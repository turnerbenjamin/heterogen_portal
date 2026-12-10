package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourceStore interface {
	GetResource(resourceName string, accessLevel resources.TableAccess) (querymodel.Resource, error)
}

// QueryExecutor executes resource queries and returns their results.
type QueryExecutor interface {
	Execute(
		ctx context.Context,
		resource querymodel.Resource,
		queryString string,
	) (*querymodel.ExecuteResult, error)
}

type QueryApiService struct {
	resourceStore ResourceStore
	queryExecutor QueryExecutor
}

func NewQueryApiService(
	queryRepo querymodel.Repository,
	resourceStore ResourceStore,
	queryExecutorFactory NewQueryStackQueryExecutor,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,

) (*QueryApiService, error) {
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

	return &QueryApiService{
		resourceStore: resourceStore,
		queryExecutor: queryExecutor,
	}, nil
}

func (s *QueryApiService) ExecuteQuery(
	ctx context.Context,
	resourceName string,
	queryString string,
) (*querymodel.ExecuteResult, error) {
	resource, err := s.resourceStore.GetResource(resourceName, resources.TableAccessPublic)
	if err != nil {
		return nil, err
	}

	results, err := s.queryExecutor.Execute(
		ctx,
		resource,
		queryString,
	)

	if err != nil {
		return nil, err
	}
	return results, nil
}
