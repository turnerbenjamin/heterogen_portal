package templates

import (
	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/routes"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ToastData struct {
	ToastSuccess string
}

type ErrorTemplateData struct {
	Code       int
	Error      string
	SubErrors  []string
	InnerError error
}

type AuthenticatedUser struct {
	Id               string
	DisplayName      string
	Permissions      permissions.PermissionsSet
	RoutePermissions permissions.RoutePermissionSet
}

type PageConfig struct {
	ContentOnly       bool
	Title             string
	ToastSuccess      string
	AuthenticatedUser *AuthenticatedUser
}

type FormMode uint8

const (
	FormModeNil FormMode = iota
	FormModeCreate
	FormModeEdit
)

type FormContext[T querymodel.TableModel] struct {
	EntityId string
	FormMode routes.FormMode
	Entity   T
}

type FormConstructor[T querymodel.TableModel] func(*FormContext[T]) templ.Component
