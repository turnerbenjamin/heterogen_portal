package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/services"
)

func TestPipelineBuilder_New_RoutePermissionConfig(t *testing.T) {
	t.Parallel()

	t.Run("must panic if route permission config not defined", func(t *testing.T) {
		routeKey := permissions.AppRouteKey(1)

		b := NewPipelineBuilder(
			NewMockAuthService(t),
			NewMockTemplateStore(t),
			NewTestRoutePermissionConfigGetter(t, routeKey, nil, false),
			NewMockErrorWriter(t),
			io.Discard,
			NoStateInit,
		)

		handler := &testHandler[NoState]{t: t}

		assert.PanicsWithValue(
			t,
			fmt.Sprintf(constants.ErrMsgUnableToAccessRoutePermissions, routeKey),
			func() {
				b.New(routeKey, ContentTypeHtml, nil, handler.handle)
			},
		)
	})

	t.Run("default stacks must enforce authentication and authorisation", func(t *testing.T) {
		noPerms := permissions.NewPermissionsSet(
			[]permissions.ResourcePermissionKey{},
			[]permissions.MiscPermissionKey{},
		)
		privilegedRoute := permissions.SecurityRolesCreateFormRoute

		tests := []struct {
			name          string
			signedIn      bool
			authorisation bool // which stack to run
			wantCalls     int
		}{
			{"authentication blocks signed out user", false, false, 0},
			{"authentication allows signed in user", true, false, 1},
			{"authorisation blocks signed out user", false, true, 0},
			{"authorisation blocks user without privileges", true, true, 0},
		}

		for _, td := range tests {
			t.Run(td.name, func(t *testing.T) {
				as := NewMockAuthService(t)
				r := httptest.NewRequest(http.MethodGet, "/", nil)

				if td.signedIn {
					r.AddCookie(buildExpectedSetJwtCookie("token"))
					as.EXPECT().ParseUserJwtCookie("token").Return(&services.AppClaims{
						RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour)),
						UserId:           "test-user-id",
						UserDisplayName:  "Test User",
						Permissions:      noPerms,
						RoutePermissions: permissions.NewRoutePermissionSet(noPerms),
					}, nil)
				} else {
					as.EXPECT().BuildSignInRedirectRequest(mock.Anything).
						Return(&services.SignInRedirectRequest{Url: "https://example.test/sign-in"}, nil)
				}

				eh := NewMockErrorWriter(t)
				if td.signedIn && td.authorisation {
					eh.EXPECT().Write(mock.Anything, mock.Anything, mock.Anything).Return(nil)
				}

				b := NewPipelineBuilder(
					as,
					NewMockTemplateStore(t),
					NewTestRoutePermissionConfigGetter(t, privilegedRoute, &permissions.RoutePermissionConfig{
						DoRequireAuthentication: true,
						DoRequireAuthorisation:  td.authorisation,
					}, true),
					eh,
					io.Discard,
					NoStateInit,
				)

				middlewareCallCount := 0
				routeMiddlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{
					fn: func(
						r *http.Request,
						c *PipelineContext[NoState],
					) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
						middlewareCallCount++
						return r, nil, nil, nil
					},
				}})

				handlerCallCount := 0
				testHandler := &testAppHandler[NoState]{
					t: t,
					fn: func(r *http.Request, c *PipelineContext[NoState]) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
						handlerCallCount++
						return r, nil, nil, nil
					},
				}

				p := b.New(
					privilegedRoute,
					ContentTypeJson,
					routeMiddlewareStack.stack,
					testHandler.handle,
				)

				w := httptest.NewRecorder()
				p.ServeHTTP(w, r)

				assert.Equal(t, td.wantCalls, middlewareCallCount)
				assert.Equal(t, td.wantCalls, handlerCallCount)
			})
		}
	})
}

