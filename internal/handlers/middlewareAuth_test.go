package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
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
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
)

func TestParseJwtMiddleware_CallsNextWithAuthenticatedUserNilWhenNoCookie(t *testing.T) {
	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	w := httptest.NewRecorder()
	c := &PipelineContext[NoState]{}

	next := testHandler[NoState]{t: t}

	as := NewMockAuthService(t)
	mw := parseJwtMiddleware[NoState](as)(next.handle)

	err := mw(w, r, c)

	assert.Nil(t, err)
	assert.Equal(t, 1, next.callCount)

	var wantAuthenticatedUser *templates.AuthenticatedUser = nil
	assert.Equal(t, wantAuthenticatedUser, c.AuthenticatedUser)
}

func TestParseJwtMiddleware_HandlesErrorsReturnedFromAuthService(t *testing.T) {
	testUserId := "a-test-user-id"
	parseUserErr := errors.New("test-parse-user-error")
	testCookieJwtToken := "some-jwt-token"

	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	r.AddCookie(buildExpectedSetJwtCookie(testCookieJwtToken))

	w := httptest.NewRecorder()

	logSink := &bytes.Buffer{}
	c := &PipelineContext[NoState]{
		state:  NoStateInit(),
		logger: slog.New(slog.NewJSONHandler(logSink, &slog.HandlerOptions{})),
	}

	next := testHandler[NoState]{t: t}

	as := NewMockAuthService(t)
	as.
		EXPECT().ParseUserJwtCookie(testCookieJwtToken).
		Return(&services.AppClaims{UserId: testUserId}, parseUserErr)

	mw := parseJwtMiddleware[NoState](as)(next.handle)

	appErr := mw(w, r, c)
	c.logger.Log(context.Background(), slog.LevelInfo, "test")

	assert.Nil(t, appErr)
	assert.Equal(t, 1, next.callCount)

	var wantAuthenticatedUser *templates.AuthenticatedUser = nil
	assert.Equal(t, wantAuthenticatedUser, c.AuthenticatedUser)

	require.Equal(t, 1, len(w.Result().Cookies()))
	gotUnsetCookie := w.Result().Cookies()[0]
	gotUnsetCookie.Raw = ""
	gotUnsetCookie.RawExpires = ""

	wantUnsetCookie := buildExpectedUnsetAppJwtCookie()
	assert.EqualValues(t, wantUnsetCookie, gotUnsetCookie)
	assertLogsContain(
		t,
		logSink,
		map[string]any{
			constants.SlogKeyNonFatalErrParseAppJWT: parseUserErr.Error(),
		},
	)
}

func TestParseJwtMiddleware_HandlesErrorsOnRefreshCookie(t *testing.T) {
	testCookieJwtToken := "some-jwt-token"
	wantErr := errors.New("refresh-cookie-error")

	testUserPermissions := permissions.NewPermissionsSet([]permissions.ResourcePermissionKey{}, []permissions.MiscPermissionKey{})
	testRoutePermissions := permissions.NewRoutePermissionSet(testUserPermissions)

	require.True(t, testUserPermissions.Validate(), "test permission set must be valid")
	require.True(t, testRoutePermissions.Validate(), "test route permission set must be valid")

	testClaims := &services.AppClaims{
		RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * -24)),
		UserId:           "test-user-id",
		UserDisplayName:  "Test User Display Name",
		Permissions:      testUserPermissions,
		RoutePermissions: testRoutePermissions,
	}

	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	r.AddCookie(buildExpectedSetJwtCookie(testCookieJwtToken))

	w := httptest.NewRecorder()
	c := &PipelineContext[NoState]{}
	next := testHandler[NoState]{t: t}

	as := NewMockAuthService(t)
	as.
		EXPECT().ParseUserJwtCookie(testCookieJwtToken).
		Return(testClaims, nil)

	as.
		EXPECT().RefreshCookie(r.Context(), testClaims).
		Return(nil, wantErr)

	mw := parseJwtMiddleware[NoState](as)(next.handle)

	err := mw(w, r, c)

	assert.NotNil(t, err)
	assert.Equal(t, wantErr, err.InnerError)
}

