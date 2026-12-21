// GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionGrantsModels []*ResourcePermissionGrantsModel

// ResourcePermissionGrantsModel represents a row from the hg_system.resource_permission_grants table.
type ResourcePermissionGrantsModel struct {
	// system
	GrantedAt            *time.Time             `json:"granted_at"`
	GrantedById          mssql.UniqueIdentifier `json:"granted_by_id"`
	ResourcePermissionId mssql.UniqueIdentifier `json:"resource_permission_id"`
	SecurityRoleId       mssql.UniqueIdentifier `json:"security_role_id"`

	// expansion
	GrantedBy          *UsersModel               `json:"granted_by"`
	ResourcePermission *ResourcePermissionsModel `json:"resource_permission"`
	SecurityRole       *SecurityRolesModel       `json:"security_role"`

	// projection
	projection ResourcePermissionGrantsProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *ResourcePermissionGrantsModel) GetValue(
	v querymodel.ValueBuilder,
	path []*querymodel.TraversalStep,
	columnName string,
) (querymodel.Value, error) {
	if len(path) > 0 {
		nextStep := path[0]
		nextEntity, nextEntityIsNil, err := m.getRelatedEntity(nextStep.Relationship)
		if err != nil {
			return nil, err
		}
		if nextEntityIsNil {
			return v.Null(), nil
		}
		return nextEntity.GetValue(v, path[1:], columnName)
	}
	val, err := m.getValue(columnName, v)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return v.Null(), nil
	}
	return val, nil
}

// getRelatedEntity returns the value from N:1/1:1 relationships as a TableModel
// It will return an error for invalid relationships and relationship types
func (m *ResourcePermissionGrantsModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "resource_permission_grants_granted_by_id_users_id":
		v := m.GrantedBy
		return v, v == nil, nil
	case "resource_permission_grants_resource_permission_id_resource_permissions_id":
		v := m.ResourcePermission
		return v, v == nil, nil
	case "resource_permission_grants_security_role_id_security_roles_id":
		v := m.SecurityRole
		return v, v == nil, nil
	default:
		return nil, true, fmt.Errorf(
			"unable to get related entity: unsupported relationship '%s'",
			relationship.Id,
		)
	}
}

// Project adds a column to the model's projection set
func (m *ResourcePermissionGrantsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcePermissionGrantsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcePermissionGrantsProjection
	switch p := projection.(type) {
	case *ResourcePermissionGrantsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setResourcePermissionGrantsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms ResourcePermissionGrantsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcePermissionGrantsProjection
	switch p := projection.(type) {
	case *ResourcePermissionGrantsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setResourcePermissionGrantsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setResourcePermissionGrantsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcePermissionGrantsModel) setResourcePermissionGrantsProjection(
	projection ResourcePermissionGrantsProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["granted_by"]; exists {
		if m.GrantedBy != nil {
			if err := m.GrantedBy.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource_permission"]; exists {
		if m.ResourcePermission != nil {
			if err := m.ResourcePermission.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["security_role"]; exists {
		if m.SecurityRole != nil {
			if err := m.SecurityRole.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals ResourcePermissionGrantsModel to a json string based on the projection
func (m *ResourcePermissionGrantsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(resourcePermissionGrantsProjectionGrantedAt) {
		err := marshalProperty(&buf, isFirst, "granted_at", m.GrantedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionFkResourceGrant1bff8e0c) {
		err := marshalProperty(&buf, isFirst, "granted_by", m.GrantedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionGrantedById) {
		err := marshalProperty(&buf, isFirst, "granted_by_id", m.GrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionFkResourcePermissionGrantsResourcePermission) {
		err := marshalProperty(&buf, isFirst, "resource_permission", m.ResourcePermission)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionResourcePermissionId) {
		err := marshalProperty(&buf, isFirst, "resource_permission_id", m.ResourcePermissionId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionFkResourcePermissionGrantsSecurityRole) {
		err := marshalProperty(&buf, isFirst, "security_role", m.SecurityRole)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionGrantsProjectionSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "security_role_id", m.SecurityRoleId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *ResourcePermissionGrantsModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "granted_at":
		return v.DateTime(*m.GrantedAt), nil
	case "granted_by_id":
		return v.String(m.GrantedById.String()), nil
	case "resource_permission_id":
		return v.String(m.ResourcePermissionId.String()), nil
	case "security_role_id":
		return v.String(m.SecurityRoleId.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitResourcePermissionGrantsProjection() querymodel.Projection {
	return new(ResourcePermissionGrantsProjection)
}

// ResourcePermissionGrantsSliceFromJson unmarshals a json array of resource_permission_grants and returns it as a slice
func ResourcePermissionGrantsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*ResourcePermissionGrantsModel
	if err := json.Unmarshal(jsonData, &concreteSlice); err != nil {
		return nil, err
	}
	result := make([]querymodel.TableModel, len(concreteSlice))

	for i := range concreteSlice {
		if err := concreteSlice[i].SetProjection(projectionNode); err != nil {
			return nil, err
		}
		result[i] = concreteSlice[i]
	}
	return result, nil
}

// TypedSliceFromJSON unmarshals a json array of resource_permission_grants and returns it as a slice
func TypedResourcePermissionGrantsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*ResourcePermissionGrantsModel, error) {
	if len(jsonData) == 0 {
		return []*ResourcePermissionGrantsModel{}, nil
	}

	var results []*ResourcePermissionGrantsModel
	if err := json.Unmarshal(jsonData, &results); err != nil {
		return nil, err
	}
	for _, result := range results {
		if err := result.SetProjection(projectionNode); err != nil {
			return nil, err
		}
	}
	return results, nil
}

// ResourcePermissionGrantsProjection represents column projection for the resource_permission_grants table.
type ResourcePermissionGrantsProjection uint64

const (
	resourcePermissionGrantsProjectionGrantedAt ResourcePermissionGrantsProjection = 1 << iota
	resourcePermissionGrantsProjectionFkResourceGrant1bff8e0c
	resourcePermissionGrantsProjectionGrantedById
	resourcePermissionGrantsProjectionFkResourcePermissionGrantsResourcePermission
	resourcePermissionGrantsProjectionResourcePermissionId
	resourcePermissionGrantsProjectionFkResourcePermissionGrantsSecurityRole
	resourcePermissionGrantsProjectionSecurityRoleId
)

// Add includes a given column within the projection
func (p *ResourcePermissionGrantsProjection) Add(columnName string) error {
	switch columnName {
	case "granted_at":
		*p |= resourcePermissionGrantsProjectionGrantedAt
	case "granted_by":
		*p |= resourcePermissionGrantsProjectionFkResourceGrant1bff8e0c
	case "granted_by_id":
		*p |= resourcePermissionGrantsProjectionGrantedById
	case "resource_permission":
		*p |= resourcePermissionGrantsProjectionFkResourcePermissionGrantsResourcePermission
	case "resource_permission_id":
		*p |= resourcePermissionGrantsProjectionResourcePermissionId
	case "security_role":
		*p |= resourcePermissionGrantsProjectionFkResourcePermissionGrantsSecurityRole
	case "security_role_id":
		*p |= resourcePermissionGrantsProjectionSecurityRoleId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p ResourcePermissionGrantsProjection) Has(projection ResourcePermissionGrantsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p ResourcePermissionGrantsProjection) IsEmpty() bool {
	return p == 0
}
