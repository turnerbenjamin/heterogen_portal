// GENERATED CODE
// see cmd/modelbuilder/
package columndefinitions

import (
	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
)

var BusinessesAddressLine1Column = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Address Line 1",
	Path:        "address_line_1",
	Type: AppColTypeString{
		MaxLength: int16(255),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.AddressLine1
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.AddressLine1
		return b.StringCell(&v)
	},
}

var BusinessesAddressLine2Column = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Address Line 2",
	Path:        "address_line_2",
	Type: AppColTypeString{
		MaxLength: int16(255),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.AddressLine2
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.AddressLine2
		return b.StringCell(&v)
	},
}

var BusinessesBusinessTypeColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Business Type",
	Path:        "business_type",
	Type: AppColTypeEnum{
		TypeName: "EnumBusinessesBusinessType",
		Options:  enums.EnumBusinessesBusinessTypeOptions,
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.BusinessType
		_, exists := v.String()
		if !exists {
			return b.EnumInput("EnumBusinessesBusinessType", enums.EnumBusinessesBusinessTypeOptions, nil)
		}
		cv := uint8(v)
		return b.EnumInput("EnumBusinessesBusinessType", enums.EnumBusinessesBusinessTypeOptions, &cv)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.BusinessType
		label, exists := v.String()
		if !exists {
			return b.EnumCell(nil)
		}
		return b.EnumCell(&label)
	},
}

var BusinessesContactNumberColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Contact Number",
	Path:        "contact_number",
	Type: AppColTypeString{
		MaxLength: int16(50),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.ContactNumber
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.ContactNumber
		return b.StringCell(&v)
	},
}

var BusinessesCountryColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Country",
	Path:        "country",
	Type: AppColTypeString{
		MaxLength: int16(100),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Country
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Country
		return b.StringCell(&v)
	},
}

var BusinessesCountyColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "County",
	Path:        "county",
	Type: AppColTypeString{
		MaxLength: int16(100),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.County
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.County
		return b.StringCell(&v)
	},
}

var BusinessesCphNumberColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Cph Number",
	Path:        "cph_number",
	Type: AppColTypeString{
		MaxLength: int16(11),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.CphNumber
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.CphNumber
		return b.StringCell(&v)
	},
}

var BusinessesCreatedAtColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Created At",
	Path:        "created_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.CreatedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.CreatedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var BusinessesCreatedByIdColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Created By",
	Path:        "created_by_id",
	Expansion: &Expansion{
		Path:   "created_by",
		Select: "display_name",
	},
	Type: AppColTypeLookup{
		TableName: "users",
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		intermediateVal1 := r.CreatedBy
		if intermediateVal1 == nil {
			return b.StringInput(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		intermediateVal1 := r.CreatedBy
		if intermediateVal1 == nil {
			return b.StringCell(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringCell(&v)
	},
}

var BusinessesDescriptionColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Description",
	Path:        "description",
	Type: AppColTypeString{
		MaxLength: int16(4000),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Description
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Description
		return b.StringCell(&v)
	},
}

var BusinessesEmailAddressColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Email Address",
	Path:        "email_address",
	Type: AppColTypeString{
		MaxLength: int16(320),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.EmailAddress
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.EmailAddress
		return b.StringCell(&v)
	},
}

var BusinessesIdColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Id",
	Path:        "id",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierCell(&s)
	},
}

var BusinessesLocationColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Location",
	Path:        "location",
	Type:        AppColTypePoint{},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Location
		return b.PointInput(v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Location
		return b.PointCell(v)
	},
}

var BusinessesLogoUrlColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Logo Url",
	Path:        "logo_url",
	Type: AppColTypeString{
		MaxLength: int16(2048),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.LogoUrl
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.LogoUrl
		return b.StringCell(&v)
	},
}

var BusinessesModifiedAtColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Modified At",
	Path:        "modified_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.ModifiedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.ModifiedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var BusinessesModifiedByIdColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Modified By",
	Path:        "modified_by_id",
	Expansion: &Expansion{
		Path:   "modified_by",
		Select: "display_name",
	},
	Type: AppColTypeLookup{
		TableName: "users",
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		intermediateVal1 := r.ModifiedBy
		if intermediateVal1 == nil {
			return b.StringInput(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		intermediateVal1 := r.ModifiedBy
		if intermediateVal1 == nil {
			return b.StringCell(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringCell(&v)
	},
}

var BusinessesPostcodeColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Postcode",
	Path:        "postcode",
	Type: AppColTypeString{
		MaxLength: int16(20),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Postcode
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Postcode
		return b.StringCell(&v)
	},
}

var BusinessesReferenceColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Reference",
	Path:        "reference",
	Type: AppColTypeString{
		MaxLength: int16(8),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Reference
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Reference
		return b.StringCell(&v)
	},
}

var BusinessesTownColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Town",
	Path:        "town",
	Type: AppColTypeString{
		MaxLength: int16(100),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.Town
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.Town
		return b.StringCell(&v)
	},
}

var BusinessesTradingNameColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Trading Name",
	Path:        "trading_name",
	Type: AppColTypeString{
		MaxLength: int16(255),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.TradingName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.TradingName
		return b.StringCell(&v)
	},
}

var BusinessesWebsiteUrlColumn = TableColumn[*entities.BusinessesModel]{
	DisplayName: "Website Url",
	Path:        "website_url",
	Type: AppColTypeString{
		MaxLength: int16(2048),
	},
	BuildInput: func(r *entities.BusinessesModel, b UiInputControlBuilder) templ.Component {
		v := r.WebsiteUrl
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.BusinessesModel, b UiTableCellBuilder) templ.Component {
		v := r.WebsiteUrl
		return b.StringCell(&v)
	},
}
