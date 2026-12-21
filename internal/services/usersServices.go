package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersService struct {
	protectedResource  querymodel.TypedResource[*entities.UsersModel]
	queryExecutor      *querystack.QueryExecutor
	typedQueryExecutor func(
		executor *querystack.QueryExecutor,
		resource querymodel.TypedResource[*entities.UsersModel],
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[*entities.UsersModel], error)
}

func NewUsersService(
	queryRepo querymodel.Repository,
	queryExecutorFactory NewQueryStackQueryExecutor,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,

) (*UsersService, error) {
	protectedResource, err := views.NewUsersPermissionAwareView(
		entities.ResourcePermissionScopeGlobal,
		entities.NewPermissionCollection([]entities.ResourcePermission{
			entities.ResourcePermissionUsersReadGlobal,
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

	return &UsersService{
		protectedResource:  protectedResource,
		queryExecutor:      queryExecutor,
		typedQueryExecutor: querystack.Execute[*entities.UsersModel],
	}, nil
}

func (s *UsersService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.UsersModel], error) {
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