func TestPipelineBuilder_New_SetsResponseTypeCorrectly(t *testing.T) {
	t.Parallel()

	testResponseTypes := []contentType{
		ContentTypeHtml,
		ContentTypeJson,
	}

	for _, responseType := range testResponseTypes {
		testRouteKey := permissions.AppRouteKey(15)
		middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
		testHandler := &testAppHandler[NoState]{
			t: t,
			fn: func(
				r *http.Request,
				c *PipelineContext[NoState],
			) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
				return r, nil, []byte("test-query"), nil
			},
		}

		eh := NewMockErrorWriter(t)
		b := NewPipelineBuilder(
			NewMockAuthService(t),
			NewMockTemplateStore(t),
			NewTestRoutePermissionConfigGetter(
				t,
				testRouteKey,
				nil,
				true,
			),
			eh,
			&bytes.Buffer{},
			NoStateInit,
		)
		p := b.New(testRouteKey, responseType, middlewareStack.stack, testHandler.handle)

		r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
		w := httptest.NewRecorder()

		p.ServeHTTP(w, r)

		rawContentType := w.Header().Get("Content-Type")
		gotContentType, _, err := mime.ParseMediaType(rawContentType)

		require.NoError(t, err)

		assert.Equal(t, responseType.String(), gotContentType)
	}
}

func TestPipelineBuilder_New_invokesHandler(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(22)
	wantBody := []byte("expected-body")
	wantStatusCode := 418

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, &wantStatusCode, wantBody, nil
		},
	}

	eh := NewMockErrorWriter(t)
	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		eh,
		&bytes.Buffer{},
		NoStateInit,
	)

	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)
	assert.Equal(t, wantStatusCode, w.Result().StatusCode)
	assert.EqualValues(t, string(wantBody), w.Body.String())
}

func TestPipelineBuilder_New_defaultsStatusTo200_whenWriteWithoutHeader(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(42)
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, []byte("expected-body"), nil
		},
	}
	eh := NewMockErrorWriter(t)
	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		eh,
		&bytes.Buffer{},
		NoStateInit,
	)

	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	wantStatusCode := 200
	gotStatusCode := w.Result().StatusCode
	assert.Equal(t, wantStatusCode, gotStatusCode)
}

func TestPipelineBuilder_New_flushesHeaderOnlyResponse(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(666)
	wantLocation := "/target"
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	handler := func(w http.ResponseWriter, r *http.Request, c *PipelineContext[NoState]) *etc.AppError {
		w.Header().Set("Location", wantLocation)
		w.WriteHeader(http.StatusSeeOther)
		return nil
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeHtml, middlewareStack.stack, handler)

	r := httptest.NewRequest("GET", "/source", nil)
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	assert.Equal(t, http.StatusSeeOther, w.Result().StatusCode)
	assert.Equal(t, wantLocation, w.Result().Header.Get("Location"))
	assert.Empty(t, w.Body.String())
}

func TestPipelineBuilder_New_appliesMiddlewaresCorrectly(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(67)
	middlewareCount := 5
	wantCalls := make([]string, 0, middlewareCount)
	gotCalls := make([]string, 0, middlewareCount)
	middlewares := make([]testMiddleware[NoState], 0, middlewareCount)

	for i := range middlewareCount {
		id := fmt.Sprintf("mw-id-%d", i)
		wantCalls = append(wantCalls, id)
		middlewares = append(middlewares, testMiddleware[NoState]{
			fn: func(
				r *http.Request,
				c *PipelineContext[NoState],
			) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
				gotCalls = append(gotCalls, id)
				return r, nil, nil, nil
			},
		})
	}
	middlewareStack := newTestMiddlewareStack(t, middlewares)

	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, []byte("expected-body"), nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	assert.Equal(t, middlewareCount, len(gotCalls))
	for i, wantCall := range wantCalls {
		gotCall := gotCalls[i]
		assert.Equal(t, wantCall, gotCall)
	}
}

func TestPipelineBuilder_New_middlewareCanModifyRequest_andHandlerSeesChange(t *testing.T) {
	t.Parallel()

	type mwKey string
	testRouteKey := permissions.AppRouteKey(15)
	wantBodyKey := mwKey("want_body_key")
	wantBodyValue := []byte("want_body_value")

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			updatedRequest := r.WithContext(
				context.WithValue(r.Context(), wantBodyKey, wantBodyValue),
			)
			return updatedRequest, nil, nil, nil
		},
	},
	})

	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			gotWantBodyValue, ok := r.Context().Value(wantBodyKey).([]byte)
			if !ok {
				gotWantBodyValue = []byte("unexpected-body")
			}

			return r, nil, gotWantBodyValue, nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	assert.Equal(t, string(wantBodyValue), w.Body.String())
}

