// GENERATED CODE
// see cmd/modelbuilder/
package columndefinitions

import (
	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
)

var UsersCreatedAtColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Created At",
	Path:        "created_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.CreatedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.CreatedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var UsersCreatedByIdColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Created By Id",
	Path:        "created_by_id",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.CreatedById
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.CreatedById
		s := v.String()
		return b.IdentifierCell(&s)
	},
}

var UsersDisplayNameColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Display Name",
	Path:        "display_name",
	Type: AppColTypeString{
		MaxLength: int16(128),
	},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.DisplayName
		return b.StringCell(&v)
	},
}

var UsersEmailAddressColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Email Address",
	Path:        "email_address",
	Type: AppColTypeString{
		MaxLength: int16(320),
	},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.EmailAddress
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.EmailAddress
		return b.StringCell(&v)
	},
}

var UsersFamilyNameColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Family Name",
	Path:        "family_name",
	Type: AppColTypeString{
		MaxLength: int16(64),
	},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.FamilyName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.FamilyName
		return b.StringCell(&v)
	},
}

var UsersGivenNameColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Given Name",
	Path:        "given_name",
	Type: AppColTypeString{
		MaxLength: int16(64),
	},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.GivenName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.GivenName
		return b.StringCell(&v)
	},
}

var UsersIdColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Id",
	Path:        "id",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierCell(&s)
	},
}

var UsersModifiedAtColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Modified At",
	Path:        "modified_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.ModifiedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.ModifiedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var UsersModifiedByIdColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Modified By Id",
	Path:        "modified_by_id",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.ModifiedById
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.ModifiedById
		s := v.String()
		return b.IdentifierCell(&s)
	},
}

var UsersOidColumn = TableColumn[*entities.UsersModel]{
	DisplayName: "Oid",
	Path:        "oid",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.UsersModel, b UiInputControlBuilder) templ.Component {
		v := r.Oid
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.UsersModel, b UiTableCellBuilder) templ.Component {
		v := r.Oid
		s := v.String()
		return b.IdentifierCell(&s)
	},
}
