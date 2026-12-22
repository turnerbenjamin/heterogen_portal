package services

import (
	"context"

	"github.com/turnerbenjamin/querystack"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type TypedQueryExecutor[T querymodel.TableModel] func(
	executor *querystack.QueryExecutor,
	resource querymodel.TypedResource[T],
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[T], error)

type NewQueryStackQueryExecutor func(
	repository querymodel.Repository,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,
	sqlFlavor querymodel.SqlFlavour,
	queryConfig querymodel.QueryConfig,
) (*querystack.QueryExecutor, error)

type GridService[T querymodel.TableModel] struct {
	gridView           querymodel.TypedResource[T]
	queryExecutor      *querystack.QueryExecutor
	typedQueryExecutor TypedQueryExecutor[T]
}

type GridServiceFactory struct {
	queryExecutor *querystack.QueryExecutor
}

func NewGridServiceFactory(
	queryRepo querymodel.Repository,
	queryExecutorFactory NewQueryStackQueryExecutor,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,
) (*GridServiceFactory, error) {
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

	return &GridServiceFactory{queryExecutor: queryExecutor}, nil
}

func (f *GridServiceFactory) NewGridService[T querymodel.TableModel](
	gridView querymodel.TypedResource[T],
) *GridService[T] {
	return &GridService[T]{
		gridView:           gridView,
		queryExecutor:      f.queryExecutor,
		typedQueryExecutor: querystack.Execute[T],
	}
}

func (s *GridService[T]) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[T], error) {
	results, err := s.typedQueryExecutor(
		s.queryExecutor,
		s.gridView,
		ctx,
		queryString,
	)

	if err != nil {
		return nil, err
	}
	return results, nil
}