func TestPipelineBuilder_New_middlewareCanModifyResponseBeforeHandler(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(88)
	wantBody := []byte("want_body")
	wantStatusCode := 400

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, &wantStatusCode, wantBody, nil
		},
	},
	})

	handlerCallCount := 0
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			handlerCallCount = handlerCallCount + 1
			sc := 200
			return r, &sc, []byte("unexpected_body_value"), nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))

	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	gotStatusCode := w.Result().StatusCode
	assert.Equal(t, wantStatusCode, gotStatusCode)
	assert.Equal(t, string(wantBody), w.Body.String())
	assert.Equal(t, 0, handlerCallCount)
}

func TestPipelineBuilder_New_invokesHandlerDirectly_WhenNoMiddlewares(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(12)
	wantBody := []byte("expected-body")
	wantStatusCode := 418

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, &wantStatusCode, wantBody, nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)
	assert.Equal(t, string(wantBody), w.Body.String())
	assert.Equal(t, wantStatusCode, w.Result().StatusCode)
}

func TestPipelineBuilder_New_invokesHandlerDirectly_WhenMiddlewaresIsNil(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(77)
	wantBody := []byte("expected-body")
	wantStatusCode := 418

	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, &wantStatusCode, wantBody, nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, nil, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)
	assert.Equal(t, string(wantBody), w.Body.String())
	assert.Equal(t, wantStatusCode, w.Result().StatusCode)
}

func TestPipelineBuilder_New_initializesPipelineContext_withCorrectState(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(101)
	wantPipelineStateValue := 0
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[testPipelineStateInterface]{{}})

	gotPipelineStateValue := wantPipelineStateValue - 1
	testHandler := &testAppHandler[testPipelineStateInterface]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[testPipelineStateInterface],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			gotPipelineStateValue = c.state.getValue()
			return r, nil, nil, nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		newTestPipelineState,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)
	assert.Equal(t, wantPipelineStateValue, gotPipelineStateValue)
}

func TestPipelineBuilder_New_carriesPipelineContextState_throughMiddlewareChain(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(22)
	middlewareCount := 5
	middlewares := make([]testMiddleware[testPipelineStateInterface], 0, middlewareCount)

	wantStateValue := 0
	for i := range middlewareCount {
		wantStateValue = wantStateValue + (i + 1)
		middlewares = append(middlewares, testMiddleware[testPipelineStateInterface]{
			fn: func(
				r *http.Request,
				c *PipelineContext[testPipelineStateInterface],
			) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
				c.state.setValue(c.state.getValue() + (i + 1))
				return r, nil, nil, nil
			},
		})
	}
	middlewareStack := newTestMiddlewareStack(t, middlewares)

	gotStateValue := 0
	testHandler := &testAppHandler[testPipelineStateInterface]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[testPipelineStateInterface],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			gotStateValue = c.state.getValue()
			return r, nil, []byte("expected-body"), nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		newTestPipelineState,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	assert.Equal(t, wantStateValue, gotStateValue)
}

func TestPipelineBuilder_New_invokesErrorHandler_whenHandlerReturnsError(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(92)
	testAppError := &etc.AppError{
		Code:         403,
		ErrorMessage: "expected_error",
	}

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, []byte("expected_body"), testAppError
		},
	}

	errorHandler := NewMockErrorWriter(t)

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		errorHandler,
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	errorHandler.EXPECT().Write(mock.Anything, r, testAppError).Return(nil)
	p.ServeHTTP(w, r)
}

