// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type SecurityRolesViewPublic struct{}

var SecurityRolesViewPublicSingleton = &SecurityRolesViewPublic{}

func (v *SecurityRolesViewPublic) InitProjection() querymodel.Projection {
	return entities.InitSecurityRolesProjection()
}

func (v *SecurityRolesViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.SecurityRolesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *SecurityRolesViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.SecurityRolesModel, error) {
	return entities.TypedSecurityRolesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *SecurityRolesViewPublic) GetMetadata() querymodel.TableMetadata {
	return SecurityRolesViewPublicMetadata
}

func (v *SecurityRolesViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "created_by":
		return querymodel.RelationshipMetadata{
			Id:                  "security_roles_created_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "created_by_id",
			ExpansionColumnName: "created_by",
			To:                  UsersViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "created_by_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "misc_permission_grants_security_roles_security_role_id":
		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_security_role_id_security_roles_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "misc_permission_grants_security_roles_security_role_id",
			To:                  MiscPermissionGrantsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "security_role_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "resource_permission_grants_security_roles_security_role_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_security_role_id_security_roles_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "resource_permission_grants_security_roles_security_role_id",
			To:                  ResourcePermissionGrantsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "security_role_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "modified_by":
		return querymodel.RelationshipMetadata{
			Id:                  "security_roles_modified_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "modified_by_id",
			ExpansionColumnName: "modified_by",
			To:                  UsersViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "modified_by_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true
	}
	return querymodel.RelationshipMetadata{}, false
}

var SecurityRolesViewPublicMetadata = querymodel.TableMetadata{
	Name:   "security_roles",
	Source: "hg_api.security_roles",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"created_at": {
			Name: "created_at",
			Type: querymodel.DbTypeDate,
		},
		"created_by_id": {
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
		"display_name": {
			Name: "display_name",
			Type: querymodel.DbTypeString,
		},
		"id": {
			Name: "id",
			Type: querymodel.DbTypeString,
		},
		"modified_at": {
			Name: "modified_at",
			Type: querymodel.DbTypeDate,
		},
		"modified_by_id": {
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
	},
}
