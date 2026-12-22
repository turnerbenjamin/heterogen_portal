package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type SecurityRolesService struct {
	gridService *GridService[*entities.SecurityRolesModel]
}

func NewSecurityRolesService(
	gridServiceFactory *GridServiceFactory,
	securityRolesViewConstructor func(
		rootScope entities.ResourcePermissionScope,
		permissions *entities.PermissionCollection,
	) (*views.SecurityRolesPermissionAwareView, error),
) (*SecurityRolesService, error) {
	gridView, err := securityRolesViewConstructor(
		entities.ResourcePermissionScopeNil,
		entities.NewPermissionCollection([]entities.ResourcePermission{}),
	)
	if err != nil {
		return nil, err
	}

	return &SecurityRolesService{
		gridService: gridServiceFactory.NewGridService(gridView),
	}, nil
}

func (s *SecurityRolesService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.SecurityRolesModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
