// GENERATED CODE
// see cmd/modelbuilder/
package resourceroutes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
)

var UsersAdminViewGridView = views.NewUsersPermissionAwareView(
	entities.ResourcePermissionScopeGlobal,
	entities.NewPermissionCollection([]entities.ResourcePermission{
		entities.ResourcePermissionUsersReadGlobal,
	}),
)

var UsersAdminView = GridConfig[*entities.UsersModel]{
	GridView:          UsersAdminViewGridView,
	DisplayName:       "User",
	PluralDisplayName: "Users",

	MainGridColumnsMap: map[string]columndefinitions.TableColumn[*entities.UsersModel]{
		"created_at":     columndefinitions.UsersCreatedAtColumn,
		"created_by_id":  columndefinitions.UsersCreatedByIdColumn,
		"display_name":   columndefinitions.UsersDisplayNameColumn,
		"email_address":  columndefinitions.UsersEmailAddressColumn,
		"family_name":    columndefinitions.UsersFamilyNameColumn,
		"given_name":     columndefinitions.UsersGivenNameColumn,
		"modified_at":    columndefinitions.UsersModifiedAtColumn,
		"modified_by_id": columndefinitions.UsersModifiedByIdColumn,
	},

	MainGridColumns: []columndefinitions.TableColumn[*entities.UsersModel]{
		columndefinitions.UsersCreatedAtColumn,
		columndefinitions.UsersCreatedByIdColumn,
		columndefinitions.UsersDisplayNameColumn,
		columndefinitions.UsersEmailAddressColumn,
		columndefinitions.UsersFamilyNameColumn,
		columndefinitions.UsersGivenNameColumn,
		columndefinitions.UsersModifiedAtColumn,
		columndefinitions.UsersModifiedByIdColumn,
	},

	EnumTypes: []columndefinitions.AppColTypeEnum{},

	ResourcePermissions: []entities.ResourcePermission{
		entities.ResourcePermissionUsersReadGlobal,
	},

	DefaultSelect: []columndefinitions.TableColumn[*entities.UsersModel]{
		columndefinitions.UsersDisplayNameColumn,
		columndefinitions.UsersGivenNameColumn,
		columndefinitions.UsersFamilyNameColumn,
	},
}
