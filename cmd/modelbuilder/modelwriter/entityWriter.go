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

type entityWriter struct {
	metadata *schemabuilder.Schema
	table    *schemabuilder.Table
	wtr      *writer.Writer
}

func WriteEntities(metadata *schemabuilder.Schema, path string) error {
	entityDir := fmt.Sprintf("%s/entities/", path)
	if err := os.MkdirAll(filepath.Dir(entityDir), 0o755); err != nil {
		return err
	}

	err := writeEntityModelHelpers(entityDir, metadata.TableData.Ordered)
	if err != nil {
		return err
	}

	for _, table := range metadata.TableData.Ordered {
		ew := &entityWriter{
			metadata: metadata,
			table:    table,
			wtr:      writer.New(),
		}

		writeEntitiesPackageDefinition(ew.wtr, table)

		ew.WriteEntityModel(table)
		ew.wtr.NewLine()

		ew.WriteEntityPermissions(table)
		ew.wtr.NewLine()

		if err := ew.WriteEntityModelFuncs(table); err != nil {
			return err
		}

		ew.WriteModelHelperFuncs(table)
		ew.wtr.NewLine()

		if err = ew.WriteEntityModelProjection(table); err != nil {
			return err
		}

		raw := ew.wtr.String()
		formatted, err := format.Source([]byte(raw))
		if err != nil {
			return fmt.Errorf("unable to write entity: %v", err)
		}

		entityPath := fmt.Sprintf("%s/%s.go", entityDir, table.Name)
		err = os.WriteFile(entityPath, formatted, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

func writeEntitiesPackageDefinition(wtr *writer.Writer, entity *schemabuilder.Table) {
	doImportEnums := false
	doImportTime := false
	for _, col := range entity.ColumnData.Ordered {
		if col.TypeData.QueryModelTypeIdentifier == schemabuilder.QueryModelTypeEnum {
			doImportEnums = true
		}

		if col.TypeData.GoTypeIdentifier == schemabuilder.GoColTypeTime {
			doImportTime = true
		}
	}

	standardLibImports := []string{
		"bytes",
		"encoding/json",
		"fmt",
	}

	if doImportTime {
		standardLibImports = append(standardLibImports, "time")
	}

	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
`)

	for _, dep := range standardLibImports {
		wtr.WriteLine("%s", writer.StrLit(dep))
	}

	wtr.Write(`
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

func writeEntityModelHelpers(entityDir string, tables []*schemabuilder.Table) error {
	wtr := writer.New()
	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package entities

import (
	"bytes"
	"encoding/json"
)
`)

	wtr.WriteLine("type ResourceType string")
	wtr.NewLine()
	wtr.WriteLine("const(")
	for _, t := range tables {
		wtr.WriteLine(
			"%s ResourceType = %s",
			t.Identifiers.ResourceTypeConstIdentifier,
			writer.StrLit(t.Name),
		)
	}
	wtr.WriteLine(")")

	wtr.Write(`
type ResourcePermissionScope uint8

const (
	ResourcePermissionScopeNil    ResourcePermissionScope = 0
	ResourcePermissionScopeGlobal ResourcePermissionScope = 1
	ResourcePermissionScopeRecord ResourcePermissionScope = 2
)

type ResourcePermissionVerb uint8

const (
	ResourcePermissionVerbNil   ResourcePermissionVerb = 0
	ResourcePermissionVerbRead   ResourcePermissionVerb = 1
	ResourcePermissionVerbCreate ResourcePermissionVerb = 2
	ResourcePermissionVerbUpdate ResourcePermissionVerb = 3
	ResourcePermissionVerbDelete ResourcePermissionVerb = 4
)

type ResourcePermission struct {
	DisplayName string
	Resource ResourceType
	Scope       ResourcePermissionScope
	Verb        ResourcePermissionVerb
}

type PermissionCollection struct {
	permissions map[ResourceType]map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission
}

func NewPermissionCollection(
	resourcePermissions []ResourcePermission,
) *PermissionCollection {
	pc := &PermissionCollection{
		permissions: make(
			map[ResourceType]map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission,
			len(resourcePermissions),
		),
	}

	for _, p := range resourcePermissions {
		pc.Add(p)
	}

	return pc
}

func (pc *PermissionCollection) Add(p ResourcePermission) {
	if _, exists := pc.permissions[p.Resource]; !exists {
		pc.permissions[p.Resource] = map[ResourcePermissionVerb]map[ResourcePermissionScope]ResourcePermission{}
	}

	if _, exists := pc.permissions[p.Resource][p.Verb]; !exists {
		pc.permissions[p.Resource][p.Verb] = map[ResourcePermissionScope]ResourcePermission{}
	}

	pc.permissions[p.Resource][p.Verb][p.Scope] = p
}

func (pc *PermissionCollection) Get(
	resource ResourceType,
	verb ResourcePermissionVerb,
	scope ResourcePermissionScope,
) (ResourcePermission, bool) {
	if _, exists := pc.permissions[resource]; !exists {
		return ResourcePermission{}, false
	}

	if _, exists := pc.permissions[resource][verb]; !exists {
		return ResourcePermission{}, false
	}

	if _, exists := pc.permissions[resource][verb][scope]; !exists {
		return ResourcePermission{}, false
	}

	return pc.permissions[resource][verb][scope], true
}

func (pc *PermissionCollection) Has(
	resource ResourceType,
	verb ResourcePermissionVerb,
	scope ResourcePermissionScope,
) bool {
	_, exists := pc.Get(resource, verb, scope)
	return exists
}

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
		return fmt.Errorf("unable to write entity model common: %v", err)
	}

	fn := fmt.Sprintf("%s/entity_model_common.go", entityDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (ew *entityWriter) WriteEntityModel(tableData *schemabuilder.Table) {
	ew.wtr.WriteLine(
		"type %s []*%s",
		tableData.Identifiers.CollectionType,
		tableData.Identifiers.ModelStruct,
	)
	ew.wtr.NewLine()

	ew.wtr.WriteLine(
		"// %s represents a row from the %s table.",
		tableData.Identifiers.ModelStruct,
		tableData.FullyQualifiedName,
	)
	ew.wtr.WriteLine("type %s struct {", tableData.Identifiers.ModelStruct)

	writeCol := func(col *schemabuilder.Column) {
		identifier := writer.SnakeToPascal(col.Name)
		tag := fmt.Sprintf("`json:%s`", writer.StrLit(col.Name))
		typeNS := ""
		if col.TypeData.QueryModelTypeIdentifier == schemabuilder.QueryModelTypeEnum {
			typeNS = "enums."
		}

		ew.wtr.WriteLine(
			"%s %s%s %s",
			identifier,
			typeNS,
			col.TypeData.GoTypeIdentifier,
			tag,
		)
	}

	publicColumns := []*schemabuilder.Column{}
	protectedColumns := []*schemabuilder.Column{}
	systemColumns := []*schemabuilder.Column{}
	expansionColumns := []*schemabuilder.Column{}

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

	sc := 0

	// Public cols
	if len(publicColumns) > 0 {
		if sc > 0 {
			ew.wtr.NewLine()
		}
		ew.wtr.WriteLine("// public")
		for _, col := range publicColumns {
			writeCol(col)
		}
		sc++
	}

	// Protected cols
	if len(protectedColumns) > 0 {
		if sc > 0 {
			ew.wtr.NewLine()
		}
		ew.wtr.WriteLine("// protected")
		for _, col := range protectedColumns {
			writeCol(col)
		}
		sc++
	}

	// System cols
	if len(systemColumns) > 0 {
		if sc > 0 {
			ew.wtr.NewLine()
		}
		ew.wtr.WriteLine("// system")
		for _, col := range systemColumns {
			writeCol(col)
		}
		sc++
	}

	// Expansion cols
	if len(expansionColumns) > 0 {
		if sc > 0 {
			ew.wtr.NewLine()
		}
		ew.wtr.WriteLine("// expansion")
		for _, col := range expansionColumns {
			writeCol(col)
		}
	}

	// projection column
	ew.wtr.NewLine()
	ew.wtr.WriteLine("// projection")
	ew.wtr.WriteLine("projection %s `json:\"-\"`", tableData.Identifiers.Projection)

	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()
}

func (ew *entityWriter) WriteEntityPermissions(tableData *schemabuilder.Table) {
	for _, p := range tableData.ResourcePermissions.Ordered {
		ew.wtr.WriteLine("var %s = ResourcePermission {", p.VarIdentifier)
		ew.wtr.WriteLine("  DisplayName: %s,", writer.StrLit(p.DisplayName))
		ew.wtr.WriteLine("  Resource: %s,", tableData.Identifiers.ResourceTypeConstIdentifier)
		ew.wtr.WriteLine("  Scope: %s,", p.ScopeIdentifier)
		ew.wtr.WriteLine("  Verb: %s,", p.VerbIdentifier)
		ew.wtr.WriteLine("}")
		ew.wtr.NewLine()
	}
}

func (ew *entityWriter) WriteEntityModelFuncs(tableData *schemabuilder.Table) error {
	ew.WriteGetValueExpressionFunction(tableData)
	ew.wtr.NewLine()

	ew.WriteGetRelatedEntityFunction(tableData)
	ew.wtr.NewLine()

	ew.WriteAddColToProjectionFunction(tableData)
	ew.wtr.NewLine()

	ew.WriteSetProjectionFunction(tableData)
	ew.wtr.NewLine()

	ew.WriteModelMarshalJSONFunction(tableData)
	ew.wtr.NewLine()

	err := ew.WriteGetValueExpressionPrivateFunction(tableData)
	if err != nil {
		return err
	}

	ew.wtr.NewLine()

	return nil
}

func (ew *entityWriter) WriteModelHelperFuncs(tableData *schemabuilder.Table) {
	ew.WriteInitProjectionFunction(tableData)
	ew.wtr.NewLine()

	ew.WriteSliceFromJSONFunction()
	ew.wtr.NewLine()

	ew.WriteTypedSliceFromJSONFunction()
	ew.wtr.NewLine()
}

func (ew *entityWriter) WriteSliceFromJSONFunction() {
	ew.wtr.WriteLine(
		"// %s unmarshals a json array of %s and returns it as a slice",
		ew.table.Identifiers.SliceFromJsonFunc,
		ew.table.Name,
	)

	ew.wtr.WriteLine("func %s(", ew.table.Identifiers.SliceFromJsonFunc)
	ew.wtr.WriteLine("  jsonData []byte,")
	ew.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	ew.wtr.WriteLine(") ([]querymodel.TableModel, error) {")

	ew.wtr.WriteLine("if len(jsonData) == 0 {")
	ew.wtr.WriteLine("return []querymodel.TableModel{}, nil")
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()

	ew.wtr.WriteLine("var concreteSlice []*%s", ew.table.Identifiers.ModelStruct)

	ew.wtr.WriteLine("if err := json.Unmarshal(jsonData, &concreteSlice); err != nil {")
	ew.wtr.WriteLine("return nil, err")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("result := make([]querymodel.TableModel, len(concreteSlice))")
	ew.wtr.NewLine()

	ew.wtr.WriteLine("for i := range concreteSlice {")
	ew.wtr.WriteLine("if err := concreteSlice[i].SetProjection(projectionNode); err != nil{")
	ew.wtr.WriteLine("return nil, err")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("result[i] = concreteSlice[i]")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("return result, nil")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteTypedSliceFromJSONFunction() {
	ew.wtr.WriteLine(
		"// TypedSliceFromJSON unmarshals a json array of %s and returns it as a slice",
		ew.table.Name,
	)

	ew.wtr.WriteLine("func %s(", ew.table.Identifiers.TypedSliceFromJsonFunc)
	ew.wtr.WriteLine("  jsonData []byte,")
	ew.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	ew.wtr.WriteLine(") ([]*%s, error) {", ew.table.Identifiers.ModelStruct)

	ew.wtr.WriteLine("if len(jsonData) == 0 {")
	ew.wtr.WriteLine("return []*%s{}, nil", ew.table.Identifiers.ModelStruct)
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()

	ew.wtr.WriteLine("var results []*%s", ew.table.Identifiers.ModelStruct)
	ew.wtr.WriteLine("if err := json.Unmarshal(jsonData, &results); err != nil {")
	ew.wtr.WriteLine("return nil, err")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("for _, result := range results {")
	ew.wtr.WriteLine("if err := result.SetProjection(projectionNode); err != nil{")
	ew.wtr.WriteLine("return nil, err")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("return results, nil")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteInitProjectionFunction(
	tableData *schemabuilder.Table,
) {
	ew.wtr.WriteLine(
		"func %s() querymodel.Projection {",
		tableData.Identifiers.InitProjectionFunc,
	)
	ew.wtr.WriteLine("return new(%s)", ew.table.Identifiers.Projection)
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteSetProjectionFunction(
	tableData *schemabuilder.Table,
) {
	writeDocComment := func() {
		ew.wtr.WriteLine("// SetProjection sets a projection node and sets projection for itself and any")
		ew.wtr.WriteLine("// child nodes")
	}

	writeSignature := func(receiverParam string, typeName string) {
		ew.wtr.WriteLine(
			"func (%s %s) SetProjection(projectionNode *querymodel.ProjectionNode) error {",
			receiverParam,
			typeName,
		)
	}

	writeProjectionCast := func() {
		ew.wtr.WriteLine("projection := projectionNode.Projection")
		ew.wtr.NewLine()

		ew.wtr.WriteLine("var typedProjection *%s", tableData.Identifiers.Projection)
		ew.wtr.WriteLine("switch p := projection.(type){")
		ew.wtr.WriteLine("case *%s:", tableData.Identifiers.Projection)
		ew.wtr.WriteLine("typedProjection = p")
		ew.wtr.WriteLine("default:")
		ew.wtr.WriteLine("return fmt.Errorf(\"unable to create new slice: invalid projection type received\")")
		ew.wtr.WriteLine("}")
		ew.wtr.NewLine()
	}

	concreteSetterIdentifier := fmt.Sprintf("set%s", tableData.Identifiers.Projection)

	// Write typing function for model
	receiverParam := "m"

	writeDocComment()
	writeSignature(receiverParam, "*"+tableData.Identifiers.ModelStruct)
	writeProjectionCast()
	ew.wtr.WriteLine("return m.%s(*typedProjection, projectionNode.Children)", concreteSetterIdentifier)
	ew.wtr.WriteLine("}")

	// write typing function for model collection
	receiverParam = "ms"

	writeDocComment()
	writeSignature(receiverParam, tableData.Identifiers.CollectionType)
	writeProjectionCast()

	ew.wtr.WriteLine("for _, m := range ms{")
	ew.wtr.WriteLine(
		"if err := m.%s(*typedProjection, projectionNode.Children); err != nil{",
		concreteSetterIdentifier,
	)
	ew.wtr.WriteLine("return err")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("return nil")
	ew.wtr.WriteLine("}")

	// write concrete setter function
	ew.wtr.WriteLine(
		"// %s sets a projection node and sets projection for itself and any",
		concreteSetterIdentifier,
	)
	ew.wtr.WriteLine("// child nodes")

	ew.wtr.WriteLine(
		"func (m *%s) %s(",
		tableData.Identifiers.ModelStruct,
		concreteSetterIdentifier,
	)

	ew.wtr.WriteLine("projection %s,", tableData.Identifiers.Projection)
	ew.wtr.WriteLine("childNodes map[string]*querymodel.ProjectionNode,")
	ew.wtr.WriteLine(") error {")

	ew.wtr.WriteLine("m.projection = projection")
	for _, r := range tableData.RelationshipData.Ordered {
		ew.wtr.WriteLine("if node, exists := childNodes[%s]; exists {", writer.StrLit(r.ExpansionColumn.Name))
		ew.wtr.WriteLine("if m.%s != nil {", r.ExpansionColumn.Identifiers.StructProperty)
		ew.wtr.WriteLine("if err := m.%s.SetProjection(node); err != nil{", r.ExpansionColumn.Identifiers.StructProperty)
		ew.wtr.WriteLine("return err")
		ew.wtr.WriteLine("}")
		ew.wtr.Write("}")

		if r.Type == "querymodel.RelationshipOneToMany" {
			ew.wtr.WriteLine("else{")
			ew.wtr.WriteLine(
				"m.%s = %s{}",
				r.ExpansionColumn.Identifiers.StructProperty,
				tableData.Identifiers.CollectionType,
			)
			ew.wtr.WriteLine("}")
		} else {
			ew.wtr.NewLine()
		}
		ew.wtr.WriteLine("}")
		ew.wtr.NewLine()
	}

	ew.wtr.WriteLine("return nil")
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()
}

func (ew *entityWriter) WriteModelMarshalJSONFunction(
	tableData *schemabuilder.Table,
) {
	ew.wtr.WriteLine(
		"// MarshalJSON marshals %s to a json string based on the projection",
		tableData.Identifiers.ModelStruct,
	)
	ew.wtr.WriteLine(
		"func (m *%s) MarshalJSON() ([]byte, error) {",
		tableData.Identifiers.ModelStruct,
	)

	ew.wtr.WriteLine("var buf bytes.Buffer")
	ew.wtr.WriteLine("buf.WriteByte('{')")
	ew.wtr.NewLine()

	ew.wtr.WriteLine("isFirst := true")

	writeColumn := func(isLastItem bool, column *schemabuilder.Column) {
		ew.wtr.WriteLine("if m.projection.Has(%s) {", column.Identifiers.Projection)
		ew.wtr.WriteLine(
			"err := marshalProperty(&buf, isFirst, %s, m.%s)",
			writer.StrLit(column.Name),
			column.Identifiers.StructProperty,
		)
		ew.wtr.WriteLine("if err != nil {")
		ew.wtr.WriteLine("return nil, err")
		ew.wtr.WriteLine("}")

		if !isLastItem {
			ew.wtr.WriteLine("isFirst = false")
		}

		ew.wtr.WriteLine("}")
		ew.wtr.NewLine()
	}

	colCount := len(tableData.ColumnData.All)
	for i, column := range tableData.ColumnData.All {
		isLastItem := (i == colCount-1)
		writeColumn(isLastItem, column)
	}

	ew.wtr.WriteLine("buf.WriteByte('}')")
	ew.wtr.WriteLine("return buf.Bytes(), nil")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteGetValueExpressionFunction(
	tableData *schemabuilder.Table,
) {
	ew.wtr.WriteLine("// GetValue returns the value from a given path")

	ew.wtr.WriteLine("func (m *%s) GetValue(", tableData.Identifiers.ModelStruct)
	ew.wtr.WriteLine(" v querymodel.ValueBuilder,")
	ew.wtr.WriteLine(" path []*querymodel.TraversalStep,")
	ew.wtr.WriteLine(" columnName string,")
	ew.wtr.WriteLine(") (querymodel.Value, error){")

	ew.wtr.WriteLine("if len(path) > 0 {")

	if len(tableData.RelationshipData.ManyToOneRelationships) > 0 {
		ew.wtr.WriteLine("nextStep := path[0]")
		ew.wtr.WriteLine("nextEntity, nextEntityIsNil, err := m.getRelatedEntity(nextStep.Relationship)")

		ew.wtr.WriteLine("if err != nil {")
		ew.wtr.WriteLine("return nil, err")
		ew.wtr.WriteLine("}")

		ew.wtr.WriteLine("if nextEntityIsNil{")
		ew.wtr.WriteLine("return v.Null(), nil")
		ew.wtr.WriteLine("}")

		ew.wtr.WriteLine("return nextEntity.GetValue(v, path[1:], columnName)")
	} else {
		ew.wtr.WriteLine("return nil, fmt.Errorf(\"unable to get value: invalid path\")")
	}

	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("val, err := m.getValue(columnName, v)")
	ew.wtr.WriteLine("if err != nil {")
	ew.wtr.WriteLine("return nil, err")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("if val == nil{")
	ew.wtr.WriteLine("return v.Null(), nil")
	ew.wtr.WriteLine("}")

	ew.wtr.WriteLine("return val, nil")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteGetRelatedEntityFunction(
	tableData *schemabuilder.Table,
) {
	if len(tableData.RelationshipData.ManyToOneRelationships) == 0 {
		return
	}

	ew.wtr.WriteLine("// getRelatedEntity returns the value from N:1/1:1 relationships as a TableModel")
	ew.wtr.WriteLine("// It will return an error for invalid relationships and relationship types")

	ew.wtr.WriteLine("func (m *%s) getRelatedEntity(", tableData.Identifiers.ModelStruct)
	ew.wtr.WriteLine(" relationship querymodel.RelationshipMetadata,")
	ew.wtr.WriteLine(") (querymodel.TableModel, bool, error) {")

	ew.wtr.WriteLine("switch relationship.Id {")
	for _, relationship := range tableData.RelationshipData.ManyToOneRelationships {
		ew.wtr.WriteLine("case %s:", writer.StrLit(relationship.Id))
		ew.wtr.WriteLine("v := m.%s", writer.SnakeToPascal(relationship.ExpansionColumn.Name))
		ew.wtr.WriteLine("return v, v == nil, nil")
	}

	ew.wtr.WriteLine("default:")
	ew.wtr.WriteLine("return nil, true, fmt.Errorf(")
	ew.wtr.WriteLine("  \"unable to get related entity: unsupported relationship '%%s'\",")
	ew.wtr.WriteLine(" relationship.Id,")
	ew.wtr.WriteLine(")")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) WriteGetValueExpressionPrivateFunction(
	tableData *schemabuilder.Table,
) error {
	ew.wtr.WriteLine("// getValue returns the value from a given column")

	ew.wtr.WriteLine("func (m *%s) getValue(", tableData.Identifiers.ModelStruct)
	ew.wtr.WriteLine("  columnName string,")
	ew.wtr.WriteLine("  v querymodel.ValueBuilder,")
	ew.wtr.WriteLine(") (querymodel.Value, error) {")

	ew.wtr.WriteLine("switch columnName{")
	for _, column := range tableData.ColumnData.Ordered {
		valueExpression, err := ew.buildGetValueExpression(column)
		if err != nil {
			return err
		}

		ew.wtr.WriteLine("case %s:", writer.StrLit(column.Name))
		ew.wtr.WriteLine("%s", valueExpression)
	}

	ew.wtr.WriteLine("default:")
	ew.wtr.WriteLine("return nil, fmt.Errorf(\"unsupported column: '%%s'\", columnName)")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("}")

	return nil
}

func (ew *entityWriter) WriteAddColToProjectionFunction(
	tableData *schemabuilder.Table,
) {
	ew.wtr.WriteLine("// Project adds a column to the model's projection set")

	ew.wtr.WriteLine(
		"func (m *%s) Project(columnName string) error {",
		tableData.Identifiers.ModelStruct,
	)
	ew.wtr.WriteLine("return (&m.projection).Add(columnName)")
	ew.wtr.WriteLine("}")
}

func (ew *entityWriter) buildGetValueExpression(columnData *schemabuilder.Column) (string, error) {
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

	case schemabuilder.GoColTypeBool:
		return fmt.Sprintf(
			"return v.Bool(m.%s), nil",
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

func (ew *entityWriter) WriteEntityModelProjection(
	tableData *schemabuilder.Table,
) error {
	if len(tableData.ColumnData.All) > 64 {
		return fmt.Errorf("model writer currently only supports tables with up to 64 columns")
	}

	// Write the type
	ew.wtr.WriteLine(
		"// %s represents column projection for the %s table.",
		tableData.Identifiers.Projection,
		tableData.Name,
	)
	ew.wtr.WriteLine("type %s uint64", tableData.Identifiers.Projection)
	ew.wtr.NewLine()

	// Write the constants
	ew.wtr.WriteLine("const (")
	for i, col := range tableData.ColumnData.All {
		if i == 0 {
			ew.wtr.WriteLine(
				"%s %s = 1 << iota",
				col.Identifiers.Projection,
				tableData.Identifiers.Projection,
			)
		} else {
			ew.wtr.WriteLine("%s", col.Identifiers.Projection)
		}
	}

	ew.wtr.WriteLine(")")
	ew.wtr.NewLine()

	//Write setter
	ew.wtr.WriteLine("// Add includes a given column within the projection")

	ew.wtr.WriteLine("func (p *%s) Add(columnName string) error {", tableData.Identifiers.Projection)

	ew.wtr.WriteLine("switch columnName{")
	for _, column := range tableData.ColumnData.All {
		ew.wtr.WriteLine("case %s:", writer.StrLit(column.Name))
		ew.wtr.WriteLine("*p |= %s", column.Identifiers.Projection)
	}

	ew.wtr.WriteLine("default:")
	ew.wtr.WriteLine("return fmt.Errorf(\"unsupported column: '%%s'\", columnName)")
	ew.wtr.WriteLine("}")
	ew.wtr.WriteLine("return nil")
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()

	ew.wtr.WriteLine("// Has is used to determine if a given column is in a projection")

	ew.wtr.WriteLine(
		"func (p %s) Has(projection %s) bool {",
		tableData.Identifiers.Projection,
		tableData.Identifiers.Projection,
	)
	ew.wtr.WriteLine("return p&projection != 0")
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()

	// WRITE IS EMPTY
	ew.wtr.WriteLine("// IsEmpty is used to determine if there are no projections")
	ew.wtr.WriteLine("func (p %s) IsEmpty() bool {", tableData.Identifiers.Projection)
	ew.wtr.WriteLine("return p == 0")
	ew.wtr.WriteLine("}")
	ew.wtr.NewLine()

	return nil
}