func TestPipelineBuilder_New_invokesErrorHandler_whenMiddlewareReturnsError(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(999)
	testAppError := &etc.AppError{
		Code:         405,
		ErrorMessage: "expected_error",
	}

	middlewareCount := 10
	middlewares := make([]testMiddleware[NoState], 0, middlewareCount)

	failingMiddlewareIndex := 3
	gotMiddlewareCalls := 0
	for i := range middlewareCount {
		middlewares = append(middlewares, testMiddleware[NoState]{
			fn: func(
				r *http.Request,
				c *PipelineContext[NoState],
			) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
				gotMiddlewareCalls = gotMiddlewareCalls + 1
				if i == failingMiddlewareIndex {
					return r, nil, nil, testAppError
				}
				return r, nil, nil, nil
			},
		})
	}
	middlewareStack := newTestMiddlewareStack(t, middlewares)

	gotHandlerCalls := 0
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			gotHandlerCalls = gotHandlerCalls + 1
			return r, nil, []byte("expected_body"), nil
		},
	}

	errorHandler := NewMockErrorWriter(t)

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		errorHandler,
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	errorHandler.EXPECT().Write(mock.Anything, r, testAppError).Return(nil)

	p.ServeHTTP(w, r)

	assert.Equal(t, failingMiddlewareIndex+1, gotMiddlewareCalls)
	assert.Equal(t, 0, gotHandlerCalls)
}

func TestPipelineBuilder_New_handlesErrorWriterReturningError(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(777)
	testAppError := &etc.AppError{
		Code:         402,
		ErrorMessage: "some_error",
	}

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, []byte("expected_body"), testAppError
		},
	}

	writeError := errors.New("this is a test error message")
	errorHandler := NewMockErrorWriter(t)

	logSink := &bytes.Buffer{}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		errorHandler,
		logSink,
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	errorHandler.EXPECT().Write(mock.Anything, r, testAppError).Return(writeError)

	p.ServeHTTP(w, r)

	assertLogsContain(
		t,
		logSink,
		map[string]any{
			constants.SlogKeyResponseWriterErr: writeError.Error(),
			constants.SlogKeyRequestErr:        testAppError.String(),
		},
	)
	assert.Equal(t, http.StatusInternalServerError, w.Result().StatusCode)
}

func TestPipelineBuilder_New_logsResponseErrorWhenErrorWriterSucceeds(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(5)
	testAppError := &etc.AppError{
		Code:         402,
		ErrorMessage: "some_error",
	}

	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, []byte("expected_body"), testAppError
		},
	}

	logSink := &bytes.Buffer{}
	eh := NewMockErrorWriter(t)

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		eh,
		logSink,
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	eh.EXPECT().Write(mock.Anything, r, testAppError).Return(nil)

	p.ServeHTTP(w, r)

	assertLogsContain(
		t,
		logSink,
		map[string]any{
			constants.SlogKeyRequestErr: testAppError.String(),
		},
	)
}

func TestPipelineBuilder_New_includesRequestDataInLogs(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(500)
	wantStatusCode := 201
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, &wantStatusCode, []byte("expected_body"), nil
		},
	}

	logSink := &bytes.Buffer{}
	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		logSink,
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	assertLogsContain(
		t,
		logSink,
		map[string]any{
			constants.SlogKeyRequestMethod:      r.Method,
			constants.SlogKeyRequestPath:        r.URL.Path,
			constants.SlogKeyRequestTime:        mock.Anything,
			constants.SlogKeyRequestDurationMs:  mock.Anything,
			constants.SlogKeyResponseStatusCode: float64(wantStatusCode),
		},
	)
}

func TestPipelineBuilder_New_RecoversFromHandlerPanic(t *testing.T) {
	t.Parallel()
	testRouteKey := permissions.AppRouteKey(700)
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{}})
	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			panic("handler panic")
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	wantStatusCode := 500
	gotStatusCode := w.Result().StatusCode
	assert.Equal(t, wantStatusCode, gotStatusCode)
}

