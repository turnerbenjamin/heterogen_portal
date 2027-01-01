package permissions

var routeDefinitions = map[AppRouteKey]RouteDefinition{
	GetAppRootPage: {
		key:         GetAppRootPage,
		permissions: GetAppRootPageRouteRequiredPermissions,
	},
	GetPublicJsonApi: {
		key:         GetPublicJsonApi,
		permissions: GetPublicJsonApiRouteRequiredPermissions,
	},
	GetSignInRedirect: {
		key:         GetSignInRedirect,
		permissions: GetSignInRedirectRouteRequiredPermissions,
	},
	GetSignOutRedirect: {
		key:         GetSignOutRedirect,
		permissions: GetSignOutRedirectRouteRequiredPermissions,
	},
	GetSignedOutPage: {
		key:         GetSignedOutPage,
		permissions: GetSignedOutPageRouteRequiredPermissions,
	},
	BusinessesAppAdminGridRoute: {
		key:         BusinessesAppAdminGridRoute,
		permissions: BusinessesAppAdminGridRouteRequiredPermissions,
	},
	SecurityRolesSysAdminGridRoute: {
		key:         SecurityRolesSysAdminGridRoute,
		permissions: SecurityRolesSysAdminGridRouteRequiredPermissions,
	},
	UsersAppAdminGridRoute: {
		key:         UsersAppAdminGridRoute,
		permissions: UsersAppAdminGridRouteRequiredPermissions,
	},
	BusinessesCreateFormRoute: {
		key:         BusinessesCreateFormRoute,
		permissions: BusinessesCreateFormRouteRequiredPermissions,
	},
	BusinessesReadEditFormRoute: {
		key:         BusinessesReadEditFormRoute,
		permissions: BusinessesReadEditFormRouteRequiredPermissions,
	},
	SecurityRolesCreateFormRoute: {
		key:         SecurityRolesCreateFormRoute,
		permissions: SecurityRolesCreateFormRouteRequiredPermissions,
	},
	SecurityRolesReadEditFormRoute: {
		key:         SecurityRolesReadEditFormRoute,
		permissions: SecurityRolesReadEditFormRouteRequiredPermissions,
	},
	UsersCreateFormRoute: {
		key:         UsersCreateFormRoute,
		permissions: UsersCreateFormRouteRequiredPermissions,
	},
	UsersReadEditFormRoute: {
		key:         UsersReadEditFormRoute,
		permissions: UsersReadEditFormRouteRequiredPermissions,
	},
}

// GetAppRootPageRouteRequiredPermissions
var GetAppRootPageRouteRequiredPermissions *PermissionGroup

// GetPublicJsonApiRouteRequiredPermissions
var GetPublicJsonApiRouteRequiredPermissions *PermissionGroup

// GetSignInRedirectRouteRequiredPermissions
var GetSignInRedirectRouteRequiredPermissions *PermissionGroup

// GetSignOutRedirectRouteRequiredPermissions
var GetSignOutRedirectRouteRequiredPermissions *PermissionGroup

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
