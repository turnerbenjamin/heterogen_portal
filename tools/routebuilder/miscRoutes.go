package routebuilder

import (
	"fmt"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type MiscRoute struct {
	Route
}

type MiscRoutes struct {
	Map     map[string]*MiscRoute
	Ordered []*MiscRoute
}

func InitMiscRoutes(
	miscRouteDefinitions []builderconfig.MiscRouteDefinition,
	schema *schemabuilder.Schema,
) (*MiscRoutes, error) {
	rs := &MiscRoutes{
		Map:     map[string]*MiscRoute{},
		Ordered: []*MiscRoute{},
	}

	for _, routeDefinition := range miscRouteDefinitions {
		var permissions *PermissionsGroup
		var err error
		if routeDefinition.RequiredPermissions != "" {
			permissions, err = parsePermissionsConfig(
				schema,
				routeDefinition.RequiredPermissions,
			)
			if err != nil {
				return nil, err
			}
		}

		if err := rs.AddRoute(
			routeDefinition.Id,
			routeDefinition.RequireAuthentication,
			permissions,
		); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(rs.Ordered, func(a *MiscRoute, b *MiscRoute) int {
		return strings.Compare(a.Id, b.Id)
	})

	return rs, nil
}

func (rs *MiscRoutes) AddRoute(
	snake_id string,
	requireAuthentication bool,
	requiredPermissions *PermissionsGroup,
) error {
	id := writer.SnakeToPascal(snake_id)

	if _, exists := rs.Map[id]; exists {
		return fmt.Errorf(
			"unable to add misc route: route with id '%s' already exists",
			id,
		)
	}

	r := &MiscRoute{
		Id:                    id,
		RequireAuthentication: requireAuthentication,
		RequiredPermissions: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sRouteRequiredPermissions", id),
			PermissionsGroup: requiredPermissions,
		},
	}

	rs.Map[id] = r
	rs.Ordered = append(rs.Ordered, r)

	return nil
}
