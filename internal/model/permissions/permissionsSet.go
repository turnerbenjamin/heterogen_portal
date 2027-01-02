package permissions

const maxResourcePermissionOffset = 21
const maxMiscPermissionOffset = 0
const blockWidth = 64

const resourcePermissionsBlockCount = (maxResourcePermissionOffset / blockWidth) + 1
const miscPermissionsBlockCount = (maxMiscPermissionOffset / blockWidth) + 1

type PermissionsSet struct {
	Version             string
	ResourcePermissions [resourcePermissionsBlockCount]uint64
	MiscPermissions     [miscPermissionsBlockCount]uint64
}

func NewPermissionsSet(
	resourcePermissions []ResourcePermissionKey,
	miscPermissions []MiscPermissionKey,
) PermissionsSet {
	s := PermissionsSet{
		Version: permissionSetVersion,
	}

	for _, pOffset := range resourcePermissions {
		b := pOffset / blockWidth
		s.ResourcePermissions[b] = s.ResourcePermissions[b] | 1<<(pOffset%blockWidth)
	}

	for _, pOffset := range miscPermissions {
		b := pOffset / blockWidth
		s.MiscPermissions[b] = s.MiscPermissions[b] | 1<<(pOffset%blockWidth)
	}
	return s
}

func (ps PermissionsSet) Equals(other PermissionsSet) bool {
	if ps.Version != other.Version {
		return false
	}

	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	return true
}

func (ps PermissionsSet) IncludesAll(other PermissionsSet) bool {
	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i]&other.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.MiscPermissions[i]&other.MiscPermissions[i] != other.MiscPermissions[i] {
			return false
		}
	}

	return true
}

func (ps PermissionsSet) IncludesAny(other PermissionsSet) bool {
	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i]&other.ResourcePermissions[i] > 0 {
			return true
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.MiscPermissions[i]&other.MiscPermissions[i] > 0 {
			return true
		}
	}

	return false
}

func (ps PermissionsSet) IncludesResourcePermission(p ResourcePermissionKey) bool {
	b := p / blockWidth
	m := 1 << (p % blockWidth)

	return (ps.ResourcePermissions[b] & uint64(m)) > uint64(0)
}

func (ps PermissionsSet) Validate() bool {
	return ps.Version == permissionSetVersion
}
