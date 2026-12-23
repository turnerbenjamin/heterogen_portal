package app

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"

	"github.com/turnerbenjamin/heterogen_portal/internal/db"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/handlers"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/gridconfig"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/heterogen_portal/internal/services"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates/templatestore"
)

type appRepos struct {
	userRepo           *db.UserRepo
	publicQueryRepo    *db.QueryRepo
	protectedQueryRepo *db.QueryRepo
}

type appServices struct {
	authService          *services.AuthService
	queryApiService      *services.QueryApiService
	businessesService    *services.BusinessService
	usersService         *services.UsersService
	securityRolesService *services.SecurityRolesService
}

type appHandlers struct {
	authHandler          *handlers.AuthHandler
	errorHandler         *handlers.ErrorHandler
	queryApiHandler      *handlers.QueryApiHandler
	usersHandler         *handlers.ResourceRouteHandler[*entities.UsersModel]
	businessesHandler    *handlers.ResourceRouteHandler[*entities.BusinessesModel]
	securityRolesHandler *handlers.ResourceRouteHandler[*entities.SecurityRolesModel]
}

type application struct {
	appContext       context.Context
	dbConnection     *db.Database
	staticFileSystem fs.FS
	templateStore    *templatestore.Store
	services         *appServices
	handlers         *appHandlers
	serveMux         *http.ServeMux
	server           *http.Server
}

func (a *application) Start() error {
	return a.server.ListenAndServe()
}

func (a *application) Shutdown(shutdownContext context.Context) error {
	return a.server.Shutdown(shutdownContext)
}

func (a *application) Address() string {
	return a.server.Addr
}

func Init(
	ctx context.Context,
	appSettings *etc.AppSettings,
	staticFileSystem fs.FS,
) (*application, error) {
	var err error
	app := &application{
		appContext:       ctx,
		staticFileSystem: staticFileSystem,
	}

	app.dbConnection, err = db.SetUpDB(appSettings)
	if err != nil {
		app.CleanUp()
		return nil, err
	}

	app.templateStore = templatestore.NewStore()

	dependencies := initAppDependencies()
	repos := initRepos(app.dbConnection)

	app.services, err = initServices(
		ctx,
		appSettings,
		dependencies,
		repos,
	)
	if err != nil {
		app.CleanUp()
		return nil, err
	}

	app.handlers, err = initHandlers(
		dependencies,
		app.templateStore,
		app.services,
	)
	if err != nil {
		return nil, err
	}

	app.serveMux = http.NewServeMux()
	app.addRoutes()

	app.server = &http.Server{
		Addr:    net.JoinHostPort("", "8080"),
		Handler: app.serveMux,
	}
	return app, nil
}

func initRepos(dbConnection *db.Database) *appRepos {
	return &appRepos{
		userRepo:           db.BuildUserRepo(dbConnection),
		publicQueryRepo:    db.BuildQueryRepo(dbConnection, db.ExecuteAsAppUser),
		protectedQueryRepo: db.BuildQueryRepo(dbConnection, db.ExecuteAsAuthenticatedUser),
	}
}

func initServices(
	ctx context.Context,
	appSettings *etc.AppSettings,
	dependencies *appDependencies,
	repos *appRepos,
) (*appServices, error) {
	gridServiceFactory, err := services.NewGridServiceFactory(
		repos.protectedQueryRepo,
		dependencies.queryExecutorFactory,
		dependencies.payloadSigner,
		appSettings.QueryTokenSecret,
	)
	if err != nil {
		return nil, err
	}

	authService, err := services.NewAuthService(
		ctx,
		appSettings,
		dependencies.httpClient,
		dependencies.jsonSerialiser,
		dependencies.randReader,
		dependencies.tokenSigner,
		dependencies.payloadSigner,
		dependencies.newOidcProvider,
		repos.userRepo,
	)
	if err != nil {
		return nil, err
	}

	queryApiService, err := services.NewQueryApiService(
		repos.publicQueryRepo,
		dependencies.resourceStore,
		dependencies.queryExecutorFactory,
		dependencies.payloadSigner,
		appSettings.QueryTokenSecret,
	)
	if err != nil {
		return nil, err
	}

	businessesService, err := services.NewBusinessesService(
		gridServiceFactory,
		views.NewBusinessesPermissionAwareView,
	)
	if err != nil {
		return nil, err
	}

	usersService, err := services.NewUsersService(
		gridServiceFactory,
		views.NewUsersPermissionAwareView,
	)
	if err != nil {
		return nil, err
	}

	securityRolesService, err := services.NewSecurityRolesService(
		gridServiceFactory,
		views.NewSecurityRolesPermissionAwareView,
	)
	if err != nil {
		return nil, err
	}

	return &appServices{
		authService:          authService,
		queryApiService:      queryApiService,
		businessesService:    businessesService,
		usersService:         usersService,
		securityRolesService: securityRolesService,
	}, nil
}

func initHandlers(
	dependencies *appDependencies,
	templateStore *templatestore.Store,
	services *appServices,
) (*appHandlers, error) {
	usersHandler, err := handlers.NewResourceRouteHandler(
		"Users",
		templateStore.ExecuteMainGrid,
		services.usersService,
		gridconfig.UsersAdminView,
	)
	if err != nil {
		return nil, err
	}

	businessesHandler, err := handlers.NewResourceRouteHandler(
		"Businesses",
		templateStore.ExecuteMainGrid,
		services.businessesService,
		gridconfig.BusinessesAdminView,
	)
	if err != nil {
		return nil, err
	}

	securityRolesHandler, err := handlers.NewResourceRouteHandler(
		"Security Roles",
		templateStore.ExecuteMainGrid,
		services.securityRolesService,
		gridconfig.SecurityRolesAdminView,
	)
	if err != nil {
		return nil, err
	}

	return &appHandlers{
		authHandler: handlers.NewAuthHandler(
			templateStore,
			services.authService,
		),
		errorHandler: handlers.NewErrorHandler(
			templateStore,
			dependencies.jsonSerialiser,
		),
		queryApiHandler: handlers.NewQueryApiHandler(
			services.queryApiService,
			dependencies.decodeUrl,
			dependencies.jsonSerialiser,
		),
		usersHandler:         usersHandler,
		businessesHandler:    businessesHandler,
		securityRolesHandler: securityRolesHandler,
	}, nil
}

func (app *application) CleanUp() {
	fmt.Println("closing application")

	if app.dbConnection != nil {
		fmt.Println("closing DB connection")
		err := app.dbConnection.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error closing DB connection: %s\n", err)
		}
	}
}
