package routebuilder

import (
	"fmt"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
)

type CreateFormRoute struct {
	Route
}

type ReadEditFormRoute struct {
	Route
	RequiredPermissionsReadProtected *RoutePermissions
	RequiredPermissionsEdit          *RoutePermissions
}

type FormRoutes struct {
	Id       string
	Table    *schemabuilder.Table
	Create   *CreateFormRoute
	ReadEdit *ReadEditFormRoute
}

type FormConfig struct {
	Map     map[string]*FormRoutes
	Ordered []*FormRoutes
}

func InitFormConfig(
	formConfigDefinitions []builderconfig.MainFormDefinition,
	schema *schemabuilder.Schema,
) (*FormConfig, error) {
	rs := &FormConfig{
		Map:     map[string]*FormRoutes{},
		Ordered: []*FormRoutes{},
	}

	for _, config := range formConfigDefinitions {

		if err := rs.AddFormRoute(
			config,
			schema,
		); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(rs.Ordered, func(a *FormRoutes, b *FormRoutes) int {
		return strings.Compare(a.Table.Name, b.Table.Name)
	})

	return rs, nil
}

func (rs *FormConfig) AddFormRoute(
	config builderconfig.MainFormDefinition,
	schema *schemabuilder.Schema,
) error {
	table, exists := schema.TableData.Map[config.TableName]
	if !exists {
		return fmt.Errorf(
			"unable to build form config: unable to find table '%s'",
			config.TableName,
		)
	}

	if _, exists := rs.Map[table.Name]; exists {
		return fmt.Errorf(
			"unable to build form route: duplicate definition for %s",
			config.TableName,
		)
	}

	createFormRoute, err := rs.buildCreateRouteConfig(
		config,
		table,
		schema,
	)
	if err != nil {
		return err
	}

	readEditFormRoute, err := rs.buildReadEditRouteConfig(
		config,
		table,
		schema,
	)
	if err != nil {
		return err
	}

	r := &FormRoutes{
		Id:       fmt.Sprintf("%sFormRoutes", table.Identifiers.PascalName),
		Table:    table,
		Create:   createFormRoute,
		ReadEdit: readEditFormRoute,
	}

	rs.Map[table.Name] = r
	rs.Ordered = append(rs.Ordered, r)

	return nil
}

func (rs *FormConfig) buildCreateRouteConfig(
	formConfig builderconfig.MainFormDefinition,
	table *schemabuilder.Table,
	schema *schemabuilder.Schema,
) (*CreateFormRoute, error) {
	// build create permission config
	var createPermissionsConfig string
	if formConfig.CustomPermissionConfig != nil &&
		formConfig.CustomPermissionConfig.Create != "" {
		createPermissionsConfig = formConfig.CustomPermissionConfig.Create
	} else {
		createPermissions := []string{}
		if table.ResourcePermissions.CreateGlobal != nil {
			createPermissions = append(
				createPermissions,
				fmt.Sprintf("resource(%s, create, global)", table.Name),
			)
		}

		if table.ResourcePermissions.CreateRecord != nil {
			createPermissions = append(
				createPermissions,
				fmt.Sprintf("resource(%s, create, record)", table.Name),
			)
		}

		createPermissionsConfig = strings.Join(createPermissions, " or ")
	}

	if createPermissionsConfig == "" {
		return nil, fmt.Errorf(
			"unable to build create route config: no create permissions found for '%s'",
			table.Name,
		)
	}

	requiredPermissions, err := parsePermissionsConfig(
		schema,
		createPermissionsConfig,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"unable to build create route config: %w",
			err,
		)
	}

	return &CreateFormRoute{
		Id:                    fmt.Sprintf("%sCreateFormRoute", table.Identifiers.PascalName),
		RequireAuthentication: true,
		RequiredPermissions: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sCreateFormRouteRequiredPermissions", table.Identifiers.PascalName),
			PermissionsGroup: requiredPermissions,
		},
	}, nil
}

