package routebuilder

import (
	"fmt"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type MainGridGroup uint8

const (
	MainGridGroupSystemAdmin MainGridGroup = iota
	MainGridGroupAppAdmin
	MainGridGroupAgent
)

type MainGridRoute struct {
	Route
	Table                           *schemabuilder.Table
	View                            *schemabuilder.View
	DefaultSelect                   []*schemabuilder.Column
	Columns                         []*schemabuilder.Column
	ResourcePermissions             []*schemabuilder.ResourcePermission
	MiscPermissions                 []*schemabuilder.MiscPermission
	GridPermissionContextIdentifier string
}

type MainGridRoutes struct {
	SystemAdmin []*MainGridRoute
	AppAdmin    []*MainGridRoute
	Agent       []*MainGridRoute
	Map         map[string]*MainGridRoute
	Ordered     []*MainGridRoute
}

func InitMainGridRoutes(
	mainGridConfig *builderconfig.MainGridConfig,
	schema *schemabuilder.Schema,
) (*MainGridRoutes, error) {
	rs := &MainGridRoutes{
		SystemAdmin: []*MainGridRoute{},
		AppAdmin:    []*MainGridRoute{},
		Agent:       []*MainGridRoute{},
		Map:         map[string]*MainGridRoute{},
		Ordered:     []*MainGridRoute{},
	}

	// Add system admin grids
	for _, gridDef := range mainGridConfig.SystemAdminGrids {
		if err := rs.AddRouteFromConfig(
			MainGridGroupSystemAdmin,
			gridDef,
			schema,
		); err != nil {
			return nil, err
		}
	}

	// Add app admin grids
	for _, gridDef := range mainGridConfig.AppAdminGrids {
		if err := rs.AddRouteFromConfig(
			MainGridGroupAppAdmin,
			gridDef,
			schema,
		); err != nil {
			return nil, err
		}
	}

	// Add agent grids
	for _, gridDef := range mainGridConfig.AgentGrids {
		if err := rs.AddRouteFromConfig(
			MainGridGroupAgent,
			gridDef,
			schema,
		); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(rs.Ordered, func(a *MainGridRoute, b *MainGridRoute) int {
		return strings.Compare(a.Id, b.Id)
	})

	return rs, nil
}

func (rs *MainGridRoutes) AddRoute(
	group MainGridGroup,
	r *MainGridRoute,
) error {
	if _, exists := rs.Map[r.Id]; exists {
		return fmt.Errorf(
			"unable to add main grid route: A route already exists with id '%s'",
			r.Id,
		)
	}
	rs.Map[r.Id] = r
	rs.Ordered = append(rs.Ordered, r)

	switch group {
	case MainGridGroupSystemAdmin:
		rs.SystemAdmin = append(rs.SystemAdmin, r)
	case MainGridGroupAppAdmin:
		rs.AppAdmin = append(rs.AppAdmin, r)
	case MainGridGroupAgent:
		rs.Agent = append(rs.Agent, r)
	default:
		return fmt.Errorf("unable to add main grid route: invalid group")
	}

	return nil
}

func (rs *MainGridRoutes) AddRouteFromConfig(
	group MainGridGroup,
	config builderconfig.MainGridDefinition,
	schema *schemabuilder.Schema,
) error {
	// access table
	table, exists := schema.TableData.Map[config.TableName]
	if !exists {
		return fmt.Errorf(
			"unable to parse main grid config: table '%s' cannot be found",
			config.TableName,
		)
	}

	// build permission config
	permissionConfig := config.CustomPermissionConfig
	if permissionConfig == "" {
		switch group {
		case MainGridGroupSystemAdmin, MainGridGroupAppAdmin:
			permissionConfig = fmt.Sprintf(
				"resource(%s, read, global)",
				config.TableName,
			)
		case MainGridGroupAgent:
			permissionConfig = fmt.Sprintf(
				"resource(%s, read, global) or resource(%s, read, record)",
				config.TableName,
				config.TableName,
			)
		default:
			return fmt.Errorf(
				"unable to parse main grid config: invalid main grid group '%d'",
				group,
			)
		}
	}

	// parse permission config
	requiredPermissions, err := parsePermissionsConfig(
		schema,
		permissionConfig,
	)
	if err != nil {
		return err
	}

	// require that grid permissions are a single level 'and' group - this allows
	// us to infer the actual permission set a user has when building the view
	resourcePermissions := []*schemabuilder.ResourcePermission{}
	miscPermissions := []*schemabuilder.MiscPermission{}
	if requiredPermissions != nil {
		if requiredPermissions.LogicalOperator != LogicalOperatorAnd || len(requiredPermissions.NestedGroups) > 0 {
			return fmt.Errorf(
				"unable to parse main grid config: permissions must be a single depth and group",
			)
		}
		resourcePermissions = requiredPermissions.ResourcePermissions
		miscPermissions = requiredPermissions.MiscPermissions
	}

	// default to protected view for the main grid - there will not be any need
	// for public views except for where a protected view is not present
	view := table.Views.Protected
	if view == nil {
		view = table.Views.Public
	}

	if view == nil {
		return fmt.Errorf(
			"unable to parse main grid route: %s does not contain any views",
			table.Name,
		)
	}

	// parse the columns in the default select
	if len(config.DefaultSelect) == 0 {
		return fmt.Errorf(
			"unable to parse main grid route: one or more grids are missing " +
				"default select columns",
		)
	}
	defaultSelect := make([]*schemabuilder.Column, 0, len(config.DefaultSelect))
	for _, cn := range config.DefaultSelect {
		if _, exists := view.ColumnMap[cn]; !exists {
			return fmt.Errorf(
				"unable to parse main grid route: %s view does contain a '%s' column",
				view.FullyQualifiedName,
				cn,
			)
		}

		defaultSelect = append(defaultSelect, table.ColumnData.Map[cn])
	}

	// parse columns to exclude from the main grid
	excludedColumns := make(map[string]*schemabuilder.Column, len(config.DefaultSelect))
	for _, cn := range config.ExcludeColumns {
		if _, exists := view.ColumnMap[cn]; !exists {
			return fmt.Errorf(
				"unable to parse main grid route: %s view does contain a '%s' column",
				view.FullyQualifiedName,
				cn,
			)
		}

		excludedColumns[cn] = table.ColumnData.Map[cn]
	}

	columns := []*schemabuilder.Column{}
	for _, col := range view.Columns {
		if _, exists := excludedColumns[col]; exists {
			continue
		}

		if _, exists := table.ColumnData.Map[col]; !exists {
			return fmt.Errorf(
				"unable to parse main grid route: %s does contain a '%s' column",
				table.Name,
				col,
			)
		}

		columns = append(columns, table.ColumnData.Map[col])
	}
	slices.SortFunc(columns, func(a *schemabuilder.Column, b *schemabuilder.Column) int {
		return strings.Compare(a.Name, b.Name)
	})

	// build the route id
	var routeId string
	switch group {
	case MainGridGroupSystemAdmin:
		routeId = fmt.Sprintf("%sSysAdminGridRoute", writer.SnakeToPascal(table.Name))
	case MainGridGroupAppAdmin:
		routeId = fmt.Sprintf("%sAppAdminGridRoute", writer.SnakeToPascal(table.Name))
	case MainGridGroupAgent:
		routeId = fmt.Sprintf("%sAgentGridRoute", writer.SnakeToPascal(table.Name))
	default:
		return fmt.Errorf(
			"unable to parse main grid config: invalid main grid group '%d'",
			group,
		)
	}

	// build and add the route object
	r := &MainGridRoute{
		Id:                    routeId,
		RequireAuthentication: true,
		Table:                 table,
		View:                  view,
		RequiredPermissions: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sRequiredPermissions", routeId),
			PermissionsGroup: requiredPermissions,
		},
		DefaultSelect:                   defaultSelect,
		Columns:                         columns,
		ResourcePermissions:             resourcePermissions,
		MiscPermissions:                 miscPermissions,
		GridPermissionContextIdentifier: fmt.Sprintf("%sGridPermissionContext", routeId),
	}
	return rs.AddRoute(group, r)
}
