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

type ResourcesModels []*ResourcesModel

// ResourcesModel represents a row from the hg_system.resources table.
type ResourcesModel struct {
	// public
	DisplayName string                 `json:"display_name"`
	Id          mssql.UniqueIdentifier `json:"id"`

	// system
	AgencyColumnName  string                      `json:"agency_column_name"`
	AgencyResourceId  mssql.UniqueIdentifier      `json:"agency_resource_id"`
	PluralName        string                      `json:"plural_name"`
	PrimaryColumnName string                      `json:"primary_column_name"`
	SchemaName        string                      `json:"schema_name"`
	TableName         string                      `json:"table_name"`
	TableType         enums.EnumResourceTableType `json:"table_type"`

	// expansion
	AgencyResource                         *ResourcesModel            `json:"agency_resource"`
	AgencyResourcesResourceId              *AgencyModels              `json:"agency_resources_resource_id"`
	ResourceColumnsResourcesResourceId     *ResourceColumnsModels     `json:"resource_columns_resources_resource_id"`
	ResourcePermissionsResourcesResourceId *ResourcePermissionsModels `json:"resource_permissions_resources_resource_id"`

	// projection
	projection ResourcesProjection `json:"-"`
}

// GetValue returns the value from a given path
func (m *ResourcesModel) GetValue(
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
func (m *ResourcesModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "resources_agency_resource_id_resources_id":
		v := m.AgencyResource
		return v, v == nil, nil
	default:
		return nil, true, fmt.Errorf(
			"unable to get related entity: unsupported relationship '%s'",
			relationship.Id,
		)
	}
}

// Project adds a column to the model's projection set
func (m *ResourcesModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcesModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcesProjection
	switch p := projection.(type) {
	case *ResourcesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setResourcesProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms ResourcesModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *ResourcesProjection
	switch p := projection.(type) {
	case *ResourcesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setResourcesProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setResourcesProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *ResourcesModel) setResourcesProjection(
	projection ResourcesProjection,
	childNodes map[string]*querymodel.ProjectionNode,
) error {
	m.projection = projection
	if node, exists := childNodes["agency_resource"]; exists {
		if m.AgencyResource != nil {
			if err := m.AgencyResource.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["agency_resources_resource_id"]; exists {
		if m.AgencyResourcesResourceId != nil {
			if err := m.AgencyResourcesResourceId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource_columns_resources_resource_id"]; exists {
		if m.ResourceColumnsResourcesResourceId != nil {
			if err := m.ResourceColumnsResourcesResourceId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	if node, exists := childNodes["resource_permissions_resources_resource_id"]; exists {
		if m.ResourcePermissionsResourcesResourceId != nil {
			if err := m.ResourcePermissionsResourcesResourceId.SetProjection(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// MarshalJSON marshals ResourcesModel to a json string based on the projection
func (m *ResourcesModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(resourcesProjectionAgencyColumnName) {
		err := marshalProperty(&buf, isFirst, "agency_column_name", m.AgencyColumnName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionAgencyResource) {
		err := marshalProperty(&buf, isFirst, "agency_resource", m.AgencyResource)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionAgencyResourceId) {
		err := marshalProperty(&buf, isFirst, "agency_resource_id", m.AgencyResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionAgencyResourcesResourceId) {
		err := marshalProperty(&buf, isFirst, "agency_resources_resource_id", m.AgencyResourcesResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionDisplayName) {
		err := marshalProperty(&buf, isFirst, "display_name", m.DisplayName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionPluralName) {
		err := marshalProperty(&buf, isFirst, "plural_name", m.PluralName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionPrimaryColumnName) {
		err := marshalProperty(&buf, isFirst, "primary_column_name", m.PrimaryColumnName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionResourceColumnsResourcesResourceId) {
		err := marshalProperty(&buf, isFirst, "resource_columns_resources_resource_id", m.ResourceColumnsResourcesResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionResourcePermissionsResourcesResourceId) {
		err := marshalProperty(&buf, isFirst, "resource_permissions_resources_resource_id", m.ResourcePermissionsResourcesResourceId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionSchemaName) {
		err := marshalProperty(&buf, isFirst, "schema_name", m.SchemaName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionTableName) {
		err := marshalProperty(&buf, isFirst, "table_name", m.TableName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(resourcesProjectionTableType) {
		err := marshalProperty(&buf, isFirst, "table_type", m.TableType)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *ResourcesModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "agency_column_name":
		return v.String(m.AgencyColumnName), nil
	case "agency_resource_id":
		return v.String(m.AgencyResourceId.String()), nil
	case "display_name":
		return v.String(m.DisplayName), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "plural_name":
		return v.String(m.PluralName), nil
	case "primary_column_name":
		return v.String(m.PrimaryColumnName), nil
	case "schema_name":
		return v.String(m.SchemaName), nil
	case "table_name":
		return v.String(m.TableName), nil
	case "table_type":
		return v.Int(int64(m.TableType)), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitResourcesProjection() querymodel.Projection {
	return new(ResourcesProjection)
}

// ResourcesSliceFromJson unmarshals a json array of resources and returns it as a slice
func ResourcesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*ResourcesModel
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

// TypedSliceFromJSON unmarshals a json array of resources and returns it as a slice
func TypedResourcesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*ResourcesModel, error) {
	if len(jsonData) == 0 {
		return []*ResourcesModel{}, nil
	}

	var results []*ResourcesModel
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

// ResourcesProjection represents column projection for the resources table.
type ResourcesProjection uint64

const (
	resourcesProjectionAgencyColumnName ResourcesProjection = 1 << iota
	resourcesProjectionAgencyResource
	resourcesProjectionAgencyResourceId
	resourcesProjectionAgencyResourcesResourceId
	resourcesProjectionDisplayName
	resourcesProjectionId
	resourcesProjectionPluralName
	resourcesProjectionPrimaryColumnName
	resourcesProjectionResourceColumnsResourcesResourceId
	resourcesProjectionResourcePermissionsResourcesResourceId
	resourcesProjectionSchemaName
	resourcesProjectionTableName
	resourcesProjectionTableType
)

// Add includes a given column within the projection
func (p *ResourcesProjection) Add(columnName string) error {
	switch columnName {
	case "agency_column_name":
		*p |= resourcesProjectionAgencyColumnName
	case "agency_resource":
		*p |= resourcesProjectionAgencyResource
	case "agency_resource_id":
		*p |= resourcesProjectionAgencyResourceId
	case "agency_resources_resource_id":
		*p |= resourcesProjectionAgencyResourcesResourceId
	case "display_name":
		*p |= resourcesProjectionDisplayName
	case "id":
		*p |= resourcesProjectionId
	case "plural_name":
		*p |= resourcesProjectionPluralName
	case "primary_column_name":
		*p |= resourcesProjectionPrimaryColumnName
	case "resource_columns_resources_resource_id":
		*p |= resourcesProjectionResourceColumnsResourcesResourceId
	case "resource_permissions_resources_resource_id":
		*p |= resourcesProjectionResourcePermissionsResourcesResourceId
	case "schema_name":
		*p |= resourcesProjectionSchemaName
	case "table_name":
		*p |= resourcesProjectionTableName
	case "table_type":
		*p |= resourcesProjectionTableType
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p ResourcesProjection) Has(projection ResourcesProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p ResourcesProjection) IsEmpty() bool {
	return p == 0
}