func (rs *FormConfig) buildReadEditRouteConfig(
	formConfig builderconfig.MainFormDefinition,
	table *schemabuilder.Table,
	schema *schemabuilder.Schema,
) (*ReadEditFormRoute, error) {
	// build edit permission config
	var editPermissionsConfig string
	if formConfig.CustomPermissionConfig != nil &&
		formConfig.CustomPermissionConfig.Edit != "" {
		editPermissionsConfig = formConfig.CustomPermissionConfig.Edit
	} else {
		editPermissions := []string{}
		if table.ResourcePermissions.UpdateGlobal != nil {
			editPermissions = append(
				editPermissions,
				fmt.Sprintf("resource(%s, update, global)", table.Name),
			)
		}

		if table.ResourcePermissions.UpdateRecord != nil {
			editPermissions = append(
				editPermissions,
				fmt.Sprintf("resource(%s, update, record)", table.Name),
			)
		}

		editPermissionsConfig = strings.Join(editPermissions, " or ")
	}

	if editPermissionsConfig == "" {
		return nil, fmt.Errorf(
			"unable to build read edit route config: no update permissions found for '%s'",
			table.Name,
		)
	}

	editPermissions, err := parsePermissionsConfig(
		schema,
		editPermissionsConfig,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"unable to build read/edit route config: %w",
			err,
		)
	}

	// build read protected permission config
	var readProtectedPermissionsConfig string
	if formConfig.CustomPermissionConfig != nil &&
		formConfig.CustomPermissionConfig.ReadProtected != "" {
		readProtectedPermissionsConfig = formConfig.CustomPermissionConfig.ReadProtected
	} else {
		readPermissions := []string{}
		if table.ResourcePermissions.ReadGlobal != nil {
			readPermissions = append(
				readPermissions,
				fmt.Sprintf("resource(%s, read, global)", table.Name),
			)
		}

		if table.ResourcePermissions.ReadRecord != nil {
			readPermissions = append(
				readPermissions,
				fmt.Sprintf("resource(%s, read, record)", table.Name),
			)
		}

		readProtectedPermissionsConfig = strings.Join(readPermissions, " or ")
	}

	var readProtectedPermissions *PermissionsGroup
	if readProtectedPermissionsConfig != "" {
		readProtectedPermissions, err = parsePermissionsConfig(
			schema,
			readProtectedPermissionsConfig,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"unable to build read/edit route config: %w",
				err,
			)
		}
	}

	if table.Views.Protected != nil && readProtectedPermissions == nil {
		return nil, fmt.Errorf(
			"unable to build read/edit route config for '%s': table has a "+
				"protected view but no protected permissions found",
			table.Name,
		)
	}

	var routePermissions *PermissionsGroup
	if table.Views.Public == nil {
		if readProtectedPermissions == nil {
			return nil, fmt.Errorf(
				"unable to build read/edit route config for '%s': table has no public "+
					"view but no protected permissions found",
				table.Name,
			)
		}

		routePermissions = readProtectedPermissions
	}

	return &ReadEditFormRoute{
		Id:                    fmt.Sprintf("%sReadEditFormRoute", table.Identifiers.PascalName),
		RequireAuthentication: true,
		RequiredPermissions: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sReadEditFormRouteRequiredPermissions", table.Identifiers.PascalName),
			PermissionsGroup: routePermissions,
		},
		RequiredPermissionsEdit: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sReadEditFormRouteEditPermissions", table.Identifiers.PascalName),
			PermissionsGroup: editPermissions,
		},
		RequiredPermissionsReadProtected: &RoutePermissions{
			PermissionSetId:  fmt.Sprintf("%sReadEditFormRouteReadProtectedPermissions", table.Identifiers.PascalName),
			PermissionsGroup: readProtectedPermissions,
		},
	}, nil
}
