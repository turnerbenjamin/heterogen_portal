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

type MiscPermissionGrantsModels []*MiscPermissionGrantsModel

// MiscPermissionGrantsModel represents a row from the hg_system.misc_permission_grants table.
type MiscPermissionGrantsModel struct {
	// system
	GrantedAt        *time.Time             `json:"granted_at"`
	GrantedById      mssql.UniqueIdentifier `json:"granted_by_id"`
	MiscPermissionId mssql.UniqueIdentifier `json:"misc_permission_id"`
	SecurityRoleId   mssql.UniqueIdentifier `json:"security_role_id"`

	// expansion
	GrantedBy      *UsersModel           `json:"granted_by"`
	MiscPermission *MiscPermissionsModel `json:"misc_permission"`
	SecurityRole   *SecurityRolesModel   `json:"security_role"`

	// projection
	projection MiscPermissionGrantsProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *MiscPermissionGrantsModel) GetValue(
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
func (m *MiscPermissionGrantsModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "misc_permission_grants_granted_by_id_users_id":
		v := m.GrantedBy
		return v, v == nil, nil
	case "misc_permission_grants_misc_permission_id_misc_permissions_id":
		v := m.MiscPermission
		return v, v == nil, nil
	case "misc_permission_grants_security_role_id_security_roles_id":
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
func (m *MiscPermissionGrantsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *MiscPermissionGrantsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *MiscPermissionGrantsProjection
	switch p := projection.(type) {
	case *MiscPermissionGrantsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setMiscPermissionGrantsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms MiscPermissionGrantsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *MiscPermissionGrantsProjection
	switch p := projection.(type) {
	case *MiscPermissionGrantsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setMiscPermissionGrantsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setMiscPermissionGrantsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *MiscPermissionGrantsModel) setMiscPermissionGrantsProjection(
	projection MiscPermissionGrantsProjection,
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

	if node, exists := childNodes["misc_permission"]; exists {
		if m.MiscPermission != nil {
			if err := m.MiscPermission.SetProjection(node); err != nil {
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

// MarshalJSON marshals MiscPermissionGrantsModel to a json string based on the projection
func (m *MiscPermissionGrantsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(miscPermissionGrantsProjectionGrantedAt) {
		err := marshalProperty(&buf, isFirst, "granted_at", m.GrantedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionFkMiscPermGrant300686b9) {
		err := marshalProperty(&buf, isFirst, "granted_by", m.GrantedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionGrantedById) {
		err := marshalProperty(&buf, isFirst, "granted_by_id", m.GrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionFkMiscPermMisc2e1e3e47) {
		err := marshalProperty(&buf, isFirst, "misc_permission", m.MiscPermission)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionMiscPermissionId) {
		err := marshalProperty(&buf, isFirst, "misc_permission_id", m.MiscPermissionId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionFkMiscPermSecur2d2a1a0e) {
		err := marshalProperty(&buf, isFirst, "security_role", m.SecurityRole)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionGrantsProjectionSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "security_role_id", m.SecurityRoleId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *MiscPermissionGrantsModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "granted_at":
		return v.DateTime(*m.GrantedAt), nil
	case "granted_by_id":
		return v.String(m.GrantedById.String()), nil
	case "misc_permission_id":
		return v.String(m.MiscPermissionId.String()), nil
	case "security_role_id":
		return v.String(m.SecurityRoleId.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitMiscPermissionGrantsProjection() querymodel.Projection {
	return new(MiscPermissionGrantsProjection)
}

// MiscPermissionGrantsSliceFromJson unmarshals a json array of misc_permission_grants and returns it as a slice
func MiscPermissionGrantsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*MiscPermissionGrantsModel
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

// TypedSliceFromJSON unmarshals a json array of misc_permission_grants and returns it as a slice
func TypedMiscPermissionGrantsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*MiscPermissionGrantsModel, error) {
	if len(jsonData) == 0 {
		return []*MiscPermissionGrantsModel{}, nil
	}

	var results []*MiscPermissionGrantsModel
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

// MiscPermissionGrantsProjection represents column projection for the misc_permission_grants table.
type MiscPermissionGrantsProjection uint64

const (
	miscPermissionGrantsProjectionGrantedAt MiscPermissionGrantsProjection = 1 << iota
	miscPermissionGrantsProjectionFkMiscPermGrant300686b9
	miscPermissionGrantsProjectionGrantedById
	miscPermissionGrantsProjectionFkMiscPermMisc2e1e3e47
	miscPermissionGrantsProjectionMiscPermissionId
	miscPermissionGrantsProjectionFkMiscPermSecur2d2a1a0e
	miscPermissionGrantsProjectionSecurityRoleId
)

// Add includes a given column within the projection
func (p *MiscPermissionGrantsProjection) Add(columnName string) error {
	switch columnName {
	case "granted_at":
		*p |= miscPermissionGrantsProjectionGrantedAt
	case "granted_by":
		*p |= miscPermissionGrantsProjectionFkMiscPermGrant300686b9
	case "granted_by_id":
		*p |= miscPermissionGrantsProjectionGrantedById
	case "misc_permission":
		*p |= miscPermissionGrantsProjectionFkMiscPermMisc2e1e3e47
	case "misc_permission_id":
		*p |= miscPermissionGrantsProjectionMiscPermissionId
	case "security_role":
		*p |= miscPermissionGrantsProjectionFkMiscPermSecur2d2a1a0e
	case "security_role_id":
		*p |= miscPermissionGrantsProjectionSecurityRoleId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p MiscPermissionGrantsProjection) Has(projection MiscPermissionGrantsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p MiscPermissionGrantsProjection) IsEmpty() bool {
	return p == 0
}
