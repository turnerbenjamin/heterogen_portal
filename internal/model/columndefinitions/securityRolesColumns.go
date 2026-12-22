// GENERATED CODE
// see cmd/modelbuilder/
package columndefinitions

import (
	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
)

var SecurityRolesCreatedAtColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Created At",
	Path:        "created_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		v := r.CreatedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		v := r.CreatedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var SecurityRolesCreatedByIdColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Created By",
	Path:        "created_by_id",
	Expansion: &Expansion{
		Path:   "created_by",
		Select: "display_name",
	},
	Type: AppColTypeLookup{
		TableName: "users",
	},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		intermediateVal1 := r.CreatedBy
		if intermediateVal1 == nil {
			return b.StringInput(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		intermediateVal1 := r.CreatedBy
		if intermediateVal1 == nil {
			return b.StringCell(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringCell(&v)
	},
}

var SecurityRolesDisplayNameColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Display Name",
	Path:        "display_name",
	Type: AppColTypeString{
		MaxLength: int16(128),
	},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		v := r.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		v := r.DisplayName
		return b.StringCell(&v)
	},
}

var SecurityRolesIdColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Id",
	Path:        "id",
	Type:        AppColTypeIdentifier{},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierInput(&s)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		v := r.Id
		s := v.String()
		return b.IdentifierCell(&s)
	},
}

var SecurityRolesIsSystemColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Is System",
	Path:        "is_system",
	Type:        AppColTypeBool{},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		v := r.IsSystem
		return b.BoolInput(&v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		v := r.IsSystem
		return b.BoolCell(&v)
	},
}

var SecurityRolesModifiedAtColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Modified At",
	Path:        "modified_at",
	Type:        AppColTypeDate{},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		v := r.ModifiedAt
		return b.DateInput(v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		v := r.ModifiedAt
		if v == nil {
			return b.DateCell(nil)
		}
		return b.DateCell(v)
	},
}

var SecurityRolesModifiedByIdColumn = TableColumn[*entities.SecurityRolesModel]{
	DisplayName: "Modified By",
	Path:        "modified_by_id",
	Expansion: &Expansion{
		Path:   "modified_by",
		Select: "display_name",
	},
	Type: AppColTypeLookup{
		TableName: "users",
	},
	BuildInput: func(r *entities.SecurityRolesModel, b UiInputControlBuilder) templ.Component {
		intermediateVal1 := r.ModifiedBy
		if intermediateVal1 == nil {
			return b.StringInput(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringInput(&v)
	},
	BuildTableCell: func(r *entities.SecurityRolesModel, b UiTableCellBuilder) templ.Component {
		intermediateVal1 := r.ModifiedBy
		if intermediateVal1 == nil {
			return b.StringCell(nil)
		}

		v := intermediateVal1.DisplayName
		return b.StringCell(&v)
	},
}
