// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type FarmFieldsViewPublic struct{}

var FarmFieldsViewPublicSingleton = &FarmFieldsViewPublic{}

func (v *FarmFieldsViewPublic) InitProjection() querymodel.Projection {
	return entities.InitFarmFieldsProjection()
}

func (v *FarmFieldsViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.FarmFieldsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *FarmFieldsViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.FarmFieldsModel, error) {
	return entities.TypedFarmFieldsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *FarmFieldsViewPublic) GetMetadata() querymodel.TableMetadata {
	return FarmFieldsViewPublicMetadata
}

func (v *FarmFieldsViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "business_id":
		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_business_id_businesses_id",
			Type:                "N:1",
			ColumnName:          "business_id",
			ExpansionColumnName: "business",
			To:                  BusinessesViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "business_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "created_by_id":
		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_created_by_id_users_id",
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

	case "modified_by_id":
		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_modified_by_id_users_id",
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

var FarmFieldsViewPublicMetadata = querymodel.TableMetadata{
	Name:   "farm_fields",
	Source: "hg_api.farm_fields",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"business_id": {
			Name: "business_id",
			Type: querymodel.DbTypeString,
		},
		"created_at": {
			Name: "created_at",
			Type: querymodel.DbTypeDate,
		},
		"created_by_id": {
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
		"id": {
			Name: "id",
			Type: querymodel.DbTypeString,
		},
		"location": {
			Name: "location",
			Type: querymodel.DbTypePoint,
		},
		"modified_at": {
			Name: "modified_at",
			Type: querymodel.DbTypeDate,
		},
		"modified_by_id": {
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
		"reference": {
			Name: "reference",
			Type: querymodel.DbTypeString,
		},
	},
}
