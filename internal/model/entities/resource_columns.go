// GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
	"fmt"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourceColumnsModels []*ResourceColumnsModel

// ResourceColumnsModel represents a row from the hg_system.resource_columns table.
type ResourceColumnsModel struct {
	// system
	ColumnName  string                 `json:"column_name"`
	DisplayName string                 `json:"display_name"`
	ResourceId  mssql.UniqueIdentifier `json:"resource_id"`

	// expansion
	Resource *ResourcesModel `json:"resource"`

	// projection
	projection ResourceColumnsProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *ResourceColumnsModel) GetValue(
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
func (m *ResourceColumnsModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "resource_columns_resource_id_resources_id":
		v := m.Resource
		return v, v == nil, nil
	default:
		return nil, true, fmt.Errorf(
			"unable to get related entity: unsupported relationship '%s'",
			relationship.Id,
		)
	}
}

// Project adds a column to the model's projection set
func (m *ResourceColumnsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourceColumnsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourceColumnsProjection
	switch p := projection.(type) {
	case *ResourceColumnsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setResourceColumnsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms ResourceColumnsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourceColumnsProjection
	switch p := projection.(type) {
	case *ResourceColumnsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setResourceColumnsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setResourceColumnsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourceColumnsModel) setResourceColumnsProjection(
	projection ResourceColumnsProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["resource"]; exists {
		if m.Resource != nil {
			if err := m.Resource.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals ResourceColumnsModel to a json string based on the projection
func (m *ResourceColumnsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(resourceColumnsProjectionColumnName) {
		err := marshalProperty(&buf, isFirst, "column_name", m.ColumnName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourceColumnsProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourceColumnsProjectionFkResourceResou71153007) {
		err := marshalProperty(&buf, isFirst, "resource", m.Resource)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourceColumnsProjectionResourceId) {
		err := marshalProperty(&buf, isFirst, "resource_id", m.ResourceId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *ResourceColumnsModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "column_name":
		return v.String(m.ColumnName), nil
	case "display_name":
		return v.String(m.DisplayName), nil
	case "resource_id":
		return v.String(m.ResourceId.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitResourceColumnsProjection() querymodel.Projection {
	return new(ResourceColumnsProjection)
}

// ResourceColumnsSliceFromJson unmarshals a json array of resource_columns and returns it as a slice
func ResourceColumnsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*ResourceColumnsModel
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

// TypedSliceFromJSON unmarshals a json array of resource_columns and returns it as a slice
func TypedResourceColumnsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*ResourceColumnsModel, error) {
	if len(jsonData) == 0 {
		return []*ResourceColumnsModel{}, nil
	}

	var results []*ResourceColumnsModel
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

// ResourceColumnsProjection represents column projection for the resource_columns table.
type ResourceColumnsProjection uint64

const (
	resourceColumnsProjectionColumnName ResourceColumnsProjection = 1 << iota
	resourceColumnsProjectionDisplayName
	resourceColumnsProjectionFkResourceResou71153007
	resourceColumnsProjectionResourceId
)

// Add includes a given column within the projection
func (p *ResourceColumnsProjection) Add(columnName string) error {
	switch columnName {
	case "column_name":
		*p |= resourceColumnsProjectionColumnName
	case "display_name":
		*p |= resourceColumnsProjectionDisplayName
	case "resource":
		*p |= resourceColumnsProjectionFkResourceResou71153007
	case "resource_id":
		*p |= resourceColumnsProjectionResourceId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p ResourceColumnsProjection) Has(projection ResourceColumnsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p ResourceColumnsProjection) IsEmpty() bool {
	return p == 0
}