func TestParseJwtMiddleware_SetsUserOnContextOnSuccessfulParse(t *testing.T) {
	testCookieJwtToken := "some-jwt-token"

	testUserPermissions := permissions.NewPermissionsSet([]permissions.ResourcePermissionKey{}, []permissions.MiscPermissionKey{})
	testRoutePermissions := permissions.NewRoutePermissionSet(testUserPermissions)

	require.True(t, testUserPermissions.Validate(), "test permission set must be valid")
	require.True(t, testRoutePermissions.Validate(), "test route permission set must be valid")

	testClaims := &services.AppClaims{
		RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
		UserId:           "test-user-id",
		UserDisplayName:  "Test User Display Name",
		Permissions:      testUserPermissions,
		RoutePermissions: testRoutePermissions,
	}

	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	r.AddCookie(buildExpectedSetJwtCookie(testCookieJwtToken))

	w := httptest.NewRecorder()
	c := &PipelineContext[NoState]{}
	next := testHandler[NoState]{t: t}

	as := NewMockAuthService(t)
	as.
		EXPECT().ParseUserJwtCookie(testCookieJwtToken).
		Return(testClaims, nil)

	mw := parseJwtMiddleware[NoState](as)(next.handle)

	err := mw(w, r, c)

	assert.Nil(t, err)
	assert.Equal(t, 1, next.callCount)

	require.NotNil(t, c.AuthenticatedUser)
	assert.Equal(t, testClaims.UserId, c.AuthenticatedUser.Id)
	assert.Equal(t, testClaims.UserDisplayName, c.AuthenticatedUser.DisplayName)
	assert.Equal(t, testClaims.Permissions, c.AuthenticatedUser.Permissions)
	assert.Equal(t, testClaims.RoutePermissions, c.AuthenticatedUser.RoutePermissions)
}

