package permissions

type GridPermissionContext struct {
	permissions PermissionsSet
}

func (ps *GridPermissionContext) Has(
	resource ResourceType,
	scope ResourcePermissionScope,
) bool {
	switch scope {
	case ResourcePermissionScopeGlobal:
		switch resource {
		case ResourceTypeBusinesses:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyBusinessesReadGlobal)
		case ResourceTypeFarmFields:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyFarmFieldsReadGlobal)
		case ResourceTypeUsers:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyUsersReadGlobal)
		}
	case ResourcePermissionScopeRecord:
		switch resource {
		case ResourceTypeBusinesses:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyBusinessesReadRecord)
		case ResourceTypeFarmFields:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyFarmFieldsReadRecord)
		case ResourceTypeUsers:
			return ps.permissions.IncludesResourcePermission(ResourcePermissionKeyUsersReadRecord)
		}
	}
	return false
}

// BusinessesAppAdminGridRoute Grid Permission Context
var BusinessesAppAdminGridRouteGridPermissionContext = &GridPermissionContext{
	permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyBusinessesReadGlobal,
		},
		[]MiscPermissionKey{},
	),
}

// SecurityRolesSysAdminGridRoute Grid Permission Context
var SecurityRolesSysAdminGridRouteGridPermissionContext = &GridPermissionContext{
	permissions: NewPermissionsSet(
		[]ResourcePermissionKey{},
		[]MiscPermissionKey{
			MiscPermissionAssignSecurityRole,
		},
	),
}

// UsersAppAdminGridRoute Grid Permission Context
var UsersAppAdminGridRouteGridPermissionContext = &GridPermissionContext{
	permissions: NewPermissionsSet(
		[]ResourcePermissionKey{
			ResourcePermissionKeyUsersReadGlobal,
		},
		[]MiscPermissionKey{},
	),
}
