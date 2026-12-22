package tables

import (
	"fmt"
	"math"
	"time"

	"github.com/a-h/templ"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/querystack/querymodel"
	"github.com/turnerbenjamin/querystack/valuebuilder"
)

type FilterValue interface {
	BuildInput(columndefinitions.UiInputControlBuilder) templ.Component
}

type DateTimeValue struct {
	Column columndefinitions.AppColTypeDate
	Value  *time.Time
}

func (v DateTimeValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.DateInput(v.Value)
}

type FloatValue struct {
	Column columndefinitions.AppColTypeFloat
	Value  *float64
}

func (v FloatValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.FloatInput(v.Value)
}

type IntegerValue struct {
	Column columndefinitions.AppColTypeInteger
	Value  *int64
}

func (v IntegerValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.IntegerInput(v.Value)
}

type PointValue struct {
	Column columndefinitions.AppColTypePoint
	Value  *querymodel.Point
}

func (v PointValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.PointInput(v.Value)
}

type StringValue struct {
	Column columndefinitions.AppColTypeString
	Value  *string
}

func (v StringValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.StringInput(v.Value)
}

type IdentifierValue struct {
	Column columndefinitions.AppColTypeIdentifier
	Value  *string
}

func (v IdentifierValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.IdentifierInput(v.Value)
}

type LookupValue struct {
	Column columndefinitions.AppColTypeLookup
	Value  *string
}

func (v LookupValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.LookupInput(v.Column.TableName, v.Value)
}

type EnumValue struct {
	Column columndefinitions.AppColTypeEnum
	Value  *uint8
}

func (v EnumValue) BuildInput(b columndefinitions.UiInputControlBuilder) templ.Component {
	return b.EnumInput(v.Column.TypeName, v.Column.Options, v.Value)
}

func parseFilterValue[T querymodel.TableModel](
	column *columndefinitions.TableColumn[T],
	queryValue querymodel.Value,
) (FilterValue, error) {

	switch c := column.Type.(type) {

	case columndefinitions.AppColTypeDate:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return DateTimeValue{Value: nil, Column: c}, nil

		case valuebuilder.DateTimeValue:
			return DateTimeValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for date col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeFloat:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return FloatValue{Value: nil, Column: c}, nil

		case valuebuilder.FloatValue:
			return FloatValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for float col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeInteger:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return IntegerValue{Value: nil, Column: c}, nil

		case valuebuilder.IntValue:
			return IntegerValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for int col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypePoint:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return PointValue{Value: nil, Column: c}, nil

		case valuebuilder.PointValue:
			return PointValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for point col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeString:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return StringValue{Value: nil, Column: c}, nil

		case valuebuilder.StringValue:
			return StringValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for string col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeIdentifier:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return IdentifierValue{Value: nil, Column: c}, nil

		case valuebuilder.StringValue:
			return IdentifierValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for identifier col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeLookup:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return LookupValue{Value: nil, Column: c}, nil

		case valuebuilder.StringValue:
			return LookupValue{Value: &v.Value, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for lookup col: %d",
				v.Type(),
			)
		}

	case columndefinitions.AppColTypeEnum:
		switch v := queryValue.(type) {

		case valuebuilder.NullValue:
			return EnumValue{Value: nil, Column: c}, nil

		case valuebuilder.IntValue:
			if v.Value < 0 || v.Value > math.MaxUint8 {
				return nil, fmt.Errorf(
					"unable to parse filter value: enum value is out of range: %d",
					v.Type(),
				)
			}
			cv := uint8(v.Value)
			return EnumValue{Value: &cv, Column: c}, nil

		default:
			return nil, fmt.Errorf(
				"unable to parse filter value: invalid value type for lookup col: %d",
				v.Type(),
			)
		}
	default:
		{
			return nil, fmt.Errorf(
				"unable to parse filter value: unsupported app col type: %s",
				column.Type.GetInputType(),
			)
		}
	}
}
