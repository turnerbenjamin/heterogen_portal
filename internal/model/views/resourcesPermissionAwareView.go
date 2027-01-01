// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcesPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewResourcesPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *ResourcesPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeResources,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcesPermissionAwareView{
		rootResource:      permissions.ResourceTypeResources,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
}

func (v *ResourcesPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitResourcesProjection()
}

func (v *ResourcesPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcesPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcesModel, error) {
	return entities.TypedResourcesSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcesPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	return ResourcesMetadata
}

func (v *ResourcesPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "resource_permissions_resources_resource_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"resource_permissions_resources_resource_id",
			permissions.ResourceTypeResourcePermissions,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permissions_resource_id_resources_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "resource_permissions_resources_resource_id",
			To:                  toResource,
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

func (v *ResourcesPermissionAwareView) GetRelatedResource(
	key string,
	resourceType permissions.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	switch resourceType {
	// RESOURCE PERMISSION VIEWS
	case permissions.ResourceTypeResourcePermissions:
		scope := permissions.ResourcePermissionScopeNil
		r := NewResourcePermissionsPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	}
	return nil, false
}
