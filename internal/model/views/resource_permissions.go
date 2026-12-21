// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionsViewPublic struct{}

var ResourcePermissionsViewPublicSingleton = &ResourcePermissionsViewPublic{}

func (v *ResourcePermissionsViewPublic) InitProjection() querymodel.Projection {
	return entities.InitResourcePermissionsProjection()
}

func (v *ResourcePermissionsViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcePermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionsViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcePermissionsModel, error) {
	return entities.TypedResourcePermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionsViewPublic) GetMetadata() querymodel.TableMetadata {
	return ResourcePermissionsViewPublicMetadata
}

func (v *ResourcePermissionsViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "resource_id":
		return querymodel.RelationshipMetadata{
			Id:                  "resource_permissions_resource_id_resources_id",
			Type:                "N:1",
			ColumnName:          "resource_id",
			ExpansionColumnName: "resource",
			To:                  ResourcesViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "resource_id",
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

var ResourcePermissionsViewPublicMetadata = querymodel.TableMetadata{
	Name:   "resource_permissions",
	Source: "hg_api.resource_permissions",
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
		"resource_id": {
			Name: "resource_id",
			Type: querymodel.DbTypeString,
		},
		"scope": {
			Name: "scope",
			Type: querymodel.DbTypeEnum,
		},
		"verb": {
			Name: "verb",
			Type: querymodel.DbTypeEnum,
		},
	},
}
