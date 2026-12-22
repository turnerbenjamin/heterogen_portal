// Package handlers contains HTTP handlers for the application
package handlers

import (
	"context"
	"io"

	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
)

// TemplateStore is an interface wrapping a simple Execute method used to
// write a given template to a writer
type TemplateStore interface {
	ExecutePageApp(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
		user *entities.UsersModel,
	) error

	ExecutePageUserSignedOut(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
	) error

	ExecutePageUsersMainGrid(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
		tableData *tables.TableData[*entities.UsersModel],
		resourceEndpoint string,
	) error

	ExecutePageBusinessesMainGrid(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
		tableData *tables.TableData[*entities.BusinessesModel],
		resourceEndpoint string,
	) error

	ExecutePageSecurityRolesMainGrid(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
		tableData *tables.TableData[*entities.SecurityRolesModel],
		resourceEndpoint string,
	) error

	ExecutePageOutOfAppError(
		ctx context.Context,
		w io.Writer,
		pageConfig templates.PageConfig,
	) error

	ExecuteRenderAppError(
		ctx context.Context,
		w io.Writer,
		errorData *etc.AppError,
	) error
}
