// GENERATED CODE
// see cmd/modelbuilder/
package routes

import "github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"

type FormMode uint8

const (
	FormModeUnauthorised FormMode = iota
	FormModeCreate
	FormModePublicRead
	FormModeProtectedRead
	FormModeEdit
)

type FormRoute struct {
	Key      permissions.AppRouteKey
	FormMode func(userPermissions permissions.PermissionsSet) FormMode
}

type FormRoutes struct {
	EntityDisplayName string
	ResourceRoot      string
	Create            FormRoute
	ReadEdit          FormRoute
}

// BusinessesFormRoutes
var BusinessesFormRoutes = FormRoutes{
	ResourceRoot:      "/businesses",
	EntityDisplayName: "Business",
	Create: FormRoute{
		Key: permissions.BusinessesCreateFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.BusinessesCreateFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}
			return FormModeCreate
		},
	},
	ReadEdit: FormRoute{
		Key: permissions.BusinessesReadEditFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.BusinessesReadEditFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}

			hasEditPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.BusinessesReadEditFormRouteEditPermissions,
			)

			hasReadProtectedPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.BusinessesReadEditFormRouteReadProtectedPermissions,
			)

			if hasEditPermission && hasReadProtectedPermission {
				return FormModeEdit
			}

			if hasReadProtectedPermission {
				return FormModeProtectedRead
			}

			return FormModePublicRead
		},
	},
}

// SecurityRolesFormRoutes
var SecurityRolesFormRoutes = FormRoutes{
	ResourceRoot:      "/security-roles",
	EntityDisplayName: "Security Role",
	Create: FormRoute{
		Key: permissions.SecurityRolesCreateFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.SecurityRolesCreateFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}
			return FormModeCreate
		},
	},
	ReadEdit: FormRoute{
		Key: permissions.SecurityRolesReadEditFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.SecurityRolesReadEditFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}

			hasEditPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.SecurityRolesReadEditFormRouteEditPermissions,
			)

			hasReadProtectedPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.SecurityRolesReadEditFormRouteReadProtectedPermissions,
			)

			if hasEditPermission && hasReadProtectedPermission {
				return FormModeEdit
			}

			if hasReadProtectedPermission {
				return FormModeProtectedRead
			}

			return FormModePublicRead
		},
	},
}

// UsersFormRoutes
var UsersFormRoutes = FormRoutes{
	ResourceRoot:      "/users",
	EntityDisplayName: "User",
	Create: FormRoute{
		Key: permissions.UsersCreateFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.UsersCreateFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}
			return FormModeCreate
		},
	},
	ReadEdit: FormRoute{
		Key: permissions.UsersReadEditFormRoute,
		FormMode: func(userPermissions permissions.PermissionsSet) FormMode {
			if !permissions.CheckUserPermission(
				userPermissions,
				permissions.UsersReadEditFormRouteRequiredPermissions,
			) {
				return FormModeUnauthorised
			}

			hasEditPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.UsersReadEditFormRouteEditPermissions,
			)

			hasReadProtectedPermission := permissions.CheckUserPermission(
				userPermissions,
				permissions.UsersReadEditFormRouteReadProtectedPermissions,
			)

			if hasEditPermission && hasReadProtectedPermission {
				return FormModeEdit
			}

			if hasReadProtectedPermission {
				return FormModeProtectedRead
			}

			return FormModePublicRead
		},
	},
}
