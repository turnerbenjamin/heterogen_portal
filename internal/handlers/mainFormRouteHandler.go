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
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MainFormTemplateExecutor[T querymodel.TableModel] func(
	ctx context.Context,
	w io.Writer,
	pageConfig templates.PageConfig,
	formConstructor templates.FormConstructor[T],
	formContext *templates.FormContext[T],
) error

type MainFormRouteHandler[T querymodel.TableModel] struct {
	EntityDisplayName        string
	MainFormTemplateExecutor MainFormTemplateExecutor[T]
	MainFormConstructor      templates.FormConstructor[T]
	FormRoutes               routes.FormRoutes
}

func NewMainFormRouteHandler[T querymodel.TableModel](
	entityDisplayName string,
	mainFormTemplateExecutor MainFormTemplateExecutor[T],
	mainFormConstructor templates.FormConstructor[T],
	formRoutes routes.FormRoutes,
) (*MainFormRouteHandler[T], error) {

	h := &MainFormRouteHandler[T]{
		EntityDisplayName:        entityDisplayName,
		MainFormTemplateExecutor: mainFormTemplateExecutor,
		MainFormConstructor:      mainFormConstructor,
		FormRoutes:               formRoutes,
	}

	return h, nil
}

func (h *MainFormRouteHandler[T]) GetMainEditForm(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainFormState[T]],
) *etc.AppError {
	c.state.FormContext.FormMode = h.FormRoutes.ReadEdit.FormMode(c.AuthenticatedUser.Permissions)
	c.state.FormContext.EntityId = r.PathValue("id")

	pageConfig := templates.PageConfig{
		ContentOnly: DoSendContentOnly(r),
		Title:       fmt.Sprintf("HETEROGEN - %s", h.EntityDisplayName),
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

func (h *MainFormRouteHandler[T]) GetMainCreateForm(
	w http.ResponseWriter,
	r *http.Request,
	c *PipelineContext[*MainFormState[T]],
) *etc.AppError {
	c.state.FormContext.FormMode = h.FormRoutes.Create.FormMode(c.AuthenticatedUser.Permissions)

	pageConfig := templates.PageConfig{
		ContentOnly:       DoSendContentOnly(r),
		Title:             fmt.Sprintf("HETEROGEN - %s - New", h.EntityDisplayName),
		AuthenticatedUser: c.AuthenticatedUser,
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
