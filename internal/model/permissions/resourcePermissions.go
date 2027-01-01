package permissions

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
	Key         string
	DisplayName string
	Resource    ResourceType
	Scope       ResourcePermissionScope
	Verb        ResourcePermissionVerb
}

// Business Table Resource Permissions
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

// Field Table Resource Permissions
var ResourcePermissionFarmFieldsCreateGlobal = ResourcePermission{
	DisplayName: "Farm Fields Create: Global",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbCreate,
}

var ResourcePermissionFarmFieldsCreateRecord = ResourcePermission{
	DisplayName: "Farm Fields Create: Record",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbCreate,
}

var ResourcePermissionFarmFieldsDeleteGlobal = ResourcePermission{
	DisplayName: "Farm Fields Delete: Global",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionFarmFieldsDeleteRecord = ResourcePermission{
	DisplayName: "Farm Fields Delete: Record",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionFarmFieldsReadGlobal = ResourcePermission{
	DisplayName: "Farm Fields Read: Global",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionFarmFieldsReadRecord = ResourcePermission{
	DisplayName: "Farm Fields Read: Record",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionFarmFieldsUpdateGlobal = ResourcePermission{
	DisplayName: "Farm Fields Update: Global",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbUpdate,
}

var ResourcePermissionFarmFieldsUpdateRecord = ResourcePermission{
	DisplayName: "Farm Fields Update: Record",
	Resource:    ResourceTypeFarmFields,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbUpdate,
}

// User Table Resource Permissions
var ResourcePermissionUsersCreateGlobal = ResourcePermission{
	DisplayName: "Users Create: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbCreate,
}

var ResourcePermissionUsersDeleteGlobal = ResourcePermission{
	DisplayName: "Users Delete: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionUsersDeleteRecord = ResourcePermission{
	DisplayName: "Users Delete: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbDelete,
}

var ResourcePermissionUsersReadGlobal = ResourcePermission{
	DisplayName: "Users Read: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionUsersReadRecord = ResourcePermission{
	DisplayName: "Users Read: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbRead,
}

var ResourcePermissionUsersUpdateGlobal = ResourcePermission{
	DisplayName: "Users Update: Global",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeGlobal,
	Verb:        ResourcePermissionVerbUpdate,
}

var ResourcePermissionUsersUpdateRecord = ResourcePermission{
	DisplayName: "Users Update: Record",
	Resource:    ResourceTypeUsers,
	Scope:       ResourcePermissionScopeRecord,
	Verb:        ResourcePermissionVerbUpdate,
}
