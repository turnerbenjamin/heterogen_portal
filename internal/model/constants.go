// GENERATED CODE
// see cmd/modelbuilder/
package model

type DataType string

const (
	DataTypeString DataType = "string"
	DataTypeNumber DataType = "number"
	DataTypeEnum   DataType = "enum"
	DataTypeTime   DataType = "time"
	DataTypePoint  DataType = "point"
)

// Constants representing column names in the database
const (
	ColAgencyRecordId   = "record_id"
	ColAgencyResourceId = "resource_id"
	ColAgencyUserId     = "user_id"

	ColBusinessesAddressLine1  = "address_line_1"
	ColBusinessesAddressLine2  = "address_line_2"
	ColBusinessesBusinessType  = "business_type"
	ColBusinessesContactNumber = "contact_number"
	ColBusinessesCountry       = "country"
	ColBusinessesCounty        = "county"
	ColBusinessesCphNumber     = "cph_number"
	ColBusinessesCreatedAt     = "created_at"
	ColBusinessesCreatedById   = "created_by_id"
	ColBusinessesDescription   = "description"
	ColBusinessesEmailAddress  = "email_address"
	ColBusinessesId            = "id"
	ColBusinessesLocation      = "location"
	ColBusinessesLogoUrl       = "logo_url"
	ColBusinessesModifiedAt    = "modified_at"
	ColBusinessesModifiedById  = "modified_by_id"
	ColBusinessesPostcode      = "postcode"
	ColBusinessesReference     = "reference"
	ColBusinessesTown          = "town"
	ColBusinessesTradingName   = "trading_name"
	ColBusinessesWebsiteUrl    = "website_url"

	ColFarmFieldsBusinessId   = "business_id"
	ColFarmFieldsCreatedAt    = "created_at"
	ColFarmFieldsCreatedById  = "created_by_id"
	ColFarmFieldsId           = "id"
	ColFarmFieldsLocation     = "location"
	ColFarmFieldsModifiedAt   = "modified_at"
	ColFarmFieldsModifiedById = "modified_by_id"
	ColFarmFieldsReference    = "reference"

	ColMiscPermissionGrantsGrantedAt        = "granted_at"
	ColMiscPermissionGrantsGrantedById      = "granted_by_id"
	ColMiscPermissionGrantsMiscPermissionId = "misc_permission_id"
	ColMiscPermissionGrantsSecurityRoleId   = "security_role_id"

	ColMiscPermissionsDisplayName = "display_name"
	ColMiscPermissionsId          = "id"
	ColMiscPermissionsOffset      = "offset"

	ColResourceColumnsColumnName  = "column_name"
	ColResourceColumnsDisplayName = "display_name"
	ColResourceColumnsResourceId  = "resource_id"

	ColResourcePermissionGrantsGrantedAt            = "granted_at"
	ColResourcePermissionGrantsGrantedById          = "granted_by_id"
	ColResourcePermissionGrantsResourcePermissionId = "resource_permission_id"
	ColResourcePermissionGrantsSecurityRoleId       = "security_role_id"

	ColResourcePermissionsDisplayName = "display_name"
	ColResourcePermissionsId          = "id"
	ColResourcePermissionsOffset      = "offset"
	ColResourcePermissionsResourceId  = "resource_id"
	ColResourcePermissionsScope       = "scope"
	ColResourcePermissionsVerb        = "verb"

	ColResourcesAgencyColumnName  = "agency_column_name"
	ColResourcesAgencyResourceId  = "agency_resource_id"
	ColResourcesDisplayName       = "display_name"
	ColResourcesId                = "id"
	ColResourcesPluralName        = "plural_name"
	ColResourcesPrimaryColumnName = "primary_column_name"
	ColResourcesSchemaName        = "schema_name"
	ColResourcesTableName         = "table_name"
	ColResourcesTableType         = "table_type"

	ColSecurityRolesCreatedAt    = "created_at"
	ColSecurityRolesCreatedById  = "created_by_id"
	ColSecurityRolesDisplayName  = "display_name"
	ColSecurityRolesId           = "id"
	ColSecurityRolesIsSystem     = "is_system"
	ColSecurityRolesModifiedAt   = "modified_at"
	ColSecurityRolesModifiedById = "modified_by_id"

	ColUsersCreatedAt    = "created_at"
	ColUsersCreatedById  = "created_by_id"
	ColUsersDisplayName  = "display_name"
	ColUsersEmailAddress = "email_address"
	ColUsersFamilyName   = "family_name"
	ColUsersGivenName    = "given_name"
	ColUsersId           = "id"
	ColUsersModifiedAt   = "modified_at"
	ColUsersModifiedById = "modified_by_id"
	ColUsersOid          = "oid"

	ColUsersSecurityRolesGrantedAt      = "granted_at"
	ColUsersSecurityRolesGrantedById    = "granted_by_id"
	ColUsersSecurityRolesSecurityRoleId = "security_role_id"
	ColUsersSecurityRolesUserId         = "user_id"
)

