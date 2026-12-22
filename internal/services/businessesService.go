package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack"
	"github.com/turnerbenjamin/querystack/querymodel"
)

// QueryExecutor executes resource queries and returns their results.
type TypedQueryExecutor[T querymodel.TableModel] interface {
}

type NewQueryStackQueryExecutor func(
	repository querymodel.Repository,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,
	sqlFlavor querymodel.SqlFlavour,
	queryConfig querymodel.QueryConfig,
) (*querystack.QueryExecutor, error)

type BusinessService struct {
	protectedResource  querymodel.TypedResource[*entities.BusinessesModel]
	queryExecutor      *querystack.QueryExecutor
	typedQueryExecutor func(
		executor *querystack.QueryExecutor,
		resource querymodel.TypedResource[*entities.BusinessesModel],
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[*entities.BusinessesModel], error)
}

func NewBusinessesService(
	queryRepo querymodel.Repository,
	queryExecutorFactory NewQueryStackQueryExecutor,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,
) (*BusinessService, error) {
	protectedResource, err := views.NewBusinessesPermissionAwareView(
		entities.ResourcePermissionScopeGlobal,
		entities.NewPermissionCollection([]entities.ResourcePermission{
			entities.ResourcePermissionBusinessesReadGlobal,
		}),
	)
	if err != nil {
		return nil, err
	}

	queryExecutor, err := queryExecutorFactory(
		queryRepo,
		paginationTokenSigner,
		paginationTokenSecret,
		querymodel.SqlFlavorAzureSql,
		querymodel.QueryConfig{
			DefaultPageSize:   100,
			MaxRecordsPerPage: 100_000,
			MaxDepth:          10,
		},
	)
	if err != nil {
		return nil, err
	}

	return &BusinessService{
		protectedResource:  protectedResource,
		queryExecutor:      queryExecutor,
		typedQueryExecutor: querystack.Execute[*entities.BusinessesModel],
	}, nil
}

func (s *BusinessService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.BusinessesModel], error) {
	results, err := s.typedQueryExecutor(
		s.queryExecutor,
		s.protectedResource,
		ctx,
		queryString,
	)

	if err != nil {
		return nil, err
	}
	return results, nil
}
