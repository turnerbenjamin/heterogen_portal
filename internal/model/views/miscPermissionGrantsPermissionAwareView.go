// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MiscPermissionGrantsPermissionAwareView struct {
	rootResource      permissions.ResourceType
	rootScope         permissions.ResourcePermissionScope
	permissionContext *permissions.GridPermissionContext
	resourceStore     map[string]querymodel.Resource
}

func NewMiscPermissionGrantsPermissionAwareView(
	rootScope permissions.ResourcePermissionScope,
	permissionContext *permissions.GridPermissionContext,
) *MiscPermissionGrantsPermissionAwareView {
	if rootScope != permissions.ResourcePermissionScopeNil && !permissionContext.Has(
		permissions.ResourceTypeMiscPermissionGrants,
		rootScope,
	) {
		panic("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &MiscPermissionGrantsPermissionAwareView{
		rootResource:      permissions.ResourceTypeMiscPermissionGrants,
		rootScope:         rootScope,
		permissionContext: permissionContext,
		resourceStore:     make(map[string]querymodel.Resource),
	}
}

func (v *MiscPermissionGrantsPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitMiscPermissionGrantsProjection()
}

func (v *MiscPermissionGrantsPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.MiscPermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionGrantsPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.MiscPermissionGrantsModel, error) {
	return entities.TypedMiscPermissionGrantsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionGrantsPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	return MiscPermissionGrantsMetadata
}

func (v *MiscPermissionGrantsPermissionAwareView) GetRelationship(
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
			Id:                  "misc_permission_grants_granted_by_id_users_id",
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

	case "misc_permission":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"misc_permission",
			permissions.ResourceTypeMiscPermissions,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_misc_permission_id_misc_permissions_id",
			Type:                "N:1",
			ColumnName:          "misc_permission_id",
			ExpansionColumnName: "misc_permission",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "misc_permission_id",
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
			Id:                  "misc_permission_grants_security_role_id_security_roles_id",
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

func (v *MiscPermissionGrantsPermissionAwareView) GetRelatedResource(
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

	// MISC PERMISSION VIEWS
	case permissions.ResourceTypeMiscPermissions:
		scope := permissions.ResourcePermissionScopeNil
		r := NewMiscPermissionsPermissionAwareView(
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
