package tables

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
)

type ComparisonOperator struct {
	Operator       string
	DisplayName    string
	SupportedTypes map[columndefinitions.AppInputType]struct{}
	IsUnary        bool
}

var (
	ComparisonOperatorEmpty = &ComparisonOperator{
		Operator:    "empty",
		DisplayName: "Empty",
		IsUnary:     true,
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString:     {},
			columndefinitions.AppTypeInteger:    {},
			columndefinitions.AppTypeFloat:      {},
			columndefinitions.AppTypeDate:       {},
			columndefinitions.AppTypeEnum:       {},
			columndefinitions.AppTypeIdentifier: {},
			columndefinitions.AppTypeLookup:     {},
		},
	}

	ComparisonOperatorNotEmpty = &ComparisonOperator{
		Operator:    "notempty",
		DisplayName: "Not Empty",
		IsUnary:     true,
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString:     {},
			columndefinitions.AppTypeInteger:    {},
			columndefinitions.AppTypeFloat:      {},
			columndefinitions.AppTypeDate:       {},
			columndefinitions.AppTypeEnum:       {},
			columndefinitions.AppTypeIdentifier: {},
			columndefinitions.AppTypeLookup:     {},
		},
	}

	ComparisonOperatorEq = &ComparisonOperator{
		Operator:    "eq",
		DisplayName: "Equals",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString:     {},
			columndefinitions.AppTypeInteger:    {},
			columndefinitions.AppTypeFloat:      {},
			columndefinitions.AppTypeDate:       {},
			columndefinitions.AppTypeEnum:       {},
			columndefinitions.AppTypeIdentifier: {},
			columndefinitions.AppTypeLookup:     {},
		},
	}

	ComparisonOperatorNe = &ComparisonOperator{
		Operator:    "ne",
		DisplayName: "Not Equal",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString:     {},
			columndefinitions.AppTypeInteger:    {},
			columndefinitions.AppTypeFloat:      {},
			columndefinitions.AppTypeDate:       {},
			columndefinitions.AppTypeEnum:       {},
			columndefinitions.AppTypeIdentifier: {},
			columndefinitions.AppTypeLookup:     {},
		},
	}

	ComparisonOperatorGt = &ComparisonOperator{
		Operator:    "gt",
		DisplayName: "Greater Than",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeInteger: {},
			columndefinitions.AppTypeFloat:   {},
			columndefinitions.AppTypeDate:    {},
		},
	}

	ComparisonOperatorGe = &ComparisonOperator{
		Operator:    "ge",
		DisplayName: "Greater Than or Equal",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeInteger: {},
			columndefinitions.AppTypeFloat:   {},
			columndefinitions.AppTypeDate:    {},
		},
	}
	ComparisonOperatorLt = &ComparisonOperator{
		Operator:    "lt",
		DisplayName: "Less Than",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeInteger: {},
			columndefinitions.AppTypeFloat:   {},
			columndefinitions.AppTypeDate:    {},
		},
	}
	ComparisonOperatorLe = &ComparisonOperator{
		Operator:    "le",
		DisplayName: "Less Than or Equal",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeInteger: {},
			columndefinitions.AppTypeFloat:   {},
			columndefinitions.AppTypeDate:    {},
		},
	}
	ComparisonOperatorContains = &ComparisonOperator{
		Operator:    "contains",
		DisplayName: "Contains",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString: {},
		},
	}
	ComparisonOperatorStartsWith = &ComparisonOperator{
		Operator:    "startswith",
		DisplayName: "Starts With",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString: {},
		},
	}
	ComparisonOperatorEndsWith = &ComparisonOperator{
		Operator:    "endswith",
		DisplayName: "Ends With",
		SupportedTypes: map[columndefinitions.AppInputType]struct{}{
			columndefinitions.AppTypeString: {},
		},
	}

	ComparisonOperators = []*ComparisonOperator{
		ComparisonOperatorEmpty,
		ComparisonOperatorNotEmpty,
		ComparisonOperatorEq,
		ComparisonOperatorNe,
		ComparisonOperatorGt,
		ComparisonOperatorGe,
		ComparisonOperatorLt,
		ComparisonOperatorLe,
		ComparisonOperatorContains,
		ComparisonOperatorStartsWith,
		ComparisonOperatorEndsWith,
	}
)
