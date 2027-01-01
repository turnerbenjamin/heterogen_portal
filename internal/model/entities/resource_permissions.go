// GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
	"fmt"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type ResourcePermissionsModels []*ResourcePermissionsModel

// ResourcePermissionsModel represents a row from the hg_system.resource_permissions table.
type ResourcePermissionsModel struct {
	// public
	DisplayName string                             `json:"display_name"`
	Id          mssql.UniqueIdentifier             `json:"id"`
	ResourceId  mssql.UniqueIdentifier             `json:"resource_id"`
	Scope       enums.EnumResourcePermissionsScope `json:"scope"`
	Verb        enums.EnumResourcePermissionsVerb  `json:"verb"`

	// system
	Offset int16 `json:"offset"`

	// expansion
	Resource                                                        *ResourcesModel                 `json:"resource"`
	ResourcePermissionGrantsResourcePermissionsResourcePermissionId *ResourcePermissionGrantsModels `json:"resource_permission_grants_resource_permissions_resource_permission_id"`

	// projection
	projection ResourcePermissionsProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *ResourcePermissionsModel) GetValue(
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
func (m *ResourcePermissionsModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "resource_permissions_resource_id_resources_id":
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
func (m *ResourcePermissionsModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcePermissionsModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcePermissionsProjection
	switch p := projection.(type) {
	case *ResourcePermissionsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setResourcePermissionsProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms ResourcePermissionsModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcePermissionsProjection
	switch p := projection.(type) {
	case *ResourcePermissionsProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setResourcePermissionsProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setResourcePermissionsProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcePermissionsModel) setResourcePermissionsProjection(
	projection ResourcePermissionsProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["resource_permission_grants_resource_permissions_resource_permission_id"]; exists {
		if m.ResourcePermissionGrantsResourcePermissionsResourcePermissionId != nil {
			if err := m.ResourcePermissionGrantsResourcePermissionsResourcePermissionId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource"]; exists {
		if m.Resource != nil {
			if err := m.Resource.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals ResourcePermissionsModel to a json string based on the projection
func (m *ResourcePermissionsModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(resourcePermissionsProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionOffset) {
		err := marshalProperty(&buf, isFirst, "offset", m.Offset)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionResource) {
		err := marshalProperty(&buf, isFirst, "resource", m.Resource)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionResourceId) {
		err := marshalProperty(&buf, isFirst, "resource_id", m.ResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionResourcePermissionGrantsResourcePermissionsResourcePermissionId) {
		err := marshalProperty(&buf, isFirst, "resource_permission_grants_resource_permissions_resource_permission_id", m.ResourcePermissionGrantsResourcePermissionsResourcePermissionId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionScope) {
		err := marshalProperty(&buf, isFirst, "scope", m.Scope)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcePermissionsProjectionVerb) {
		err := marshalProperty(&buf, isFirst, "verb", m.Verb)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *ResourcePermissionsModel) getValue(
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
	case "resource_id":
		return v.String(m.ResourceId.String()), nil
	case "scope":
		return v.Int(int64(m.Scope)), nil
	case "verb":
		return v.Int(int64(m.Verb)), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitResourcePermissionsProjection() querymodel.Projection {
	return new(ResourcePermissionsProjection)
}

// ResourcePermissionsSliceFromJson unmarshals a json array of resource_permissions and returns it as a slice
func ResourcePermissionsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*ResourcePermissionsModel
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

// TypedSliceFromJSON unmarshals a json array of resource_permissions and returns it as a slice
func TypedResourcePermissionsSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*ResourcePermissionsModel, error) {
	if len(jsonData) == 0 {
		return []*ResourcePermissionsModel{}, nil
	}

	var results []*ResourcePermissionsModel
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

// ResourcePermissionsProjection represents column projection for the resource_permissions table.
type ResourcePermissionsProjection uint64

const (
	resourcePermissionsProjectionDisplayName ResourcePermissionsProjection = 1 << iota
	resourcePermissionsProjectionId
	resourcePermissionsProjectionOffset
	resourcePermissionsProjectionResource
	resourcePermissionsProjectionResourceId
	resourcePermissionsProjectionResourcePermissionGrantsResourcePermissionsResourcePermissionId
	resourcePermissionsProjectionScope
	resourcePermissionsProjectionVerb
)

// Add includes a given column within the projection
func (p *ResourcePermissionsProjection) Add(columnName string) error {
	switch columnName {
	case "display_name":
		*p |= resourcePermissionsProjectionDisplayName
	case "id":
		*p |= resourcePermissionsProjectionId
	case "offset":
		*p |= resourcePermissionsProjectionOffset
	case "resource":
		*p |= resourcePermissionsProjectionResource
	case "resource_id":
		*p |= resourcePermissionsProjectionResourceId
	case "resource_permission_grants_resource_permissions_resource_permission_id":
		*p |= resourcePermissionsProjectionResourcePermissionGrantsResourcePermissionsResourcePermissionId
	case "scope":
		*p |= resourcePermissionsProjectionScope
	case "verb":
		*p |= resourcePermissionsProjectionVerb
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p ResourcePermissionsProjection) Has(projection ResourcePermissionsProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p ResourcePermissionsProjection) IsEmpty() bool {
	return p == 0
}