func TestParseJwtMiddleware_SetsUserOnContextOnSuccessfulParseWherePermissionsExpired(t *testing.T) {

	const expiryReasonRefreshAt = 0
	const expiryReasonInvalidPermissions = 1
	const expiryReasonInvalidRoutePermissions = 2

	tests := []struct {
		name   string
		reason int
	}{
		{name: "expired refresh at", reason: expiryReasonRefreshAt},
		{name: "invalid permissions", reason: expiryReasonInvalidPermissions},
		{name: "invalid route permissions", reason: expiryReasonInvalidRoutePermissions},
	}

	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			expiredJWTCookie := "expired-jwt-token"

			buildExpiredPermissionSet := func(isValid bool) permissions.PermissionsSet {
				if isValid {
					s := permissions.NewPermissionsSet(
						[]permissions.ResourcePermissionKey{permissions.ResourcePermissionKeyBusinessesCreateGlobal},
						[]permissions.MiscPermissionKey{},
					)
					require.True(t, s.Validate(), "expired permission set must be valid")
					return s
				} else {
					s := permissions.PermissionsSet{Version: "invalid"}
					require.False(t, s.Validate(), "expired permission set must be invalid")
					return s
				}
			}

			buildExpiredRoutePermissionSet := func(isValid bool) permissions.RoutePermissionSet {
				if isValid {
					s := permissions.NewRoutePermissionSet(permissions.PermissionsSet{})
					require.True(t, s.Validate(), "expired route permission set must be valid")
					return s
				} else {
					s := permissions.RoutePermissionSet{Version: "invalid"}
					require.False(t, s.Validate(), "expired route permission set must be invalid")
					return s
				}
			}

			expiredUserPermissions := buildExpiredPermissionSet(td.reason != expiryReasonInvalidPermissions)
			expiredRoutePermissions := buildExpiredRoutePermissionSet(td.reason != expiryReasonInvalidRoutePermissions)

			expiredClaims := &services.AppClaims{
				RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
				UserId:           "expired-test-user-id",
				UserDisplayName:  "Expired Test User Display Name",
				Permissions:      expiredUserPermissions,
				RoutePermissions: expiredRoutePermissions,
			}
			if td.reason == expiryReasonRefreshAt {
				expiredClaims.RefreshAt = jwt.NewNumericDate(time.Now().Add(time.Hour * -24))
			}

			refreshedJWTCookie := "refreshed-jwt-token"

			refreshedUserPermissions := permissions.NewPermissionsSet(
				[]permissions.ResourcePermissionKey{},
				[]permissions.MiscPermissionKey{permissions.MiscPermissionAssignSecurityRole},
			)
			refreshedRoutePermissions := permissions.NewRoutePermissionSet(refreshedUserPermissions)

			require.True(t, refreshedRoutePermissions.Validate(), "refreshed permission set must be valid")
			require.True(t, refreshedRoutePermissions.Validate(), "refreshed route permission set must be valid")
			require.False(t, refreshedRoutePermissions.Equals(expiredRoutePermissions), "refreshed route permissions must not equal expired route permissions")

			refreshedClaims := services.AppClaims{
				RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
				UserId:           "refreshed-test-user-id",
				UserDisplayName:  "Refreshed Test User Display Name",
				Permissions:      refreshedUserPermissions,
				RoutePermissions: refreshedRoutePermissions,
			}

			r := httptest.NewRequest("GET", "/", strings.NewReader(""))
			r.AddCookie(buildExpectedSetJwtCookie(expiredJWTCookie))

			w := httptest.NewRecorder()
			c := &PipelineContext[NoState]{}
			next := testHandler[NoState]{t: t}

			as := NewMockAuthService(t)
			as.
				EXPECT().ParseUserJwtCookie(expiredJWTCookie).
				Return(expiredClaims, nil)

			as.
				EXPECT().RefreshCookie(r.Context(), expiredClaims).
				Return(&services.RefreshCookieResponse{
					TokenString: refreshedJWTCookie,
					Claims:      refreshedClaims,
				}, nil)

			mw := parseJwtMiddleware[NoState](as)(next.handle)

			err := mw(w, r, c)

			assert.Nil(t, err)
			assert.Equal(t, 1, next.callCount)

			require.NotNil(t, c.AuthenticatedUser)
			assert.Equal(t, refreshedClaims.UserId, c.AuthenticatedUser.Id)
			assert.Equal(t, refreshedClaims.UserDisplayName, c.AuthenticatedUser.DisplayName)
			assert.Equal(t, refreshedClaims.Permissions, c.AuthenticatedUser.Permissions)
			assert.Equal(t, refreshedClaims.RoutePermissions, c.AuthenticatedUser.RoutePermissions)
		})
	}
}

