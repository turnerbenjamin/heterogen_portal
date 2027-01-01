package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	h "github.com/turnerbenjamin/heterogen_portal/internal/handlers"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/routes"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates/forms"
	"github.com/turnerbenjamin/querystack/querymodel"
)

func (app *application) addRoute(pattern string, handler http.Handler) {
	app.serveMux.Handle(pattern, handler)
}

func (app *application) addRoutes() error {
	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.NoStateInit,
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
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[h.NoState]{
				h.ParseJwtMiddleware[h.NoState](app.services.authService),
				h.RequireSignInMiddleware[h.NoState](app.services.authService),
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

	// ** MAIN NAVIGATION - SYSTEM ADMIN ROUTES
	// SECURITY ROLES - SYSTEM ADMIN GRID
	if err := app.addGridRoute(routes.SecurityRolesSysAdminGridRoute); err != nil {
		return err
	}

	// ** MAIN NAVIGATION - APP ADMIN ROUTES
	// USERS - APP ADMIN GRID
	if err := app.addGridRoute(routes.UsersAppAdminGridRoute); err != nil {
		return err
	}

	// BUSINESSES - APP ADMIN GRID
	if err := app.addGridRoute(routes.BusinessesAppAdminGridRoute); err != nil {
		return err
	}

	// ** FORM ROUTES **
	// SECURITY ROLES - FORM ROUTES
	if err := app.addResourceMainFormRoutes(
		routes.SecurityRolesFormRoutes,
		forms.SecurityRolesMainForm,
	); err != nil {
		return err
	}

	// USERS - FORM ROUTES
	if err := app.addResourceMainFormRoutes(
		routes.UsersFormRoutes,
		forms.UsersMainForm,
	); err != nil {
		return err
	}

	// BUSINESSES - FORM ROUTES
	if err := app.addResourceMainFormRoutes(
		routes.BusinessesFormRoutes,
		forms.BusinessesMainForm,
	); err != nil {
		return err
	}

	return nil
}

func (app *application) addGridRoute[T querymodel.TableModel](
	gridConfig routes.MainGridRoute[T],
) error {
	gridService := app.services.gridServiceFactory.NewGridService(gridConfig.GridView)

	handler, err := h.NewMainGridRouteHandler(
		app.templateStore.ExecuteMainGrid,
		gridService,
		gridConfig,
	)
	if err != nil {
		return err
	}

	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		func() *h.MainGridState[T] {
			return h.MainGridStateInit(gridConfig)
		},
	)

	app.addRoute(
		fmt.Sprintf("GET %s", gridConfig.ResourceRoot),
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainGridState[T]]{
				h.ParseJwtMiddleware[*h.MainGridState[T]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainGridState[T]](app.services.authService),
				h.MainTableRequestEnrichment[T, *h.MainGridState[T]](),
			},
			handler.GetMainGrid,
		),
	)

	return nil
}

func (app *application) addResourceMainFormRoutes[T querymodel.TableModel](
	formRoutes routes.FormRoutes,
	mainFormTemplate templates.FormConstructor[T],
) error {

	handler, err := h.NewMainFormRouteHandler(
		formRoutes.EntityDisplayName,
		app.templateStore.ExecuteMainForm,
		mainFormTemplate,
		formRoutes,
	)
	if err != nil {
		return err
	}

	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.MainFormStateInit[T],
	)

	app.addRoute(
		fmt.Sprintf("GET %s/{id}", formRoutes.ResourceRoot),
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainFormState[T]]{
				h.ParseJwtMiddleware[*h.MainFormState[T]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainFormState[T]](app.services.authService),
			},
			handler.GetMainEditForm,
		),
	)

	app.addRoute(
		fmt.Sprintf("GET %s/new", formRoutes.ResourceRoot),
		pipeline.New(
			h.ContentTypeHtml,
			[]h.Middleware[*h.MainFormState[T]]{
				h.ParseJwtMiddleware[*h.MainFormState[T]](app.services.authService),
				h.RequireSignInMiddleware[*h.MainFormState[T]](app.services.authService),
			},
			handler.GetMainCreateForm,
		),
	)
	return nil
}
