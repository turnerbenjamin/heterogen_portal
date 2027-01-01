package services

import (
	"context"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessService struct {
	gridService *GridService[*entities.BusinessesModel]
}

func NewBusinessesService(
	gridService *GridService[*entities.BusinessesModel],
) (*BusinessService, error) {
	return &BusinessService{
		gridService: gridService,
	}, nil
}

func (s *BusinessService) ExecuteQuery(
	ctx context.Context,
	queryString string,
) (*querymodel.TypedExecuteResult[*entities.BusinessesModel], error) {
	return s.gridService.ExecuteQuery(ctx, queryString)
}
