// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersViewPublic struct{}

var UsersViewPublicSingleton = &UsersViewPublic{}

func (v *UsersViewPublic) InitProjection() querymodel.Projection {
	return entities.InitUsersProjection()
}

func (v *UsersViewPublic) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.UsersSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *UsersViewPublic) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.UsersModel, error) {
	return entities.TypedUsersSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *UsersViewPublic) GetMetadata() querymodel.TableMetadata {
	return UsersViewPublicMetadata
}

func (v *UsersViewPublic) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "created_by_id":
		return querymodel.RelationshipMetadata{
			Id:                  "users_created_by_id_users_id",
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
			Id:                  "users_modified_by_id_users_id",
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

var UsersViewPublicMetadata = querymodel.TableMetadata{
	Name:   "users",
	Source: "hg_api.users",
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
