package permissions

type RoutePermissionConfig struct {
	DoRequireAuthentication bool
	DoRequireAuthorisation  bool
	CheckUserPermission     func(userPermissions PermissionsSet) bool
}

func GetRoutePermissionConfig(key AppRouteKey) (RoutePermissionConfig, bool) {
	route, exists := routeDefinitions[key]
	if !exists {
		return RoutePermissionConfig{}, false
	}
	return RoutePermissionConfig{
		DoRequireAuthentication: route.doRequireAuthentication,
		DoRequireAuthorisation:  route.permissions != nil,
		CheckUserPermission: func(userPermissions PermissionsSet) bool {
			return CheckUserPermission(userPermissions, route.permissions)
		},
	}, true
}

var routeDefinitions = map[AppRouteKey]RouteDefinition{
	GetAppRootPage: {
		key:                     GetAppRootPage,
		permissions:             GetAppRootPageRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	GetPublicJsonApi: {
		key:                     GetPublicJsonApi,
		permissions:             GetPublicJsonApiRouteRequiredPermissions,
		doRequireAuthentication: false,
	},
	GetSignInRedirect: {
		key:                     GetSignInRedirect,
		permissions:             GetSignInRedirectRouteRequiredPermissions,
		doRequireAuthentication: false,
	},
	GetSignOut: {
		key:                     GetSignOut,
		permissions:             GetSignOutRouteRequiredPermissions,
		doRequireAuthentication: false,
	},
	GetSignedOutPage: {
		key:                     GetSignedOutPage,
		permissions:             GetSignedOutPageRouteRequiredPermissions,
		doRequireAuthentication: false,
	},
	BusinessesAppAdminGridRoute: {
		key:                     BusinessesAppAdminGridRoute,
		permissions:             BusinessesAppAdminGridRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	SecurityRolesSysAdminGridRoute: {
		key:                     SecurityRolesSysAdminGridRoute,
		permissions:             SecurityRolesSysAdminGridRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	UsersAppAdminGridRoute: {
		key:                     UsersAppAdminGridRoute,
		permissions:             UsersAppAdminGridRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	BusinessesCreateFormRoute: {
		key:                     BusinessesCreateFormRoute,
		permissions:             BusinessesCreateFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	BusinessesReadEditFormRoute: {
		key:                     BusinessesReadEditFormRoute,
		permissions:             BusinessesReadEditFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	SecurityRolesCreateFormRoute: {
		key:                     SecurityRolesCreateFormRoute,
		permissions:             SecurityRolesCreateFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	SecurityRolesReadEditFormRoute: {
		key:                     SecurityRolesReadEditFormRoute,
		permissions:             SecurityRolesReadEditFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	UsersCreateFormRoute: {
		key:                     UsersCreateFormRoute,
		permissions:             UsersCreateFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
	UsersReadEditFormRoute: {
		key:                     UsersReadEditFormRoute,
		permissions:             UsersReadEditFormRouteRequiredPermissions,
		doRequireAuthentication: true,
	},
}

// GetAppRootPageRouteRequiredPermissions
var GetAppRootPageRouteRequiredPermissions *PermissionGroup

// GetPublicJsonApiRouteRequiredPermissions
var GetPublicJsonApiRouteRequiredPermissions *PermissionGroup

// GetSignInRedirectRouteRequiredPermissions
var GetSignInRedirectRouteRequiredPermissions *PermissionGroup

// GetSignOutRouteRequiredPermissions
var GetSignOutRouteRequiredPermissions *PermissionGroup

// GetSignedOutPageRouteRequiredPermissions
var GetSignedOutPageRouteRequiredPermissions *PermissionGroup

// BusinessesAppAdminGridRouteRequiredPermissions
var BusinessesAppAdminGridRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyBusinessesReadGlobal,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// SecurityRolesSysAdminGridRouteRequiredPermissions
var SecurityRolesSysAdminGridRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{},
		[]MiscPermissionKey{
			MiscPermissionAssignSecurityRole,
		},
	),
	NestedGroups: []*PermissionGroup{},
}

// UsersAppAdminGridRouteRequiredPermissions
var UsersAppAdminGridRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyUsersReadGlobal,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// BusinessesCreateFormRouteRequiredPermissions
var BusinessesCreateFormRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyBusinessesCreateGlobal,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// BusinessesReadEditFormRouteRequiredPermissions
var BusinessesReadEditFormRouteRequiredPermissions *PermissionGroup

// SecurityRolesCreateFormRouteRequiredPermissions
var SecurityRolesCreateFormRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{},
		[]MiscPermissionKey{
			MiscPermissionAssignSecurityRole,
		},
	),
	NestedGroups: []*PermissionGroup{},
}

// SecurityRolesReadEditFormRouteRequiredPermissions
var SecurityRolesReadEditFormRouteRequiredPermissions *PermissionGroup

// UsersCreateFormRouteRequiredPermissions
var UsersCreateFormRouteRequiredPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyUsersCreateGlobal,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// UsersReadEditFormRouteRequiredPermissions
var UsersReadEditFormRouteRequiredPermissions *PermissionGroup

// BusinessesReadEditFormRouteReadProtectedPermissions
var BusinessesReadEditFormRouteReadProtectedPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorOr,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyBusinessesReadGlobal,
			ResourcePermissionKeyBusinessesReadRecord,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// BusinessesReadEditFormRouteEditPermissions
var BusinessesReadEditFormRouteEditPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorOr,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyBusinessesUpdateGlobal,
			ResourcePermissionKeyBusinessesUpdateRecord,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// SecurityRolesReadEditFormRouteReadProtectedPermissions
var SecurityRolesReadEditFormRouteReadProtectedPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{},
		[]MiscPermissionKey{
			MiscPermissionAssignSecurityRole,
		},
	),
	NestedGroups: []*PermissionGroup{},
}

// SecurityRolesReadEditFormRouteEditPermissions
var SecurityRolesReadEditFormRouteEditPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorAnd,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{},
		[]MiscPermissionKey{
			MiscPermissionAssignSecurityRole,
		},
	),
	NestedGroups: []*PermissionGroup{},
}

// UsersReadEditFormRouteReadProtectedPermissions
var UsersReadEditFormRouteReadProtectedPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorOr,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyUsersReadGlobal,
			ResourcePermissionKeyUsersReadRecord,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}

// UsersReadEditFormRouteEditPermissions
var UsersReadEditFormRouteEditPermissions = &PermissionGroup{
	LogicalOperator: LogicalOperatorOr,
	Permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyUsersUpdateGlobal,
			ResourcePermissionKeyUsersUpdateRecord,
		},
		[]MiscPermissionKey{},
	),
	NestedGroups: []*PermissionGroup{},
}
