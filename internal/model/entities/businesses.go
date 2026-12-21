// GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type BusinessesModels []*BusinessesModel

// BusinessesModel represents a row from the hg.businesses table.
type BusinessesModel struct {
	// public
	AddressLine1 string                           `json:"address_line_1"`
	AddressLine2 string                           `json:"address_line_2"`
	BusinessType enums.EnumBusinessesBusinessType `json:"business_type"`
	Country      string                           `json:"country"`
	County       string                           `json:"county"`
	CphNumber    string                           `json:"cph_number"`
	CreatedAt    *time.Time                       `json:"created_at"`
	CreatedById  mssql.UniqueIdentifier           `json:"created_by_id"`
	Description  string                           `json:"description"`
	Id           mssql.UniqueIdentifier           `json:"id"`
	Location     *querymodel.Point                `json:"location"`
	LogoUrl      string                           `json:"logo_url"`
	ModifiedAt   *time.Time                       `json:"modified_at"`
	ModifiedById mssql.UniqueIdentifier           `json:"modified_by_id"`
	Postcode     string                           `json:"postcode"`
	Reference    string                           `json:"reference"`
	Town         string                           `json:"town"`
	TradingName  string                           `json:"trading_name"`
	WebsiteUrl   string                           `json:"website_url"`

	// protected
	ContactNumber string `json:"contact_number"`
	EmailAddress  string `json:"email_address"`

	// expansion
	CreatedBy                      *UsersModel       `json:"created_by"`
	FarmFieldsBusinessesBusinessId *FarmFieldsModels `json:"farm_fields_businesses_business_id"`
	ModifiedBy                     *UsersModel       `json:"modified_by"`

	// projection
	projection BusinessesProjection `json:"-"`
}

var ResourcePermissionBusinessesCreateGlobal = ResourcePermission{
	DisplayName: "Businesses Create: Global",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbCreate,
}

