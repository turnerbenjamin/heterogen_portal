// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MiscPermissionGrantsViewPublic struct{}

var MiscPermissionGrantsViewPublicSingleton = &MiscPermissionGrantsViewPublic{}

func (v *MiscPermissionGrantsViewPublic) InitProjection() querymodel.Projection {
	return entities.InitMiscPermissionGrantsProjection()
}

func (v *MiscPermissionGrantsViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.MiscPermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionGrantsViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.MiscPermissionGrantsModel, error) {
	return entities.TypedMiscPermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionGrantsViewPublic) GetMetadata() querymodel.TableMetadata {
	return MiscPermissionGrantsViewPublicMetadata
}

func (v *MiscPermissionGrantsViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "granted_by":
		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_granted_by_id_users_id",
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

	case "misc_permission":
		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_misc_permission_id_misc_permissions_id",
			Type:                "N:1",
			ColumnName:          "misc_permission_id",
			ExpansionColumnName: "misc_permission",
			To:                  MiscPermissionsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "misc_permission_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "security_role":
		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_security_role_id_security_roles_id",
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

var MiscPermissionGrantsViewPublicMetadata = querymodel.TableMetadata{
	Name:   "misc_permission_grants",
	Source: "hg_api.misc_permission_grants",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "security_role_id",
			Type: querymodel.DbTypeString,
		},
		{
			Name: "misc_permission_id",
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
		"misc_permission_id": {
			Name: "misc_permission_id",
			Type: querymodel.DbTypeString,
		},
		"security_role_id": {
			Name: "security_role_id",
			Type: querymodel.DbTypeString,
		},
	},
}
