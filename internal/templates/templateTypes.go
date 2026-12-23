package templates

import (
	"github.com/a-h/templ"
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

type PageConfig struct {
	ContentOnly  bool
	Title        string
	ToastSuccess string
}

type FormMode uint8

const (
	FormModeNil FormMode = iota
	FormModeCreate
	FormModeEdit
)

type FormContext[T querymodel.TableModel] struct {
	EntityId string
	FormMode FormMode
	Entity   T
}

type FormConstructor[T querymodel.TableModel] func(*FormContext[T]) templ.Component
