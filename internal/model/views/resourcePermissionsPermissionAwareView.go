// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionsPermissionAwareView struct {
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewResourcePermissionsPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*ResourcePermissionsPermissionAwareView, error) {
	if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(
		entities.ResourceTypeResourcePermissions,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcePermissionsPermissionAwareView{
		rootResource:  entities.ResourceTypeResourcePermissions,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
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
			entities.ResourceTypeResourcePermissionGrants,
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
			entities.ResourceTypeResources,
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
	resourceType entities.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	switch resourceType {
	// SECURITY ROLE PERMISSION VIEWS
	case entities.ResourceTypeResourcePermissionGrants:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewResourcePermissionGrantsPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

	// RESOURCE VIEWS
	case entities.ResourceTypeResources:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewResourcesPermissionAwareView(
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
