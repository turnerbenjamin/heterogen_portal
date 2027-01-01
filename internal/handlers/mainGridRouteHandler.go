// Package handlers contains HTTP handlers for the application.
//
// This file exposes handlers for the users resource
package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/routes"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MainGridTemplateExecutor[T querymodel.TableModel] func(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
	tableData *tables.TableData[T],
	resourceEndpoint string,
) error

type TypedQueryService[T querymodel.TableModel] interface {
	ExecuteQuery(
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[T], error)
}

type MainGridRouteHandler[T querymodel.TableModel] struct {
	MainGridTitle            string
	MainGridTemplateExecutor MainGridTemplateExecutor[T]
	TypedQueryService        TypedQueryService[T]
	defaultSelect            tables.SelectQuery[T]
	TableDefinition          routes.MainGridRoute[T]
}

func NewMainGridRouteHandler[T querymodel.TableModel](
	mainGridTemplateExecutor MainGridTemplateExecutor[T],
	service TypedQueryService[T],
	gridConfig routes.MainGridRoute[T],
) (*MainGridRouteHandler[T], error) {

	defaultSelect := tables.BuildSelectQuery(gridConfig.DefaultSelect)
	h := &MainGridRouteHandler[T]{
		MainGridTitle:            fmt.Sprintf("HETEROGEN - %s", gridConfig.DisplayName),
		MainGridTemplateExecutor: mainGridTemplateExecutor,
		TypedQueryService:        service,
		TableDefinition:          gridConfig,
		defaultSelect:            defaultSelect,
	}

	return h, nil
}

// GetMainGrid returns a handler for the main grid of the resource
func (h *MainGridRouteHandler[T]) GetMainGrid(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainGridState[T]],
) *etc.AppError {
	pageConfig := templates.PageConfig{
		ContentOnly:       DoSendContentOnly(r),
		Title:             h.MainGridTitle,
		AuthenticatedUser: c.AuthenticatedUser,
	}

	d := c.state.TableData
	d.GridConfig = h.TableDefinition

	if len(d.Query.SelectQuery.Columns) == 0 {
		d.Query.SetSelect(h.defaultSelect)
	}

	result, err := h.TypedQueryService.ExecuteQuery(
		r.Context(),
		d.Query.QueryString,
	)
	if err != nil {
		return etc.NewServerError(err)
	}

	tableFilter, err := tables.BuildTableFilter(
		&h.TableDefinition,
		result.Filter,
	)
	if err != nil {
		return etc.NewServerError(err)
	}

	d.Filter = tableFilter
	d.Rows = result.Data

	err = h.MainGridTemplateExecutor(
		r.Context(),
		w,
		pageConfig,
		c.state.TableData,
		r.URL.Path,
	)
	if err != nil {
		return etc.NewServerError(err)
	}
	return nil
}
