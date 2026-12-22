// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcesPermissionAwareView struct {
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewResourcesPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*ResourcesPermissionAwareView, error) {
	if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(
		entities.ResourceTypeResources,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcesPermissionAwareView{
		rootResource:  entities.ResourceTypeResources,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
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
			entities.ResourceTypeResourcePermissions,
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
	resourceType entities.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	switch resourceType {
	// RESOURCE PERMISSION VIEWS
	case entities.ResourceTypeResourcePermissions:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewResourcePermissionsPermissionAwareView(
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
