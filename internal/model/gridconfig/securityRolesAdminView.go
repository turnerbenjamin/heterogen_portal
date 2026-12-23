// GENERATED CODE
// see cmd/modelbuilder/
package gridconfig

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
)

var SecurityRolesAdminView = GridConfig[*entities.SecurityRolesModel]{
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
