// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewUsersPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *UsersPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeUsers,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &UsersPermissionAwareView{
		rootResource:      permissions.ResourceTypeUsers,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
}

func (v *UsersPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitUsersProjection()
}

func (v *UsersPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.UsersSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *UsersPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.UsersModel, error) {
	return entities.TypedUsersSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *UsersPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	if v.rootScope != permissions.ResourcePermissionScopeNil {
		return UsersProtectedMetadata
	}

	return UsersMetadata
}

func (v *UsersPermissionAwareView) GetRelationship(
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
			Id:                  "users_created_by_id_users_id",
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

	case "farm_fields_users_created_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"farm_fields_users_created_by_id",
			permissions.ResourceTypeFarmFields,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_created_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "farm_fields_users_created_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "created_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "farm_fields_users_modified_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"farm_fields_users_modified_by_id",
			permissions.ResourceTypeFarmFields,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "farm_fields_modified_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "farm_fields_users_modified_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "modified_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "businesses_users_modified_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"businesses_users_modified_by_id",
			permissions.ResourceTypeBusinesses,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "businesses_modified_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "businesses_users_modified_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "modified_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "businesses_users_created_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"businesses_users_created_by_id",
			permissions.ResourceTypeBusinesses,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "businesses_created_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "businesses_users_created_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "created_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "misc_permission_grants_users_granted_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"misc_permission_grants_users_granted_by_id",
			permissions.ResourceTypeMiscPermissionGrants,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_granted_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "misc_permission_grants_users_granted_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "granted_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "resource_permission_grants_users_granted_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"resource_permission_grants_users_granted_by_id",
			permissions.ResourceTypeResourcePermissionGrants,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "resource_permission_grants_granted_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "resource_permission_grants_users_granted_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "granted_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "security_roles_users_created_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"security_roles_users_created_by_id",
			permissions.ResourceTypeSecurityRoles,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "security_roles_created_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "security_roles_users_created_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "created_by_id",
				Type: querymodel.DbTypeString,
			},
		}, true

	case "security_roles_users_modified_by_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"security_roles_users_modified_by_id",
			permissions.ResourceTypeSecurityRoles,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "security_roles_modified_by_id_users_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "security_roles_users_modified_by_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "modified_by_id",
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
			Id:                  "users_modified_by_id_users_id",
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

func (v *UsersPermissionAwareView) GetRelatedResource(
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

	// BUSINESS VIEWS
	case permissions.ResourceTypeBusinesses:
		scope := permissions.ResourcePermissionScopeNil
		if hasGlobalPermission {
			scope = permissions.ResourcePermissionScopeGlobal
		}

		r := NewBusinessesPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	// SECURITY ROLE MISC PERMISSION VIEWS
	case permissions.ResourceTypeMiscPermissionGrants:
		scope := permissions.ResourcePermissionScopeNil
		r := NewMiscPermissionGrantsPermissionAwareView(
			scope,
			v.permissionContext,
		)

		v.resourceStore[key] = r
		return r, true

	// SECURITY ROLE PERMISSION VIEWS
	case permissions.ResourceTypeResourcePermissionGrants:
		scope := permissions.ResourcePermissionScopeNil
		r := NewResourcePermissionGrantsPermissionAwareView(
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
