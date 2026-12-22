// GENERATED CODE
// see cmd/modelbuilder/
package views

import (
	"fmt"

	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type MiscPermissionsPermissionAwareView struct {
	rootResource  entities.ResourceType
	rootScope     entities.ResourcePermissionScope
	permissions   *entities.PermissionCollection
	resourceStore map[string]querymodel.Resource
}

func NewMiscPermissionsPermissionAwareView(
	rootScope entities.ResourcePermissionScope,
	permissions *entities.PermissionCollection,
) (*MiscPermissionsPermissionAwareView, error) {
	if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(
		entities.ResourceTypeMiscPermissions,
		entities.ResourcePermissionVerbRead,
		rootScope,
	) {
		return nil, fmt.Errorf("unable to build view: expected permisions to permission matching the root scope for the root entity")
	}

	return &MiscPermissionsPermissionAwareView{
		rootResource:  entities.ResourceTypeMiscPermissions,
		rootScope:     rootScope,
		permissions:   permissions,
		resourceStore: make(map[string]querymodel.Resource),
	}, nil
}

func (v *MiscPermissionsPermissionAwareView) InitProjection() querymodel.Projection {
	return entities.InitMiscPermissionsProjection()
}

func (v *MiscPermissionsPermissionAwareView) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	return entities.MiscPermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionsPermissionAwareView) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*entities.MiscPermissionsModel, error) {
	return entities.TypedMiscPermissionsSliceFromJson(
		jsonData,
		projectionNode,
	)
}

func (v *MiscPermissionsPermissionAwareView) GetMetadata() querymodel.TableMetadata {
	return MiscPermissionsMetadata
}

func (v *MiscPermissionsPermissionAwareView) GetRelationship(
	relationshipName string,
) (querymodel.RelationshipMetadata, bool) {
	switch relationshipName {

	case "misc_permission_grants_misc_permissions_misc_permission_id":
		doesInheritAgency := false
		toResource, exists := v.GetRelatedResource(
			"misc_permission_grants_misc_permissions_misc_permission_id",
			entities.ResourceTypeMiscPermissionGrants,
			doesInheritAgency,
		)
		if !exists {
			return querymodel.RelationshipMetadata{}, false
		}

		return querymodel.RelationshipMetadata{
			Id:                  "misc_permission_grants_misc_permission_id_misc_permissions_id",
			Type:                "1:N",
			ColumnName:          "id",
			ExpansionColumnName: "misc_permission_grants_misc_permissions_misc_permission_id",
			To:                  toResource,
			FromColumn: querymodel.ColumnMetadata{
				Name: "id",
				Type: querymodel.DbTypeString,
			},
			ToColumn: querymodel.ColumnMetadata{
				Name: "misc_permission_id",
				Type: querymodel.DbTypeString,
			},
		}, true
	}
	return querymodel.RelationshipMetadata{}, false
}

func (v *MiscPermissionsPermissionAwareView) GetRelatedResource(
	key string,
	resourceType entities.ResourceType,
	doesInheritAgency bool,
) (querymodel.Resource, bool) {
	if r, exists := v.resourceStore[key]; exists {
		return r, true
	}

	switch resourceType {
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

	}
	return nil, false
}
