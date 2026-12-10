package handlers

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/resources"
	"github.com/turnerbenjamin/heterogen_portal/internal/tables"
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
	GetUser() *resources.UsersModel
	SetUser(v *resources.UsersModel)
}

type TableState[T querymodel.TableModel] interface {
	GetTableData() *tables.TableData[T]
}

type userState struct {
	user *resources.UsersModel
}

func UserStateInit() UserState {
	return &userState{}
}

func (s *userState) GetUser() *resources.UsersModel {
	return s.user
}

func (s *userState) SetUser(v *resources.UsersModel) {
	s.user = v
}

type UsersTableState struct {
	User      *resources.UsersModel
	TableData *tables.TableData[*resources.UsersModel]
}

func UsersTableStateInit() *UsersTableState {
	return &UsersTableState{
		TableData: &tables.TableData[*resources.UsersModel]{
			TableDefinition: model.UsersTable,
		},
	}
}

func (s *UsersTableState) GetUser() *resources.UsersModel {
	return s.User
}

func (s *UsersTableState) SetUser(v *resources.UsersModel) {
	s.User = v
}

func (s *UsersTableState) GetTableData() *tables.TableData[*resources.UsersModel] {
	return s.TableData
}

type BusinessesTableState struct {
	User      *resources.UsersModel
	TableData *tables.TableData[*resources.BusinessesModel]
}

func BusinessesTableStateInit() *BusinessesTableState {
	return &BusinessesTableState{
		TableData: &tables.TableData[*resources.BusinessesModel]{
			TableDefinition: model.BusinessesTable,
		},
	}
}

func (s *BusinessesTableState) GetUser() *resources.UsersModel {
	return s.User
}

func (s *BusinessesTableState) SetUser(v *resources.UsersModel) {
	s.User = v
}

func (s *BusinessesTableState) GetTableData() *tables.TableData[*resources.BusinessesModel] {
	return s.TableData
}
