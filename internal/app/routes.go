package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	h "github.com/turnerbenjamin/heterogen_portal/internal/handlers"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/gridconfig"
)

func (app *application) addRoute(pattern string, handler http.Handler) {
	app.serveMux.Handle(pattern, handler)
}

func (app *application) addRoutes() {
	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.NoStateInit,
	)

	pipelineWithUserState := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.UserStateInit,
	)

	pipelineWithUserTableState := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		func() *h.MainGridState[*entities.UsersModel] {
			return h.MainGridStateInit(gridconfig.UsersAdminView)
		},
	)

	pipelineWithBusinessesTableState := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		func() *h.MainGridState[*entities.BusinessesModel] {
			return h.MainGridStateInit(gridconfig.BusinessesAdminView)
		},
	)

	pipelineWithSecurityRoleTableState := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		func() *h.MainGridState[*entities.SecurityRolesModel] {
			return h.MainGridStateInit(gridconfig.SecurityRolesAdminView)
		},
	)

	if sub, err := fs.Sub(app.staticFileSystem, "static"); err == nil {
		app.addRoute("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	} else {
		app.addRoute("GET /static/", http.FileServer(http.FS(app.staticFileSystem)))
	}

	app.addRoute(
		fmt.Sprintf("GET /api/{%s}", constants.UrlParamResource),
		pipeline.New(
			h.ContentTypeJson,
			[]h.Middleware[h.NoState]{},
			app.handlers.queryApiHandler.ProcessQuery,
		),
	)

	app.addRoute(
		"GET /",
		pipelineWithUserState.New(
			h.ContentTypeHtml,
			[]h.Middleware[h.UserState]{
				h.ParseJwtMiddleware[h.UserState](app.services.authService),
				h.RequireSignInMiddleware[h.UserState](app.services.authService),
			},
			app.handlers.authHandler.GetRoot,
		),
	)

	app.addRoute(
		"GET /sign-in-redirect",
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[h.NoState]{},
			app.handlers.authHandler.GetSignInRedirect,
		),
	)

	app.addRoute(
		"GET /sign-out",
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[h.NoState]{},
			app.handlers.authHandler.GetSignOut,
		),
	)

	app.addRoute(
		"GET /signed-out",
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[h.NoState]{},
			app.handlers.authHandler.GetSignedOut,
		),
	)

	app.addRoute(
		"GET /users",
		pipelineWithUserTableState.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainGridState[*entities.UsersModel]]{
				h.ParseJwtMiddleware[*h.MainGridState[*entities.UsersModel]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainGridState[*entities.UsersModel]](app.services.authService),
				h.MainTableRequestEnrichment[*entities.UsersModel, *h.MainGridState[*entities.UsersModel]](),
			},
			app.handlers.usersHandler.GetMainGrid,
		),
	)

	app.addRoute(
		"GET /businesses",
		pipelineWithBusinessesTableState.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainGridState[*entities.BusinessesModel]]{
				h.ParseJwtMiddleware[*h.MainGridState[*entities.BusinessesModel]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainGridState[*entities.BusinessesModel]](app.services.authService),
				h.MainTableRequestEnrichment[*entities.BusinessesModel, *h.MainGridState[*entities.BusinessesModel]](),
			},
			app.handlers.businessesHandler.GetMainGrid,
		),
	)

	app.addRoute(
		"GET /security-roles",
		pipelineWithSecurityRoleTableState.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainGridState[*entities.SecurityRolesModel]]{
				h.ParseJwtMiddleware[*h.MainGridState[*entities.SecurityRolesModel]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainGridState[*entities.SecurityRolesModel]](app.services.authService),
				h.MainTableRequestEnrichment[*entities.SecurityRolesModel, *h.MainGridState[*entities.SecurityRolesModel]](),
			},
			app.handlers.securityRolesHandler.GetMainGrid,
		),
	)
}
