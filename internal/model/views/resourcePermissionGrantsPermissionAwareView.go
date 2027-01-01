// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionGrantsPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewResourcePermissionGrantsPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *ResourcePermissionGrantsPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeResourcePermissionGrants,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &ResourcePermissionGrantsPermissionAwareView{
		rootResource:      permissions.ResourceTypeResourcePermissionGrants,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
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
			permissions.ResourceTypeUsers,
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
			permissions.ResourceTypeResourcePermissions,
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
			permissions.ResourceTypeSecurityRoles,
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

	// RESOURCE PERMISSION VIEWS
	case permissions.ResourceTypeResourcePermissions:
		scope := permissions.ResourcePermissionScopeNil
		r := NewResourcePermissionsPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	// SECURITY ROLE VIEWS
	case permissions.ResourceTypeSecurityRoles:
		scope := permissions.ResourcePermissionScopeNil
		r := NewSecurityRolesPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	}
	return nil, false
}