func TestPipelineBuilder_New_RecoversFromMiddlewarePanic(t *testing.T) {
	t.Parallel()

	testRouteKey := permissions.AppRouteKey(11235)
	middlewareStack := newTestMiddlewareStack(t, []testMiddleware[NoState]{{
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			panic("middleware panic")
		},
	}})

	testHandler := &testAppHandler[NoState]{
		t: t,
		fn: func(
			r *http.Request,
			c *PipelineContext[NoState],
		) (request *http.Request, statusCode *int, response []byte, err *etc.AppError) {
			return r, nil, nil, nil
		},
	}

	b := NewPipelineBuilder(
		NewMockAuthService(t),
		NewMockTemplateStore(t),
		NewTestRoutePermissionConfigGetter(
			t,
			testRouteKey,
			nil,
			true,
		),
		NewMockErrorWriter(t),
		&bytes.Buffer{},
		NoStateInit,
	)
	p := b.New(testRouteKey, ContentTypeJson, middlewareStack.stack, testHandler.handle)

	r := httptest.NewRequest("POST", "/test", strings.NewReader(""))
	w := httptest.NewRecorder()

	p.ServeHTTP(w, r)

	wantStatusCode := 500
	gotStatusCode := w.Result().StatusCode
	assert.Equal(t, wantStatusCode, gotStatusCode)
}

type testPipelineStateInterface interface {
	getValue() int
	setValue(int)
}

type testPipelineState struct {
	value int
}

func newTestPipelineState() testPipelineStateInterface {
	return &testPipelineState{}
}

func (s *testPipelineState) getValue() int {
	return s.value
}

func (s *testPipelineState) setValue(v int) {
	s.value = v
}

type testAppHandler[T any] struct {
	t  testing.TB
	fn func(r *http.Request, c *PipelineContext[T]) (request *http.Request, statusCode *int, response []byte, err *etc.AppError)
}

func (h *testAppHandler[T]) handle(w http.ResponseWriter, r *http.Request, c *PipelineContext[T]) *etc.AppError {
	h.t.Helper()

	_, statusCode, res, appErr := h.fn(r, c)
	if appErr != nil {
		return appErr
	}

	if statusCode != nil {
		w.WriteHeader(*statusCode)
	}

	if res == nil {
		res = []byte("default_body")
	}
	_, err := w.Write(res)
	if err != nil {
		h.t.Fatalf("failed to write response: %s", err.Error())
	}
	return nil
}

type testMiddleware[T any] struct {
	t  testing.TB
	fn func(r *http.Request, c *PipelineContext[T]) (request *http.Request, statusCode *int, response []byte, err *etc.AppError)
}

func (m *testMiddleware[T]) handle(h AppHandler[T]) AppHandler[T] {
	return func(w http.ResponseWriter, r *http.Request, c *PipelineContext[T]) *etc.AppError {
		m.t.Helper()

		if m.fn == nil {
			return h(w, r, c)
		}

		request, statusCode, response, err := m.fn(r, c)

		if err != nil {
			return err
		}
		r = request

		if statusCode != nil {
			w.WriteHeader(*statusCode)
		}

		if response != nil {
			_, err := w.Write(response)
			if err != nil {
				m.t.Fatal(err.Error())
			}
			return nil
		}

		return h(w, r, c)
	}
}

type testMiddlewareStack[T any] struct {
	stack  []Middleware[T]
	calls  []string
	errors []etc.AppError
	count  int
}

func newTestMiddlewareStack[T any](t testing.TB, data []testMiddleware[T]) *testMiddlewareStack[T] {
	t.Helper()

	c := len(data)
	s := &testMiddlewareStack[T]{
		stack:  make([]Middleware[T], c),
		calls:  make([]string, 0),
		errors: make([]etc.AppError, c),
		count:  c,
	}

	for i, mw := range data {
		mw.t = t
		s.stack[i] = mw.handle
	}
	return s
}

func NewTestRoutePermissionConfigGetter(
	t *testing.T,
	routeKey permissions.AppRouteKey,
	config *permissions.RoutePermissionConfig,
	isDefined bool,
) GetRoutePermissionConfig {
	c := permissions.RoutePermissionConfig{}
	if config != nil {
		c = *config
	}
	return func(submittedKey permissions.AppRouteKey) (permissions.RoutePermissionConfig, bool) {
		assert.Equal(t, routeKey, submittedKey)
		return c, isDefined
	}
}
