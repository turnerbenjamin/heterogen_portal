// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessesViewPublic struct{}

var BusinessesViewPublicSingleton = &BusinessesViewPublic{}

func (v *BusinessesViewPublic) InitProjection() querymodel.Projection {
	return entities.InitBusinessesProjection()
}

func (v *BusinessesViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.BusinessesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *BusinessesViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.BusinessesModel, error) {
	return entities.TypedBusinessesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *BusinessesViewPublic) GetMetadata() querymodel.TableMetadata {
	return BusinessesMetadata
}

func (v *BusinessesViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "created_by":
		return querymodel.RelationshipMetadata{
			Id:                  "businesses_created_by_id_users_id",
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

	case "farm_fields_businesses_business_id":
		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_business_id_businesses_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "farm_fields_businesses_business_id",
			To:                  FarmFieldsViewPublicSingleton,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "business_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "modified_by":
		return querymodel.RelationshipMetadata{
			Id:                  "businesses_modified_by_id_users_id",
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

var BusinessesMetadata = querymodel.TableMetadata{
	Name:   "businesses",
	Source: "hg_api.businesses",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"address_line_1": {
			Name: "address_line_1",
			Type: querymodel.DbTypeString,
		},
		"address_line_2": {
			Name: "address_line_2",
			Type: querymodel.DbTypeString,
		},
		"business_type": {
			Name: "business_type",
			Type: querymodel.DbTypeEnum,
		},
		"country": {
			Name: "country",
			Type: querymodel.DbTypeString,
		},
		"county": {
			Name: "county",
			Type: querymodel.DbTypeString,
		},
		"cph_number": {
			Name: "cph_number",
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
		"description": {
			Name: "description",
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
		"logo_url": {
			Name: "logo_url",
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
		"postcode": {
			Name: "postcode",
			Type: querymodel.DbTypeString,
		},
		"reference": {
			Name: "reference",
			Type: querymodel.DbTypeString,
		},
		"town": {
			Name: "town",
			Type: querymodel.DbTypeString,
		},
		"trading_name": {
			Name: "trading_name",
			Type: querymodel.DbTypeString,
		},
		"website_url": {
			Name: "website_url",
			Type: querymodel.DbTypeString,
		},
	},
}

var BusinessesProtectedMetadata = querymodel.TableMetadata{
	Name:   "businesses",
	Source: "hg_api.businesses_protected",
	PrimaryKeyColumns: []querymodel.ColumnMetadata{
		{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	Columns: map[string]querymodel.ColumnMetadata{
		"address_line_1": {
			Name: "address_line_1",
			Type: querymodel.DbTypeString,
		},
		"address_line_2": {
			Name: "address_line_2",
			Type: querymodel.DbTypeString,
		},
		"business_type": {
			Name: "business_type",
			Type: querymodel.DbTypeEnum,
		},
		"contact_number": {
			Name: "contact_number",
			Type: querymodel.DbTypeString,
		},
		"country": {
			Name: "country",
			Type: querymodel.DbTypeString,
		},
		"county": {
			Name: "county",
			Type: querymodel.DbTypeString,
		},
		"cph_number": {
			Name: "cph_number",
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
		"description": {
			Name: "description",
			Type: querymodel.DbTypeString,
		},
		"email_address": {
			Name: "email_address",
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
		"logo_url": {
			Name: "logo_url",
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
		"postcode": {
			Name: "postcode",
			Type: querymodel.DbTypeString,
		},
		"reference": {
			Name: "reference",
			Type: querymodel.DbTypeString,
		},
		"town": {
			Name: "town",
			Type: querymodel.DbTypeString,
		},
		"trading_name": {
			Name: "trading_name",
			Type: querymodel.DbTypeString,
		},
		"website_url": {
			Name: "website_url",
			Type: querymodel.DbTypeString,
		},
	},
}