func TestRequireSignInMiddleware_RedirectsUserToSignInWhenUserIsNil(t *testing.T) {
	t.Parallel()

	testData := []struct {
		isHtmx            bool
		redirectKey       string
		signInRedirectReq *services.SignInRedirectRequest
	}{
		{
			isHtmx:      true,
			redirectKey: "HX-Redirect",
			signInRedirectReq: &services.SignInRedirectRequest{
				Url:             "https://test-redirect-link-1/sign-in",
				SignedOidcState: "some state",
			},
		},
		{
			isHtmx:      false,
			redirectKey: "Location",
			signInRedirectReq: &services.SignInRedirectRequest{
				Url:             "https://test-redirect-link-2/sign-in",
				SignedOidcState: "more state",
			},
		},
	}

	for _, td := range testData {
		wantCode := 303
		wantPath := td.signInRedirectReq.Url
		wantTestHandlerCallCount := 0
		wantCookie := &http.Cookie{
			Name:     constants.IdentifierOidcStateCookie,
			Value:    td.signInRedirectReq.SignedOidcState,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			Path:     "/sign-in-redirect",
			MaxAge:   600,
			Quoted:   true,
		}

		r := httptest.NewRequest("GET", "/", strings.NewReader(""))
		if td.isHtmx {
			r.Header.Set(constants.HxRequestHeaderRequest, "true")
		}

		w := httptest.NewRecorder()
		c := &PipelineContext[NoState]{}

		as := NewMockAuthService(t)
		as.
			EXPECT().BuildSignInRedirectRequest(mock.Anything).
			Return(td.signInRedirectReq, nil)

		testHandler := &testHandler[NoState]{t: t}
		mw := requireSignInMiddleware[NoState](as)(testHandler.handle)
		err := mw(w, r, c)

		assert.Nil(t, err)
		assert.Equal(t, wantCode, w.Code)
		assert.Equal(t, wantPath, w.Result().Header.Get(td.redirectKey))

		cookies := w.Result().Cookies()
		assert.Equal(t, 1, len(cookies))

		gotCookie := cookies[0]
		gotCookie.Raw = ""

		assert.EqualValues(t, wantCookie, gotCookie)
		assert.Equal(t, wantTestHandlerCallCount, testHandler.callCount)
	}
}

func TestRequireSignInMiddleware_HandlesAuthServicesErrors(t *testing.T) {
	t.Parallel()

	wantInnerError := errors.New("test auth services err")
	wantAppError := &etc.AppError{
		Code:         http.StatusInternalServerError,
		ErrorMessage: constants.ErrMsgInternalServerError,
		InnerError:   wantInnerError,
	}
	wantTestHandlerCallCount := 0

	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	w := httptest.NewRecorder()
	c := &PipelineContext[NoState]{}

	as := NewMockAuthService(t)
	as.
		EXPECT().BuildSignInRedirectRequest(mock.Anything).
		Return(nil, wantInnerError)

	testHandler := &testHandler[NoState]{t: t}
	mw := requireSignInMiddleware[NoState](as)(testHandler.handle)
	err := mw(w, r, c)

	assert.EqualValues(t, wantAppError, err)
	assert.Equal(t, wantTestHandlerCallCount, testHandler.callCount)
}

func TestRequireSignInMiddleware_CallsNextWhenUserIsNotNil(t *testing.T) {
	t.Parallel()
	wantTestHandlerCallCount := 1

	r := httptest.NewRequest("GET", "/", strings.NewReader(""))
	w := httptest.NewRecorder()
	c := &PipelineContext[NoState]{}
	c.AuthenticatedUser = &templates.AuthenticatedUser{
		Id:          "some id",
		DisplayName: "a display name",
	}
	as := NewMockAuthService(t)

	testHandler := &testHandler[NoState]{t: t}
	mw := requireSignInMiddleware[NoState](as)(testHandler.handle)
	err := mw(w, r, c)

	assert.Nil(t, err)
	assert.Equal(t, wantTestHandlerCallCount, testHandler.callCount)
}

type testHandler[T any] struct {
	t          *testing.T
	returnsErr *etc.AppError
	callCount  int
}

func (m *testHandler[T]) handle(_ http.ResponseWriter, _ *http.Request, _ *PipelineContext[T]) *etc.AppError {
	m.t.Helper()

	m.callCount = m.callCount + 1
	return m.returnsErr
}

func assertLogsContain(t testing.TB, logSink *bytes.Buffer, wantAttributes map[string]any) {
	t.Helper()

	gotLogAttributes := map[string]any{}
	err := json.Unmarshal(logSink.Bytes(), &gotLogAttributes)
	require.NoError(t, err)

	for k, v := range wantAttributes {
		gotV, ok := gotLogAttributes[k]
		require.Equal(t, true, ok)

		if v != mock.Anything {
			assert.Equal(t, v, gotV)
		}
	}
}
