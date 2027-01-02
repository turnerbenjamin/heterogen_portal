// Package handlers contains HTTP handlers for the application.
//
// This file provides handlers responsible for authentication
package handlers

import (
	"context"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
)

// parseJwtMiddleware parses app jwt cookies, retrieves the user and adds it
// to pipeline context. If there is no cookie, or it cannot be parsed, user will
// not be set on the pipeline context
func parseJwtMiddleware[T any](authService AuthService) Middleware[T] {
	return func(next AppHandler[T]) AppHandler[T] {
		return func(w http.ResponseWriter, r *http.Request, c *PipelineContext[T]) *etc.AppError {
			jwtCookie, err := r.Cookie(constants.IdentifierJwtCookie)
			if err != nil {
				return next(w, r, c)
			}

			cookieClaims, err := authService.ParseUserJwtCookie(jwtCookie.Value)
			// if the user cookie is not valid - log the error, unset the cookie and
			// continue without setting authenticated user
			if err != nil {
				c.AddLoggerKV(slog.String(
					constants.SlogKeyNonFatalErrParseAppJWT,
					err.Error(),
				))
				unsetJwtCookie(w)
				return next(w, r, c)
			}

			// if the cookie refresh at time has passed or the permissions are
			// invalid, refresh the cookie to keep the claims up to date
			if time.Now().After(cookieClaims.RefreshAt.Time) ||
				!cookieClaims.Permissions.Validate() ||
				!cookieClaims.RoutePermissions.Validate() {
				refreshCookieResponse, err := authService.RefreshCookie(
					r.Context(),
					cookieClaims,
				)
				if err != nil {
					return etc.NewServerError(err)
				}
				setJwtCookie(w, refreshCookieResponse.TokenString)

				cookieClaims = &refreshCookieResponse.Claims
			}

			// Set authenticated user data on the pipeline
			c.AuthenticatedUser = &templates.AuthenticatedUser{
				Id:               cookieClaims.UserId,
				DisplayName:      cookieClaims.UserDisplayName,
				Permissions:      cookieClaims.Permissions,
				RoutePermissions: cookieClaims.RoutePermissions,
			}

			// Update context with the user id so that it can be set as context on
			// db queries for the purposes of RLS
			r = r.WithContext(context.WithValue(
				r.Context(),
				constants.CtxKeyStringUserId,
				cookieClaims.UserId,
			))

			return next(w, r, c)
		}
	}
}

// requireSignInMiddleware accesses user state from the pipeline context. If
// user is nil, they will be redirected to authenticate with the auth provider.
// This middleware should be called after NewParseJwtMiddleware
func requireSignInMiddleware[T any](authService AuthService) Middleware[T] {
	return func(next AppHandler[T]) AppHandler[T] {
		return func(w http.ResponseWriter, r *http.Request, c *PipelineContext[T]) *etc.AppError {
			// If user is nil, redirect to sign-in service
			if c.AuthenticatedUser == nil || c.AuthenticatedUser.Id == "" {
				redirectReq, err := authService.BuildSignInRedirectRequest(r.URL.Path)
				if err != nil {
					return etc.NewServerError(err)
				}

				// store oidc state in a cookie so it can be retrieved on the
				// redirect post sign-in for validation/authorisation when
				// exchanging the returned code for an id token
				setOidcStateCookie(w, redirectReq.SignedOidcState)
				redirect(w, r, redirectReq.Url)
				return nil
			}
			return next(w, r, c)
		}
	}
}

func checkUserPrivileges[T any](routeKey permissions.AppRouteKey, templateStore TemplateStore) Middleware[T] {
	return func(next AppHandler[T]) AppHandler[T] {
		return func(w http.ResponseWriter, r *http.Request, c *PipelineContext[T]) *etc.AppError {

			// If user is authenticated return early
			if c.AuthenticatedUser != nil &&
				c.AuthenticatedUser.Id != "" &&
				c.AuthenticatedUser.RoutePermissions.Has(routeKey) {
				return next(w, r, c)
			}

			statusCode := http.StatusForbidden
			if c.AuthenticatedUser == nil || c.AuthenticatedUser.Id == "" {
				statusCode = http.StatusUnauthorized
			}
			w.WriteHeader(statusCode)

			// access content type
			rawContentTypeValue := w.Header().Get("Content-Type")
			contentType, _, err := mime.ParseMediaType(rawContentTypeValue)
			if err != nil {
				return etc.NewServerError(err)
			}

			// Use unauthorised page when content type is html
			if contentType == string(ContentTypeHtml) {
				err := templateStore.ExecuteUnauthorisedPage(
					r.Context(),
					w,
					templates.PageConfig{
						ContentOnly:       false,
						Title:             "Heterogen - Unauthorised Access",
						AuthenticatedUser: c.AuthenticatedUser,
					},
				)
				if err != nil {
					return etc.NewServerError(err)
				}
				return nil
			}

			// return an error otherwise and let the error writer manage it
			return &etc.AppError{
				Code:         statusCode,
				ErrorMessage: "you have not been authorised to access this route",
				InnerError:   nil,
			}
		}
	}
}
