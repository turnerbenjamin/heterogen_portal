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
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resourceroutes"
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

type MainFormTemplateExecutor[T querymodel.TableModel] func(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
	formConstructor templates.FormConstructor[T],
	formContext *templates.FormContext[T],
) error

type TypedQueryService[T querymodel.TableModel] interface {
	ExecuteQuery(
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[T], error)
}

type ResourceRouteHandler[T querymodel.TableModel] struct {
	MainGridTitle            string
	MainGridTemplateExecutor MainGridTemplateExecutor[T]
	MainFormTemplateExecutor MainFormTemplateExecutor[T]
	MainFormConstructor      templates.FormConstructor[T]
	TypedQueryService        TypedQueryService[T]
	defaultSelect            tables.SelectQuery[T]
	TableDefinition          resourceroutes.GridConfig[T]
}

func NewResourceRouteHandler[T querymodel.TableModel](
	mainGridTemplateExecutor MainGridTemplateExecutor[T],
	mainFormTemplateExecutor MainFormTemplateExecutor[T],
	mainFormConstructor templates.FormConstructor[T],
	service TypedQueryService[T],
	gridConfig resourceroutes.GridConfig[T],
) (*ResourceRouteHandler[T], error) {

	defaultSelect := tables.BuildSelectQuery(gridConfig.DefaultSelect)
	h := &ResourceRouteHandler[T]{
		MainGridTitle:            fmt.Sprintf("HETEROGEN - %s", gridConfig.DisplayName),
		MainGridTemplateExecutor: mainGridTemplateExecutor,
		MainFormTemplateExecutor: mainFormTemplateExecutor,
		MainFormConstructor:      mainFormConstructor,
		TypedQueryService:        service,
		TableDefinition:          gridConfig,
		defaultSelect:            defaultSelect,
	}

	return h, nil
}

// GetMainGrid returns a handler for the main grid of the resource
func (h *ResourceRouteHandler[T]) GetMainGrid(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainGridState[T]],
) *etc.AppError {
	pageConfig := templates.PageConfig{
		ContentOnly: DoSendContentOnly(r),
		Title:       h.MainGridTitle,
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

func (h *ResourceRouteHandler[T]) GetMainEditForm(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainFormState[T]],
) *etc.AppError {
	c.state.FormContext.FormMode = templates.FormModeEdit
	c.state.FormContext.EntityId = r.PathValue("id")

	pageConfig := templates.PageConfig{
		ContentOnly: DoSendContentOnly(r),
		Title:       h.MainGridTitle,
	}

	err := h.MainFormTemplateExecutor(
		r.Context(),
		w,
		pageConfig,
		h.MainFormConstructor,
		c.state.FormContext,
	)
	if err != nil {
		return etc.NewServerError(err)
	}

	return nil
}

func (h *ResourceRouteHandler[T]) GetMainCreateForm(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainFormState[T]],
) *etc.AppError {
	c.state.FormContext.FormMode = templates.FormModeCreate

	pageConfig := templates.PageConfig{
		ContentOnly: DoSendContentOnly(r),
		Title:       h.MainGridTitle,
	}

	err := h.MainFormTemplateExecutor(
		r.Context(),
		w,
		pageConfig,
		h.MainFormConstructor,
		c.state.FormContext,
	)
	if err != nil {
		return etc.NewServerError(err)
	}

	return nil
}
