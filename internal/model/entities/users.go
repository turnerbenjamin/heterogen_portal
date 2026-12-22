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

type UsersModels []*UsersModel

// UsersModel represents a row from the hg.users table.
type UsersModel struct {
	// public
	CreatedAt    *time.Time             `json:"created_at"`
	CreatedById  mssql.UniqueIdentifier `json:"created_by_id"`
	DisplayName  string                 `json:"display_name"`
	Id           mssql.UniqueIdentifier `json:"id"`
	ModifiedAt   *time.Time             `json:"modified_at"`
	ModifiedById mssql.UniqueIdentifier `json:"modified_by_id"`

	// protected
	EmailAddress string                 `json:"email_address"`
	FamilyName   string                 `json:"family_name"`
	GivenName    string                 `json:"given_name"`
	Oid          mssql.UniqueIdentifier `json:"oid"`

	// expansion
	AgencyUsersUserId                        *AgencyModels                   `json:"agency_users_user_id"`
	BusinessesUsersCreatedById               *BusinessesModels               `json:"businesses_users_created_by_id"`
	BusinessesUsersModifiedById              *BusinessesModels               `json:"businesses_users_modified_by_id"`
	CreatedBy                                *UsersModel                     `json:"created_by"`
	FarmFieldsUsersCreatedById               *FarmFieldsModels               `json:"farm_fields_users_created_by_id"`
	FarmFieldsUsersModifiedById              *FarmFieldsModels               `json:"farm_fields_users_modified_by_id"`
	MiscPermissionGrantsUsersGrantedById     *MiscPermissionGrantsModels     `json:"misc_permission_grants_users_granted_by_id"`
	ModifiedBy                               *UsersModel                     `json:"modified_by"`
	ResourcePermissionGrantsUsersGrantedById *ResourcePermissionGrantsModels `json:"resource_permission_grants_users_granted_by_id"`
	SecurityRolesUsersCreatedById            *SecurityRolesModels            `json:"security_roles_users_created_by_id"`
	SecurityRolesUsersModifiedById           *SecurityRolesModels            `json:"security_roles_users_modified_by_id"`
	UsersSecurityRolesUsersGrantedById       *UsersSecurityRolesModels       `json:"users_security_roles_users_granted_by_id"`
	UsersSecurityRolesUsersUserId            *UsersSecurityRolesModels       `json:"users_security_roles_users_user_id"`

	// projection
	projection UsersProjection `json:"-"`
}

var ResourcePermissionUsersCreateGlobal = ResourcePermission{
	DisplayName: "Users Create: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbCreate,
}

var ResourcePermissionUsersDeleteGlobal = ResourcePermission{
	DisplayName: "Users Delete: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionUsersDeleteRecord = ResourcePermission{
	DisplayName: "Users Delete: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionUsersReadGlobal = ResourcePermission{
	DisplayName: "Users Read: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionUsersReadRecord = ResourcePermission{
	DisplayName: "Users Read: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionUsersUpdateGlobal = ResourcePermission{
	DisplayName: "Users Update: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbUpdate,
}

var ResourcePermissionUsersUpdateRecord = ResourcePermission{
	DisplayName: "Users Update: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbUpdate,
}

