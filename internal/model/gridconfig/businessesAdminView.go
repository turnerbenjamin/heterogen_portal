// GENERATED CODE
// see cmd/modelbuilder/
package gridconfig

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
)

var BusinessesAdminView = GridConfig[*entities.BusinessesModel]{
	DisplayName:       "Business",
	PluralDisplayName: "Businesses",

	MainGridColumnsMap: map[string]columndefinitions.TableColumn[*entities.BusinessesModel]{
		"address_line_1": columndefinitions.BusinessesAddressLine1Column,
		"address_line_2": columndefinitions.BusinessesAddressLine2Column,
		"business_type":  columndefinitions.BusinessesBusinessTypeColumn,
		"contact_number": columndefinitions.BusinessesContactNumberColumn,
		"country":        columndefinitions.BusinessesCountryColumn,
		"county":         columndefinitions.BusinessesCountyColumn,
		"cph_number":     columndefinitions.BusinessesCphNumberColumn,
		"created_at":     columndefinitions.BusinessesCreatedAtColumn,
		"created_by_id":  columndefinitions.BusinessesCreatedByIdColumn,
		"description":    columndefinitions.BusinessesDescriptionColumn,
		"email_address":  columndefinitions.BusinessesEmailAddressColumn,
		"modified_at":    columndefinitions.BusinessesModifiedAtColumn,
		"modified_by_id": columndefinitions.BusinessesModifiedByIdColumn,
		"postcode":       columndefinitions.BusinessesPostcodeColumn,
		"reference":      columndefinitions.BusinessesReferenceColumn,
		"town":           columndefinitions.BusinessesTownColumn,
		"trading_name":   columndefinitions.BusinessesTradingNameColumn,
	},

	MainGridColumns: []columndefinitions.TableColumn[*entities.BusinessesModel]{
		columndefinitions.BusinessesAddressLine1Column,
		columndefinitions.BusinessesAddressLine2Column,
		columndefinitions.BusinessesBusinessTypeColumn,
		columndefinitions.BusinessesContactNumberColumn,
		columndefinitions.BusinessesCountryColumn,
		columndefinitions.BusinessesCountyColumn,
		columndefinitions.BusinessesCphNumberColumn,
		columndefinitions.BusinessesCreatedAtColumn,
		columndefinitions.BusinessesCreatedByIdColumn,
		columndefinitions.BusinessesDescriptionColumn,
		columndefinitions.BusinessesEmailAddressColumn,
		columndefinitions.BusinessesModifiedAtColumn,
		columndefinitions.BusinessesModifiedByIdColumn,
		columndefinitions.BusinessesPostcodeColumn,
		columndefinitions.BusinessesReferenceColumn,
		columndefinitions.BusinessesTownColumn,
		columndefinitions.BusinessesTradingNameColumn,
	},

	EnumTypes: []columndefinitions.AppColTypeEnum{
		{
			TypeName: "EnumBusinessesBusinessType",
			Options:  enums.EnumBusinessesBusinessTypeOptions,
		}},

	ResourcePermissions: []entities.ResourcePermission{
		entities.ResourcePermissionBusinessesReadGlobal,
	},

	DefaultSelect: []columndefinitions.TableColumn[*entities.BusinessesModel]{
		columndefinitions.BusinessesReferenceColumn,
		columndefinitions.BusinessesTradingNameColumn,
		columndefinitions.BusinessesBusinessTypeColumn,
		columndefinitions.BusinessesCountyColumn,
		columndefinitions.BusinessesCreatedByIdColumn,
	},
}
