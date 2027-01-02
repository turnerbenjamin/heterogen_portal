package permissions

const permissionSetVersion = "7574ad31f5e7851500eb22463abf286b19c88af1353e0c70c1b0857495a293cf"

type MiscPermissionKey int16

type ResourcePermissionKey int16

type AppRouteKey int16

type LogicalOperator uint16

const (
	LogicalOperatorNil LogicalOperator = iota
	LogicalOperatorAnd
	LogicalOperatorOr
)

type PermissionGroup struct {
	LogicalOperator LogicalOperator
	NestedGroups    []*PermissionGroup
	Permissions     PermissionsSet
}

type RouteDefinition struct {
	key                     AppRouteKey
	doRequireAuthentication bool
	permissions             *PermissionGroup
}

// Misc Permissions
const (
	MiscPermissionAssignSecurityRole MiscPermissionKey = 0
)

// Resource Permissions
const (
	ResourcePermissionKeyUsersReadGlobal        ResourcePermissionKey = 0
	ResourcePermissionKeyUsersReadRecord        ResourcePermissionKey = 1
	ResourcePermissionKeyUsersCreateGlobal      ResourcePermissionKey = 2
	ResourcePermissionKeyUsersUpdateGlobal      ResourcePermissionKey = 3
	ResourcePermissionKeyUsersUpdateRecord      ResourcePermissionKey = 4
	ResourcePermissionKeyUsersDeleteGlobal      ResourcePermissionKey = 5
	ResourcePermissionKeyUsersDeleteRecord      ResourcePermissionKey = 6
	ResourcePermissionKeyBusinessesReadGlobal   ResourcePermissionKey = 7
	ResourcePermissionKeyBusinessesReadRecord   ResourcePermissionKey = 8
	ResourcePermissionKeyBusinessesCreateGlobal ResourcePermissionKey = 9
	ResourcePermissionKeyBusinessesUpdateGlobal ResourcePermissionKey = 10
	ResourcePermissionKeyBusinessesUpdateRecord ResourcePermissionKey = 11
	ResourcePermissionKeyBusinessesDeleteGlobal ResourcePermissionKey = 12
	ResourcePermissionKeyBusinessesDeleteRecord ResourcePermissionKey = 13
	ResourcePermissionKeyFarmFieldsReadGlobal   ResourcePermissionKey = 14
	ResourcePermissionKeyFarmFieldsReadRecord   ResourcePermissionKey = 15
	ResourcePermissionKeyFarmFieldsCreateGlobal ResourcePermissionKey = 16
	ResourcePermissionKeyFarmFieldsCreateRecord ResourcePermissionKey = 17
	ResourcePermissionKeyFarmFieldsUpdateGlobal ResourcePermissionKey = 18
	ResourcePermissionKeyFarmFieldsUpdateRecord ResourcePermissionKey = 19
	ResourcePermissionKeyFarmFieldsDeleteGlobal ResourcePermissionKey = 20
	ResourcePermissionKeyFarmFieldsDeleteRecord ResourcePermissionKey = 21
)

// App Route Keys
const (
	GetAppRootPage                 AppRouteKey = 0
	GetPublicJsonApi               AppRouteKey = 1
	GetSignInRedirect              AppRouteKey = 2
	GetSignOut                     AppRouteKey = 3
	GetSignedOutPage               AppRouteKey = 4
	BusinessesAppAdminGridRoute    AppRouteKey = 5
	SecurityRolesSysAdminGridRoute AppRouteKey = 6
	UsersAppAdminGridRoute         AppRouteKey = 7
	BusinessesCreateFormRoute      AppRouteKey = 8
	BusinessesReadEditFormRoute    AppRouteKey = 9
	SecurityRolesCreateFormRoute   AppRouteKey = 10
	SecurityRolesReadEditFormRoute AppRouteKey = 11
	UsersCreateFormRoute           AppRouteKey = 12
	UsersReadEditFormRoute         AppRouteKey = 13
)
