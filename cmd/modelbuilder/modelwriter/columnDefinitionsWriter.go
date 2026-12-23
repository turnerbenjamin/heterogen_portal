package modelwriter

import (
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type Expansion struct {
	Path   string
	Select string
}

type columnDefinition struct {
	Identifier         string
	Name               string
	ValuePath          string
	FilterPath         string
	Expansion          *Expansion
	DisplayName        string
	PropertyName       string
	BuildInputFunc     string
	BuildTableCellFunc string
	AppColType         schemabuilder.AppColType
	Enums              []*schemabuilder.Enum
}

type columnDefinitionWriter struct {
	columnDefinitions     []*columnDefinition
	wtr                   *writer.Writer
	modelStructIdentifier string
}

type tableColumnDefinitionConfig struct {
	table          *schemabuilder.Table
	relatedColumns []string
}

func WriteColumnDefinitions(
	config builderconfig.BuilderConfig,
	path string,
	metadata *schemabuilder.Schema,
) (map[string][]*columnDefinition, error) {
	columnDefinitionDir := fmt.Sprintf("%s/columndefinitions/", path)
	if err := os.MkdirAll(filepath.Dir(columnDefinitionDir), 0o755); err != nil {
		return nil, err
	}

	o := map[string][]*columnDefinition{}

	// column definitions are used for grid configs only so only build for those
	// tables with a grid config
	tableConfigIdx := map[string]int{}
	tableConfigs := []tableColumnDefinitionConfig{}
	for _, d := range config.ResourceRouteDefinitions {
		// init table config if table not seen
		if _, exists := tableConfigIdx[d.TableName]; !exists {
			t, exists := metadata.TableData.Map[d.TableName]
			if !exists {
				return nil, fmt.Errorf(
					"unable to write column definitions: cannot find table '%s'",
					d.TableName,
				)
			}

			tableConfigIdx[d.TableName] = len(tableConfigs)
			tableConfigs = append(tableConfigs, tableColumnDefinitionConfig{
				table:          t,
				relatedColumns: make([]string, 0),
			})
		}

		c := tableConfigs[tableConfigIdx[d.TableName]]
		cols, err := writeColumnDefinitions(
			c,
			columnDefinitionDir,
		)
		if err != nil {
			return nil, err
		}
		o[d.TableName] = cols
	}

	// write common file with type defs and helper methods
	if len(tableConfigs) > 0 {
		if err := writeColumnDefinitionCommon(columnDefinitionDir); err != nil {
			return nil, err
		}
	}

	return o, nil
}

func writeColumnDefinitions(
	config tableColumnDefinitionConfig,
	columnDefinitionDir string,
) ([]*columnDefinition, error) {

	columnDefinitions, err := modelColumnDefs(config)
	if err != nil {
		return nil, err
	}

	w := &columnDefinitionWriter{
		columnDefinitions:     columnDefinitions,
		wtr:                   writer.New(),
		modelStructIdentifier: config.table.Identifiers.ModelStruct,
	}

	w.writePackageDefinition()
	if err := w.write(); err != nil {
		return nil, err
	}

	raw := w.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(fmt.Errorf("unable to write column definitions: %v", err))
	}

	filePath := fmt.Sprintf(
		"%s/%sColumns.go",
		columnDefinitionDir,
		config.table.Identifiers.CamelName,
	)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return columnDefinitions, nil
}

func modelColumnDefs(config tableColumnDefinitionConfig) ([]*columnDefinition, error) {
	// Build column definitions for all standard columns
	tableColumnDefinitions := []*columnDefinition{}
	for _, column := range config.table.ColumnData.Ordered {
		columnDefiniton, err := buildColumnDef(config.table, column.Name)
		if err != nil {
			return tableColumnDefinitions, err
		}
		tableColumnDefinitions = append(tableColumnDefinitions, columnDefiniton)
	}

	// Build columns definitions for any related Columns
	for _, path := range config.relatedColumns {
		columnDefiniton, err := buildColumnDef(config.table, path)
		if err != nil {
			return tableColumnDefinitions, err
		}
		tableColumnDefinitions = append(tableColumnDefinitions, columnDefiniton)
	}

	slices.SortFunc(
		tableColumnDefinitions,
		func(a *columnDefinition, b *columnDefinition) int {
			return strings.Compare(a.DisplayName, b.DisplayName)
		},
	)

	return tableColumnDefinitions, nil
}

