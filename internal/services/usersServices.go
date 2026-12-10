package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
	"github.com/turnerbenjamin/querystack"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersService struct {
	protectedResource  querymodel.TypedResource[*resources.UsersModel]
	queryExecutor      *querystack.QueryExecutor
	typedQueryExecutor func(
		executor *querystack.QueryExecutor,
		resource querymodel.TypedResource[*resources.UsersModel],
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[*resources.UsersModel], error)
}

func NewUsersService(
	queryRepo querymodel.Repository,
	queryExecutorFactory NewQueryStackQueryExecutor,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,

) (*UsersService, error) {
	protectedResource, err := resources.GetUsersResource(resources.TableAccessProtected)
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
		typedQueryExecutor: querystack.Execute[*resources.UsersModel],
	}, nil
}

func (s *UsersService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*resources.UsersModel], error) {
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
