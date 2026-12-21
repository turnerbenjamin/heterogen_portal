// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionGrantsViewPublic struct{}

var ResourcePermissionGrantsViewPublicSingleton = &ResourcePermissionGrantsViewPublic{}

func (v *ResourcePermissionGrantsViewPublic) InitProjection() querymodel.Projection {
	return entities.InitResourcePermissionGrantsProjection()
}

func (v *ResourcePermissionGrantsViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcePermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionGrantsViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcePermissionGrantsModel, error) {
	return entities.TypedResourcePermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionGrantsViewPublic) GetMetadata() querymodel.TableMetadata {
	return ResourcePermissionGrantsViewPublicMetadata
}

func (v *ResourcePermissionGrantsViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "granted_by_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_granted_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "granted_by_id",
			ExpansionColumnName: "granted_by",
			To:                  UsersViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "granted_by_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "resource_permission_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_resource_permission_id_resource_permissions_id",
			Type:                "N:1",
			ColumnName:          "resource_permission_id",
			ExpansionColumnName: "resource_permission",
			To:                  ResourcePermissionsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "resource_permission_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "security_role_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_security_role_id_security_roles_id",
			Type:                "N:1",
			ColumnName:          "security_role_id",
			ExpansionColumnName: "security_role",
			To:                  SecurityRolesViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "security_role_id",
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

var ResourcePermissionGrantsViewPublicMetadata = querymodel.TableMetadata{
	Name:   "resource_permission_grants",
	Source: "hg_api.resource_permission_grants",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "security_role_id",
			Type: querymodel.DbTypeString,
		},
		{
			Name: "resource_permission_id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"granted_at": {
			Name: "granted_at",
			Type: querymodel.DbTypeDate,
		},
		"granted_by_id": {
			Name: "granted_by_id",
			Type: querymodel.DbTypeString,
		},
		"resource_permission_id": {
			Name: "resource_permission_id",
			Type: querymodel.DbTypeString,
		},
		"security_role_id": {
			Name: "security_role_id",
			Type: querymodel.DbTypeString,
		},
	},
}
