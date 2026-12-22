package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersService struct {
	gridService *GridService[*entities.UsersModel]
}

func NewUsersService(
	gridServiceFactory *GridServiceFactory,
	usersViewConstructor func(
		rootScope entities.ResourcePermissionScope,
		permissions *entities.PermissionCollection,
	) (*views.UsersPermissionAwareView, error),
) (*UsersService, error) {
	gridView, err := usersViewConstructor(
		entities.ResourcePermissionScopeGlobal,
		entities.NewPermissionCollection([]entities.ResourcePermission{
			entities.ResourcePermissionUsersReadGlobal,
		}),
	)
	if err != nil {
		return nil, err
	}

	return &UsersService{
		gridService: gridServiceFactory.NewGridService(gridView),
	}, nil
}

func (s *UsersService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.UsersModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
