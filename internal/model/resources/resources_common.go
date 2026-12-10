// GENERATED CODE
// see cmd/modelbuilder/
package resources

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type TableAccess uint8

const (
	TableAccessPublic TableAccess = iota
	TableAccessProtected
)

type columnDefinition struct {
	requiredAccess TableAccess
	metadata       querymodel.ColumnMetadata
}

type views[T querymodel.Resource] struct {
	public    T
	protected T
}
type entityViews struct {
	Businesses views[*businessesResource]
	FarmFields views[*farmFieldsResource]
	Users      views[*usersResource]
}

var resources *entityViews = nil

func (v entityViews) getBusinessesView(accessLevel TableAccess) (querymodel.TypedResource[*BusinessesModel], error) {
	switch accessLevel {
	case TableAccessPublic:
		return v.Businesses.public, nil
	case TableAccessProtected:
		return v.Businesses.protected, nil
	default:
		return nil, fmt.Errorf("unable to get Businesses view. Invalid access level received")
	}
}

func (v entityViews) getFarmFieldsView(accessLevel TableAccess) (querymodel.TypedResource[*FarmFieldsModel], error) {
	switch accessLevel {
	case TableAccessPublic:
		return v.FarmFields.public, nil
	case TableAccessProtected:
		return v.FarmFields.protected, nil
	default:
		return nil, fmt.Errorf("unable to get Fields view. Invalid access level received")
	}
}

func (v entityViews) getUsersView(accessLevel TableAccess) (querymodel.TypedResource[*UsersModel], error) {
	switch accessLevel {
	case TableAccessPublic:
		return v.Users.public, nil
	case TableAccessProtected:
		return v.Users.protected, nil
	default:
		return nil, fmt.Errorf("unable to get Users view. Invalid access level received")
	}
}

func GetResource(resourceName string, accessLevel TableAccess) (querymodel.Resource, error) {
	switch resourceName {
	case "businesses":
		return GetBusinessesResource(accessLevel)
	case "farm_fields":
		return GetFarmFieldsResource(accessLevel)
	case "users":
		return GetUsersResource(accessLevel)
	default:
		return nil, fmt.Errorf("unable to get resource: unrecognised resource name '%s'", resourceName)
	}
}

func GetBusinessesResource(accessLevel TableAccess) (querymodel.TypedResource[*BusinessesModel], error) {
	if resources == nil {
		if err := initResources(); err != nil {
			return nil, err
		}
	}
	if accessLevel == TableAccessPublic {
		return resources.Businesses.public, nil
	}

	if accessLevel == TableAccessProtected {
		return resources.Businesses.protected, nil
	}
	return nil, fmt.Errorf("unable to get resource: invalid access level")
}

func GetFarmFieldsResource(accessLevel TableAccess) (querymodel.TypedResource[*FarmFieldsModel], error) {
	if resources == nil {
		if err := initResources(); err != nil {
			return nil, err
		}
	}
	if accessLevel == TableAccessPublic {
		return resources.FarmFields.public, nil
	}

	if accessLevel == TableAccessProtected {
		return resources.FarmFields.protected, nil
	}
	return nil, fmt.Errorf("unable to get resource: invalid access level")
}

func GetUsersResource(accessLevel TableAccess) (querymodel.TypedResource[*UsersModel], error) {
	if resources == nil {
		if err := initResources(); err != nil {
			return nil, err
		}
	}
	if accessLevel == TableAccessPublic {
		return resources.Users.public, nil
	}

	if accessLevel == TableAccessProtected {
		return resources.Users.protected, nil
	}
	return nil, fmt.Errorf("unable to get resource: invalid access level")
}

func initResources() error {
	var err error = nil
	resources = &entityViews{}

	// Businesses - Public Resource - Definition
	resources.Businesses.public, err = getBusinessesResource(TableAccessPublic)
	if err != nil {
		return err
	}
	resources.Businesses.public.metadata.Columns = buildColumns(businessesColumns, TableAccessPublic)

	// Businesses - Protected Resource - Definition
	resources.Businesses.protected, err = getBusinessesResource(TableAccessProtected)
	if err != nil {
		return err
	}
	resources.Businesses.protected.metadata.Columns = buildColumns(businessesColumns, TableAccessProtected)

	// FarmFields - Public Resource - Definition
	resources.FarmFields.public, err = getFarmFieldsResource(TableAccessPublic)
	if err != nil {
		return err
	}
	resources.FarmFields.public.metadata.Columns = buildColumns(farmFieldsColumns, TableAccessPublic)

	// FarmFields - Protected Resource - Definition
	resources.FarmFields.protected, err = getFarmFieldsResource(TableAccessProtected)
	if err != nil {
		return err
	}
	resources.FarmFields.protected.metadata.Columns = buildColumns(farmFieldsColumns, TableAccessProtected)

	// Users - Public Resource - Definition
	resources.Users.public, err = getUsersResource(TableAccessPublic)
	if err != nil {
		return err
	}
	resources.Users.public.metadata.Columns = buildColumns(usersColumns, TableAccessPublic)

	// Users - Protected Resource - Definition
	resources.Users.protected, err = getUsersResource(TableAccessProtected)
	if err != nil {
		return err
	}
	resources.Users.protected.metadata.Columns = buildColumns(usersColumns, TableAccessProtected)

	// Businesses - Public Resource - Relationships
	resources.Businesses.public.metadata.Relationships, err = buildBusinessesRelationships(resources, TableAccessPublic)
	if err != nil {
		return err
	}

	// Businesses - Protected Resource - Relationships
	resources.Businesses.protected.metadata.Relationships, err = buildBusinessesRelationships(resources, TableAccessProtected)
	if err != nil {
		return err
	}

	// FarmFields - Public Resource - Relationships
	resources.FarmFields.public.metadata.Relationships, err = buildFarmFieldsRelationships(resources, TableAccessPublic)
	if err != nil {
		return err
	}

	// FarmFields - Protected Resource - Relationships
	resources.FarmFields.protected.metadata.Relationships, err = buildFarmFieldsRelationships(resources, TableAccessProtected)
	if err != nil {
		return err
	}

	// Users - Public Resource - Relationships
	resources.Users.public.metadata.Relationships, err = buildUsersRelationships(resources, TableAccessPublic)
	if err != nil {
		return err
	}

	// Users - Protected Resource - Relationships
	resources.Users.protected.metadata.Relationships, err = buildUsersRelationships(resources, TableAccessProtected)
	if err != nil {
		return err
	}
	return nil
}

func buildColumns(columns []columnDefinition, accessLevel TableAccess) map[string]querymodel.ColumnMetadata {
	cols := map[string]querymodel.ColumnMetadata{}
	for _, col := range columns {
		if accessLevel == TableAccessPublic && col.requiredAccess == TableAccessPublic {
			cols[col.metadata.Name] = col.metadata
			continue
		}

		if accessLevel == TableAccessProtected &&
			(col.requiredAccess == TableAccessPublic ||
				col.requiredAccess == TableAccessProtected) {
			cols[col.metadata.Name] = col.metadata
			continue
		}
	}
	return cols
}

// marshalProperty is a helper method to marshal an attribute and value to a json string buffer
func marshalProperty(buf *bytes.Buffer, isFirst bool, columnName string, value any) error {
	if !isFirst {
		buf.WriteByte(',')
	}

	buf.WriteString("\"")
	buf.WriteString(columnName)
	buf.WriteString("\":")

	v, err := json.Marshal(value)
	if err != nil {
		return err
	}

	buf.Write(v)
	return nil
}
