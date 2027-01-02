// Package handlers contains HTTP handlers for the application.
//
// This file provides a Pipeline which controls execution of the handler and any
// middleware for a given route. The pipeline is responsible for logging request
// data, handling errors and panic recovery. Generics are used to allow typed
// context to be shared by middlewares and the handler
package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
)

type contentType string

const (
	ContentTypeJson contentType = "application/json"
	ContentTypeHtml contentType = "text/html"
)

func (t contentType) String() string {
	return string(t)
}

// PipelineContext holds per-request logger and state for the pipeline.
type PipelineContext[T any] struct {
	logger            *slog.Logger
	state             T
	AuthenticatedUser *templates.AuthenticatedUser
}

type (
	// AppHandler is the signature for a handler in the pipeline. Pipeline state
	// is passed to the handler in PipelineContext and any AppErrors returned
	// will be handled by the pipeline.
	AppHandler[T any] func(http.ResponseWriter, *http.Request, *PipelineContext[T]) *etc.AppError

	// Middleware is the signature for a middleware function in the pipeline.
	// This receives the next AppHandler in the pipeline and returns a new
	// AppHandler. The returned AppHandler can be used, for instance, to perform
	// validations and exit early with an AppError if validations fail, or to
	// enrich the PipelineContext before calling the next AppHandler in the
	// pipeline.
	Middleware[T any] func(AppHandler[T]) AppHandler[T]
)

// ErrorWriter writes an AppError to the provided ResponseWriter.
type ErrorWriter interface {
	Write(http.ResponseWriter, *http.Request, *etc.AppError) error
}

// RoutePermissionGetter is used to retrieve a route permissions config by
// route key
type GetRoutePermissionConfig func(
	key permissions.AppRouteKey,
) (config permissions.RoutePermissionConfig, isDefined bool)

// PipelineBuilder is used as a factory for building a Pipeline
type PipelineBuilder[T any] struct {
	authService                 AuthService
	templateStore               TemplateStore
	routePermissionConfigGetter GetRoutePermissionConfig
	errorHandler                ErrorWriter
	rootLogger                  *slog.Logger
	stateInitialiser            func() T
}

// NewPipelineBuilder creates a PipelineBuilder using the given error writer
// and log sink.
func NewPipelineBuilder[T any](
	authService AuthService,
	templateStore TemplateStore,
	routePermissionConfigGetter GetRoutePermissionConfig,
	errorHandler ErrorWriter,
	logSink io.Writer,
	stateInitialiser func() T,
) *PipelineBuilder[T] {
	return &PipelineBuilder[T]{
		authService:                 authService,
		templateStore:               templateStore,
		routePermissionConfigGetter: routePermissionConfigGetter,
		errorHandler:                errorHandler,
		rootLogger:                  slog.New(slog.NewJSONHandler(logSink, &slog.HandlerOptions{})),
		stateInitialiser:            stateInitialiser,
	}
}

// New composes the provided middlewares and handler into an http.HandlerFunc.
// It initializes request context, recovers from panics, records timing, and
// delegates error responses to the configured ErrorWriter.
func (p *PipelineBuilder[T]) New(
	routeKey permissions.AppRouteKey,
	responseType contentType,
	middlewares []Middleware[T],
	handler AppHandler[T],
) http.HandlerFunc {
	// access route permissions - defined should always be true
	routePermissions, definied := p.routePermissionConfigGetter(routeKey)
	if !definied {
		panic(fmt.Sprintf(constants.ErrMsgUnableToAccessRoutePermissions, routeKey))
	}

	// prepend auth middlewares as required
	if routePermissions.DoRequireAuthentication || routePermissions.DoRequireAuthorisation {
		authMiddlewares := []Middleware[T]{
			parseJwtMiddleware[T](p.authService),
			requireSignInMiddleware[T](p.authService),
		}

		if routePermissions.DoRequireAuthorisation {
			authMiddlewares = append(authMiddlewares, checkUserPrivileges[T](
				routeKey,
				p.templateStore,
			))
		}

		middlewares = append(authMiddlewares, middlewares...)
	}

	pipeline := handler

	i := len(middlewares) - 1
	for i >= 0 {
		pipeline = middlewares[i](pipeline)
		i--
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", string(responseType))

		sw := &statusSpyWriter{ResponseWriter: w}
		defer sw.flush()

		startTime := time.Now()
		slogger := p.rootLogger.With(
			slog.String(constants.SlogKeyRequestMethod, r.Method),
			slog.String(constants.SlogKeyRequestPath, r.URL.Path),
			slog.String(constants.SlogKeyRequestTime, startTime.Format(time.RFC3339Nano)),
		)

		defer func() {
			if rec := recover(); rec != nil {
				slogger.Error(
					"panic",
					slog.String(constants.SlogKeyRequestPanicMsg, fmt.Sprint(rec)),
					slog.String(constants.SlogKeyRequestPanicStack, string(debug.Stack())),
				)
				http.Error(sw, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		pipelineData := &PipelineContext[T]{
			logger: slogger,
			state:  p.stateInitialiser(),
		}

		defer func() {
			pipelineData.logger.Info(
				"",
				slog.Int64(constants.SlogKeyRequestDurationMs, time.Since(startTime).Milliseconds()),
			)
		}()

		appError := pipeline(sw, r, pipelineData)
		if appError != nil {
			err := p.errorHandler.Write(sw, r, appError)
			if err != nil {
				pipelineData.AddLoggerKV(
					slog.String(constants.SlogKeyResponseWriterErr, err.Error()),
					slog.String(constants.SlogKeyRequestErr, appError.String()),
				)
				http.Error(sw, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			} else {
				pipelineData.AddLoggerKV(
					slog.String(constants.SlogKeyRequestErr, appError.String()),
				)
			}
		}

		pipelineData.logger = pipelineData.logger.With(
			slog.Int(constants.SlogKeyResponseStatusCode, sw.statusCode),
		)
	})
}

// AddLoggerKV appends key/value attributes to the pipeline logger.
func (d *PipelineContext[T]) AddLoggerKV(attrs ...slog.Attr) {
	anyAttrs := make([]any, len(attrs))
	for i, attr := range attrs {
		anyAttrs[i] = attr
	}
	d.logger = d.logger.With(anyAttrs...)
}
