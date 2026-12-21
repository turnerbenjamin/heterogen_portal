// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcesViewPublic struct{}

var ResourcesViewPublicSingleton = &ResourcesViewPublic{}

func (v *ResourcesViewPublic) InitProjection() querymodel.Projection {
	return entities.InitResourcesProjection()
}

func (v *ResourcesViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcesViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcesModel, error) {
	return entities.TypedResourcesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcesViewPublic) GetMetadata() querymodel.TableMetadata {
	return ResourcesViewPublicMetadata
}

func (v *ResourcesViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "resource_permissions_resources_resource_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permissions_resource_id_resources_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "resource_permissions_resources_resource_id",
			To:                  ResourcePermissionsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "resource_id",
				Type: querymodel.DbTypeString,
			},
		}, true
	}
	return querymodel.RelationshipMetadata{}, false
}

var ResourcesViewPublicMetadata = querymodel.TableMetadata{
	Name:   "resources",
	Source: "hg_api.resources",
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