// Constants representing column display names in the database
const (
	ColDisplayNameAgencyRecordId   = "Record Id"
	ColDisplayNameAgencyResourceId = "Resource Id"
	ColDisplayNameAgencyUserId     = "User Id"

	ColDisplayNameBusinessesAddressLine1  = "Address Line 1"
	ColDisplayNameBusinessesAddressLine2  = "Address Line 2"
	ColDisplayNameBusinessesBusinessType  = "Business Type"
	ColDisplayNameBusinessesContactNumber = "Contact Number"
	ColDisplayNameBusinessesCountry       = "Country"
	ColDisplayNameBusinessesCounty        = "County"
	ColDisplayNameBusinessesCphNumber     = "Cph Number"
	ColDisplayNameBusinessesCreatedAt     = "Created At"
	ColDisplayNameBusinessesCreatedById   = "Created By Id"
	ColDisplayNameBusinessesDescription   = "Description"
	ColDisplayNameBusinessesEmailAddress  = "Email Address"
	ColDisplayNameBusinessesId            = "Id"
	ColDisplayNameBusinessesLocation      = "Location"
	ColDisplayNameBusinessesLogoUrl       = "Logo Url"
	ColDisplayNameBusinessesModifiedAt    = "Modified At"
	ColDisplayNameBusinessesModifiedById  = "Modified By Id"
	ColDisplayNameBusinessesPostcode      = "Postcode"
	ColDisplayNameBusinessesReference     = "Reference"
	ColDisplayNameBusinessesTown          = "Town"
	ColDisplayNameBusinessesTradingName   = "Trading Name"
	ColDisplayNameBusinessesWebsiteUrl    = "Website Url"

	ColDisplayNameFarmFieldsBusinessId   = "Business Id"
	ColDisplayNameFarmFieldsCreatedAt    = "Created At"
	ColDisplayNameFarmFieldsCreatedById  = "Created By Id"
	ColDisplayNameFarmFieldsId           = "Id"
	ColDisplayNameFarmFieldsLocation     = "Location"
	ColDisplayNameFarmFieldsModifiedAt   = "Modified At"
	ColDisplayNameFarmFieldsModifiedById = "Modified By Id"
	ColDisplayNameFarmFieldsReference    = "Reference"

	ColDisplayNameMiscPermissionGrantsGrantedAt        = "Granted At"
	ColDisplayNameMiscPermissionGrantsGrantedById      = "Granted By Id"
	ColDisplayNameMiscPermissionGrantsMiscPermissionId = "Misc Permission Id"
	ColDisplayNameMiscPermissionGrantsSecurityRoleId   = "Security Role Id"

	ColDisplayNameMiscPermissionsDisplayName = "Display Name"
	ColDisplayNameMiscPermissionsId          = "Id"
	ColDisplayNameMiscPermissionsOffset      = "Offset"

	ColDisplayNameResourceColumnsColumnName  = "Column Name"
	ColDisplayNameResourceColumnsDisplayName = "Display Name"
	ColDisplayNameResourceColumnsResourceId  = "Resource Id"

	ColDisplayNameResourcePermissionGrantsGrantedAt            = "Granted At"
	ColDisplayNameResourcePermissionGrantsGrantedById          = "Granted By Id"
	ColDisplayNameResourcePermissionGrantsResourcePermissionId = "Resource Permission Id"
	ColDisplayNameResourcePermissionGrantsSecurityRoleId       = "Security Role Id"

	ColDisplayNameResourcePermissionsDisplayName = "Display Name"
	ColDisplayNameResourcePermissionsId          = "Id"
	ColDisplayNameResourcePermissionsOffset      = "Offset"
	ColDisplayNameResourcePermissionsResourceId  = "Resource Id"
	ColDisplayNameResourcePermissionsScope       = "Scope"
	ColDisplayNameResourcePermissionsVerb        = "Verb"

	ColDisplayNameResourcesAgencyColumnName  = "Agency Column Name"
	ColDisplayNameResourcesAgencyResourceId  = "Agency Resource Id"
	ColDisplayNameResourcesDisplayName       = "Display Name"
	ColDisplayNameResourcesId                = "Id"
	ColDisplayNameResourcesPluralName        = "Plural Name"
	ColDisplayNameResourcesPrimaryColumnName = "Primary Column Name"
	ColDisplayNameResourcesSchemaName        = "Schema Name"
	ColDisplayNameResourcesTableName         = "Table Name"
	ColDisplayNameResourcesTableType         = "Table Type"

	ColDisplayNameSecurityRolesCreatedAt    = "Created At"
	ColDisplayNameSecurityRolesCreatedById  = "Created By Id"
	ColDisplayNameSecurityRolesDisplayName  = "Display Name"
	ColDisplayNameSecurityRolesId           = "Id"
	ColDisplayNameSecurityRolesIsSystem     = "Is System"
	ColDisplayNameSecurityRolesModifiedAt   = "Modified At"
	ColDisplayNameSecurityRolesModifiedById = "Modified By Id"

	ColDisplayNameUsersCreatedAt    = "Created At"
	ColDisplayNameUsersCreatedById  = "Created By Id"
	ColDisplayNameUsersDisplayName  = "Display Name"
	ColDisplayNameUsersEmailAddress = "Email Address"
	ColDisplayNameUsersFamilyName   = "Family Name"
	ColDisplayNameUsersGivenName    = "Given Name"
	ColDisplayNameUsersId           = "Id"
	ColDisplayNameUsersModifiedAt   = "Modified At"
	ColDisplayNameUsersModifiedById = "Modified By Id"
	ColDisplayNameUsersOid          = "Oid"

	ColDisplayNameUsersSecurityRolesGrantedAt      = "Granted At"
	ColDisplayNameUsersSecurityRolesGrantedById    = "Granted By Id"
	ColDisplayNameUsersSecurityRolesSecurityRoleId = "Security Role Id"
	ColDisplayNameUsersSecurityRolesUserId         = "User Id"
)

