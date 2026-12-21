// GENERATED CODE
// see cmd/modelbuilder/
package enums

type EnumOption struct {
	DisplayName string
	Value       uint8
}

type Enum interface {
	String() (string, bool)
	Options() []EnumOption
}

type EnumBusinessesBusinessType uint8

const (
	EnumBusinessesBusinessTypeMerchant EnumBusinessesBusinessType = 1
	EnumBusinessesBusinessTypeGrower   EnumBusinessesBusinessType = 2
)

func (e EnumBusinessesBusinessType) String() (string, bool) {
	switch e {
	case 1:
		return "Merchant", true
	case 2:
		return "Grower", true
	default:
		return "", false
	}
}

var EnumBusinessesBusinessTypeOptions = []EnumOption{
	{
		DisplayName: "Merchant",
		Value:       1,
	},
	{
		DisplayName: "Grower",
		Value:       2,
	},
}

func (e EnumBusinessesBusinessType) Options() []EnumOption {
	return EnumBusinessesBusinessTypeOptions
}

type EnumResourcePermissionsScope uint8

const (
	EnumResourcePermissionsScopeGlobal EnumResourcePermissionsScope = 1
	EnumResourcePermissionsScopeRecord EnumResourcePermissionsScope = 2
)

func (e EnumResourcePermissionsScope) String() (string, bool) {
	switch e {
	case 1:
		return "Global", true
	case 2:
		return "Record", true
	default:
		return "", false
	}
}

var EnumResourcePermissionsScopeOptions = []EnumOption{
	{
		DisplayName: "Global",
		Value:       1,
	},
	{
		DisplayName: "Record",
		Value:       2,
	},
}

func (e EnumResourcePermissionsScope) Options() []EnumOption {
	return EnumResourcePermissionsScopeOptions
}

type EnumResourcePermissionsVerb uint8

const (
	EnumResourcePermissionsVerbRead   EnumResourcePermissionsVerb = 1
	EnumResourcePermissionsVerbCreate EnumResourcePermissionsVerb = 2
	EnumResourcePermissionsVerbUpdate EnumResourcePermissionsVerb = 3
	EnumResourcePermissionsVerbDelete EnumResourcePermissionsVerb = 4
)

func (e EnumResourcePermissionsVerb) String() (string, bool) {
	switch e {
	case 1:
		return "Read", true
	case 2:
		return "Create", true
	case 3:
		return "Update", true
	case 4:
		return "Delete", true
	default:
		return "", false
	}
}

var EnumResourcePermissionsVerbOptions = []EnumOption{
	{
		DisplayName: "Read",
		Value:       1,
	},
	{
		DisplayName: "Create",
		Value:       2,
	},
	{
		DisplayName: "Update",
		Value:       3,
	},
	{
		DisplayName: "Delete",
		Value:       4,
	},
}

func (e EnumResourcePermissionsVerb) Options() []EnumOption {
	return EnumResourcePermissionsVerbOptions
}

type EnumResourceTableType uint8

const (
	EnumResourceTableTypeEntity    EnumResourceTableType = 1
	EnumResourceTableTypeIntersect EnumResourceTableType = 2
)

func (e EnumResourceTableType) String() (string, bool) {
	switch e {
	case 1:
		return "Entity", true
	case 2:
		return "Intersect", true
	default:
		return "", false
	}
}

var EnumResourceTableTypeOptions = []EnumOption{
	{
		DisplayName: "Entity",
		Value:       1,
	},
	{
		DisplayName: "Intersect",
		Value:       2,
	},
}

func (e EnumResourceTableType) Options() []EnumOption {
	return EnumResourceTableTypeOptions
}
