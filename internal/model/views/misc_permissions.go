// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MiscPermissionsViewPublic struct{}

var MiscPermissionsViewPublicSingleton = &MiscPermissionsViewPublic{}

func (v *MiscPermissionsViewPublic) InitProjection() querymodel.Projection {
	return entities.InitMiscPermissionsProjection()
}

func (v *MiscPermissionsViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.MiscPermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionsViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.MiscPermissionsModel, error) {
	return entities.TypedMiscPermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionsViewPublic) GetMetadata() querymodel.TableMetadata {
	return MiscPermissionsViewPublicMetadata
}

func (v *MiscPermissionsViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "misc_permission_grants_misc_permissions_misc_permission_id":
		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_misc_permission_id_misc_permissions_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "misc_permission_grants_misc_permissions_misc_permission_id",
			To:                  MiscPermissionGrantsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "misc_permission_id",
				Type: querymodel.DbTypeString,
			},
		}, true
	}
	return querymodel.RelationshipMetadata{}, false
}

var MiscPermissionsViewPublicMetadata = querymodel.TableMetadata{
	Name:   "misc_permissions",
	Source: "hg_api.misc_permissions",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"display_name": {
			Name: "display_name",
			Type: querymodel.DbTypeString,
		},
		"id": {
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
}
