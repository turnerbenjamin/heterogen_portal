package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
	"github.com/turnerbenjamin/querystack"
	"github.com/turnerbenjamin/querystack/querymodel"
)

func TestNewQueryApiService_ShouldConfigureTheExecutorFactoryCorrectly(t *testing.T) {
	repo := NewMockRepository(t)
	paginationTokenSigner := NewMockPayloadSigner(t)
	resourceStore := NewMockResourceStore(t)
	paginationTokenSecret := []byte("super-secret")
	f := &mockQueryExecutorFactory{
		t:             t,
		queryExecutor: &querystack.QueryExecutor{},
	}

	_, err := NewQueryApiService(
		repo,
		resourceStore,
		f.builder,
		paginationTokenSigner,
		paginationTokenSecret,
	)

	require.NoError(t, err)

	assert.Equal(t, repo, f.repository)
	assert.Equal(t, paginationTokenSigner, f.paginationtokenSigner)
	assert.Equal(t, paginationTokenSecret, f.paginationTokenSecret)
	assert.Equal(t, querymodel.SqlFlavorAzureSql, f.sqlFlavor)
	assert.Equal(t, uint32(100), f.queryConfig.DefaultPageSize)
	assert.Equal(t, uint32(100_000), f.queryConfig.MaxRecordsPerPage)
	assert.Equal(t, uint8(10), f.queryConfig.MaxDepth)
}

func TestNewQueryApiService_ShouldReturnErrorsReturnedFromTheQueryExecutorFactory(t *testing.T) {
	repo := NewMockRepository(t)
	paginationTokenSigner := NewMockPayloadSigner(t)
	resourceStore := NewMockResourceStore(t)
	paginationTokenSecret := []byte("super-secret")

	expectedErr := errors.New("query executor factory err")

	f := &mockQueryExecutorFactory{
		t:             t,
		queryExecutor: &querystack.QueryExecutor{},
		builderErr:    expectedErr,
	}

	_, err := NewQueryApiService(
		repo,
		resourceStore,
		f.builder,
		paginationTokenSigner,
		paginationTokenSecret,
	)

	require.EqualError(t, err, expectedErr.Error())
}

func TestExecuteQuery_ShouldCallQueryExecutorAndReturnTheResults(t *testing.T) {
	qe := NewMockQueryExecutor(t)
	resourceName := "test_resource_name"

	ctx := context.TODO()
	resource := NewMockResource(t)
	queryString := "test-query-string"

	resourceStore := NewMockResourceStore(t)
	resourceStore.
		EXPECT().
		GetResource(resourceName, resources.TableAccessPublic).
		Return(resource, nil)

	expectedResults := &querymodel.ExecuteResult{}
	qe.
		EXPECT().
		Execute(
			ctx,
			resource,
			queryString,
		).
		Return(expectedResults, nil)

	s := QueryApiService{
		resourceStore: resourceStore,
		queryExecutor: qe,
	}
	r, err := s.ExecuteQuery(ctx, resourceName, queryString)

	require.NoError(t, err)
	assert.Equal(t, expectedResults, r)
}

func TestExecuteQuery_ShouldHandleErrorsReturnedByTheResourceStore(t *testing.T) {
	qe := NewMockQueryExecutor(t)
	resourceName := "test_resource_name"

	expectedErr := errors.New("query executor error")
	ctx := context.TODO()
	queryString := "test-query-string"

	resourceStore := NewMockResourceStore(t)
	resourceStore.
		EXPECT().
		GetResource(resourceName, resources.TableAccessPublic).
		Return(nil, expectedErr)

	s := QueryApiService{
		resourceStore: resourceStore,
		queryExecutor: qe,
	}
	r, err := s.ExecuteQuery(ctx, resourceName, queryString)

	require.Nil(t, r)
	assert.EqualError(t, err, expectedErr.Error())
}

func TestExecuteQuery_ShouldReturnErrorsFromTheQueryExecutor(t *testing.T) {
	qe := NewMockQueryExecutor(t)
	resourceName := "test_resource_name"

	ctx := context.TODO()
	resource := NewMockResource(t)
	queryString := "test-query-string"

	resourceStore := NewMockResourceStore(t)
	resourceStore.
		EXPECT().
		GetResource(resourceName, resources.TableAccessPublic).
		Return(resource, nil)

	expectedErr := errors.New("query executor error")
	qe.
		EXPECT().
		Execute(
			ctx,
			resource,
			queryString,
		).
		Return(nil, expectedErr)

	s := QueryApiService{
		resourceStore: resourceStore,
		queryExecutor: qe,
	}
	r, err := s.ExecuteQuery(ctx, resourceName, queryString)

	require.Nil(t, r)
	assert.EqualError(t, err, expectedErr.Error())
}

type mockQueryExecutorFactory struct {
	t             testing.TB
	queryExecutor *querystack.QueryExecutor

	builderErr error

	repository            querymodel.Repository
	paginationtokenSigner querymodel.PayloadSigner
	paginationTokenSecret []byte
	sqlFlavor             querymodel.SqlFlavour
	queryConfig           querymodel.QueryConfig
}

func (f *mockQueryExecutorFactory) builder(
	repository querymodel.Repository,
	paginationTokenSigner querymodel.PayloadSigner,
	paginationTokenSecret []byte,
	sqlFlavor querymodel.SqlFlavour,
	queryConfig querymodel.QueryConfig,
) (*querystack.QueryExecutor, error) {
	f.t.Helper()

	if repository != nil {
		f.repository = repository
	}

	if paginationTokenSigner != nil {
		f.paginationtokenSigner = paginationTokenSigner
	}

	f.paginationTokenSecret = paginationTokenSecret
	f.sqlFlavor = sqlFlavor
	f.queryConfig = queryConfig

	if f.builderErr != nil {
		return nil, f.builderErr
	}

	return f.queryExecutor, nil
}
