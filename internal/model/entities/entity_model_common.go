// GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
)

type ResourceType string

const (
	ResourceTypeAgency                   ResourceType = "agency"
	ResourceTypeBusinesses               ResourceType = "businesses"
	ResourceTypeFarmFields               ResourceType = "farm_fields"
	ResourceTypeMiscPermissionGrants     ResourceType = "misc_permission_grants"
	ResourceTypeMiscPermissions          ResourceType = "misc_permissions"
	ResourceTypeResourceColumns          ResourceType = "resource_columns"
	ResourceTypeResourcePermissionGrants ResourceType = "resource_permission_grants"
	ResourceTypeResourcePermissions      ResourceType = "resource_permissions"
	ResourceTypeResources                ResourceType = "resources"
	ResourceTypeSecurityRoles            ResourceType = "security_roles"
	ResourceTypeUsers                    ResourceType = "users"
	ResourceTypeUsersSecurityRoles       ResourceType = "users_security_roles"
)

type ResourcePermissionScope uint8

const (
	ResourcePermissionScopeNil    ResourcePermissionScope = 0
	ResourcePermissionScopeGlobal ResourcePermissionScope = 1
	ResourcePermissionScopeRecord ResourcePermissionScope = 2
)

type ResourcePermissionVerb uint8

const (
	ResourcePermissionVerbNil    ResourcePermissionVerb = 0
	ResourcePermissionVerbRead   ResourcePermissionVerb = 1
	ResourcePermissionVerbCreate ResourcePermissionVerb = 2
	ResourcePermissionVerbUpdate ResourcePermissionVerb = 3
	ResourcePermissionVerbDelete ResourcePermissionVerb = 4
)

type ResourcePermission struct {
	DisplayName string
	Resource    ResourceType
	Scope       ResourcePermissionScope
	Verb        ResourcePermissionVerb
}

type PermissionCollection struct {
	permissions map[ResourceType]map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission
}

func NewPermissionCollection(
	resourcePermissions []ResourcePermission,
) *PermissionCollection {
	pc := &PermissionCollection{
		permissions: make(
			map[ResourceType]map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission,
			len(resourcePermissions),
		),
	}

	for _, p := range resourcePermissions {
		pc.Add(p)
	}

	return pc
}

func (pc *PermissionCollection) Add(p ResourcePermission) {
	if _, exists := pc.permissions[p.Resource]; !exists {
		pc.permissions[p.Resource] = map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission{}
	}

	if _, exists := pc.permissions[p.Resource][p.Verb]; !exists {
		pc.permissions[p.Resource][p.Verb] = map[ResourcePermissionScope]ResourcePermission{}
	}

	pc.permissions[p.Resource][p.Verb][p.Scope] = p
}

func (pc *PermissionCollection) Get(
	resource ResourceType,
	verb ResourcePermissionVerb,
	scope ResourcePermissionScope,
) (ResourcePermission, bool) {
	if _, exists := pc.permissions[resource]; !exists {
		return ResourcePermission{}, false
	}

	if _, exists := pc.permissions[resource][verb]; !exists {
		return ResourcePermission{}, false
	}

	if _, exists := pc.permissions[resource][verb][scope]; !exists {
		return ResourcePermission{}, false
	}

	return pc.permissions[resource][verb][scope], true
}

func (pc *PermissionCollection) Has(
	resource ResourceType,
	verb ResourcePermissionVerb,
	scope ResourcePermissionScope,
) bool {
	_, exists := pc.Get(resource, verb, scope)
	return exists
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
