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

type FarmFieldsModels []*FarmFieldsModel

// FarmFieldsModel represents a row from the hg.farm_fields table.
type FarmFieldsModel struct {
	// public
	BusinessId   mssql.UniqueIdentifier `json:"business_id"`
	CreatedAt    *time.Time             `json:"created_at"`
	CreatedById  mssql.UniqueIdentifier `json:"created_by_id"`
	Id           mssql.UniqueIdentifier `json:"id"`
	Location     *querymodel.Point      `json:"location"`
	ModifiedAt   *time.Time             `json:"modified_at"`
	ModifiedById mssql.UniqueIdentifier `json:"modified_by_id"`
	Reference    string                 `json:"reference"`

	// expansion
	Business   *BusinessesModel `json:"business"`
	CreatedBy  *UsersModel      `json:"created_by"`
	ModifiedBy *UsersModel      `json:"modified_by"`

	// projection
	projection FarmFieldsProjection `json:"-"`
}

type farmFieldsResource struct {
	metadata querymodel.TableMetadata
}

func getFarmFieldsResource(accessLevel TableAccess) (*farmFieldsResource, error) {
	o := farmFieldsResource{}
	src := ""
	switch accessLevel {
	case TableAccessPublic:
		src = "hg_api.farm_fields"
	case TableAccessProtected:
		src = "hg_api.farm_fields"
	default:
		return nil, fmt.Errorf("unable to get resource: invalid access level")
	}
	o.metadata = querymodel.TableMetadata{
		Name:   "farm_fields",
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
func (m *FarmFieldsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *FarmFieldsProjection
	switch p := projection.(type) {
	case *FarmFieldsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setFarmFieldsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms FarmFieldsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *FarmFieldsProjection
	switch p := projection.(type) {
	case *FarmFieldsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setFarmFieldsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setFarmFieldsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *FarmFieldsModel) setFarmFieldsProjection(
	projection FarmFieldsProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["business"]; exists {
		if m.Business != nil {
			if err := m.Business.SetProjection(node); err != nil {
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

	if node, exists := childNodes["modified_by"]; exists {
		if m.ModifiedBy != nil {
			if err := m.ModifiedBy.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals FarmFieldsModel to a json string based on the projection
func (m *FarmFieldsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(farmFieldsProjectionFkFieldBusiness) {
		err := marshalProperty(&buf, isFirst, "business", m.Business)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionBusinessId) {
		err := marshalProperty(&buf, isFirst, "business_id", m.BusinessId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionCreatedAt) {
		err := marshalProperty(&buf, isFirst, "created_at", m.CreatedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionFkFieldCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by", m.CreatedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by_id", m.CreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionLocation) {
		err := marshalProperty(&buf, isFirst, "location", m.Location)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionModifiedAt) {
		err := marshalProperty(&buf, isFirst, "modified_at", m.ModifiedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionFkFieldModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by", m.ModifiedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by_id", m.ModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(farmFieldsProjectionReference) {
		err := marshalProperty(&buf, isFirst, "reference", m.Reference)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// GetValue returns the value from a given path
func (m *FarmFieldsModel) GetValue(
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
func (m *FarmFieldsModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "farm_fields_business_id_businesses_id":
		v := m.Business
		return v, v == nil, nil
	case "farm_fields_created_by_id_users_id":
		v := m.CreatedBy
		return v, v == nil, nil
	case "farm_fields_modified_by_id_users_id":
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
func (m *FarmFieldsModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "business_id":
		return v.String(m.BusinessId.String()), nil
	case "created_at":
		return v.DateTime(*m.CreatedAt), nil
	case "created_by_id":
		return v.String(m.CreatedById.String()), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "location":
		return v.Point(m.Location.Coordinates[0], m.Location.Coordinates[1]), nil
	case "modified_at":
		return v.DateTime(*m.ModifiedAt), nil
	case "modified_by_id":
		return v.String(m.ModifiedById.String()), nil
	case "reference":
		return v.String(m.Reference), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

// Project adds a column to the model's projection set
func (m *FarmFieldsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

var farmFieldsColumns = []columnDefinition{
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "business_id",
			Type: querymodel.DbTypeString,
		},
	},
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
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	},
	{
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "location",
			Type: querymodel.DbTypePoint,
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
		requiredAccess: TableAccessPublic,
		metadata: querymodel.ColumnMetadata{
			Name: "reference",
			Type: querymodel.DbTypeString,
		},
	},
}

func buildFarmFieldsRelationships(resources *entityViews, _ TableAccess) (map[string]querymodel.RelationshipMetadata, error) {
	o := map[string]querymodel.RelationshipMetadata{}

	to0, err := resources.getBusinessesView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["business_id"] = querymodel.RelationshipMetadata{
		Id:                  "farm_fields_business_id_businesses_id",
		Type:                "N:1",
		ColumnName:          "business_id",
		ExpansionColumnName: "business",
		To:                  to0,
		FromColumn: querymodel.ColumnMetadata{
			Name: "business_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	}

	to1, err := resources.getUsersView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["created_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "farm_fields_created_by_id_users_id",
		Type:                "N:1",
		ColumnName:          "created_by_id",
		ExpansionColumnName: "created_by",
		To:                  to1,
		FromColumn: querymodel.ColumnMetadata{
			Name: "created_by_id",
			Type: querymodel.DbTypeString,
		},
		ToColumn: querymodel.ColumnMetadata{
			Name: "id",
			Type: querymodel.DbTypeString,
		},
	}

	to2, err := resources.getUsersView(TableAccessPublic)
	if err != nil {
		return nil, err
	}

	o["modified_by_id"] = querymodel.RelationshipMetadata{
		Id:                  "farm_fields_modified_by_id_users_id",
		Type:                "N:1",
		ColumnName:          "modified_by_id",
		ExpansionColumnName: "modified_by",
		To:                  to2,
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

func (r farmFieldsResource) GetMetadata() querymodel.TableMetadata {
	return r.metadata
}

func (r farmFieldsResource) InitProjection() querymodel.Projection {
	return new(FarmFieldsProjection)
}

// SliceFromJSON unmarshals a json array of farm_fields and returns it as a slice
func (m farmFieldsResource) SliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*FarmFieldsModel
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

// TypedSliceFromJSON unmarshals a json array of farm_fields and returns it as a slice
func (m farmFieldsResource) TypedSliceFromJSON(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*FarmFieldsModel, error) {
	if len(jsonData) == 0 {
		return []*FarmFieldsModel{}, nil
	}

	var results []*FarmFieldsModel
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

// FarmFieldsProjection represents column projection for the farm_fields table.
type FarmFieldsProjection uint64

const (
	farmFieldsProjectionFkFieldBusiness FarmFieldsProjection = 1 << iota
	farmFieldsProjectionBusinessId
	farmFieldsProjectionCreatedAt
	farmFieldsProjectionFkFieldCreatedById
	farmFieldsProjectionCreatedById
	farmFieldsProjectionId
	farmFieldsProjectionLocation
	farmFieldsProjectionModifiedAt
	farmFieldsProjectionFkFieldModifiedById
	farmFieldsProjectionModifiedById
	farmFieldsProjectionReference
)

// Add includes a given column within the projection
func (p *FarmFieldsProjection) Add(columnName string) error {
	switch columnName {
	case "business":
		*p |= farmFieldsProjectionFkFieldBusiness
	case "business_id":
		*p |= farmFieldsProjectionBusinessId
	case "created_at":
		*p |= farmFieldsProjectionCreatedAt
	case "created_by":
		*p |= farmFieldsProjectionFkFieldCreatedById
	case "created_by_id":
		*p |= farmFieldsProjectionCreatedById
	case "id":
		*p |= farmFieldsProjectionId
	case "location":
		*p |= farmFieldsProjectionLocation
	case "modified_at":
		*p |= farmFieldsProjectionModifiedAt
	case "modified_by":
		*p |= farmFieldsProjectionFkFieldModifiedById
	case "modified_by_id":
		*p |= farmFieldsProjectionModifiedById
	case "reference":
		*p |= farmFieldsProjectionReference
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p FarmFieldsProjection) Has(projection FarmFieldsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p FarmFieldsProjection) IsEmpty() bool {
	return p == 0
}
