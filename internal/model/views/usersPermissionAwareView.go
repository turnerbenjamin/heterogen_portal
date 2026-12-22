// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type UsersPermissionAwareView struct {
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewUsersPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*UsersPermissionAwareView, error) {
	if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(
		entities.ResourceTypeUsers,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &UsersPermissionAwareView{
		rootResource:  entities.ResourceTypeUsers,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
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
	if v.rootScope != entities.ResourcePermissionScopeNil {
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
			entities.ResourceTypeUsers,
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
			entities.ResourceTypeFarmFields,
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
			entities.ResourceTypeFarmFields,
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
			entities.ResourceTypeBusinesses,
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
			entities.ResourceTypeBusinesses,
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
			entities.ResourceTypeMiscPermissionGrants,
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
			entities.ResourceTypeResourcePermissionGrants,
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
			entities.ResourceTypeSecurityRoles,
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
			entities.ResourceTypeSecurityRoles,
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
			entities.ResourceTypeUsers,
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

	// FIELD VIEWS
	case entities.ResourceTypeFarmFields:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewFarmFieldsPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

	// BUSINESS VIEWS
	case entities.ResourceTypeBusinesses:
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

	// SECURITY ROLE MISC PERMISSION VIEWS
	case entities.ResourceTypeMiscPermissionGrants:
		scope := entities.ResourcePermissionScopeNil
		r, err := NewMiscPermissionGrantsPermissionAwareView(
			scope,
			v.permissions,
		)
		if err != nil {
			return nil, false
		}

		v.resourceStore[key] = r
		return r, true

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
