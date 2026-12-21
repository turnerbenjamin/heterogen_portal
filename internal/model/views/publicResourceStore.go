package views

import (
	"fmt"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type publicResourceStore struct{}

func NewPublicResourceStore() *publicResourceStore {
	return &publicResourceStore{}
}

func (s *publicResourceStore) GetResource(
	resourceName string,
) (querymodel.Resource, error) {
	switch resourceName {
	case "businesses":
		return BusinessesViewPublicSingleton, nil
	case "farm_fields":
		return FarmFieldsViewPublicSingleton, nil
	case "misc_permission_grants":
		return MiscPermissionGrantsViewPublicSingleton, nil
	case "misc_permissions":
		return MiscPermissionsViewPublicSingleton, nil
	case "resource_permission_grants":
		return ResourcePermissionGrantsViewPublicSingleton, nil
	case "resource_permissions":
		return ResourcePermissionsViewPublicSingleton, nil
	case "resources":
		return ResourcesViewPublicSingleton, nil
	case "security_roles":
		return SecurityRolesViewPublicSingleton, nil
	case "users":
		return UsersViewPublicSingleton, nil
	default:
		return nil, fmt.Errorf("unable to get resource: invalid resource name '%s'", resourceName)
	}
}
