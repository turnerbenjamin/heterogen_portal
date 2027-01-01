// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessesPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewBusinessesPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *BusinessesPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeBusinesses,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &BusinessesPermissionAwareView{
		rootResource:      permissions.ResourceTypeBusinesses,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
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
	if v.rootScope != permissions.ResourcePermissionScopeNil {
		return BusinessesProtectedMetadata
	}

	return BusinessesMetadata
}

func (v *BusinessesPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "created_by":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"created_by",
			permissions.ResourceTypeUsers,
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
			permissions.ResourceTypeFarmFields,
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
			permissions.ResourceTypeUsers,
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
	resourceType permissions.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	hasGlobalPermission := v.permissionContext.Has(
		resourceType,
		permissions.ResourcePermissionScopeGlobal,
	)

	switch resourceType {
	// USER VIEWS
	case permissions.ResourceTypeUsers:
		scope := permissions.ResourcePermissionScopeNil
		if hasGlobalPermission {
			scope = permissions.ResourcePermissionScopeGlobal
		}

		r := NewUsersPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	// FIELD VIEWS
	case permissions.ResourceTypeFarmFields:
		scope := permissions.ResourcePermissionScopeNil
		r := NewFarmFieldsPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	}
	return nil, false
}
