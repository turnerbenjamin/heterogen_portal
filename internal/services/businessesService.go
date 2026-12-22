package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessService struct {
	gridService *GridService[*entities.BusinessesModel]
}

func NewBusinessesService(
	gridServiceFactory *GridServiceFactory,
	businessViewConstructor func(
		rootScope entities.ResourcePermissionScope,
		permissions *entities.PermissionCollection,
	) (*views.BusinessesPermissionAwareView, error),
) (*BusinessService, error) {
	gridView, err := businessViewConstructor(
		entities.ResourcePermissionScopeGlobal,
		entities.NewPermissionCollection([]entities.ResourcePermission{
			entities.ResourcePermissionBusinessesReadGlobal,
		}),
	)
	if err != nil {
		return nil, err
	}

	return &BusinessService{
		gridService: gridServiceFactory.NewGridService(gridView),
	}, nil
}

func (s *BusinessService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.BusinessesModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
