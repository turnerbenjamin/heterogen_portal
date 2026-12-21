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

type AgencyModels []*AgencyModel

// AgencyModel represents a row from the hg_system.agency table.
type AgencyModel struct {
	// system
	RecordId   mssql.UniqueIdentifier `json:"record_id"`
	ResourceId mssql.UniqueIdentifier `json:"resource_id"`
	UserId     mssql.UniqueIdentifier `json:"user_id"`

	// expansion
	Resource *ResourcesModel `json:"resource"`
	User     *UsersModel     `json:"user"`

	// projection
	projection AgencyProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *AgencyModel) GetValue(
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
func (m *AgencyModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "agency_resource_id_resources_id":
		v := m.Resource
		return v, v == nil, nil
	case "agency_user_id_users_id":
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
func (m *AgencyModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *AgencyModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *AgencyProjection
	switch p := projection.(type) {
	case *AgencyProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setAgencyProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms AgencyModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *AgencyProjection
	switch p := projection.(type) {
	case *AgencyProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setAgencyProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setAgencyProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *AgencyModel) setAgencyProjection(
	projection AgencyProjection,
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

	if node, exists := childNodes["user"]; exists {
		if m.User != nil {
			if err := m.User.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals AgencyModel to a json string based on the projection
func (m *AgencyModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(agencyProjectionRecordId) {
		err := marshalProperty(&buf, isFirst, "record_id", m.RecordId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(agencyProjectionFkAgencyResource) {
		err := marshalProperty(&buf, isFirst, "resource", m.Resource)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(agencyProjectionResourceId) {
		err := marshalProperty(&buf, isFirst, "resource_id", m.ResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(agencyProjectionFkAgencyUser) {
		err := marshalProperty(&buf, isFirst, "user", m.User)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(agencyProjectionUserId) {
		err := marshalProperty(&buf, isFirst, "user_id", m.UserId)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *AgencyModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "record_id":
		return v.String(m.RecordId.String()), nil
	case "resource_id":
		return v.String(m.ResourceId.String()), nil
	case "user_id":
		return v.String(m.UserId.String()), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitAgencyProjection() querymodel.Projection {
	return new(AgencyProjection)
}

// AgencySliceFromJson unmarshals a json array of agency and returns it as a slice
func AgencySliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*AgencyModel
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

// TypedSliceFromJSON unmarshals a json array of agency and returns it as a slice
func TypedAgencySliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*AgencyModel, error) {
	if len(jsonData) == 0 {
		return []*AgencyModel{}, nil
	}

	var results []*AgencyModel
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

// AgencyProjection represents column projection for the agency table.
type AgencyProjection uint64

const (
	agencyProjectionRecordId AgencyProjection = 1 << iota
	agencyProjectionFkAgencyResource
	agencyProjectionResourceId
	agencyProjectionFkAgencyUser
	agencyProjectionUserId
)

// Add includes a given column within the projection
func (p *AgencyProjection) Add(columnName string) error {
	switch columnName {
	case "record_id":
		*p |= agencyProjectionRecordId
	case "resource":
		*p |= agencyProjectionFkAgencyResource
	case "resource_id":
		*p |= agencyProjectionResourceId
	case "user":
		*p |= agencyProjectionFkAgencyUser
	case "user_id":
		*p |= agencyProjectionUserId
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p AgencyProjection) Has(projection AgencyProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p AgencyProjection) IsEmpty() bool {
	return p == 0
}
