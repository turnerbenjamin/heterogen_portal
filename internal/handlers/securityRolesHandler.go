// Package handlers contains HTTP handlers for the application.
//
// This file exposes handlers for the users resource
package handlers

import (
	"context"
	"net/http"

	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/gridconfig"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type SecurityRolesService interface {
	ExecuteQuery(
		ctx context.Context,
		queryString string,
	) (*querymodel.TypedExecuteResult[*entities.SecurityRolesModel], error)
}

type SecurityRolesHandler struct {
	templateStore        TemplateStore
	securityRolesService SecurityRolesService
	defaultSelect        tables.SelectQuery[*entities.SecurityRolesModel]
	TableDefinition      gridconfig.GridConfig[*entities.SecurityRolesModel]
}

func NewSecurityRolesHandler(
	templateStore TemplateStore,
	service SecurityRolesService,
) (*SecurityRolesHandler, error) {
	h := &SecurityRolesHandler{
		templateStore:        templateStore,
		securityRolesService: service,

		TableDefinition: gridconfig.SecurityRolesAdminView,

		defaultSelect: tables.BuildSelectQuery([]columndefinitions.TableColumn[*entities.SecurityRolesModel]{
			columndefinitions.SecurityRolesDisplayNameColumn,
			columndefinitions.SecurityRolesCreatedByIdColumn,
		}),
	}

	return h, nil
}

// GetRootHandler returns a handler for the application root.
func (h *SecurityRolesHandler) GetRoot(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainGridState[*entities.SecurityRolesModel]],
) *etc.AppError {
	pageConfig := templates.PageConfig{
		ContentOnly: DoSendContentOnly(r),
		Title:       "HETEROGEN - SECURITY ROLES",
	}

	d := c.state.TableData
	d.GridConfig = h.TableDefinition

	if len(d.Query.SelectQuery.Columns) == 0 {
		d.Query.SetSelect(h.defaultSelect)
	}

	result, err := h.securityRolesService.ExecuteQuery(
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

	err = h.templateStore.ExecutePageSecurityRolesMainGrid(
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
