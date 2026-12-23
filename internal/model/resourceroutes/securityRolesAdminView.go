// GENERATED CODE
// see cmd/modelbuilder/
package resourceroutes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
)

var SecurityRolesAdminViewGridView = views.NewSecurityRolesPermissionAwareView(
	entities.ResourcePermissionScopeNil,
	entities.NewPermissionCollection([]entities.ResourcePermission{}),
)

var SecurityRolesAdminView = GridConfig[*entities.SecurityRolesModel]{
	GridView:          SecurityRolesAdminViewGridView,
	DisplayName:       "Security Role",
	PluralDisplayName: "Security Roles",

	MainGridColumnsMap: map[string]columndefinitions.TableColumn[*entities.SecurityRolesModel]{
		"created_at":     columndefinitions.SecurityRolesCreatedAtColumn,
		"created_by_id":  columndefinitions.SecurityRolesCreatedByIdColumn,
		"display_name":   columndefinitions.SecurityRolesDisplayNameColumn,
		"modified_at":    columndefinitions.SecurityRolesModifiedAtColumn,
		"modified_by_id": columndefinitions.SecurityRolesModifiedByIdColumn,
	},

	MainGridColumns: []columndefinitions.TableColumn[*entities.SecurityRolesModel]{
		columndefinitions.SecurityRolesCreatedAtColumn,
		columndefinitions.SecurityRolesCreatedByIdColumn,
		columndefinitions.SecurityRolesDisplayNameColumn,
		columndefinitions.SecurityRolesModifiedAtColumn,
		columndefinitions.SecurityRolesModifiedByIdColumn,
	},

	EnumTypes: []columndefinitions.AppColTypeEnum{},

	ResourcePermissions: []entities.ResourcePermission{},

	DefaultSelect: []columndefinitions.TableColumn[*entities.SecurityRolesModel]{
		columndefinitions.SecurityRolesDisplayNameColumn,
		columndefinitions.SecurityRolesCreatedByIdColumn,
	},
}
