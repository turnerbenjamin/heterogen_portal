// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessesPermissionAwareView struct {
	metadata      querymodel.TableMetadata
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewBusinessesPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*BusinessesPermissionAwareView, error) {
	if !permissions.Has(
		entities.ResourceTypeBusinesses,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &BusinessesPermissionAwareView{
		rootResource:  entities.ResourceTypeBusinesses,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
}

func (v *BusinessesPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitBusinessesProjection()
}

func (v *BusinessesPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.BusinessesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *BusinessesPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.BusinessesModel, error) {
	return entities.TypedBusinessesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *BusinessesPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	if v.rootScope == entities.ResourcePermissionScopeNil {
		return BusinessesViewPublicMetadata
	} else {
		return BusinessesViewProtectedMetadata
	}
}

func (v *BusinessesPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "created_by":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"created_by",
			entities.ResourceTypeUsers,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "businesses_created_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "created_by_id",
			ExpansionColumnName: "created_by",
			To:                  toResource,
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
		doesInheritAgency := true
		toResource, exists := v.GetRelatedResource(
			"farm_fields_businesses_business_id",
			entities.ResourceTypeFarmFields,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_business_id_businesses_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "farm_fields_businesses_business_id",
			To:                  toResource,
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
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"modified_by",
			entities.ResourceTypeUsers,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "businesses_modified_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "modified_by_id",
			ExpansionColumnName: "modified_by",
			To:                  toResource,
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

func (v *BusinessesPermissionAwareView) GetRelatedResource(
	key string,
	resourceType entities.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	hasGlobalPermission := v.permissions.Has(
		resourceType,
		entities.ResourcePermissionVerbRead,
		entities.ResourcePermissionScopeGlobal,
	)

	switch resourceType {
	// USER VIEWS
	case entities.ResourceTypeUsers:
		scope := entities.ResourcePermissionScopeNil
		if hasGlobalPermission {
			scope = entities.ResourcePermissionScopeGlobal
		}

		r, err := NewBusinessesPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

	// FIELD VIEWS
	case entities.ResourceTypeFarmFields:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewBusinessesPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

	}
	return nil, false
}

var BusinessesViewProtectedMetadata = querymodel.TableMetadata{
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
