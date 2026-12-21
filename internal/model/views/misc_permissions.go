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