var ResourcePermissionBusinessesDeleteGlobal = ResourcePermission{
	DisplayName: "Businesses Delete: Global",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionBusinessesDeleteRecord = ResourcePermission{
	DisplayName: "Businesses Delete: Record",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionBusinessesReadGlobal = ResourcePermission{
	DisplayName: "Businesses Read: Global",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionBusinessesReadRecord = ResourcePermission{
	DisplayName: "Businesses Read: Record",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionBusinessesUpdateGlobal = ResourcePermission{
	DisplayName: "Businesses Update: Global",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbUpdate,
}

var ResourcePermissionBusinessesUpdateRecord = ResourcePermission{
	DisplayName: "Businesses Update: Record",
	Resource:    ResourceTypeBusinesses,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbUpdate,
}

// GetValue returns the value from a given path
func (m *BusinessesModel) GetValue(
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
func (m *BusinessesModel) getRelatedEntity(
	relationship querymodel.RelationshipMetadata,
) (querymodel.TableModel, bool, error) {
	switch relationship.Id {
	case "businesses_created_by_id_users_id":
		v := m.CreatedBy
		return v, v == nil, nil
	case "businesses_modified_by_id_users_id":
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
func (m *BusinessesModel) Project(columnName string) error {
	return (&m.projection).Add(columnName)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *BusinessesModel) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *BusinessesProjection
	switch p := projection.(type) {
	case *BusinessesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	return m.setBusinessesProjection(*typedProjection, projectionNode.Children)
}

// SetProjection sets a projection node and sets projection for itself and any
// child nodes
func (ms BusinessesModels) SetProjection(projectionNode *querymodel.ProjectionNode) error {
	projection := projectionNode.Projection

	var typedProjection *BusinessesProjection
	switch p := projection.(type) {
	case *BusinessesProjection:
		typedProjection = p
	default:
		return fmt.Errorf("unable to create new slice: invalid projection type received")
	}

	for _, m := range ms {
		if err := m.setBusinessesProjection(*typedProjection, projectionNode.Children); err != nil {
			return err
		}
	}
	return nil
}

// setBusinessesProjection sets a projection node and sets projection for itself and any
// child nodes
func (m *BusinessesModel) setBusinessesProjection(
	projection BusinessesProjection,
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

	if node, exists := childNodes["farm_fields_businesses_business_id"]; exists {
		if m.FarmFieldsBusinessesBusinessId != nil {
			if err := m.FarmFieldsBusinessesBusinessId.SetProjection(node); err != nil {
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

// MarshalJSON marshals BusinessesModel to a json string based on the projection
func (m *BusinessesModel) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')

	isFirst := true
	if m.projection.Has(businessesProjectionAddressLine1) {
		err := marshalProperty(&buf, isFirst, "address_line_1", m.AddressLine1)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionAddressLine2) {
		err := marshalProperty(&buf, isFirst, "address_line_2", m.AddressLine2)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionBusinessType) {
		err := marshalProperty(&buf, isFirst, "business_type", m.BusinessType)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionContactNumber) {
		err := marshalProperty(&buf, isFirst, "contact_number", m.ContactNumber)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionCountry) {
		err := marshalProperty(&buf, isFirst, "country", m.Country)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionCounty) {
		err := marshalProperty(&buf, isFirst, "county", m.County)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionCphNumber) {
		err := marshalProperty(&buf, isFirst, "cph_number", m.CphNumber)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionCreatedAt) {
		err := marshalProperty(&buf, isFirst, "created_at", m.CreatedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionFkBusinessCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by", m.CreatedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionCreatedById) {
		err := marshalProperty(&buf, isFirst, "created_by_id", m.CreatedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionDescription) {
		err := marshalProperty(&buf, isFirst, "description", m.Description)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionEmailAddress) {
		err := marshalProperty(&buf, isFirst, "email_address", m.EmailAddress)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionFkFieldBusiness) {
		err := marshalProperty(&buf, isFirst, "farm_fields_businesses_business_id", m.FarmFieldsBusinessesBusinessId)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionId) {
		err := marshalProperty(&buf, isFirst, "id", m.Id)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionLocation) {
		err := marshalProperty(&buf, isFirst, "location", m.Location)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionLogoUrl) {
		err := marshalProperty(&buf, isFirst, "logo_url", m.LogoUrl)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionModifiedAt) {
		err := marshalProperty(&buf, isFirst, "modified_at", m.ModifiedAt)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionFkBusinessModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by", m.ModifiedBy)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionModifiedById) {
		err := marshalProperty(&buf, isFirst, "modified_by_id", m.ModifiedById)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionPostcode) {
		err := marshalProperty(&buf, isFirst, "postcode", m.Postcode)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionReference) {
		err := marshalProperty(&buf, isFirst, "reference", m.Reference)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionTown) {
		err := marshalProperty(&buf, isFirst, "town", m.Town)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionTradingName) {
		err := marshalProperty(&buf, isFirst, "trading_name", m.TradingName)
		if err != nil {
			return nil, err
		}
		isFirst = false
	}

	if m.projection.Has(businessesProjectionWebsiteUrl) {
		err := marshalProperty(&buf, isFirst, "website_url", m.WebsiteUrl)
		if err != nil {
			return nil, err
		}
	}

	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// getValue returns the value from a given column
func (m *BusinessesModel) getValue(
	columnName string,
	v querymodel.ValueBuilder,
) (querymodel.Value, error) {
	switch columnName {
	case "address_line_1":
		return v.String(m.AddressLine1), nil
	case "address_line_2":
		return v.String(m.AddressLine2), nil
	case "business_type":
		return v.Int(int64(m.BusinessType)), nil
	case "contact_number":
		return v.String(m.ContactNumber), nil
	case "country":
		return v.String(m.Country), nil
	case "county":
		return v.String(m.County), nil
	case "cph_number":
		return v.String(m.CphNumber), nil
	case "created_at":
		return v.DateTime(*m.CreatedAt), nil
	case "created_by_id":
		return v.String(m.CreatedById.String()), nil
	case "description":
		return v.String(m.Description), nil
	case "email_address":
		return v.String(m.EmailAddress), nil
	case "id":
		return v.String(m.Id.String()), nil
	case "location":
		return v.Point(m.Location.Coordinates[0], m.Location.Coordinates[1]), nil
	case "logo_url":
		return v.String(m.LogoUrl), nil
	case "modified_at":
		return v.DateTime(*m.ModifiedAt), nil
	case "modified_by_id":
		return v.String(m.ModifiedById.String()), nil
	case "postcode":
		return v.String(m.Postcode), nil
	case "reference":
		return v.String(m.Reference), nil
	case "town":
		return v.String(m.Town), nil
	case "trading_name":
		return v.String(m.TradingName), nil
	case "website_url":
		return v.String(m.WebsiteUrl), nil
	default:
		return nil, fmt.Errorf("unsupported column: '%s'", columnName)
	}
}

func InitBusinessesProjection() querymodel.Projection {
	return new(BusinessesProjection)
}

// BusinessesSliceFromJson unmarshals a json array of businesses and returns it as a slice
func BusinessesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]querymodel.TableModel, error) {
	if len(jsonData) == 0 {
		return []querymodel.TableModel{}, nil
	}

	var concreteSlice []*BusinessesModel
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

// TypedSliceFromJSON unmarshals a json array of businesses and returns it as a slice
func TypedBusinessesSliceFromJson(
	jsonData []byte,
	projectionNode *querymodel.ProjectionNode,
) ([]*BusinessesModel, error) {
	if len(jsonData) == 0 {
		return []*BusinessesModel{}, nil
	}

	var results []*BusinessesModel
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

// BusinessesProjection represents column projection for the businesses table.
type BusinessesProjection uint64

const (
	businessesProjectionAddressLine1 BusinessesProjection = 1 << iota
	businessesProjectionAddressLine2
	businessesProjectionBusinessType
	businessesProjectionContactNumber
	businessesProjectionCountry
	businessesProjectionCounty
	businessesProjectionCphNumber
	businessesProjectionCreatedAt
	businessesProjectionFkBusinessCreatedById
	businessesProjectionCreatedById
	businessesProjectionDescription
	businessesProjectionEmailAddress
	businessesProjectionFkFieldBusiness
	businessesProjectionId
	businessesProjectionLocation
	businessesProjectionLogoUrl
	businessesProjectionModifiedAt
	businessesProjectionFkBusinessModifiedById
	businessesProjectionModifiedById
	businessesProjectionPostcode
	businessesProjectionReference
	businessesProjectionTown
	businessesProjectionTradingName
	businessesProjectionWebsiteUrl
)

// Add includes a given column within the projection
func (p *BusinessesProjection) Add(columnName string) error {
	switch columnName {
	case "address_line_1":
		*p |= businessesProjectionAddressLine1
	case "address_line_2":
		*p |= businessesProjectionAddressLine2
	case "business_type":
		*p |= businessesProjectionBusinessType
	case "contact_number":
		*p |= businessesProjectionContactNumber
	case "country":
		*p |= businessesProjectionCountry
	case "county":
		*p |= businessesProjectionCounty
	case "cph_number":
		*p |= businessesProjectionCphNumber
	case "created_at":
		*p |= businessesProjectionCreatedAt
	case "created_by":
		*p |= businessesProjectionFkBusinessCreatedById
	case "created_by_id":
		*p |= businessesProjectionCreatedById
	case "description":
		*p |= businessesProjectionDescription
	case "email_address":
		*p |= businessesProjectionEmailAddress
	case "farm_fields_businesses_business_id":
		*p |= businessesProjectionFkFieldBusiness
	case "id":
		*p |= businessesProjectionId
	case "location":
		*p |= businessesProjectionLocation
	case "logo_url":
		*p |= businessesProjectionLogoUrl
	case "modified_at":
		*p |= businessesProjectionModifiedAt
	case "modified_by":
		*p |= businessesProjectionFkBusinessModifiedById
	case "modified_by_id":
		*p |= businessesProjectionModifiedById
	case "postcode":
		*p |= businessesProjectionPostcode
	case "reference":
		*p |= businessesProjectionReference
	case "town":
		*p |= businessesProjectionTown
	case "trading_name":
		*p |= businessesProjectionTradingName
	case "website_url":
		*p |= businessesProjectionWebsiteUrl
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

// Has is used to determine if a given column is in a projection
func (p BusinessesProjection) Has(projection BusinessesProjection) bool {
	return p&projection != 0
}

// IsEmpty is used to determine if there are no projections
func (p BusinessesProjection) IsEmpty() bool {
	return p == 0
}