func (w *columnDefinitionWriter) writePackageDefinition() {

	deps := []string{
		"github.com/a-h/templ",
		"github.com/turnerbenjamin/heterogen_portal/internal/model/entities",
	}

	doUseEnums := false
	for _, cd := range w.columnDefinitions {
		switch cd.AppColType.(type) {
		case schemabuilder.AppColTypeEnum:
			doUseEnums = true
			continue
		}
	}

	if doUseEnums {
		deps = append(deps, "github.com/turnerbenjamin/heterogen_portal/internal/model/enums")
	}

	w.wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package columndefinitions

import (
`)

	for _, dep := range deps {
		w.wtr.WriteLine("%s", writer.StrLit(dep))
	}

	w.wtr.WriteLine(")")
	w.wtr.NewLine()
}

func writeColumnDefinitionCommon(columnDefinitionDir string) error {
	wtr := writer.New()
	wtr.Write(`//GENERATED CODE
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
	AppTypeInteger     AppInputType = "integer"
	AppTypeFloat     AppInputType = "float"
	AppTypeDate       AppInputType = "date"
	AppTypeEnum       AppInputType = "enum"
	AppTypeIdentifier AppInputType = "identifier"
	AppTypeLookup     AppInputType = "lookup"
	AppTypePoint      AppInputType = "point"
	AppTypeBool      AppInputType = "bool"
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

type TableColumn[T querymodel.TableModel] struct{
	DisplayName string
	Type AppColType

	Path string
	Expansion *Expansion

	BuildInput func(T, UiInputControlBuilder) templ.Component
	BuildTableCell func(T, UiTableCellBuilder) templ.Component
}
`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(fmt.Errorf("unable to write column definition column: %v", err))
	}

	filePath := fmt.Sprintf("%s/columnDefinitionsCommon.go", columnDefinitionDir)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func (w *columnDefinitionWriter) write() error {

	// Write individual column definitions
	for _, colDef := range w.columnDefinitions {
		w.wtr.WriteLine(
			"var %s = TableColumn[*entities.%s]{",
			colDef.Identifier,
			w.modelStructIdentifier,
		)

		appType, err := w.writeTypeData(colDef.AppColType)
		if err != nil {
			return err
		}

		w.wtr.WriteLine("DisplayName: %s,", writer.StrLit(colDef.DisplayName))
		w.wtr.WriteLine("Path: %s,", writer.StrLit(colDef.ValuePath))
		if colDef.Expansion != nil {
			w.wtr.WriteLine("Expansion: &Expansion{")
			w.wtr.WriteLine("  Path: %s,", writer.StrLit(colDef.Expansion.Path))
			w.wtr.WriteLine("  Select: %s,", writer.StrLit(colDef.Expansion.Select))
			w.wtr.WriteLine("},")
		}
		w.wtr.WriteLine("Type: %s,", appType)
		w.wtr.WriteLine("BuildInput: %s,", colDef.BuildInputFunc)
		w.wtr.WriteLine("BuildTableCell: %s,", colDef.BuildTableCellFunc)
		w.wtr.WriteLine("}")
		w.wtr.NewLine()
	}

	return nil
}

func (w *columnDefinitionWriter) writeTypeData(
	appColType schemabuilder.AppColType,
) (string, error) {
	twtr := writer.New()

	switch t := appColType.(type) {

	case schemabuilder.AppColTypeString:
		twtr.WriteLine("AppColTypeString {")
		twtr.WriteLine("MaxLength: int16(%d),", t.MaxLenth)
		twtr.Write("}")

	case schemabuilder.AppColTypeInteger:
		twtr.Write("AppColTypeNumber {}")

	case schemabuilder.AppColTypeDate:
		twtr.Write("AppColTypeDate {}")

	case schemabuilder.AppColTypePoint:
		twtr.Write("AppColTypePoint {}")

	case schemabuilder.AppColTypeBool:
		twtr.Write("AppColTypeBool {}")

	case schemabuilder.AppColTypeIdentifier:
		twtr.Write("AppColTypeIdentifier {}")

	case schemabuilder.AppColTypeEnum:
		twtr.WriteLine("AppColTypeEnum {")
		twtr.WriteLine("TypeName: %s,", writer.StrLit(t.EnumData.TypeName))
		twtr.WriteLine("Options: enums.%s,", t.EnumData.OptionSetName)
		twtr.Write("}")

	case schemabuilder.AppColTypeLookup:
		twtr.WriteLine("AppColTypeLookup {")
		twtr.WriteLine("TableName: %s,", writer.StrLit(t.Relationship.RelatedTable.Name))
		twtr.Write("}")
	}

	return twtr.String(), nil
}

func buildColumnDef(
	table *schemabuilder.Table,
	columnPath string,
) (*columnDefinition, error) {
	pathComponents := strings.Split(columnPath, "/")
	if len(pathComponents) == 0 {
		return nil, fmt.Errorf("unable to build column def: invalid path: %s", columnPath)
	}

	endResource := table
	traversalSteps := []*schemabuilder.Relationship{}
	i := 0
	for i < (len(pathComponents) - 1) {
		intermediateComponent := pathComponents[i]

		var relationship *schemabuilder.Relationship = nil
		for _, r := range endResource.RelationshipData.ManyToOneRelationships {
			if r.ColumnName == intermediateComponent {
				relationship = r
				break
			}
		}

		if relationship == nil {
			return nil, fmt.Errorf("unable to find related table from col: %s", intermediateComponent)
		}
		endResource = relationship.RelatedTable
		traversalSteps = append(traversalSteps, relationship)

		i++
	}

	columnName := pathComponents[len(pathComponents)-1]
	colData, exists := endResource.ColumnData.Map[columnName]
	if !exists {
		return nil, fmt.Errorf("unable to find column data for: %s", columnName)
	}

	buildInputFuncVal, err := generateBuilderFunc(
		table,
		traversalSteps,
		colData,
		"UiInputControlBuilder",
		writeCallInputBuilder,
	)
	if err != nil {
		return nil, err
	}

	buildTableCellFuncVal, err := generateBuilderFunc(
		table,
		traversalSteps,
		colData,
		"UiTableCellBuilder",
		writeCallTableCellBuilder,
	)
	if err != nil {
		return nil, err
	}

	enums := make([]*schemabuilder.Enum, 0, len(table.Enums))
	for _, e := range table.Enums {
		enums = append(enums, e)
	}
	slices.SortFunc(enums, func(a *schemabuilder.Enum, b *schemabuilder.Enum) int {
		return strings.Compare(a.DbName, b.DbName)
	})

	return &columnDefinition{
		Name: columnName,
		Identifier: fmt.Sprintf(
			"%s%sColumn",
			writer.SnakeToPascal(table.Name),
			writer.SnakeToPascal(strings.ReplaceAll(columnPath, "/", "_")),
		),
		DisplayName:        buildColumnDisplayName(traversalSteps, colData),
		PropertyName:       colData.Identifiers.StructProperty,
		ValuePath:          columnPath,
		BuildInputFunc:     buildInputFuncVal,
		BuildTableCellFunc: buildTableCellFuncVal,
		AppColType:         colData.TypeData.AppType,
		Expansion:          buildExpansionStatement(pathComponents, colData),
		Enums:              enums,
	}, nil

}

func buildColumnDisplayName(
	traversalSteps []*schemabuilder.Relationship,
	column *schemabuilder.Column,
) string {
	if len(traversalSteps) == 0 {
		return getColumnDisplayName(column)
	}

	step := traversalSteps[0]
	return fmt.Sprintf(
		"%s (%s)",
		getColumnDisplayName(step.Column),
		buildColumnDisplayName(traversalSteps[1:], column),
	)
}

func getColumnDisplayName(column *schemabuilder.Column) string {
	switch c := column.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeLookup:
		return c.Relationship.ExpansionColumn.DisplayName
	default:
		return column.DisplayName
	}
}

func generateBuilderFunc(
	table *schemabuilder.Table,
	traversalSteps []*schemabuilder.Relationship,
	column *schemabuilder.Column,
	builderTypeName string,
	writeCallToBuilder func(
		w *writer.Writer,
		builderIdentifier string,
		valueIdentifier string,
		column *schemabuilder.Column,
		valueIsNil bool,
	) error,
) (string, error) {
	switch c := column.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeLookup:
		traversalSteps = append(traversalSteps, c.Relationship)
		column = c.Relationship.RelatedTable.PrimaryColumn
	}

	fwtr := writer.New()

	resourceId := "r"
	builderId := "b"
	valueId := "v"

	fwtr.WriteLine(
		"func(%s *entities.%s, %s %s) templ.Component {",
		resourceId,
		table.Identifiers.ModelStruct,
		builderId,
		builderTypeName,
	)

	for i, step := range traversalSteps {
		stepId := fmt.Sprintf("intermediateVal%d", i+1)
		fwtr.WriteLine(
			"%s := %s.%s",
			stepId,
			resourceId,
			step.ExpansionColumn.Identifiers.StructProperty,
		)
		fwtr.WriteLine("if %s == nil {", stepId)
		err := writeCallToBuilder(
			fwtr,
			builderId,
			valueId,
			column,
			true,
		)
		if err != nil {
			return "", err
		}
		fwtr.WriteLine("}")
		fwtr.NewLine()

		resourceId = stepId
	}

	fwtr.WriteLine("%s := %s.%s", valueId, resourceId, column.Identifiers.StructProperty)
	err := writeCallToBuilder(
		fwtr,
		builderId,
		valueId,
		column,
		false,
	)
	if err != nil {
		return "", err
	}

	fwtr.Write("}")

	return fwtr.String(), nil

}

func writeCallInputBuilder(
	w *writer.Writer,
	builderIdentifier string,
	valueIdentifier string,
	column *schemabuilder.Column,
	valueIsNil bool,
) error {
	switch c := column.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeString:
		if valueIsNil {
			w.WriteLine("return %s.StringInput(nil)", builderIdentifier)
			return nil
		}
		w.WriteLine("return %s.StringInput(&%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypeDate:
		if valueIsNil {
			w.WriteLine("return %s.DateInput(nil)", builderIdentifier)
			return nil
		}
		w.WriteLine(
			"return %s.DateInput(%s)",
			builderIdentifier,
			valueIdentifier,
		)
		return nil

	case schemabuilder.AppColTypeEnum:
		if valueIsNil {
			w.WriteLine(
				" return %s.EnumInput(%s, enums.%s, nil)",
				builderIdentifier,
				writer.StrLit(c.EnumData.TypeName),
				c.EnumData.OptionSetName,
			)
			return nil
		}

		w.WriteLine("_, exists := %s.String()", valueIdentifier)
		w.WriteLine("if !exists{")
		w.WriteLine(
			" return %s.EnumInput(%s, enums.%s, nil)",
			builderIdentifier,
			writer.StrLit(c.EnumData.TypeName),
			c.EnumData.OptionSetName,
		)
		w.WriteLine("}")
		w.WriteLine("cv := uint8(v)")
		w.WriteLine(
			" return %s.EnumInput(%s, enums.%s, &cv)",
			builderIdentifier,
			writer.StrLit(c.EnumData.TypeName),
			c.EnumData.OptionSetName,
		)
		return nil

	case schemabuilder.AppColTypeIdentifier:
		if valueIsNil {
			w.WriteLine("return %s.IdentifierInput(nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("s := %s.String()", valueIdentifier)
		w.WriteLine(
			"return %s.IdentifierInput(&s)",
			builderIdentifier,
		)
		return nil

	case schemabuilder.AppColTypeLookup:
		if valueIsNil {
			w.WriteLine("return %s.LookupInput(\"\", nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("s := %s.String()", valueIdentifier)
		w.WriteLine(
			"return %s.LookupInput(%s, &s)",
			builderIdentifier,
			writer.StrLit(c.Relationship.RelatedTableName),
		)
		return nil

	case schemabuilder.AppColTypeInteger:
		if valueIsNil {
			w.WriteLine("return %s.NumberInput(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.NumberInput(&%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypePoint:
		if valueIsNil {
			w.WriteLine("return %s.PointInput(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.PointInput(%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypeBool:
		if valueIsNil {
			w.WriteLine("return %s.BoolInput(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.BoolInput(&%s)", builderIdentifier, valueIdentifier)
		return nil

	default:
		return fmt.Errorf(
			"unable to generate input Builder call: unsupported app type",
		)
	}
}

func writeCallTableCellBuilder(
	w *writer.Writer,
	builderIdentifier string,
	valueIdentifier string,
	column *schemabuilder.Column,
	valueIsNil bool,
) error {
	switch column.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeString:
		if valueIsNil {
			w.WriteLine("return %s.StringCell(nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("return %s.StringCell(&%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypeDate:
		if valueIsNil {
			w.WriteLine(
				"return %s.DateCell(nil)",
				builderIdentifier,
			)
			return nil
		}

		w.WriteLine("if v == nil {")
		w.WriteLine(
			"return %s.DateCell(nil)",
			builderIdentifier,
		)
		w.WriteLine("}")
		w.WriteLine(
			"return %s.DateCell(%s)",
			builderIdentifier,
			valueIdentifier,
		)
		return nil

	case schemabuilder.AppColTypeEnum:
		if valueIsNil {
			w.WriteLine("return %s.EnumCell(nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("label, exists := %s.String()", valueIdentifier)
		w.WriteLine("if !exists{")
		w.WriteLine("return %s.EnumCell(nil)", builderIdentifier)
		w.WriteLine("}")
		w.WriteLine("return %s.EnumCell(&label)", builderIdentifier)
		return nil

	case schemabuilder.AppColTypeIdentifier:
		if valueIsNil {
			w.WriteLine("return %s.IdentifierCell(nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("s := %s.String()", valueIdentifier)
		w.WriteLine(
			"return %s.IdentifierCell(&s)",
			builderIdentifier,
		)
		return nil

	case schemabuilder.AppColTypeLookup:
		if valueIsNil {
			w.WriteLine("return %s.LookupCell(nil)", builderIdentifier)
			return nil
		}

		w.WriteLine("s := %s.String()", valueIdentifier)
		w.WriteLine(
			"return %s.LookupCell(&s)",
			builderIdentifier,
		)
		return nil

	case schemabuilder.AppColTypeInteger:
		if valueIsNil {
			w.WriteLine("return %s.IntegerCell(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.IntegerCell(&%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypePoint:
		if valueIsNil {
			w.WriteLine("return %s.PointCell(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.PointCell(%s)", builderIdentifier, valueIdentifier)
		return nil

	case schemabuilder.AppColTypeBool:
		if valueIsNil {
			w.WriteLine("return %s.BoolCell(nil)", builderIdentifier)
			return nil
		}

		w.Write("return %s.BoolCell(&%s)", builderIdentifier, valueIdentifier)
		return nil

	default:
		return fmt.Errorf(
			"unable to generate table cell Builder call: unsupported app type",
		)
	}
}

func buildExpansionStatement(pathComponents []string, column *schemabuilder.Column) *Expansion {
	segments := slices.Clone(pathComponents)

	switch c := column.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeLookup:
		segments[len(segments)-1] = c.Relationship.ExpansionColumn.Name
		segments = append(segments, c.Relationship.RelatedTable.PrimaryColumn.Name)
	}

	if len(segments) == 1 {
		return nil
	}

	return &Expansion{
		Path:   buildExpansion(0, segments[0:len(segments)-1]),
		Select: segments[len(segments)-1],
	}
}

func buildExpansion(depth int, pathComponents []string) string {
	operator := ""
	if depth > 1 {
		operator = "expand="
	}

	if len(pathComponents) == 1 {
		return fmt.Sprintf("%s%s", operator, pathComponents[0])
	}

	return fmt.Sprintf(
		"%s%s(%s)",
		operator,
		pathComponents[0],
		buildExpansion(depth+1, pathComponents[1:]),
	)
}