// Constants representing relationship columns names
const (
	RelColAgencyResourceId = "resource_id"
	RelColAgencyUserId     = "user_id"

	RelColBusinessesCreatedById  = "created_by_id"
	RelColBusinessesModifiedById = "modified_by_id"

	RelColFarmFieldsBusinessId   = "business_id"
	RelColFarmFieldsCreatedById  = "created_by_id"
	RelColFarmFieldsModifiedById = "modified_by_id"

	RelColMiscPermissionGrantsGrantedById      = "granted_by_id"
	RelColMiscPermissionGrantsMiscPermissionId = "misc_permission_id"
	RelColMiscPermissionGrantsSecurityRoleId   = "security_role_id"

	RelColResourceColumnsResourceId = "resource_id"

	RelColResourcePermissionGrantsGrantedById          = "granted_by_id"
	RelColResourcePermissionGrantsResourcePermissionId = "resource_permission_id"
	RelColResourcePermissionGrantsSecurityRoleId       = "security_role_id"

	RelColResourcePermissionsResourceId = "resource_id"

	RelColResourcesAgencyResourceId = "agency_resource_id"

	RelColSecurityRolesCreatedById  = "created_by_id"
	RelColSecurityRolesModifiedById = "modified_by_id"

	RelColUsersCreatedById  = "created_by_id"
	RelColUsersModifiedById = "modified_by_id"

	RelColUsersSecurityRolesGrantedById    = "granted_by_id"
	RelColUsersSecurityRolesSecurityRoleId = "security_role_id"
	RelColUsersSecurityRolesUserId         = "user_id"
)

