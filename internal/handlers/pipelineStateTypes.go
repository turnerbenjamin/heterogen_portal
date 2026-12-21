package handlers

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/gridconfig"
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

type UsersTableState struct {
	User      *entities.UsersModel
	TableData *tables.TableData[*entities.UsersModel]
}

func UsersTableStateInit() *UsersTableState {
	return &UsersTableState{
		TableData: &tables.TableData[*entities.UsersModel]{
			GridConfig: gridconfig.UsersAdminView,
		},
	}
}

func (s *UsersTableState) GetUser() *entities.UsersModel {
	return s.User
}

func (s *UsersTableState) SetUser(v *entities.UsersModel) {
	s.User = v
}

func (s *UsersTableState) GetTableData() *tables.TableData[*entities.UsersModel] {
	return s.TableData
}

type BusinessesTableState struct {
	User      *entities.UsersModel
	TableData *tables.TableData[*entities.BusinessesModel]
}

func BusinessesTableStateInit() *BusinessesTableState {
	return &BusinessesTableState{
		TableData: &tables.TableData[*entities.BusinessesModel]{
			GridConfig: gridconfig.BusinessesAdminView,
		},
	}
}

func (s *BusinessesTableState) GetUser() *entities.UsersModel {
	return s.User
}

func (s *BusinessesTableState) SetUser(v *entities.UsersModel) {
	s.User = v
}

func (s *BusinessesTableState) GetTableData() *tables.TableData[*entities.BusinessesModel] {
	return s.TableData
}
