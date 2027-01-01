// GENERATED CODE
// see cmd/modelbuilder/
package routes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type Columns[T querymodel.TableModel] struct {
	Ordered []columndefinitions.TableColumn[T]
	Map     map[string]columndefinitions.TableColumn[T]
}

type MainGridRoute[T querymodel.TableModel] struct {
	Key               permissions.AppRouteKey
	ResourceRoot      string
	GridView          querymodel.TypedResource[T]
	DisplayName       string
	PluralDisplayName string
	Columns           Columns[T]
	DefaultSelect     []columndefinitions.TableColumn[T]
	EnumTypes         []columndefinitions.AppColTypeEnum
}

type MainNavigationRoute struct {
	Key   permissions.AppRouteKey
	Label string
	Path  string
}

var SystemAdminRoutes = []MainNavigationRoute{
	{
		Key:   permissions.SecurityRolesSysAdminGridRoute,
		Path:  "/security-roles",
		Label: "Security Role",
	},
}

var AppAdminRoutes = []MainNavigationRoute{
	{
		Key:   permissions.UsersAppAdminGridRoute,
		Path:  "/users",
		Label: "User",
	},
	{
		Key:   permissions.BusinessesAppAdminGridRoute,
		Path:  "/businesses",
		Label: "Business",
	},
}

var AgentRoutes = []MainNavigationRoute{}

// ** SYSTEM ADMIN ROUTES **
// SecurityRolesSysAdminGridRoute
var SecurityRolesSysAdminGridRoute = MainGridRoute[*entities.SecurityRolesModel]{
	Key:          permissions.SecurityRolesSysAdminGridRoute,
	ResourceRoot: "/security-roles",
	GridView: views.NewSecurityRolesPermissionAwareView(
		permissions.ResourcePermissionScopeNil,
		permissions.SecurityRolesSysAdminGridRouteGridPermissionContext,
	),
	DisplayName:       "Security Role",
	PluralDisplayName: "Security Roles",
	Columns: Columns[*entities.SecurityRolesModel]{
		Map: map[string]columndefinitions.TableColumn[*entities.SecurityRolesModel]{
			"created_at":     columndefinitions.SecurityRolesCreatedAtColumn,
			"created_by_id":  columndefinitions.SecurityRolesCreatedByIdColumn,
			"display_name":   columndefinitions.SecurityRolesDisplayNameColumn,
			"modified_at":    columndefinitions.SecurityRolesModifiedAtColumn,
			"modified_by_id": columndefinitions.SecurityRolesModifiedByIdColumn,
		},
		Ordered: []columndefinitions.TableColumn[*entities.SecurityRolesModel]{
			columndefinitions.SecurityRolesCreatedAtColumn,
			columndefinitions.SecurityRolesCreatedByIdColumn,
			columndefinitions.SecurityRolesDisplayNameColumn,
			columndefinitions.SecurityRolesModifiedAtColumn,
			columndefinitions.SecurityRolesModifiedByIdColumn,
		},
	},
	DefaultSelect: []columndefinitions.TableColumn[*entities.SecurityRolesModel]{
		columndefinitions.SecurityRolesDisplayNameColumn,
		columndefinitions.SecurityRolesCreatedByIdColumn,
	},
	EnumTypes: []columndefinitions.AppColTypeEnum{},
}

// ** APP ADMIN ROUTES **
// UsersAppAdminGridRoute
var UsersAppAdminGridRoute = MainGridRoute[*entities.UsersModel]{
	Key:          permissions.UsersAppAdminGridRoute,
	ResourceRoot: "/users",
	GridView: views.NewUsersPermissionAwareView(
		permissions.ResourcePermissionScopeGlobal,
		permissions.UsersAppAdminGridRouteGridPermissionContext,
	),
	DisplayName:       "User",
	PluralDisplayName: "Users",
	Columns: Columns[*entities.UsersModel]{
		Map: map[string]columndefinitions.TableColumn[*entities.UsersModel]{
			"created_at":     columndefinitions.UsersCreatedAtColumn,
			"created_by_id":  columndefinitions.UsersCreatedByIdColumn,
			"display_name":   columndefinitions.UsersDisplayNameColumn,
			"email_address":  columndefinitions.UsersEmailAddressColumn,
			"family_name":    columndefinitions.UsersFamilyNameColumn,
			"given_name":     columndefinitions.UsersGivenNameColumn,
			"modified_at":    columndefinitions.UsersModifiedAtColumn,
			"modified_by_id": columndefinitions.UsersModifiedByIdColumn,
		},
		Ordered: []columndefinitions.TableColumn[*entities.UsersModel]{
			columndefinitions.UsersCreatedAtColumn,
			columndefinitions.UsersCreatedByIdColumn,
			columndefinitions.UsersDisplayNameColumn,
			columndefinitions.UsersEmailAddressColumn,
			columndefinitions.UsersFamilyNameColumn,
			columndefinitions.UsersGivenNameColumn,
			columndefinitions.UsersModifiedAtColumn,
			columndefinitions.UsersModifiedByIdColumn,
		},
	},
	DefaultSelect: []columndefinitions.TableColumn[*entities.UsersModel]{
		columndefinitions.UsersDisplayNameColumn,
		columndefinitions.UsersGivenNameColumn,
		columndefinitions.UsersFamilyNameColumn,
	},
	EnumTypes: []columndefinitions.AppColTypeEnum{},
}