// Constants representing relationship columns display names
const (
	RelColDisplayNameAgencyResourceId = "Resource"
	RelColDisplayNameAgencyUserId     = "User"

	RelColDisplayNameBusinessesCreatedById  = "Created By"
	RelColDisplayNameBusinessesModifiedById = "Modified By"

	RelColDisplayNameFarmFieldsBusinessId   = "Business"
	RelColDisplayNameFarmFieldsCreatedById  = "Created By"
	RelColDisplayNameFarmFieldsModifiedById = "Modified By"

	RelColDisplayNameMiscPermissionGrantsGrantedById      = "Granted By"
	RelColDisplayNameMiscPermissionGrantsMiscPermissionId = "Misc Permission"
	RelColDisplayNameMiscPermissionGrantsSecurityRoleId   = "Security Role"

	RelColDisplayNameResourceColumnsResourceId = "Resource"

	RelColDisplayNameResourcePermissionGrantsGrantedById          = "Granted By"
	RelColDisplayNameResourcePermissionGrantsResourcePermissionId = "Resource Permission"
	RelColDisplayNameResourcePermissionGrantsSecurityRoleId       = "Security Role"

	RelColDisplayNameResourcePermissionsResourceId = "Resource"

	RelColDisplayNameResourcesAgencyResourceId = "Agency Resource"

	RelColDisplayNameSecurityRolesCreatedById  = "Created By"
	RelColDisplayNameSecurityRolesModifiedById = "Modified By"

	RelColDisplayNameUsersCreatedById  = "Created By"
	RelColDisplayNameUsersModifiedById = "Modified By"

	RelColDisplayNameUsersSecurityRolesGrantedById    = "Granted By"
	RelColDisplayNameUsersSecurityRolesSecurityRoleId = "Security Role"
	RelColDisplayNameUsersSecurityRolesUserId         = "User"
)

// Constants representing column max lengths
const (
	MaxLenBusinessesAddressLine1         = 255
	MaxLenBusinessesAddressLine2         = 255
	MaxLenBusinessesContactNumber        = 50
	MaxLenBusinessesCountry              = 100
	MaxLenBusinessesCounty               = 100
	MaxLenBusinessesCphNumber            = 11
	MaxLenBusinessesDescription          = 4000
	MaxLenBusinessesEmailAddress         = 320
	MaxLenBusinessesLogoUrl              = 2048
	MaxLenBusinessesPostcode             = 20
	MaxLenBusinessesReference            = 8
	MaxLenBusinessesTown                 = 100
	MaxLenBusinessesTradingName          = 255
	MaxLenBusinessesWebsiteUrl           = 2048
	MaxLenFarmFieldsReference            = 255
	MaxLenMiscPermissionsDisplayName     = 128
	MaxLenResourceColumnsColumnName      = 128
	MaxLenResourceColumnsDisplayName     = 128
	MaxLenResourcePermissionsDisplayName = 128
	MaxLenResourcesAgencyColumnName      = 128
	MaxLenResourcesDisplayName           = 50
	MaxLenResourcesPluralName            = 50
	MaxLenResourcesPrimaryColumnName     = 256
	MaxLenResourcesSchemaName            = 50
	MaxLenResourcesTableName             = 50
	MaxLenSecurityRolesDisplayName       = 128
	MaxLenUsersDisplayName               = 128
	MaxLenUsersEmailAddress              = 320
	MaxLenUsersFamilyName                = 64
	MaxLenUsersGivenName                 = 64
)
