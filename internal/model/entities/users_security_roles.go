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

type UsersSecurityRolesModels []*UsersSecurityRolesModel

// UsersSecurityRolesModel represents a row from the hg_system.users_security_roles table.
type UsersSecurityRolesModel struct {
	// system
	GrantedAt      *time.Time             `json:"granted_at"`
	GrantedById    mssql.UniqueIdentifier `json:"granted_by_id"`
	SecurityRoleId mssql.UniqueIdentifier `json:"security_role_id"`
	UserId         mssql.UniqueIdentifier `json:"user_id"`

	// expansion
	GrantedBy    *UsersModel         `json:"granted_by"`
	SecurityRole *SecurityRolesModel `json:"security_role"`
	User         *UsersModel         `json:"user"`

	// projection
	projection UsersSecurityRolesProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *UsersSecurityRolesModel) GetValue(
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
func (m *UsersSecurityRolesModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "users_security_roles_granted_by_id_users_id":
		v := m.GrantedBy
		return v, v == nil, nil
	case "users_security_roles_security_role_id_security_roles_id":
		v := m.SecurityRole
		return v, v == nil, nil
	case "users_security_roles_user_id_users_id":
		v := m.User
		return v, v == nil, nil
	default:
		return nil, true, fmt.Errorf(
			"unable to get related entity: unsupported relationship '%s'",
			relationship.Id,
		)
	}
}

// Project adds a column to the model's projection set
func (m *UsersSecurityRolesModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *UsersSecurityRolesModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *UsersSecurityRolesProjection
	switch p := projection.(type) {
	case *UsersSecurityRolesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setUsersSecurityRolesProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms UsersSecurityRolesModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *UsersSecurityRolesProjection
	switch p := projection.(type) {
	case *UsersSecurityRolesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setUsersSecurityRolesProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setUsersSecurityRolesProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *UsersSecurityRolesModel) setUsersSecurityRolesProjection(
	projection UsersSecurityRolesProjection,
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

	if node, exists := childNodes["security_role"]; exists {
		if m.SecurityRole != nil {
			if err := m.SecurityRole.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["user"]; exists {
		if m.User != nil {
			if err := m.User.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals UsersSecurityRolesModel to a json string based on the projection
func (m *UsersSecurityRolesModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(usersSecurityRolesProjectionGrantedAt) {
		err := marshalProperty(&buf, isFirst, "granted_at", m.GrantedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionFkUsersSecGrant09e0ddd1) {
		err := marshalProperty(&buf, isFirst, "granted_by", m.GrantedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionGrantedById) {
		err := marshalProperty(&buf, isFirst, "granted_by_id", m.GrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionFkUsersSecurityRolesSecurityRole) {
		err := marshalProperty(&buf, isFirst, "security_role", m.SecurityRole)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionSecurityRoleId) {
		err := marshalProperty(&buf, isFirst, "security_role_id", m.SecurityRoleId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionFkUsersSecurityRolesUser) {
		err := marshalProperty(&buf, isFirst, "user", m.User)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersSecurityRolesProjectionUserId) {
		err := marshalProperty(&buf, isFirst, "user_id", m.UserId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *UsersSecurityRolesModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "granted_at":
		return v.DateTime(*m.GrantedAt), nil
	case "granted_by_id":
		return v.String(m.GrantedById.String()), nil
	case "security_role_id":
		return v.String(m.SecurityRoleId.String()), nil
	case "user_id":
		return v.String(m.UserId.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitUsersSecurityRolesProjection() querymodel.Projection {
	return new(UsersSecurityRolesProjection)
}

// UsersSecurityRolesSliceFromJson unmarshals a json array of users_security_roles and returns it as a slice
func UsersSecurityRolesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*UsersSecurityRolesModel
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

// TypedSliceFromJSON unmarshals a json array of users_security_roles and returns it as a slice
func TypedUsersSecurityRolesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*UsersSecurityRolesModel, error) {
	if len(jsonData) == 0 {
		return []*UsersSecurityRolesModel{}, nil
	}

	var results []*UsersSecurityRolesModel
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

// UsersSecurityRolesProjection represents column projection for the users_security_roles table.
type UsersSecurityRolesProjection uint64

const (
	usersSecurityRolesProjectionGrantedAt UsersSecurityRolesProjection = 1 << iota
	usersSecurityRolesProjectionFkUsersSecGrant09e0ddd1
	usersSecurityRolesProjectionGrantedById
	usersSecurityRolesProjectionFkUsersSecurityRolesSecurityRole
	usersSecurityRolesProjectionSecurityRoleId
	usersSecurityRolesProjectionFkUsersSecurityRolesUser
	usersSecurityRolesProjectionUserId
)

// Add includes a given column within the projection
func (p *UsersSecurityRolesProjection) Add(columnName string) error {
	switch columnName {
	case "granted_at":
		*p |= usersSecurityRolesProjectionGrantedAt
	case "granted_by":
		*p |= usersSecurityRolesProjectionFkUsersSecGrant09e0ddd1
	case "granted_by_id":
		*p |= usersSecurityRolesProjectionGrantedById
	case "security_role":
		*p |= usersSecurityRolesProjectionFkUsersSecurityRolesSecurityRole
	case "security_role_id":
		*p |= usersSecurityRolesProjectionSecurityRoleId
	case "user":
		*p |= usersSecurityRolesProjectionFkUsersSecurityRolesUser
	case "user_id":
		*p |= usersSecurityRolesProjectionUserId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p UsersSecurityRolesProjection) Has(projection UsersSecurityRolesProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p UsersSecurityRolesProjection) IsEmpty() bool {
	return p == 0
}
