/* Don't look at me, I'm ugly */
package modelwriter

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderrepo"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

const (
	MsqlTypeTinyInt        builderrepo.MsqlDataTypeName = "tinyint"
	MsqlTypeNvarchar       builderrepo.MsqlDataTypeName = "nvarchar"
	MsqlTypeInt            builderrepo.MsqlDataTypeName = "int"
	MsqlTypeGeography      builderrepo.MsqlDataTypeName = "geography"
	MsqlTypeDateTimeOffset builderrepo.MsqlDataTypeName = "datetimeoffset"
)

type relationshipType string

const (
	RelationshipOneToMany relationshipType = "1:N"
	RelationshipManyToOne relationshipType = "N:1"
)

type queryModelWriter struct {
	path     string
	metadata *schemabuilder.Schema
	wtr      *writer.Writer
}

type resourceWriter struct {
	metadata *schemabuilder.Schema
	table    *schemabuilder.Table
	wtr      *writer.Writer
}

func NewQueryModelWriter(
	path string,
	metadata *schemabuilder.Schema,
) *queryModelWriter {
	return &queryModelWriter{
		path:     path,
		metadata: metadata,
		wtr:      writer.New(),
	}
}

func (w *queryModelWriter) Write() error {
	resourceDir := fmt.Sprintf("%s/resources", w.path)
	if err := os.MkdirAll(filepath.Dir(resourceDir), 0o755); err != nil {
		return err
	}

	err := writeResourceHelpers(w.metadata, resourceDir)
	if err != nil {
		return err
	}

	for _, table := range w.metadata.TableData.Ordered {
		rw := &resourceWriter{
			metadata: w.metadata,
			table:    table,
			wtr:      writer.New(),
		}

		writeResourcePackageDefinition(rw.wtr, table)

		rw.WriteTableModel(table)
		rw.wtr.NewLine()

		rw.writeResourceStructs(table)
		rw.wtr.NewLine()

		if err := rw.WriteTableModelFuncs(table); err != nil {
			return err
		}

		rw.writeResourceDataAndFuncs(table)
		rw.wtr.NewLine()

		if err = rw.WriteTableModelProjection(table); err != nil {
			return err
		}

		raw := rw.wtr.String()
		formatted, err := format.Source([]byte(raw))
		if err != nil {
			return err
		}

		resourcePath := fmt.Sprintf("%s/%s.go", resourceDir, table.Name)
		err = os.WriteFile(resourcePath, formatted, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

func writeResourcePackageDefinition(wtr *writer.Writer, resource *schemabuilder.Table) {

	doImportEnums := false
	for _, col := range resource.ColumnData.Ordered {
		if col.TypeData.QueryModelTypeIdentifier == schemabuilder.QueryModelTypeEnum {
			doImportEnums = true
			break
		}
	}

	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package resources

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	 mssql "github.com/microsoft/go-mssqldb"
`)

	if doImportEnums {
		wtr.Write(`"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"`)
	}

	wtr.Write(`
	"github.com/turnerbenjamin/querystack/querymodel"
)
`)
}

func writeResourceHelpers(
	metadata *schemabuilder.Schema,
	resourceDir string,
) error {
	wtr := writer.New()
	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package resources

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/turnerbenjamin/querystack/querymodel"
)

type TableAccess uint8

const (
	TableAccessPublic TableAccess = iota
	TableAccessProtected
)

type columnDefinition struct {
	requiredAccess TableAccess
	metadata       querymodel.ColumnMetadata
}

type views[T querymodel.Resource] struct {
	public    T
	protected T
}
`)

	// Entity Views struct
	wtr.WriteLine("type entityViews struct {")
	for _, t := range metadata.TableData.Ordered {
		wtr.WriteLine("%s views[*%s]", t.Identifiers.ModelPascal, t.Identifiers.ResourceType)
	}
	wtr.WriteLine("}")
	wtr.NewLine()

	wtr.WriteLine("var resources *entityViews = nil")
	wtr.NewLine()

	// Entity View Getter Functions
	for _, t := range metadata.TableData.Ordered {
		wtr.WriteLine("func (v entityViews) get%sView(accessLevel TableAccess) (querymodel.TypedResource[*%s], error) {", t.Identifiers.ModelPascal, t.Identifiers.ModelStruct)
		wtr.WriteLine("switch accessLevel {")
		wtr.WriteLine("case TableAccessPublic:")
		wtr.WriteLine("return v.%s.public, nil", t.Identifiers.ModelPascal)
		wtr.WriteLine("case TableAccessProtected:")
		wtr.WriteLine("return v.%s.protected, nil", t.Identifiers.ModelPascal)
		wtr.WriteLine("default:")
		wtr.WriteLine("return nil, fmt.Errorf(\"unable to get %s view. Invalid access level received\")", t.PluralDisplayName)
		wtr.WriteLine("}")
		wtr.WriteLine("}")
		wtr.NewLine()
	}

	// Generic Resource Getter
	wtr.WriteLine("func GetResource(resourceName string, accessLevel TableAccess) (querymodel.Resource, error) {")
	wtr.WriteLine("switch resourceName {")
	for _, t := range metadata.TableData.Ordered {
		wtr.WriteLine("case %s:", writer.StrLit(t.Name))
		wtr.WriteLine("return Get%sResource(accessLevel)", t.Identifiers.ModelPascal)
	}
	wtr.WriteLine("default:")
	wtr.WriteLine("return nil, fmt.Errorf(\"unable to get resource: unrecognised resource name '%%s'\", resourceName)")
	wtr.WriteLine("}")
	wtr.WriteLine("}")
	wtr.NewLine()

	// Typed Resource Getters
	for _, t := range metadata.TableData.Ordered {
		wtr.WriteLine("func Get%sResource(accessLevel TableAccess) (querymodel.TypedResource[*%s], error){", t.Identifiers.ModelPascal, t.Identifiers.ModelStruct)
		wtr.WriteLine("if resources == nil{")
		wtr.WriteLine("if err := initResources(); err != nil{")
		wtr.WriteLine("return nil, err")
		wtr.WriteLine("}")
		wtr.WriteLine("}")

		wtr.WriteLine("if accessLevel == TableAccessPublic{")
		wtr.WriteLine("return resources.%s.public, nil", t.Identifiers.ModelPascal)
		wtr.WriteLine("}")
		wtr.NewLine()

		wtr.WriteLine("if accessLevel == TableAccessProtected{")
		wtr.WriteLine("return resources.%s.protected, nil", t.Identifiers.ModelPascal)
		wtr.WriteLine("}")

		wtr.WriteLine("return nil, fmt.Errorf(\"unable to get resource: invalid access level\")")

		wtr.WriteLine("}")
		wtr.NewLine()
	}

	// Resource initialiser
	wtr.WriteLine("func initResources () error {")
	wtr.WriteLine("var err error")
	wtr.WriteLine("resources = &entityViews{}")

	// Resource initialiser: Define resource
	for _, t := range metadata.TableData.Ordered {
		wtr.NewLine()
		wtr.WriteLine("// %s - Public Resource - Definition", t.Identifiers.ModelPascal)
		wtr.WriteLine("resources.%s.public, err = %s(TableAccessPublic)", t.Identifiers.ModelPascal, t.Identifiers.ResourceGetter)
		wtr.WriteLine("if err != nil{")
		wtr.WriteLine("return err")
		wtr.WriteLine("}")
		wtr.WriteLine("resources.%s.public.metadata.Columns = buildColumns(%s, TableAccessPublic)", t.Identifiers.ModelPascal, t.Identifiers.ColumnDefinitionsVar)

		wtr.NewLine()
		wtr.WriteLine("// %s - Protected Resource - Definition", t.Identifiers.ModelPascal)
		wtr.WriteLine("resources.%s.protected, err = %s(TableAccessProtected)", t.Identifiers.ModelPascal, t.Identifiers.ResourceGetter)
		wtr.WriteLine("if err != nil{")
		wtr.WriteLine("return err")
		wtr.WriteLine("}")
		wtr.WriteLine("resources.%s.protected.metadata.Columns = buildColumns(%s, TableAccessProtected)", t.Identifiers.ModelPascal, t.Identifiers.ColumnDefinitionsVar)
	}

	// Resource initialiser: Populate relationships
	for _, t := range metadata.TableData.Ordered {
		wtr.NewLine()
		wtr.WriteLine("// %s - Public Resource - Relationships", t.Identifiers.ModelPascal)
		wtr.WriteLine("resources.%s.public.metadata.Relationships, err = %s(resources, TableAccessPublic)", t.Identifiers.ModelPascal, t.Identifiers.RelationshipBuilder)
		wtr.WriteLine("if err != nil{")
		wtr.WriteLine("return err")
		wtr.WriteLine("}")

		wtr.NewLine()
		wtr.WriteLine("// %s - Protected Resource - Relationships", t.Identifiers.ModelPascal)
		wtr.WriteLine("resources.%s.protected.metadata.Relationships, err = %s(resources, TableAccessProtected)", t.Identifiers.ModelPascal, t.Identifiers.RelationshipBuilder)
		wtr.WriteLine("if err != nil{")
		wtr.WriteLine("return err")
		wtr.WriteLine("}")
	}

	wtr.WriteLine("return nil")
	wtr.WriteLine("}")

	wtr.Write(`
func buildColumns(columns []columnDefinition, accessLevel TableAccess) map[string]querymodel.ColumnMetadata {
	cols := map[string]querymodel.ColumnMetadata{}
	for _, col := range columns {
		if accessLevel == TableAccessPublic && col.requiredAccess == TableAccessPublic {
			cols[col.metadata.Name] = col.metadata
			continue
		}

		if accessLevel == TableAccessProtected &&
			(col.requiredAccess == TableAccessPublic ||
				col.requiredAccess == TableAccessProtected) {
			cols[col.metadata.Name] = col.metadata
			continue
		}
	}
	return cols
}

`)

	wtr.Write(`
// marshalProperty is a helper method to marshal an attribute and value to a json string buffer
func marshalProperty(buf *bytes.Buffer, isFirst bool, columnName string, value any) error {
	if !isFirst {
		buf.WriteByte(',')
	}

	buf.WriteString("\"")
	buf.WriteString(columnName)
	buf.WriteString("\":")

	v, err := json.Marshal(value)
	if err != nil {
		return err
	}

	buf.Write(v)
	return nil
}

`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return err
	}

	fn := fmt.Sprintf("%s/resources_common.go", resourceDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (rw *resourceWriter) writeResourceDataAndFuncs(tableData *schemabuilder.Table) {
	// Write column definitions
	rw.wtr.NewLine()
	rw.writeResourceColumnDefinitions(tableData)
	rw.wtr.NewLine()

	// Write relationship definitions
	rw.writeResourceRelationshipDefinitions(tableData)
	rw.wtr.NewLine()

	// Write funcs
	rw.writeResourceGetMetadataFunc(tableData)
	rw.wtr.NewLine()

	rw.writeResourceInitProjectionFunc(tableData)
	rw.wtr.NewLine()

	rw.WriteResourceSliceFromJSONFunction(tableData)
	rw.wtr.NewLine()

	rw.WriteResourceTypedSliceFromJSONFunction(tableData)
	rw.wtr.NewLine()
}

func (rw *resourceWriter) writeResourceColumnDefinitions(
	tableData *schemabuilder.Table,
) {
	// Write full definitions
	rw.wtr.WriteLine("var %s = []columnDefinition{", tableData.Identifiers.ColumnDefinitionsVar)
	for _, col := range tableData.ColumnData.Ordered {
		a := ""
		if col.ColumnAccessLevel == schemabuilder.ColumnAccessLevelPublic {
			a = "TableAccessPublic"
		}
		if col.ColumnAccessLevel == schemabuilder.ColumnAccessLevelProtected {
			a = "TableAccessProtected"
		}
		if a == "" {
			continue
		}

		rw.wtr.WriteLine("{")
		rw.wtr.WriteLine("requiredAccess: %s,", a)
		rw.wtr.WriteLine("metadata: querymodel.ColumnMetadata{")
		rw.wtr.WriteLine("Name: \"%s\",", col.Name)
		rw.wtr.WriteLine("Type: querymodel.%s,", col.TypeData.QueryModelTypeIdentifier)
		rw.wtr.WriteLine("},")
		rw.wtr.WriteLine("},")
	}
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) writeResourceRelationshipDefinitions(
	tableData *schemabuilder.Table,
) {
	// Write public relationship set
	rw.wtr.WriteLine("func %s(resources *entityViews, _ TableAccess) (map[string]querymodel.RelationshipMetadata, error){", tableData.Identifiers.RelationshipBuilder)
	rw.wtr.WriteLine("o := map[string]querymodel.RelationshipMetadata{}")

	for i, relationship := range tableData.RelationshipData.Ordered {
		rw.wtr.NewLine()
		toId := fmt.Sprintf("to%d", i)
		rw.wtr.WriteLine("%s, err := resources.get%sView(TableAccessPublic)", toId, relationship.RelatedTable.Identifiers.ModelPascal)
		rw.wtr.WriteLine("if err != nil{")
		rw.wtr.WriteLine("return nil, err")
		rw.wtr.WriteLine("}")
		rw.wtr.NewLine()

		rw.wtr.WriteLine("o[%s] = querymodel.RelationshipMetadata{", writer.StrLit(relationship.ColumnName))
		rw.wtr.WriteLine("Id: %s,", writer.StrLit(relationship.Id))
		rw.wtr.WriteLine("Type: %s,", writer.StrLit(string(relationship.Type)))
		rw.wtr.WriteLine("ColumnName: %s,", writer.StrLit(relationship.ColumnName))
		rw.wtr.WriteLine("ExpansionColumnName: %s,", writer.StrLit(relationship.ExpansionColumn.Name))
		rw.wtr.WriteLine("To: %s,", toId)

		rw.wtr.WriteLine("FromColumn: querymodel.ColumnMetadata{")
		rw.wtr.WriteLine("  Name: %s,", writer.StrLit(relationship.Column.Name))
		rw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
		rw.wtr.WriteLine("},")

		rw.wtr.WriteLine("ToColumn: querymodel.ColumnMetadata{")
		rw.wtr.WriteLine("  Name: %s,", writer.StrLit(relationship.RelatedColumn.Name))
		rw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
		rw.wtr.WriteLine("},")

		rw.wtr.WriteLine("}")
	}
	rw.wtr.WriteLine("return o, nil")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()
}

func (rw *resourceWriter) writeResourceStructs(
	tableData *schemabuilder.Table,
) {
	// Write type
	rw.wtr.WriteLine("type %s struct{", tableData.Identifiers.ResourceType)
	rw.wtr.WriteLine("metadata querymodel.TableMetadata")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("func %s(accessLevel TableAccess) (*%s, error){", tableData.Identifiers.ResourceGetter, tableData.Identifiers.ResourceType)
	rw.wtr.WriteLine("o := %s{}", tableData.Identifiers.ResourceType)

	rw.wtr.WriteLine("src := %s", writer.StrLit(""))
	rw.wtr.WriteLine("switch accessLevel{")
	rw.wtr.WriteLine("case TableAccessPublic:")
	rw.wtr.WriteLine("src = %s", writer.StrLit(tableData.Views.Public.FullyQualifiedName))
	rw.wtr.WriteLine("case TableAccessProtected:")
	if tableData.Views.Protected != nil {
		rw.wtr.WriteLine("src = %s", writer.StrLit(tableData.Views.Protected.FullyQualifiedName))
	} else {
		rw.wtr.WriteLine("src = %s", writer.StrLit(tableData.Views.Public.FullyQualifiedName))
	}

	rw.wtr.WriteLine("default:")
	rw.wtr.WriteLine("return nil, fmt.Errorf(\"unable to get resource: invalid access level\")")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("o.metadata = querymodel.TableMetadata{")
	rw.wtr.WriteLine(" Name: %s,", writer.StrLit(tableData.Name))
	rw.wtr.WriteLine(" Source: src,")
	rw.wtr.WriteLine(" PrimaryKeyColumn: querymodel.ColumnMetadata{")
	rw.wtr.WriteLine("  Name: %s,", writer.StrLit(tableData.ColumnData.PrimaryKey.Name))
	rw.wtr.WriteLine("  Type: querymodel.%s,", tableData.ColumnData.PrimaryKey.TypeData.QueryModelTypeIdentifier)
	rw.wtr.WriteLine(" },")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("return &o, nil")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) writeResourceGetMetadataFunc(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine(
		"func (r %s) GetMetadata() querymodel.TableMetadata {",
		tableData.Identifiers.ResourceType,
	)

	rw.wtr.WriteLine("return r.metadata")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) writeResourceInitProjectionFunc(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine(
		"func (r %s) InitProjection() querymodel.Projection {",
		tableData.Identifiers.ResourceType,
	)
	rw.wtr.WriteLine("return new(%s)", tableData.Identifiers.Projection)
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteResourceSliceFromJSONFunction(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine(
		"// SliceFromJSON unmarshals a json array of %s and returns it as a slice",
		tableData.Name,
	)

	rw.wtr.WriteLine("func (m %s) SliceFromJSON(", tableData.Identifiers.ResourceType)
	rw.wtr.WriteLine("  jsonData []byte,")
	rw.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	rw.wtr.WriteLine(") ([]querymodel.TableModel, error) {")

	rw.wtr.WriteLine("if len(jsonData) == 0 {")
	rw.wtr.WriteLine("return []querymodel.TableModel{}, nil")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("var concreteSlice []*%s", tableData.Identifiers.ModelStruct)

	rw.wtr.WriteLine("if err := json.Unmarshal(jsonData, &concreteSlice); err != nil {")
	rw.wtr.WriteLine("return nil, err")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("result := make([]querymodel.TableModel, len(concreteSlice))")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("for i := range concreteSlice {")
	rw.wtr.WriteLine("if err := concreteSlice[i].SetProjection(projectionNode); err != nil{")
	rw.wtr.WriteLine("return nil, err")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("result[i] = concreteSlice[i]")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("return result, nil")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteResourceTypedSliceFromJSONFunction(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine(
		"// TypedSliceFromJSON unmarshals a json array of %s and returns it as a slice",
		tableData.Name,
	)

	rw.wtr.WriteLine("func (m %s) TypedSliceFromJSON(", tableData.Identifiers.ResourceType)
	rw.wtr.WriteLine("  jsonData []byte,")
	rw.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	rw.wtr.WriteLine(") ([]*%s, error) {", tableData.Identifiers.ModelStruct)

	rw.wtr.WriteLine("if len(jsonData) == 0 {")
	rw.wtr.WriteLine("return []*%s{}, nil", tableData.Identifiers.ModelStruct)
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("var results []*%s", tableData.Identifiers.ModelStruct)
	rw.wtr.WriteLine("if err := json.Unmarshal(jsonData, &results); err != nil {")
	rw.wtr.WriteLine("return nil, err")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("for _, result := range results {")
	rw.wtr.WriteLine("if err := result.SetProjection(projectionNode); err != nil{")
	rw.wtr.WriteLine("return nil, err")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("return results, nil")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteTableModel(tableData *schemabuilder.Table) {
	rw.wtr.WriteLine(
		"type %s []*%s",
		tableData.Identifiers.CollectionType,
		tableData.Identifiers.ModelStruct,
	)
	rw.wtr.NewLine()

	rw.wtr.WriteLine(
		"// %s represents a row from the %s table.",
		tableData.Identifiers.ModelStruct,
		tableData.FullyQualifiedName,
	)
	rw.wtr.WriteLine("type %s struct {", tableData.Identifiers.ModelStruct)

	writeCol := func(col *schemabuilder.Column) {
		identifier := writer.SnakeToPascal(col.Name)
		tag := fmt.Sprintf("`json:%s`", writer.StrLit(col.Name))
		typeNS := ""
		if col.TypeData.QueryModelTypeIdentifier == schemabuilder.QueryModelTypeEnum {
			typeNS = "enums."
		}

		rw.wtr.WriteLine(
			"%s %s%s %s",
			identifier,
			typeNS,
			col.TypeData.GoTypeIdentifier,
			tag,
		)
	}

	publicColumns := []*schemabuilder.Column{}
	protectedColumns := []*schemabuilder.Column{}
	expansionColumns := []*schemabuilder.Column{}
	systemColumns := []*schemabuilder.Column{}

	for _, col := range tableData.ColumnData.All {
		if col.ColumnAccessLevel == schemabuilder.ColumnAccessLevelPublic {
			publicColumns = append(publicColumns, col)
			continue
		}

		if col.ColumnAccessLevel == schemabuilder.ColumnAccessLevelProtected {
			protectedColumns = append(protectedColumns, col)
			continue
		}

		if col.IsExpansionColumn {
			expansionColumns = append(expansionColumns, col)
			continue
		}

		systemColumns = append(systemColumns, col)
	}

	// Public cols
	rw.wtr.WriteLine("// public")
	for _, col := range publicColumns {
		writeCol(col)
	}

	// Protected cols
	if len(protectedColumns) > 0 {
		rw.wtr.NewLine()
		rw.wtr.WriteLine("// protected")
		for _, col := range protectedColumns {
			writeCol(col)
		}
	}

	// Expansion cols
	if len(expansionColumns) > 0 {
		rw.wtr.NewLine()
		rw.wtr.WriteLine("// expansion")
		for _, col := range expansionColumns {
			writeCol(col)
		}
	}

	// System cols
	if len(systemColumns) > 0 {
		rw.wtr.NewLine()
		rw.wtr.WriteLine("// system")
		for _, col := range systemColumns {
			writeCol(col)
		}
	}

	// projection column
	rw.wtr.NewLine()
	rw.wtr.WriteLine("// projection")
	rw.wtr.WriteLine("projection %s `json:\"-\"`", tableData.Identifiers.Projection)

	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

}

func (rw *resourceWriter) WriteTableModelFuncs(tableData *schemabuilder.Table) error {
	rw.WriteSetProjectionFunction(tableData)
	rw.wtr.NewLine()

	rw.WriteModelMarshalJSONFunction(tableData)
	rw.wtr.NewLine()

	rw.WriteGetValueExpressionFunction(tableData)
	rw.wtr.NewLine()

	rw.WriteGetRelatedEntityFunction(tableData)
	rw.wtr.NewLine()

	err := rw.WriteGetValueExpressionPrivateFunction(tableData)
	if err != nil {
		return err
	}

	rw.wtr.NewLine()

	rw.WriteProjectionFunction(tableData)

	return nil
}

func (rw *resourceWriter) WriteSetProjectionFunction(
	tableData *schemabuilder.Table,
) {
	writeDocComment := func() {
		rw.wtr.WriteLine("// SetProjection sets a projection node and sets projection for itself and any")
		rw.wtr.WriteLine("// child nodes")
	}

	writeSignature := func(receiverParam string, typeName string) {
		rw.wtr.WriteLine(
			"func (%s %s) SetProjection(projectionNode *querymodel.ProjectionNode) error {",
			receiverParam,
			typeName,
		)
	}

	writeProjectionCast := func() {
		rw.wtr.WriteLine("projection := projectionNode.Projection")
		rw.wtr.NewLine()

		rw.wtr.WriteLine("var typedProjection *%s", tableData.Identifiers.Projection)
		rw.wtr.WriteLine("switch p := projection.(type){")
		rw.wtr.WriteLine("case *%s:", tableData.Identifiers.Projection)
		rw.wtr.WriteLine("typedProjection = p")
		rw.wtr.WriteLine("default:")
		rw.wtr.WriteLine("return fmt.Errorf(\"unable to create new slice: invalid projection type received\")")
		rw.wtr.WriteLine("}")
		rw.wtr.NewLine()
	}

	concreteSetterIdentifier := fmt.Sprintf("set%s", tableData.Identifiers.Projection)

	// Write typing function for model
	receiverParam := "m"

	writeDocComment()
	writeSignature(receiverParam, "*"+tableData.Identifiers.ModelStruct)
	writeProjectionCast()
	rw.wtr.WriteLine("return m.%s(*typedProjection, projectionNode.Children)", concreteSetterIdentifier)
	rw.wtr.WriteLine("}")

	// write typing function for model collection
	receiverParam = "ms"

	writeDocComment()
	writeSignature(receiverParam, tableData.Identifiers.CollectionType)
	writeProjectionCast()

	rw.wtr.WriteLine("for _, m := range ms{")
	rw.wtr.WriteLine(
		"if err := m.%s(*typedProjection, projectionNode.Children); err != nil{",
		concreteSetterIdentifier,
	)
	rw.wtr.WriteLine("return err")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("return nil")
	rw.wtr.WriteLine("}")

	// write concrete setter function
	rw.wtr.WriteLine(
		"// %s sets a projection node and sets projection for itself and any",
		concreteSetterIdentifier,
	)
	rw.wtr.WriteLine("// child nodes")

	rw.wtr.WriteLine(
		"func (m *%s) %s(",
		tableData.Identifiers.ModelStruct,
		concreteSetterIdentifier,
	)

	rw.wtr.WriteLine("projection %s,", tableData.Identifiers.Projection)
	rw.wtr.WriteLine("childNodes map[string]*querymodel.ProjectionNode,")
	rw.wtr.WriteLine(") error {")

	rw.wtr.WriteLine("m.projection = projection")
	for _, r := range tableData.RelationshipData.Ordered {
		rw.wtr.WriteLine("if node, exists := childNodes[%s]; exists {", writer.StrLit(r.ExpansionColumn.Name))
		rw.wtr.WriteLine("if m.%s != nil {", r.ExpansionColumn.Identifiers.StructProperty)
		rw.wtr.WriteLine("if err := m.%s.SetProjection(node); err != nil{", r.ExpansionColumn.Identifiers.StructProperty)
		rw.wtr.WriteLine("return err")
		rw.wtr.WriteLine("}")
		rw.wtr.Write("}")

		if r.Type == "querymodel.RelationshipOneToMany" {
			rw.wtr.WriteLine("else{")
			rw.wtr.WriteLine(
				"m.%s = %s{}",
				r.ExpansionColumn.Identifiers.StructProperty,
				tableData.Identifiers.CollectionType,
			)
			rw.wtr.WriteLine("}")
		} else {
			rw.wtr.NewLine()
		}
		rw.wtr.WriteLine("}")
		rw.wtr.NewLine()
	}

	rw.wtr.WriteLine("return nil")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()
}

func (rw *resourceWriter) WriteModelMarshalJSONFunction(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine(
		"// MarshalJSON marshals %s to a json string based on the projection",
		tableData.Identifiers.ModelStruct,
	)
	rw.wtr.WriteLine(
		"func (m *%s) MarshalJSON() ([]byte, error) {",
		tableData.Identifiers.ModelStruct,
	)

	rw.wtr.WriteLine("var buf bytes.Buffer")
	rw.wtr.WriteLine("buf.WriteByte('{')")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("isFirst := true")

	writeColumn := func(isLastItem bool, column *schemabuilder.Column) {
		rw.wtr.WriteLine("if m.projection.Has(%s) {", column.Identifiers.Projection)
		rw.wtr.WriteLine(
			"err := marshalProperty(&buf, isFirst, %s, m.%s)",
			writer.StrLit(column.Name),
			column.Identifiers.StructProperty,
		)
		rw.wtr.WriteLine("if err != nil {")
		rw.wtr.WriteLine("return nil, err")
		rw.wtr.WriteLine("}")

		if !isLastItem {
			rw.wtr.WriteLine("isFirst = false")
		}

		rw.wtr.WriteLine("}")
		rw.wtr.NewLine()
	}

	colCount := len(tableData.ColumnData.All)
	for i, column := range tableData.ColumnData.All {
		isLastItem := (i == colCount-1)
		writeColumn(isLastItem, column)
	}

	rw.wtr.WriteLine("buf.WriteByte('}')")
	rw.wtr.WriteLine("return buf.Bytes(), nil")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteGetValueExpressionFunction(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine("// GetValue returns the value from a given path")

	rw.wtr.WriteLine("func (m *%s) GetValue(", tableData.Identifiers.ModelStruct)
	rw.wtr.WriteLine(" v querymodel.ValueBuilder,")
	rw.wtr.WriteLine(" path []*querymodel.TraversalStep,")
	rw.wtr.WriteLine(" columnName string,")
	rw.wtr.WriteLine(") (querymodel.Value, error){")

	rw.wtr.WriteLine("if len(path) > 0 {")

	if len(tableData.RelationshipData.ManyToOneRelationships) > 0 {
		rw.wtr.WriteLine("nextStep := path[0]")
		rw.wtr.WriteLine("nextEntity, nextEntityIsNil, err := m.getRelatedEntity(nextStep.Relationship)")

		rw.wtr.WriteLine("if err != nil {")
		rw.wtr.WriteLine("return nil, err")
		rw.wtr.WriteLine("}")

		rw.wtr.WriteLine("if nextEntityIsNil{")
		rw.wtr.WriteLine("return v.Null(), nil")
		rw.wtr.WriteLine("}")

		rw.wtr.WriteLine("return nextEntity.GetValue(v, path[1:], columnName)")
	} else {
		rw.wtr.WriteLine("return nil, fmt.Errorf(\"unable to get value: invalid path\")")
	}

	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("val, err := m.getValue(columnName, v)")
	rw.wtr.WriteLine("if err != nil {")
	rw.wtr.WriteLine("return nil, err")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("if val == nil{")
	rw.wtr.WriteLine("return v.Null(), nil")
	rw.wtr.WriteLine("}")

	rw.wtr.WriteLine("return val, nil")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteGetRelatedEntityFunction(
	tableData *schemabuilder.Table,
) {
	if len(tableData.RelationshipData.ManyToOneRelationships) == 0 {
		return
	}

	rw.wtr.WriteLine("// getRelatedEntity returns the value from N:1/1:1 relationships as a TableModel")
	rw.wtr.WriteLine("// It will return an error for invalid relationships and relationship types")

	rw.wtr.WriteLine("func (m *%s) getRelatedEntity(", tableData.Identifiers.ModelStruct)
	rw.wtr.WriteLine(" relationship querymodel.RelationshipMetadata,")
	rw.wtr.WriteLine(") (querymodel.TableModel, bool, error) {")

	rw.wtr.WriteLine("switch relationship.Id {")
	for _, relationship := range tableData.RelationshipData.ManyToOneRelationships {
		rw.wtr.WriteLine("case %s:", writer.StrLit(relationship.Id))
		rw.wtr.WriteLine("v := m.%s", writer.SnakeToPascal(relationship.ExpansionColumn.Name))
		rw.wtr.WriteLine("return v, v == nil, nil")
	}

	rw.wtr.WriteLine("default:")
	rw.wtr.WriteLine("return nil, true, fmt.Errorf(")
	rw.wtr.WriteLine("  \"unable to get related entity: unsupported relationship '%%s'\",")
	rw.wtr.WriteLine(" relationship.Id,")
	rw.wtr.WriteLine(")")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) WriteGetValueExpressionPrivateFunction(
	tableData *schemabuilder.Table,
) error {
	rw.wtr.WriteLine("// getValue returns the value from a given column")

	rw.wtr.WriteLine("func (m *%s) getValue(", tableData.Identifiers.ModelStruct)
	rw.wtr.WriteLine("  columnName string,")
	rw.wtr.WriteLine("  v querymodel.ValueBuilder,")
	rw.wtr.WriteLine(") (querymodel.Value, error) {")

	rw.wtr.WriteLine("switch columnName{")
	for _, column := range tableData.ColumnData.Ordered {
		valueExpression, err := rw.buildGetValueExpression(column)
		if err != nil {
			return err
		}

		rw.wtr.WriteLine("case %s:", writer.StrLit(column.Name))
		rw.wtr.WriteLine("%s", valueExpression)
	}

	rw.wtr.WriteLine("default:")
	rw.wtr.WriteLine("return nil, fmt.Errorf(\"unsupported column: '%%s'\", columnName)")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("}")

	return nil
}

func (rw *resourceWriter) WriteProjectionFunction(
	tableData *schemabuilder.Table,
) {
	rw.wtr.WriteLine("// Project adds a column to the model's projection set")

	rw.wtr.WriteLine(
		"func (m *%s) Project(columnName string) error {",
		tableData.Identifiers.ModelStruct,
	)
	rw.wtr.WriteLine("return (&m.projection).Add(columnName)")
	rw.wtr.WriteLine("}")
}

func (rw *resourceWriter) buildGetValueExpression(columnData *schemabuilder.Column) (string, error) {
	columnIdentifier := writer.SnakeToPascal(columnData.Name)

	switch columnData.TypeData.AppType.(type) {
	case schemabuilder.AppColTypeEnum:
		return fmt.Sprintf("return v.Int(int64(m.%s)), nil", columnIdentifier), nil
	}

	switch columnData.TypeData.GoTypeIdentifier {

	case schemabuilder.GoColTypeId:
		return fmt.Sprintf("return v.String(m.%s.String()), nil", columnIdentifier), nil

	case schemabuilder.GoColTypeString:
		return fmt.Sprintf("return v.String(m.%s), nil", columnIdentifier), nil

	case schemabuilder.GoColTypeInt64:
		return fmt.Sprintf("return v.Int(m.%s), nil", columnIdentifier), nil

	case schemabuilder.GoColTypeTime:
		return fmt.Sprintf("return v.DateTime(*m.%s), nil", columnIdentifier), nil

	case schemabuilder.GoColTypePoint:
		return fmt.Sprintf(
			"return v.Point(m.%s.Coordinates[0], m.%s.Coordinates[1]), nil",
			columnIdentifier,
			columnIdentifier,
		), nil

	default:
		return "", fmt.Errorf(
			"unable to build value expression: unsupported type: %s",
			columnData.TypeData.GoTypeIdentifier,
		)
	}
}

type BusinessesProjection uint64

const (
	businessesProjectionId BusinessesProjection = 1 << iota
	businessesProjectionReference
	businessesProjectionTradingName
)

func (p *BusinessesProjection) Add(columnName string) error {
	switch columnName {
	case "id":
		*p |= businessesProjectionId
	case "reference":
		*p |= businessesProjectionReference
	case "trading_name":
		*p |= businessesProjectionTradingName
	default:
		return fmt.Errorf("unsupported column: '%s'", columnName)
	}
	return nil
}

func (p BusinessesProjection) Has(columnName string) bool {
	switch columnName {
	case "id":
		return p&businessesProjectionId != 0
	case "reference":
		return p&businessesProjectionReference != 0
	case "trading_name":
		return p&businessesProjectionTradingName != 0
	default:
		return false
	}
}

func (rw *resourceWriter) WriteTableModelProjection(
	tableData *schemabuilder.Table,
) error {
	if len(tableData.ColumnData.All) > 64 {
		return fmt.Errorf("model writer currently only supports tables with up to 64 columns")
	}

	// Write the type
	rw.wtr.WriteLine(
		"// %s represents column projection for the %s table.",
		tableData.Identifiers.Projection,
		tableData.Name,
	)
	rw.wtr.WriteLine("type %s uint64", tableData.Identifiers.Projection)
	rw.wtr.NewLine()

	// Write the constants
	rw.wtr.WriteLine("const (")
	for i, col := range tableData.ColumnData.All {
		if i == 0 {
			rw.wtr.WriteLine(
				"%s %s = 1 << iota",
				col.Identifiers.Projection,
				tableData.Identifiers.Projection,
			)
		} else {
			rw.wtr.WriteLine("%s", col.Identifiers.Projection)
		}
	}

	rw.wtr.WriteLine(")")
	rw.wtr.NewLine()

	//Write setter
	rw.wtr.WriteLine("// Add includes a given column within the projection")

	rw.wtr.WriteLine("func (p *%s) Add(columnName string) error {", tableData.Identifiers.Projection)

	rw.wtr.WriteLine("switch columnName{")
	for _, column := range tableData.ColumnData.All {
		rw.wtr.WriteLine("case %s:", writer.StrLit(column.Name))
		rw.wtr.WriteLine("*p |= %s", column.Identifiers.Projection)
	}

	rw.wtr.WriteLine("default:")
	rw.wtr.WriteLine("return fmt.Errorf(\"unsupported column: '%%s'\", columnName)")
	rw.wtr.WriteLine("}")
	rw.wtr.WriteLine("return nil")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	rw.wtr.WriteLine("// Has is used to determine if a given column is in a projection")

	rw.wtr.WriteLine(
		"func (p %s) Has(projection %s) bool {",
		tableData.Identifiers.Projection,
		tableData.Identifiers.Projection,
	)
	rw.wtr.WriteLine("return p&projection != 0")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	// WRITE IS EMPTY
	rw.wtr.WriteLine("// IsEmpty is used to determine if there are no projections")
	rw.wtr.WriteLine("func (p %s) IsEmpty() bool {", tableData.Identifiers.Projection)
	rw.wtr.WriteLine("return p == 0")
	rw.wtr.WriteLine("}")
	rw.wtr.NewLine()

	return nil
}
