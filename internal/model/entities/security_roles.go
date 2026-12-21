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

type SecurityRolesModels []*SecurityRolesModel

// SecurityRolesModel represents a row from the hg_system.security_roles table.
type SecurityRolesModel struct {
	// public
	CreatedAt    *time.Time             `json:"created_at"`
	CreatedById  mssql.UniqueIdentifier `json:"created_by_id"`
	DisplayName  string                 `json:"display_name"`
	Id           mssql.UniqueIdentifier `json:"id"`
	ModifiedAt   *time.Time             `json:"modified_at"`
	ModifiedById mssql.UniqueIdentifier `json:"modified_by_id"`

	// system
	IsSystem bool `json:"is_system"`

	// expansion
	CreatedBy                                           *UsersModel                     `json:"created_by"`
	MiscPermissionGrantsSecurityRolesSecurityRoleId     *MiscPermissionGrantsModels     `json:"misc_permission_grants_security_roles_security_role_id"`
	ModifiedBy                                          *UsersModel                     `json:"modified_by"`
	ResourcePermissionGrantsSecurityRolesSecurityRoleId *ResourcePermissionGrantsModels `json:"resource_permission_grants_security_roles_security_role_id"`
	UsersSecurityRolesSecurityRolesSecurityRoleId       *UsersSecurityRolesModels       `json:"users_security_roles_security_roles_security_role_id"`

	// projection
	projection SecurityRolesProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *SecurityRolesModel) GetValue(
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
func (m *SecurityRolesModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "security_roles_created_by_id_users_id":
		v := m.CreatedBy
		return v, v == nil, nil
	case "security_roles_modified_by_id_users_id":
		v := m.ModifiedBy
		return v, v == nil, nil
	default:
		return nil, true, fmt.Errorf(
			"unable to get related entity: unsupported relationship '%s'",
			relationship.Id,
		)
	}
}

// Project adds a column to the model's projection set
func (m *SecurityRolesModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *SecurityRolesModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *SecurityRolesProjection
	switch p := projection.(type) {
	case *SecurityRolesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setSecurityRolesProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms SecurityRolesModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *SecurityRolesProjection
	switch p := projection.(type) {
	case *SecurityRolesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setSecurityRolesProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setSecurityRolesProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *SecurityRolesModel) setSecurityRolesProjection(
	projection SecurityRolesProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["created_by"]; exists {
		if m.CreatedBy != nil {
			if err := m.CreatedBy.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["misc_permission_grants_security_roles_security_role_id"]; exists {
		if m.MiscPermissionGrantsSecurityRolesSecurityRoleId != nil {
			if err := m.MiscPermissionGrantsSecurityRolesSecurityRoleId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["modified_by"]; exists {
		if m.ModifiedBy != nil {
			if err := m.ModifiedBy.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource_permission_grants_security_roles_security_role_id"]; exists {
		if m.ResourcePermissionGrantsSecurityRolesSecurityRoleId != nil {
			if err := m.ResourcePermissionGrantsSecurityRolesSecurityRoleId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["users_security_roles_security_roles_security_role_id"]; exists {
		if m.UsersSecurityRolesSecurityRolesSecurityRoleId != nil {
			if err := m.UsersSecurityRolesSecurityRolesSecurityRoleId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals SecurityRolesModel to a json string based on the projection
func (m *SecurityRolesModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(securityRolesProjectionCreatedAt) {
		err := marshalProperty(&buf, isFirst, "created_at", m.CreatedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionCreatedBy) {
		err := marshalProperty(&buf, isFirst, "created_by", m.CreatedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by_id", m.CreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionIsSystem) {
		err := marshalProperty(&buf, isFirst, "is_system", m.IsSystem)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionMiscPermissionGrantsSecurityRolesSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "misc_permission_grants_security_roles_security_role_id", m.MiscPermissionGrantsSecurityRolesSecurityRoleId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionModifiedAt) {
		err := marshalProperty(&buf, isFirst, "modified_at", m.ModifiedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionModifiedBy) {
		err := marshalProperty(&buf, isFirst, "modified_by", m.ModifiedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by_id", m.ModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionResourcePermissionGrantsSecurityRolesSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "resource_permission_grants_security_roles_security_role_id", m.ResourcePermissionGrantsSecurityRolesSecurityRoleId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(securityRolesProjectionUsersSecurityRolesSecurityRolesSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "users_security_roles_security_roles_security_role_id", m.UsersSecurityRolesSecurityRolesSecurityRoleId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *SecurityRolesModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "created_at":
		return v.DateTime(*m.CreatedAt), nil
	case "created_by_id":
		return v.String(m.CreatedById.String()), nil
	case "display_name":
		return v.String(m.DisplayName), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "is_system":
		return v.Bool(m.IsSystem), nil
	case "modified_at":
		return v.DateTime(*m.ModifiedAt), nil
	case "modified_by_id":
		return v.String(m.ModifiedById.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitSecurityRolesProjection() querymodel.Projection {
	return new(SecurityRolesProjection)
}

// SecurityRolesSliceFromJson unmarshals a json array of security_roles and returns it as a slice
func SecurityRolesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*SecurityRolesModel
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

// TypedSliceFromJSON unmarshals a json array of security_roles and returns it as a slice
func TypedSecurityRolesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*SecurityRolesModel, error) {
	if len(jsonData) == 0 {
		return []*SecurityRolesModel{}, nil
	}

	var results []*SecurityRolesModel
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

// SecurityRolesProjection represents column projection for the security_roles table.
type SecurityRolesProjection uint64

const (
	securityRolesProjectionCreatedAt SecurityRolesProjection = 1 << iota
	securityRolesProjectionCreatedBy
	securityRolesProjectionCreatedById
	securityRolesProjectionDisplayName
	securityRolesProjectionId
	securityRolesProjectionIsSystem
	securityRolesProjectionMiscPermissionGrantsSecurityRolesSecurityRoleId
	securityRolesProjectionModifiedAt
	securityRolesProjectionModifiedBy
	securityRolesProjectionModifiedById
	securityRolesProjectionResourcePermissionGrantsSecurityRolesSecurityRoleId
	securityRolesProjectionUsersSecurityRolesSecurityRolesSecurityRoleId
)

// Add includes a given column within the projection
func (p *SecurityRolesProjection) Add(columnName string) error {
	switch columnName {
	case "created_at":
		*p |= securityRolesProjectionCreatedAt
	case "created_by":
		*p |= securityRolesProjectionCreatedBy
	case "created_by_id":
		*p |= securityRolesProjectionCreatedById
	case "display_name":
		*p |= securityRolesProjectionDisplayName
	case "id":
		*p |= securityRolesProjectionId
	case "is_system":
		*p |= securityRolesProjectionIsSystem
	case "misc_permission_grants_security_roles_security_role_id":
		*p |= securityRolesProjectionMiscPermissionGrantsSecurityRolesSecurityRoleId
	case "modified_at":
		*p |= securityRolesProjectionModifiedAt
	case "modified_by":
		*p |= securityRolesProjectionModifiedBy
	case "modified_by_id":
		*p |= securityRolesProjectionModifiedById
	case "resource_permission_grants_security_roles_security_role_id":
		*p |= securityRolesProjectionResourcePermissionGrantsSecurityRolesSecurityRoleId
	case "users_security_roles_security_roles_security_role_id":
		*p |= securityRolesProjectionUsersSecurityRolesSecurityRolesSecurityRoleId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p SecurityRolesProjection) Has(projection SecurityRolesProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p SecurityRolesProjection) IsEmpty() bool {
	return p == 0
}
