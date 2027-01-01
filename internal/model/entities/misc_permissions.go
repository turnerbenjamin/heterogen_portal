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

type MiscPermissionsModels []*MiscPermissionsModel

// MiscPermissionsModel represents a row from the hg_system.misc_permissions table.
type MiscPermissionsModel struct {
	// public
	DisplayName string                 `json:"display_name"`
	Id          mssql.UniqueIdentifier `json:"id"`

	// system
	Offset int16 `json:"offset"`

	// expansion
	MiscPermissionGrantsMiscPermissionsMiscPermissionId *MiscPermissionGrantsModels `json:"misc_permission_grants_misc_permissions_misc_permission_id"`

	// projection
	projection MiscPermissionsProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *MiscPermissionsModel) GetValue(
	v querymodel.ValueBuilder,
	path []*querymodel.TraversalStep,
	columnName string,
) (querymodel.Value, error) {
	if len(path) > 0 {
		return nil, fmt.Errorf("unable to get value: invalid path")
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

// Project adds a column to the model's projection set
func (m *MiscPermissionsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *MiscPermissionsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *MiscPermissionsProjection
	switch p := projection.(type) {
	case *MiscPermissionsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setMiscPermissionsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms MiscPermissionsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *MiscPermissionsProjection
	switch p := projection.(type) {
	case *MiscPermissionsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setMiscPermissionsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setMiscPermissionsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *MiscPermissionsModel) setMiscPermissionsProjection(
	projection MiscPermissionsProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["misc_permission_grants_misc_permissions_misc_permission_id"]; exists {
		if m.MiscPermissionGrantsMiscPermissionsMiscPermissionId != nil {
			if err := m.MiscPermissionGrantsMiscPermissionsMiscPermissionId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals MiscPermissionsModel to a json string based on the projection
func (m *MiscPermissionsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(miscPermissionsProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionsProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionsProjectionMiscPermissionGrantsMiscPermissionsMiscPermissionId) {
		err := marshalProperty(&buf, isFirst, "misc_permission_grants_misc_permissions_misc_permission_id", m.MiscPermissionGrantsMiscPermissionsMiscPermissionId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(miscPermissionsProjectionOffset) {
		err := marshalProperty(&buf, isFirst, "offset", m.Offset)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *MiscPermissionsModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "display_name":
		return v.String(m.DisplayName), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "offset":
		return v.Int(int64(m.Offset)), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitMiscPermissionsProjection() querymodel.Projection {
	return new(MiscPermissionsProjection)
}

// MiscPermissionsSliceFromJson unmarshals a json array of misc_permissions and returns it as a slice
func MiscPermissionsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*MiscPermissionsModel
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

// TypedSliceFromJSON unmarshals a json array of misc_permissions and returns it as a slice
func TypedMiscPermissionsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*MiscPermissionsModel, error) {
	if len(jsonData) == 0 {
		return []*MiscPermissionsModel{}, nil
	}

	var results []*MiscPermissionsModel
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

// MiscPermissionsProjection represents column projection for the misc_permissions table.
type MiscPermissionsProjection uint64

const (
	miscPermissionsProjectionDisplayName MiscPermissionsProjection = 1 << iota
	miscPermissionsProjectionId
	miscPermissionsProjectionMiscPermissionGrantsMiscPermissionsMiscPermissionId
	miscPermissionsProjectionOffset
)

// Add includes a given column within the projection
func (p *MiscPermissionsProjection) Add(columnName string) error {
	switch columnName {
	case "display_name":
		*p |= miscPermissionsProjectionDisplayName
	case "id":
		*p |= miscPermissionsProjectionId
	case "misc_permission_grants_misc_permissions_misc_permission_id":
		*p |= miscPermissionsProjectionMiscPermissionGrantsMiscPermissionsMiscPermissionId
	case "offset":
		*p |= miscPermissionsProjectionOffset
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p MiscPermissionsProjection) Has(projection MiscPermissionsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p MiscPermissionsProjection) IsEmpty() bool {
	return p == 0
}
