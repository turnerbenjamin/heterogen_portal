// GENERATED CODE
// see cmd/modelbuilder/
package resources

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
	BusinessesUsersCreatedById  *BusinessesModel `json:"businesses_users_created_by_id"`
	BusinessesUsersModifiedById *BusinessesModel `json:"businesses_users_modified_by_id"`
	CreatedBy                   *UsersModel      `json:"created_by"`
	FarmFieldsUsersCreatedById  *FarmFieldsModel `json:"farm_fields_users_created_by_id"`
	FarmFieldsUsersModifiedById *FarmFieldsModel `json:"farm_fields_users_modified_by_id"`
	ModifiedBy                  *UsersModel      `json:"modified_by"`

	// projection
	projection UsersProjection `json:"-"`
}

type usersResource struct {
	metadata querymodel.TableMetadata
}

func getUsersResource(accessLevel TableAccess) (*usersResource, error) {
	o := usersResource{}
	src := ""
	switch accessLevel {
	case TableAccessPublic:
		src = "hg_api.users"
	case TableAccessProtected:
		src = "hg_api.users_protected"
	default:
		return nil, fmt.Errorf("unable to get resource: invalid access level")
	}
	o.metadata = querymodel.TableMetadata{
		Name:   "users",
		Source: src,
		PrimaryKeyColumn: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	}
	return &o, nil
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
	if node, exists := childNodes["businesses_users_created_by_id"]; exists {
		if m.BusinessesUsersCreatedById != nil {
			if err := m.BusinessesUsersCreatedById.SetProjection(node); err != nil {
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

	if node, exists := childNodes["created_by"]; exists {
		if m.CreatedBy != nil {
			if err := m.CreatedBy.SetProjection(node); err != nil {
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
	if m.projection.Has(usersProjectionFkBusinessCreatedById) {
		err := marshalProperty(&buf, isFirst, "businesses_users_created_by_id", m.BusinessesUsersCreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFkBusinessModifiedById) {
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

	if m.projection.Has(usersProjectionFkUsersCreatedById) {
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

	if m.projection.Has(usersProjectionFkFieldCreatedById) {
		err := marshalProperty(&buf, isFirst, "farm_fields_users_created_by_id", m.FarmFieldsUsersCreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFkFieldModifiedById) {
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

	if m.projection.Has(usersProjectionModifiedAt) {
		err := marshalProperty(&buf, isFirst, "modified_at", m.ModifiedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(usersProjectionFkUsersModifiedById) {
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
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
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

// Project adds a column to the model's projection set
func (m *UsersModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

var usersColumns = []columnDefinition{
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "created_at",
			Type: querymodel.DbTypeDate,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "display_name",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessProtected,
		metadata: querymodel.ColumnMetadata{
			Name: "email_address",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessProtected,
		metadata: querymodel.ColumnMetadata{
			Name: "family_name",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessProtected,
		metadata: querymodel.ColumnMetadata{
			Name: "given_name",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "modified_at",
			Type: querymodel.DbTypeDate,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessProtected,
		metadata: querymodel.ColumnMetadata{
			Name: "oid",
			Type: querymodel.DbTypeString,
		},
	},
}

func buildUsersRelationships(resources *entityViews, _ TableAccess) (map[string]querymodel.RelationshipMetadata, error) {
	o := map[string]querymodel.RelationshipMetadata{}

	to0, err := resources.getBusinessesView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["businesses_users_created_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "businesses_created_by_id_users_id",
		Type:                "1:N",
		ColumnName:          "businesses_users_created_by_id",
		ExpansionColumnName: "businesses_users_created_by_id",
		To:                  to0,
		FromColumn: querymodel.ColumnMetadata{
			Name: "businesses_users_created_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
	}

	to1, err := resources.getBusinessesView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["businesses_users_modified_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "businesses_modified_by_id_users_id",
		Type:                "1:N",
		ColumnName:          "businesses_users_modified_by_id",
		ExpansionColumnName: "businesses_users_modified_by_id",
		To:                  to1,
		FromColumn: querymodel.ColumnMetadata{
			Name: "businesses_users_modified_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
	}

	to2, err := resources.getUsersView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["created_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "users_created_by_id_users_id",
		Type:                "N:1",
		ColumnName:          "created_by_id",
		ExpansionColumnName: "created_by",
		To:                  to2,
		FromColumn: querymodel.ColumnMetadata{
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	}

	to3, err := resources.getFarmFieldsView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["farm_fields_users_created_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "farm_fields_created_by_id_users_id",
		Type:                "1:N",
		ColumnName:          "farm_fields_users_created_by_id",
		ExpansionColumnName: "farm_fields_users_created_by_id",
		To:                  to3,
		FromColumn: querymodel.ColumnMetadata{
			Name: "farm_fields_users_created_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
	}

	to4, err := resources.getFarmFieldsView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["farm_fields_users_modified_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "farm_fields_modified_by_id_users_id",
		Type:                "1:N",
		ColumnName:          "farm_fields_users_modified_by_id",
		ExpansionColumnName: "farm_fields_users_modified_by_id",
		To:                  to4,
		FromColumn: querymodel.ColumnMetadata{
			Name: "farm_fields_users_modified_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
	}

	to5, err := resources.getUsersView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["modified_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "users_modified_by_id_users_id",
		Type:                "N:1",
		ColumnName:          "modified_by_id",
		ExpansionColumnName: "modified_by",
		To:                  to5,
		FromColumn: querymodel.ColumnMetadata{
			Name: "modified_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	}
	return o, nil
}

func (r usersResource) GetMetadata() querymodel.TableMetadata {
	return r.metadata
}

func (r usersResource) InitProjection() querymodel.Projection {
	return new(UsersProjection)
}

// SliceFromJSON unmarshals a json array of users and returns it as a slice
func (m usersResource) SliceFromJSON(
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
func (m usersResource) TypedSliceFromJSON(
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
	usersProjectionFkBusinessCreatedById UsersProjection = 1 << iota
	usersProjectionFkBusinessModifiedById
	usersProjectionCreatedAt
	usersProjectionFkUsersCreatedById
	usersProjectionCreatedById
	usersProjectionDisplayName
	usersProjectionEmailAddress
	usersProjectionFamilyName
	usersProjectionFkFieldCreatedById
	usersProjectionFkFieldModifiedById
	usersProjectionGivenName
	usersProjectionId
	usersProjectionModifiedAt
	usersProjectionFkUsersModifiedById
	usersProjectionModifiedById
	usersProjectionOid
)

// Add includes a given column within the projection
func (p *UsersProjection) Add(columnName string) error {
	switch columnName {
	case "businesses_users_created_by_id":
		*p |= usersProjectionFkBusinessCreatedById
	case "businesses_users_modified_by_id":
		*p |= usersProjectionFkBusinessModifiedById
	case "created_at":
		*p |= usersProjectionCreatedAt
	case "created_by":
		*p |= usersProjectionFkUsersCreatedById
	case "created_by_id":
		*p |= usersProjectionCreatedById
	case "display_name":
		*p |= usersProjectionDisplayName
	case "email_address":
		*p |= usersProjectionEmailAddress
	case "family_name":
		*p |= usersProjectionFamilyName
	case "farm_fields_users_created_by_id":
		*p |= usersProjectionFkFieldCreatedById
	case "farm_fields_users_modified_by_id":
		*p |= usersProjectionFkFieldModifiedById
	case "given_name":
		*p |= usersProjectionGivenName
	case "id":
		*p |= usersProjectionId
	case "modified_at":
		*p |= usersProjectionModifiedAt
	case "modified_by":
		*p |= usersProjectionFkUsersModifiedById
	case "modified_by_id":
		*p |= usersProjectionModifiedById
	case "oid":
		*p |= usersProjectionOid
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
