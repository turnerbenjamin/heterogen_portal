// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionGrantsPermissionAwareView struct {
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewResourcePermissionGrantsPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*ResourcePermissionGrantsPermissionAwareView, error) {
	if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(
		entities.ResourceTypeResourcePermissionGrants,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcePermissionGrantsPermissionAwareView{
		rootResource:  entities.ResourceTypeResourcePermissionGrants,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
}

func (v *ResourcePermissionGrantsPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitResourcePermissionGrantsProjection()
}

func (v *ResourcePermissionGrantsPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.ResourcePermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionGrantsPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.ResourcePermissionGrantsModel, error) {
	return entities.TypedResourcePermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *ResourcePermissionGrantsPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	return ResourcePermissionGrantsMetadata
}

func (v *ResourcePermissionGrantsPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "granted_by":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"granted_by",
			entities.ResourceTypeUsers,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_granted_by_id_users_id",
			Type:                "N:1",
			ColumnName:          "granted_by_id",
			ExpansionColumnName: "granted_by",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "granted_by_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "resource_permission":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"resource_permission",
			entities.ResourceTypeResourcePermissions,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_resource_permission_id_resource_permissions_id",
			Type:                "N:1",
			ColumnName:          "resource_permission_id",
			ExpansionColumnName: "resource_permission",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "resource_permission_id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "security_role":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"security_role",
			entities.ResourceTypeSecurityRoles,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_security_role_id_security_roles_id",
			Type:                "N:1",
			ColumnName:          "security_role_id",
			ExpansionColumnName: "security_role",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "security_role_id",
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

func (v *ResourcePermissionGrantsPermissionAwareView) GetRelatedResource(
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

		r, err := NewUsersPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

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

	// SECURITY ROLE VIEWS
	case entities.ResourceTypeSecurityRoles:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewSecurityRolesPermissionAwareView(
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