// GetValue returns the value from a given path
func (m *UsersModel) GetValue(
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
func (m *UsersModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "users_created_by_id_users_id":
		v := m.CreatedBy
		return v, v == nil, nil
	case "users_modified_by_id_users_id":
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
func (m *UsersModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *UsersModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *UsersProjection
	switch p := projection.(type) {
	case *UsersProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setUsersProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms UsersModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *UsersProjection
	switch p := projection.(type) {
	case *UsersProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setUsersProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setUsersProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *UsersModel) setUsersProjection(
	projection UsersProjection,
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

	if node, exists := childNodes["agency_users_user_id"]; exists {
		if m.AgencyUsersUserId != nil {
			if err := m.AgencyUsersUserId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["farm_fields_users_created_by_id"]; exists {
		if m.FarmFieldsUsersCreatedById != nil {
			if err := m.FarmFieldsUsersCreatedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["farm_fields_users_modified_by_id"]; exists {
		if m.FarmFieldsUsersModifiedById != nil {
			if err := m.FarmFieldsUsersModifiedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["businesses_users_modified_by_id"]; exists {
		if m.BusinessesUsersModifiedById != nil {
			if err := m.BusinessesUsersModifiedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["businesses_users_created_by_id"]; exists {
		if m.BusinessesUsersCreatedById != nil {
			if err := m.BusinessesUsersCreatedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["misc_permission_grants_users_granted_by_id"]; exists {
		if m.MiscPermissionGrantsUsersGrantedById != nil {
			if err := m.MiscPermissionGrantsUsersGrantedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource_permission_grants_users_granted_by_id"]; exists {
		if m.ResourcePermissionGrantsUsersGrantedById != nil {
			if err := m.ResourcePermissionGrantsUsersGrantedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["security_roles_users_created_by_id"]; exists {
		if m.SecurityRolesUsersCreatedById != nil {
			if err := m.SecurityRolesUsersCreatedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["security_roles_users_modified_by_id"]; exists {
		if m.SecurityRolesUsersModifiedById != nil {
			if err := m.SecurityRolesUsersModifiedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["users_security_roles_users_granted_by_id"]; exists {
		if m.UsersSecurityRolesUsersGrantedById != nil {
			if err := m.UsersSecurityRolesUsersGrantedById.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["users_security_roles_users_user_id"]; exists {
		if m.UsersSecurityRolesUsersUserId != nil {
			if err := m.UsersSecurityRolesUsersUserId.SetProjection(node); err != nil {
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

	return nil
}

// MarshalJSON marshals UsersModel to a json string based on the projection
func (m *UsersModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(usersProjectionAgencyUsersUserId) {
		err := marshalProperty(&buf, isFirst, "agency_users_user_id", m.AgencyUsersUserId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionBusinessesUsersCreatedById) {
		err := marshalProperty(&buf, isFirst, "businesses_users_created_by_id", m.BusinessesUsersCreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionBusinessesUsersModifiedById) {
		err := marshalProperty(&buf, isFirst, "businesses_users_modified_by_id", m.BusinessesUsersModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionCreatedAt) {
		err := marshalProperty(&buf, isFirst, "created_at", m.CreatedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionCreatedBy) {
		err := marshalProperty(&buf, isFirst, "created_by", m.CreatedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by_id", m.CreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionEmailAddress) {
		err := marshalProperty(&buf, isFirst, "email_address", m.EmailAddress)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFamilyName) {
		err := marshalProperty(&buf, isFirst, "family_name", m.FamilyName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFarmFieldsUsersCreatedById) {
		err := marshalProperty(&buf, isFirst, "farm_fields_users_created_by_id", m.FarmFieldsUsersCreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFarmFieldsUsersModifiedById) {
		err := marshalProperty(&buf, isFirst, "farm_fields_users_modified_by_id", m.FarmFieldsUsersModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionGivenName) {
		err := marshalProperty(&buf, isFirst, "given_name", m.GivenName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionMiscPermissionGrantsUsersGrantedById) {
		err := marshalProperty(&buf, isFirst, "misc_permission_grants_users_granted_by_id", m.MiscPermissionGrantsUsersGrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionModifiedAt) {
		err := marshalProperty(&buf, isFirst, "modified_at", m.ModifiedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionModifiedBy) {
		err := marshalProperty(&buf, isFirst, "modified_by", m.ModifiedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by_id", m.ModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionOid) {
		err := marshalProperty(&buf, isFirst, "oid", m.Oid)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionResourcePermissionGrantsUsersGrantedById) {
		err := marshalProperty(&buf, isFirst, "resource_permission_grants_users_granted_by_id", m.ResourcePermissionGrantsUsersGrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionSecurityRolesUsersCreatedById) {
		err := marshalProperty(&buf, isFirst, "security_roles_users_created_by_id", m.SecurityRolesUsersCreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionSecurityRolesUsersModifiedById) {
		err := marshalProperty(&buf, isFirst, "security_roles_users_modified_by_id", m.SecurityRolesUsersModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionUsersSecurityRolesUsersGrantedById) {
		err := marshalProperty(&buf, isFirst, "users_security_roles_users_granted_by_id", m.UsersSecurityRolesUsersGrantedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionUsersSecurityRolesUsersUserId) {
		err := marshalProperty(&buf, isFirst, "users_security_roles_users_user_id", m.UsersSecurityRolesUsersUserId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *UsersModel) getValue(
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
	case "email_address":
		return v.String(m.EmailAddress), nil
	case "family_name":
		return v.String(m.FamilyName), nil
	case "given_name":
		return v.String(m.GivenName), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "modified_at":
		return v.DateTime(*m.ModifiedAt), nil
	case "modified_by_id":
		return v.String(m.ModifiedById.String()), nil
	case "oid":
		return v.String(m.Oid.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitUsersProjection() querymodel.Projection {
	return new(UsersProjection)
}

// UsersSliceFromJson unmarshals a json array of users and returns it as a slice
func UsersSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*UsersModel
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

// TypedSliceFromJSON unmarshals a json array of users and returns it as a slice
func TypedUsersSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*UsersModel, error) {
	if len(jsonData) == 0 {
		return []*UsersModel{}, nil
	}

	var results []*UsersModel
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

// UsersProjection represents column projection for the users table.
type UsersProjection uint64

const (
	usersProjectionAgencyUsersUserId UsersProjection = 1 << iota
	usersProjectionBusinessesUsersCreatedById
	usersProjectionBusinessesUsersModifiedById
	usersProjectionCreatedAt
	usersProjectionCreatedBy
	usersProjectionCreatedById
	usersProjectionDisplayName
	usersProjectionEmailAddress
	usersProjectionFamilyName
	usersProjectionFarmFieldsUsersCreatedById
	usersProjectionFarmFieldsUsersModifiedById
	usersProjectionGivenName
	usersProjectionId
	usersProjectionMiscPermissionGrantsUsersGrantedById
	usersProjectionModifiedAt
	usersProjectionModifiedBy
	usersProjectionModifiedById
	usersProjectionOid
	usersProjectionResourcePermissionGrantsUsersGrantedById
	usersProjectionSecurityRolesUsersCreatedById
	usersProjectionSecurityRolesUsersModifiedById
	usersProjectionUsersSecurityRolesUsersGrantedById
	usersProjectionUsersSecurityRolesUsersUserId
)

// Add includes a given column within the projection
func (p *UsersProjection) Add(columnName string) error {
	switch columnName {
	case "agency_users_user_id":
		*p |= usersProjectionAgencyUsersUserId
	case "businesses_users_created_by_id":
		*p |= usersProjectionBusinessesUsersCreatedById
	case "businesses_users_modified_by_id":
		*p |= usersProjectionBusinessesUsersModifiedById
	case "created_at":
		*p |= usersProjectionCreatedAt
	case "created_by":
		*p |= usersProjectionCreatedBy
	case "created_by_id":
		*p |= usersProjectionCreatedById
	case "display_name":
		*p |= usersProjectionDisplayName
	case "email_address":
		*p |= usersProjectionEmailAddress
	case "family_name":
		*p |= usersProjectionFamilyName
	case "farm_fields_users_created_by_id":
		*p |= usersProjectionFarmFieldsUsersCreatedById
	case "farm_fields_users_modified_by_id":
		*p |= usersProjectionFarmFieldsUsersModifiedById
	case "given_name":
		*p |= usersProjectionGivenName
	case "id":
		*p |= usersProjectionId
	case "misc_permission_grants_users_granted_by_id":
		*p |= usersProjectionMiscPermissionGrantsUsersGrantedById
	case "modified_at":
		*p |= usersProjectionModifiedAt
	case "modified_by":
		*p |= usersProjectionModifiedBy
	case "modified_by_id":
		*p |= usersProjectionModifiedById
	case "oid":
		*p |= usersProjectionOid
	case "resource_permission_grants_users_granted_by_id":
		*p |= usersProjectionResourcePermissionGrantsUsersGrantedById
	case "security_roles_users_created_by_id":
		*p |= usersProjectionSecurityRolesUsersCreatedById
	case "security_roles_users_modified_by_id":
		*p |= usersProjectionSecurityRolesUsersModifiedById
	case "users_security_roles_users_granted_by_id":
		*p |= usersProjectionUsersSecurityRolesUsersGrantedById
	case "users_security_roles_users_user_id":
		*p |= usersProjectionUsersSecurityRolesUsersUserId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p UsersProjection) Has(projection UsersProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p UsersProjection) IsEmpty() bool {
	return p == 0
}
