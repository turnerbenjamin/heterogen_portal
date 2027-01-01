package permissions

const maxRoutePermissionsOffset = 13
const routePermissionsBlockCount = (maxRoutePermissionsOffset / blockWidth) + 1

type RoutePermissionSet struct {
	Version     string
	permissions [routePermissionsBlockCount]uint64
}

func NewRoutePermissionSet(
	userPermissions PermissionsSet,
) RoutePermissionSet {
	s := RoutePermissionSet{
		Version: permissionSetVersion,
	}

	for rOffset, routeDefinition := range routeDefinitions {
		if !CheckUserPermission(
			userPermissions,
			routeDefinition.permissions,
		) {
			continue
		}

		b := rOffset / blockWidth
		s.permissions[b] = s.permissions[b] | 1<<(rOffset%blockWidth)
	}

	return s
}

func (ps RoutePermissionSet) Has(routeKey AppRouteKey) bool {
	b := routeKey / blockWidth
	m := uint64(1) << (routeKey % blockWidth)
	return (m & ps.permissions[b]) > uint64(0)
}

func CheckUserPermission(
	userPermissions PermissionsSet,
	permissionGroup *PermissionGroup,
) bool {
	if permissionGroup == nil {
		return true
	}

	switch permissionGroup.LogicalOperator {
	case LogicalOperatorAnd:
		hasTopLevelPermissions := userPermissions.IncludesAll(permissionGroup.Permissions)
		if !hasTopLevelPermissions {
			return false
		}

		if len(permissionGroup.NestedGroups) > 0 {
			for _, ng := range permissionGroup.NestedGroups {
				if !CheckUserPermission(userPermissions, ng) {
					return false
				}
			}
		}

		return true

	case LogicalOperatorOr:
		hasTopLevelPermission := userPermissions.IncludesAny(permissionGroup.Permissions)
		if !hasTopLevelPermission {
			return true
		}

		if len(permissionGroup.NestedGroups) > 0 {
			for _, ng := range permissionGroup.NestedGroups {
				if CheckUserPermission(userPermissions, ng) {
					return true
				}
			}
		}

		return false

	default:
		panic("unable to determine route permissions: invalid logical operator")
	}
}

func (ps RoutePermissionSet) Equals(other RoutePermissionSet) bool {
	if ps.Version != other.Version {
		return false
	}

	for i := range routePermissionsBlockCount {
		if ps.permissions[i] != other.permissions[i] {
			return false
		}
	}

	return true
}

func (rps RoutePermissionSet) Validate() bool {
	return rps.Version == permissionSetVersion
}