// BusinessesAppAdminGridRoute
var BusinessesAppAdminGridRoute = MainGridRoute[*entities.BusinessesModel]{
	Key:          permissions.BusinessesAppAdminGridRoute,
	ResourceRoot: "/businesses",
	GridView: views.NewBusinessesPermissionAwareView(
		permissions.ResourcePermissionScopeGlobal,
		permissions.BusinessesAppAdminGridRouteGridPermissionContext,
	),
	DisplayName:       "Business",
	PluralDisplayName: "Businesses",
	Columns: Columns[*entities.BusinessesModel]{
		Map: map[string]columndefinitions.TableColumn[*entities.BusinessesModel]{
			"address_line_1": columndefinitions.BusinessesAddressLine1Column,
			"address_line_2": columndefinitions.BusinessesAddressLine2Column,
			"business_type":  columndefinitions.BusinessesBusinessTypeColumn,
			"contact_number": columndefinitions.BusinessesContactNumberColumn,
			"country":        columndefinitions.BusinessesCountryColumn,
			"county":         columndefinitions.BusinessesCountyColumn,
			"cph_number":     columndefinitions.BusinessesCphNumberColumn,
			"created_at":     columndefinitions.BusinessesCreatedAtColumn,
			"created_by_id":  columndefinitions.BusinessesCreatedByIdColumn,
			"description":    columndefinitions.BusinessesDescriptionColumn,
			"email_address":  columndefinitions.BusinessesEmailAddressColumn,
			"modified_at":    columndefinitions.BusinessesModifiedAtColumn,
			"modified_by_id": columndefinitions.BusinessesModifiedByIdColumn,
			"postcode":       columndefinitions.BusinessesPostcodeColumn,
			"reference":      columndefinitions.BusinessesReferenceColumn,
			"town":           columndefinitions.BusinessesTownColumn,
			"trading_name":   columndefinitions.BusinessesTradingNameColumn,
		},
		Ordered: []columndefinitions.TableColumn[*entities.BusinessesModel]{
			columndefinitions.BusinessesAddressLine1Column,
			columndefinitions.BusinessesAddressLine2Column,
			columndefinitions.BusinessesBusinessTypeColumn,
			columndefinitions.BusinessesContactNumberColumn,
			columndefinitions.BusinessesCountryColumn,
			columndefinitions.BusinessesCountyColumn,
			columndefinitions.BusinessesCphNumberColumn,
			columndefinitions.BusinessesCreatedAtColumn,
			columndefinitions.BusinessesCreatedByIdColumn,
			columndefinitions.BusinessesDescriptionColumn,
			columndefinitions.BusinessesEmailAddressColumn,
			columndefinitions.BusinessesModifiedAtColumn,
			columndefinitions.BusinessesModifiedByIdColumn,
			columndefinitions.BusinessesPostcodeColumn,
			columndefinitions.BusinessesReferenceColumn,
			columndefinitions.BusinessesTownColumn,
			columndefinitions.BusinessesTradingNameColumn,
		},
	},
	DefaultSelect: []columndefinitions.TableColumn[*entities.BusinessesModel]{
		columndefinitions.BusinessesTradingNameColumn,
		columndefinitions.BusinessesReferenceColumn,
		columndefinitions.BusinessesBusinessTypeColumn,
		columndefinitions.BusinessesCountyColumn,
		columndefinitions.BusinessesCreatedByIdColumn,
	},
	EnumTypes: []columndefinitions.AppColTypeEnum{
		{
			TypeName: "EnumBusinessesBusinessType",
			Options:  enums.EnumBusinessesBusinessTypeOptions,
		},
	},
}
