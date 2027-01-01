package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersService struct {
	gridService *GridService[*entities.UsersModel]
}

func NewUsersService(
	gridService *GridService[*entities.UsersModel],
) (*UsersService, error) {
	return &UsersService{
		gridService: gridService,
	}, nil
}

func (s *UsersService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.UsersModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
