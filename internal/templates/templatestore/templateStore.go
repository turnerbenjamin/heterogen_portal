package templatestore

import (
	"context"
	"io"

	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/icons"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates/components"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates/pages"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type Store struct{}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) ExecuteMainGrid[T querymodel.TableModel](
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
	tableData *tables.TableData[T],
	resourceEndpoint string,
) error {
	page := pages.MainTable(
		pageConfig,
		icons.Set,
		InputComponentBuilder,
		TableCellComponentBuilder,
		*tableData,
		resourceEndpoint,
	)
	return page.Render(ctx, w)
}

func (s *Store) ExecuteMainForm[T querymodel.TableModel](
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
	formConstructor templates.FormConstructor[T],
	formContext *templates.FormContext[T],
) error {
	page := pages.MainFormPage(
		pageConfig,
		icons.Set,
		formConstructor,
		formContext,
	)
	return page.Render(ctx, w)
}

func (s *Store) ExecutePageApp(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
) error {
	page := pages.AppDash(
		pageConfig,
		icons.Set,
	)
	return page.Render(ctx, w)
}

func (s *Store) ExecuteUnauthorisedPage(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
) error {
	page := pages.Unauthorised(
		pageConfig,
		icons.Set,
	)
	return page.Render(ctx, w)
}

func (s *Store) ExecutePageUserSignedOut(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
) error {
	page := pages.UserSignedOut(
		pageConfig,
		icons.Set,
	)
	return page.Render(ctx, w)
}

func (s *Store) ExecutePageOutOfAppError(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
) error {
	page := pages.OutOfAppError(pageConfig, icons.Set)
	return page.Render(ctx, w)
}

func (s *Store) ExecuteRenderAppError(
	ctx context.Context,
	w io.Writer,
	errorData *etc.AppError,
) error {
	component := components.Errors(errorData)
	return component.Render(ctx, w)
}
