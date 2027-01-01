package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type SecurityRolesService struct {
	gridService *GridService[*entities.SecurityRolesModel]
}

func NewSecurityRolesService(
	gridService *GridService[*entities.SecurityRolesModel],
) (*SecurityRolesService, error) {
	return &SecurityRolesService{
		gridService: gridService,
	}, nil
}

func (s *SecurityRolesService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.SecurityRolesModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
