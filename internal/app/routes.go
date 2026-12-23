package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	h "github.com/turnerbenjamin/heterogen_portal/internal/handlers"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resourceroutes"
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

	pipelineWithUserState := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.UserStateInit,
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

	if err := app.addResourceRoute(
		"/users",
		resourceroutes.UsersAdminView,
		forms.UsersMainForm,
	); err != nil {
		return err
	}

	if err := app.addResourceRoute(
		"/businesses",
		resourceroutes.BusinessesAdminView,
		forms.BusinessesMainForm,
	); err != nil {
		return err
	}

	if err := app.addResourceRoute(
		"/security-roles",
		resourceroutes.SecurityRolesAdminView,
		forms.SecurityRolesMainForm,
	); err != nil {
		return err
	}

	return nil
}

func (app *application) addResourceRoute[T querymodel.TableModel](
	resourceRoot string,
	gridConfig resourceroutes.GridConfig[T],
	mainFormConstructor templates.FormConstructor[T],
) error {
	gridService := app.services.gridServiceFactory.NewGridService(gridConfig.GridView)

	handler, err := h.NewResourceRouteHandler(
		app.templateStore.ExecuteMainGrid,
		app.templateStore.ExecuteMainForm,
		mainFormConstructor,
		gridService,
		gridConfig,
	)
	if err != nil {
		return err
	}

	if err := app.addResourceMainGridRoute(resourceRoot, handler, gridConfig); err != nil {
		return err
	}

	if err := app.addResourceMainFormRoutes(resourceRoot, handler); err != nil {
		return err
	}

	return nil
}

func (app *application) addResourceMainFormRoutes[T querymodel.TableModel](
	resourceRoot string,
	handler *h.ResourceRouteHandler[T],
) error {

	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		h.MainFormStateInit[T],
	)

	app.addRoute(
		fmt.Sprintf("GET %s/{id}", resourceRoot),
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
		fmt.Sprintf("GET %s/new", resourceRoot),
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

func (app *application) addResourceMainGridRoute[T querymodel.TableModel](
	resourceRoot string,
	handler *h.ResourceRouteHandler[T],
	gridConfig resourceroutes.GridConfig[T],
) error {
	pipeline := h.NewPipelineBuilder(
		app.handlers.errorHandler,
		os.Stdout,
		func() *h.MainGridState[T] {
			return h.MainGridStateInit(gridConfig)
		},
	)

	app.addRoute(
		fmt.Sprintf("GET %s", resourceRoot),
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
