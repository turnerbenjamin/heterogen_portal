// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionsPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewResourcePermissionsPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *ResourcePermissionsPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeResourcePermissions,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcePermissionsPermissionAwareView{
		rootResource:      permissions.ResourceTypeResourcePermissions,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
}

func (v *ResourcePermissionsPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitResourcePermissionsProjection()
}

func (v *ResourcePermissionsPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcePermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionsPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcePermissionsModel, error) {
	return entities.TypedResourcePermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionsPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	return ResourcePermissionsMetadata
}

func (v *ResourcePermissionsPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "resource_permission_grants_resource_permissions_resource_permission_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"resource_permission_grants_resource_permissions_resource_permission_id",
			permissions.ResourceTypeResourcePermissionGrants,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_resource_permission_id_resource_permissions_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "resource_permission_grants_resource_permissions_resource_permission_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "resource_permission_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "resource":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"resource",
			permissions.ResourceTypeResources,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permissions_resource_id_resources_id",
			Type:                "N:1",
			ColumnName:          "resource_id",
			ExpansionColumnName: "resource",
			To:                  toResource,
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

func (v *ResourcePermissionsPermissionAwareView) GetRelatedResource(
	key string,
	resourceType permissions.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	switch resourceType {
	// SECURITY ROLE PERMISSION VIEWS
	case permissions.ResourceTypeResourcePermissionGrants:
		scope := permissions.ResourcePermissionScopeNil
		r := NewResourcePermissionGrantsPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	// RESOURCE VIEWS
	case permissions.ResourceTypeResources:
		scope := permissions.ResourcePermissionScopeNil
		r := NewResourcesPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	}
	return nil, false
}
