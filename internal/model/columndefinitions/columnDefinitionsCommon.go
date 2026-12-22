// GENERATED CODE
// see cmd/modelbuilder/
package columndefinitions

import (
	"time"

	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type AppInputType string
type AppDataType string

const (
	AppTypeString     AppInputType = "string"
	AppTypeInteger    AppInputType = "integer"
	AppTypeFloat      AppInputType = "float"
	AppTypeDate       AppInputType = "date"
	AppTypeEnum       AppInputType = "enum"
	AppTypeIdentifier AppInputType = "identifier"
	AppTypeLookup     AppInputType = "lookup"
	AppTypePoint      AppInputType = "point"
	AppTypeBool       AppInputType = "bool"
)

type AppColType interface {
	GetInputType() AppInputType
	GetDataType() AppDataType
}

type AppColTypeString struct {
	MaxLength int16
}

type AppColTypeBool struct{}

func (t AppColTypeBool) GetInputType() AppInputType {
	return AppTypeBool
}

func (t AppColTypeString) GetInputType() AppInputType {
	return AppTypeString
}

func (t AppColTypeBool) GetDataType() AppDataType {
	return AppDataType(AppTypeBool)
}

func (t AppColTypeString) GetDataType() AppDataType {
	return AppDataType(AppTypeString)
}

type AppColTypeInteger struct{}

func (t AppColTypeInteger) GetInputType() AppInputType {
	return AppTypeInteger
}

func (t AppColTypeInteger) GetDataType() AppDataType {
	return AppDataType(AppTypeInteger)
}

type AppColTypeFloat struct{}

func (t AppColTypeFloat) GetInputType() AppInputType {
	return AppTypeFloat
}

func (t AppColTypeFloat) GetDataType() AppDataType {
	return AppDataType(AppTypeFloat)
}

type AppColTypeDate struct{}

func (t AppColTypeDate) GetInputType() AppInputType {
	return AppTypeDate
}

func (t AppColTypeDate) GetDataType() AppDataType {
	return AppDataType(AppTypeDate)
}

type AppColTypePoint struct{}

func (t AppColTypePoint) GetInputType() AppInputType {
	return AppTypePoint
}

func (t AppColTypePoint) GetDataType() AppDataType {
	return AppDataType(AppTypePoint)
}

type AppColTypeIdentifier struct{}

func (t AppColTypeIdentifier) GetInputType() AppInputType {
	return AppTypeIdentifier
}

func (t AppColTypeIdentifier) GetDataType() AppDataType {
	return AppDataType(AppTypeIdentifier)
}

type AppColTypeEnum struct {
	TypeName string
	Options  []enums.EnumOption
}

func (t AppColTypeEnum) GetInputType() AppInputType {
	return AppTypeEnum
}

func (t AppColTypeEnum) GetDataType() AppDataType {
	return AppDataType(t.TypeName)
}

type AppColTypeLookup struct {
	TableName string
}

func (t AppColTypeLookup) GetInputType() AppInputType {
	return AppTypeLookup
}

func (t AppColTypeLookup) GetDataType() AppDataType {
	return AppDataType(AppTypeLookup)
}

type UiInputControlBuilder interface {
	StringInput(v *string) templ.Component
	DateInput(v *time.Time) templ.Component
	EnumInput(typeName string, options []enums.EnumOption, v *uint8) templ.Component
	IdentifierInput(v *string) templ.Component
	LookupInput(tableName string, v *string) templ.Component
	IntegerInput(v *int64) templ.Component
	FloatInput(v *float64) templ.Component
	PointInput(v *querymodel.Point) templ.Component
	BoolInput(v *bool) templ.Component
}

type UiTableCellBuilder interface {
	StringCell(v *string) templ.Component
	DateCell(v *time.Time) templ.Component
	EnumCell(v *string) templ.Component
	IdentifierCell(v *string) templ.Component
	LookupCell(v *string) templ.Component
	IntegerCell(v *int64) templ.Component
	FloatCell(v *float64) templ.Component
	PointCell(v *querymodel.Point) templ.Component
	BoolCell(v *bool) templ.Component
}

type Expansion struct {
	Path   string
	Select string
}

type TableColumn[T querymodel.TableModel] struct {
	DisplayName string
	Type        AppColType

	Path      string
	Expansion *Expansion

	BuildInput     func(T, UiInputControlBuilder) templ.Component
	BuildTableCell func(T, UiTableCellBuilder) templ.Component
}
