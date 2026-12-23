package handlers

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resourceroutes"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
	"github.com/turnerbenjamin/heterogen_portal/internal/templates"
	"github.com/turnerbenjamin/querystack/querymodel"
)

// NoState is a placeholder type for handlers that do not require
// pipeline state.
type NoState struct{}

// NoStateInit can be used as a state initialiser when using NoState
func NoStateInit() NoState {
	return NoState{}
}

type UserState interface {
	GetUser() *entities.UsersModel
	SetUser(v *entities.UsersModel)
}

type TableState[T querymodel.TableModel] interface {
	GetTableData() *tables.TableData[T]
}

type userState struct {
	user *entities.UsersModel
}

func UserStateInit() UserState {
	return &userState{}
}

func (s *userState) GetUser() *entities.UsersModel {
	return s.user
}

func (s *userState) SetUser(v *entities.UsersModel) {
	s.user = v
}

type MainGridState[T querymodel.TableModel] struct {
	User      *entities.UsersModel
	TableData *tables.TableData[T]
}

func MainGridStateInit[T querymodel.TableModel](
	gridConfig resourceroutes.GridConfig[T],
) *MainGridState[T] {
	return &MainGridState[T]{
		TableData: &tables.TableData[T]{
			GridConfig: gridConfig,
		},
	}
}

func (s *MainGridState[T]) GetUser() *entities.UsersModel {
	return s.User
}

func (s *MainGridState[T]) SetUser(v *entities.UsersModel) {
	s.User = v
}

func (s *MainGridState[T]) GetTableData() *tables.TableData[T] {
	return s.TableData
}

type MainFormState[T querymodel.TableModel] struct {
	User        *entities.UsersModel
	FormContext *templates.FormContext[T]
}

func MainFormStateInit[T querymodel.TableModel]() *MainFormState[T] {
	return &MainFormState[T]{
		FormContext: &templates.FormContext[T]{},
	}
}

func (s *MainFormState[T]) GetUser() *entities.UsersModel {
	return s.User
}

func (s *MainFormState[T]) SetUser(v *entities.UsersModel) {
	s.User = v
}

func (s *MainFormState[T]) GetFormContext() *templates.FormContext[T] {
	return s.FormContext
}
