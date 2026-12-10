package schemabuilder

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder/schemarepo"
)

type relationshipType string
type MsqlDataTypeName string

const (
	RelationshipOneToMany relationshipType = "1:N"
	RelationshipManyToOne relationshipType = "N:1"
)

const (
	MsqlTypeUniqueIdentifier MsqlDataTypeName = "uniqueidentifier"
	MsqlTypeTinyInt          MsqlDataTypeName = "tinyint"
	MsqlTypeNvarchar         MsqlDataTypeName = "nvarchar"
	MsqlTypeInt              MsqlDataTypeName = "int"
	MsqlTypeGeography        MsqlDataTypeName = "geography"
	MsqlTypeDateTimeOffset   MsqlDataTypeName = "datetimeoffset"
)

type GoColType string

const (
	GoColTypeId     GoColType = "mssql.UniqueIdentifier"
	GoColTypeString GoColType = "string"
	GoColTypeInt64  GoColType = "int64"
	GoColTypeUInt8  GoColType = "uint8"
	GoColTypeTime   GoColType = "*time.Time"
	GoColTypePoint  GoColType = "*querymodel.Point"
)

func (t GoColType) String() string {
	return string(t)
}

type QueryModelType string

const (
	QueryModelTypeEnum   QueryModelType = "DbTypeEnum"
	QueryModelTypeString QueryModelType = "DbTypeString"
	QueryModelTypeInt    QueryModelType = "DbTypeInt"
	QueryModelTypeDate   QueryModelType = "DbTypeDate"
	QueryModelTypePoint  QueryModelType = "DbTypePoint"
)

func (t QueryModelType) String() string {
	return string(t)
}

type AppColType interface {
	IsAppColType()
}

type AppColTypeString struct {
	MaxLenth int16
}

func (t AppColTypeString) IsAppColType() {}

type AppColTypeInteger struct{}

func (t AppColTypeInteger) IsAppColType() {}

type AppColTypeDate struct{}

func (t AppColTypeDate) IsAppColType() {}

type AppColTypePoint struct{}

func (t AppColTypePoint) IsAppColType() {}

type AppColTypeIdentifier struct{}

func (t AppColTypeIdentifier) IsAppColType() {}

type AppColTypeEnum struct {
	EnumData *Enum
}

func (t AppColTypeEnum) IsAppColType() {}

type AppColTypeLookup struct {
	Relationship *Relationship
}

func (t AppColTypeLookup) IsAppColType() {}

type ColumnIdentifiers struct {
	StructProperty string
	Projection     string
}

type ColumnAccessLevel uint8

const (
	ColumnAccessLevelSystem ColumnAccessLevel = iota
	ColumnAccessLevelProtected
	ColumnAccessLevelPublic
)

type Column struct {
	Name              string
	DisplayName       string
	ColumnAccessLevel ColumnAccessLevel
	Identifiers       ColumnIdentifiers
	TypeData          TypeData
	IsExpansionColumn bool
}

type Relationship struct {
	Id   string
	Type relationshipType

	ColumnName string
	Column     *Column

	ExpansionColumn *Column

	RelatedTableName string
	RelatedTable     *Table

	RelatedColumnName string
	RelatedColumn     *Column
}

type TableIdentifiers struct {
	ModelPascal string
	ModelCamel  string

	ModelStruct    string
	CollectionType string
	ResourceType   string
	Projection     string

	ResourceGetter       string
	ColumnDefinitionsVar string
	RelationshipBuilder  string
}

type TypeData struct {
	DbType                   MsqlDataTypeName
	GoTypeIdentifier         GoColType
	QueryModelTypeIdentifier QueryModelType
	AppType                  AppColType
}

type ColumnData struct {
	// Map is a mapping from a columns database name to the column data
	Map map[string]*Column

	// Ordered is the collection of columns sorted in alphabetical order - This
	// should be used when writing the model to ensure deterministic output
	Ordered []*Column

	All []*Column

	PrimaryKey *Column

	// NameColumn is the column used as the display name/label for a given record
	// - This model requires that the display name is a string type
	NameColumn *Column
}

type RelationshipData struct {
	// Map is a mapping from a relationship column name to a relationship
	Map map[string]*Relationship

	// Ordered is the collection of relaitonships, sorted by the column name
	Ordered []*Relationship

	OneToManyRelationships []*Relationship
	ManyToOneRelationships []*Relationship
}

type View struct {
	FullyQualifiedName string
	Columns            []string
	ColumnMap          map[string]struct{}
}

type Views struct {
	Public    *View
	Protected *View
}

type Table struct {
	// Name is the database name of the table
	Name string

	// FullyQualifiedName is the full database name of the table including the
	// schema
	FullyQualifiedName string

	// DisplayName is the display name of the table
	DisplayName string

	// PluralName is the plural display name for the table
	PluralDisplayName string

	// PrimaryColumn is the column used as a display name for individual records,
	// e.g. to use in place of the raw id for lookup columns
	PrimaryColumn *Column

	// Identifiers is the collection of identifiers used when building models and
	// data structures for the table
	Identifiers TableIdentifiers

	ColumnData       ColumnData
	RelationshipData RelationshipData
	Enums            map[string]*Enum

	Views Views
}

type TableData struct {
	Map     map[string]*Table
	Ordered []*Table
}

type EnumOption struct {
	Value        uint8
	Label        string
	ConstantName string
}

type Enum struct {
	DbName        string
	TypeName      string
	OptionSetName string
	Options       []EnumOption
}

type EnumData struct {
	DbNameMap   map[string]*Enum
	TypeNameMap map[string]*Enum
	Ordered     []*Enum
}

type Schema struct {
	TableData TableData
	EnumData  EnumData
}

func BuildSchemaModel(
	connectionString string,
	doUseCache bool,
) (*Schema, error) {

	cachePath, err := filepath.Abs("tools/schemabuilder/_metadata_cache.json")
	if err != nil {
		return nil, err
	}

	repo, err := schemarepo.NewSchemaRepo(connectionString)
	if err != nil {
		return nil, err
	}

	tableData, err := repo.GetTableData(cachePath, doUseCache, schemarepo.SchemaNames{
		Model:  "hg",
		Enum:   "hg_enum",
		System: "hg_system",
		Api:    "hg_api",
	})
	if err != nil {
		return nil, err
	}

	return buildModel(tableData)
}

func buildModel(metadata *schemarepo.DatabaseSchema) (*Schema, error) {
	enumData := buildEnumData(metadata)

	schema := &Schema{
		TableData: TableData{
			Map:     make(map[string]*Table),
			Ordered: make([]*Table, 0),
		},
		EnumData: enumData,
	}

	// Build Table
	for _, tableData := range metadata.Tables {
		table, err := buildTable(
			metadata,
			enumData,
			tableData,
		)
		if err != nil {
			return nil, err
		}

		schema.TableData.Map[table.Name] = table
		schema.TableData.Ordered = append(schema.TableData.Ordered, table)
	}

	slices.SortFunc(schema.TableData.Ordered, func(a *Table, b *Table) int {
		return strings.Compare(a.Name, b.Name)
	})

	if err := schema.enrichRelationshipData(); err != nil {
		return nil, err
	}

	if err := validateSchemaRelationshipData(schema); err != nil {
		return nil, err
	}

	return schema, nil
}

func (s Schema) enrichRelationshipData() error {
	for _, localTable := range s.TableData.Ordered {
		for _, relationship := range localTable.RelationshipData.Ordered {

			localColumn, exists := localTable.ColumnData.Map[relationship.ColumnName]
			if !exists {
				return fmt.Errorf(
					"unable to enrich relationship data: cannot access column %s",
					relationship.ColumnName,
				)
			}

			foreignTable, exists := s.TableData.Map[relationship.RelatedTableName]
			if !exists {
				return fmt.Errorf(
					"unable to enrich relationship data: cannot access table %s",
					relationship.RelatedTableName,
				)
			}

			foreignColumn, exists := foreignTable.ColumnData.Map[relationship.RelatedColumnName]
			if !exists {
				return fmt.Errorf(
					"unable to enrich relationship data: cannot access column %s",
					relationship.RelatedColumnName,
				)
			}

			relationship.ExpansionColumn.TypeData = TypeData{
				DbType: MsqlTypeNvarchar,
				GoTypeIdentifier: GoColType(
					fmt.Sprintf("*%s", foreignTable.Identifiers.ModelStruct),
				),
				QueryModelTypeIdentifier: QueryModelTypeString,
				AppType: AppColTypeLookup{
					Relationship: relationship,
				},
			}

			relationship.Column = localColumn
			relationship.RelatedTable = foreignTable
			relationship.RelatedColumn = foreignColumn
		}
	}
	return nil
}

func buildEnumData(schema *schemarepo.DatabaseSchema) EnumData {
	data := EnumData{
		DbNameMap:   make(map[string]*Enum, len(schema.Enums)),
		TypeNameMap: make(map[string]*Enum, len(schema.Enums)),
		Ordered:     make([]*Enum, 0, len(schema.Enums)),
	}

	for _, enumData := range schema.Enums {
		typeName := fmt.Sprintf("Enum%s", snakeToPascal(enumData.Name))
		e := &Enum{
			DbName:        enumData.Name,
			TypeName:      typeName,
			OptionSetName: fmt.Sprintf("%sOptions", typeName),
			Options:       make([]EnumOption, 0, len(enumData.Values)),
		}

		for _, v := range enumData.Values {
			v := EnumOption{
				Value: v.Value,
				Label: v.DisplayName,
				ConstantName: fmt.Sprintf(
					"%s%s",
					e.TypeName,
					snakeToPascal(strings.ReplaceAll(v.DisplayName, " ", "_")),
				),
			}
			e.Options = append(e.Options, v)
		}

		data.DbNameMap[e.DbName] = e
		data.TypeNameMap[e.TypeName] = e
		data.Ordered = append(data.Ordered, e)
	}

	slices.SortFunc(data.Ordered, func(a *Enum, b *Enum) int {
		return strings.Compare(a.TypeName, b.TypeName)
	})

	return data
}

func buildTable(
	schema *schemarepo.DatabaseSchema,
	enumData EnumData,
	tableData *schemarepo.TableSchemaData,
) (*Table, error) {

	relationshipData, err := buildRelationshipData(
		schema,
		tableData,
	)
	if err != nil {
		return nil, err
	}

	views, err := buildViews(tableData)
	if err != nil {
		return nil, err
	}

	columnData, err := buildColumnData(tableData, views, enumData, relationshipData)
	if err != nil {
		return nil, err
	}

	err = validateColumnData(columnData)
	if err != nil {
		return nil, err
	}

	tableNamePascal := snakeToPascal(tableData.Name)
	tableNameCamel := snakeToCamel(tableData.Name)

	displayName := tableData.ResourceData.DisplayName
	if displayName == "" {
		return nil, fmt.Errorf(
			"unable to build table '%s': display name is not set",
			tableData.Name,
		)
	}

	pluralName := tableData.ResourceData.PluralName
	if pluralName == "" {
		return nil, fmt.Errorf(
			"unable to build table '%s': plural name is not set",
			tableData.Name,
		)
	}

	primaryColumnName := tableData.ResourceData.PrimaryColumnName
	if primaryColumnName == "" {
		return nil, fmt.Errorf(
			"unable to build table '%s': primary column is not set",
			tableData.Name,
		)
	}

	primaryColumn, exists := columnData.Map[primaryColumnName]
	if !exists {
		return nil, fmt.Errorf(
			"unable to build table '%s': primary column '%s' does not exist",
			tableData.Name,
			primaryColumnName,
		)
	}

	switch pc := primaryColumn.TypeData.AppType.(type) {
	case AppColTypeString:
		if pc.MaxLenth < 1 || pc.MaxLenth > 255 {
			return nil, fmt.Errorf(
				"unable to build table '%s': primary column '%s' must have a max length of 1-255",
				tableData.Name,
				primaryColumnName,
			)
		}
	default:
		return nil, fmt.Errorf(
			"unable to build table '%s': primary column '%s' must be a string type",
			tableData.Name,
			primaryColumnName,
		)
	}

	enums := map[string]*Enum{}
	for _, col := range columnData.Ordered {
		switch t := col.TypeData.AppType.(type) {
		case AppColTypeEnum:
			enums[t.EnumData.TypeName] = t.EnumData
		}
	}

	return &Table{
		Name:               tableData.Name,
		FullyQualifiedName: fmt.Sprintf("%s.%s", tableData.Schema, tableData.Name),

		DisplayName:       displayName,
		PluralDisplayName: pluralName,
		PrimaryColumn:     primaryColumn,

		Views: views,

		Identifiers: TableIdentifiers{
			ModelPascal: tableNamePascal,
			ModelCamel:  tableNameCamel,

			ModelStruct:    fmt.Sprintf("%sModel", tableNamePascal),
			CollectionType: fmt.Sprintf("%sModels", tableNamePascal),
			Projection:     fmt.Sprintf("%sProjection", tableNamePascal),
			ResourceType:   fmt.Sprintf("%sResource", tableNameCamel),

			ResourceGetter:       fmt.Sprintf("get%sResource", tableNamePascal),
			ColumnDefinitionsVar: fmt.Sprintf("%sColumns", tableNameCamel),
			RelationshipBuilder:  fmt.Sprintf("build%sRelationships", tableNamePascal),
		},

		ColumnData:       columnData,
		RelationshipData: relationshipData,
		Enums:            enums,
	}, nil
}

func buildRelationshipData(
	schema *schemarepo.DatabaseSchema,
	tableSchemaData *schemarepo.TableSchemaData,
) (RelationshipData, error) {
	data := RelationshipData{
		Map:                    map[string]*Relationship{},
		Ordered:                []*Relationship{},
		ManyToOneRelationships: []*Relationship{},
		OneToManyRelationships: []*Relationship{},
	}

	for _, metadata := range schema.Relationships {
		// check table relates to the table
		if metadata.ParentTable != tableSchemaData.Name &&
			metadata.ReferencedTable != tableSchemaData.Name {
			continue
		}

		relType, err := getRelationshipType(tableSchemaData, metadata)
		if err != nil {
			return data, err
		}

		expansionColName, err := relationshipExpansionColumnName(relType, metadata)
		if err != nil {
			return data, err
		}
		displayName := snakeToDisplayName(expansionColName)

		expansionColumn := &Column{
			Name: expansionColName,
			Identifiers: ColumnIdentifiers{
				StructProperty: snakeToPascal(expansionColName),
				Projection:     getColProjectionId(tableSchemaData.Name, metadata.Name),
			},
			DisplayName:       displayName,
			IsExpansionColumn: true,
		}

		var relationship *Relationship = nil
		if relType == RelationshipManyToOne {
			relationship = &Relationship{
				Id:                relationshipId(metadata),
				Type:              relType,
				ColumnName:        metadata.ParentColumn,
				ExpansionColumn:   expansionColumn,
				RelatedTableName:  metadata.ReferencedTable,
				RelatedColumnName: metadata.ReferencedColumn,
			}
			data.ManyToOneRelationships = append(data.ManyToOneRelationships, relationship)

		} else {
			relationship = &Relationship{
				Id:                relationshipId(metadata),
				Type:              relType,
				ColumnName:        expansionColName,
				ExpansionColumn:   expansionColumn,
				RelatedTableName:  metadata.ParentTable,
				RelatedColumnName: metadata.ParentColumn,
			}
			data.OneToManyRelationships = append(data.OneToManyRelationships, relationship)
		}

		data.Map[relationship.ColumnName] = relationship
		data.Ordered = append(data.Ordered, relationship)
	}

	slices.SortFunc(data.Ordered, func(a *Relationship, b *Relationship) int {
		return strings.Compare(a.ColumnName, b.ColumnName)
	})

	slices.SortFunc(data.ManyToOneRelationships, func(a *Relationship, b *Relationship) int {
		return strings.Compare(a.ColumnName, b.ColumnName)
	})

	slices.SortFunc(data.OneToManyRelationships, func(a *Relationship, b *Relationship) int {
		return strings.Compare(a.ColumnName, b.ColumnName)
	})

	return data, nil
}

func buildViews(
	tableData *schemarepo.TableSchemaData,
) (Views, error) {
	o := Views{}

	viewCount := len(tableData.Views)
	if viewCount != 1 && viewCount != 2 {
		return o, fmt.Errorf("unable to build views: invalid view count: %d", viewCount)
	}

	expectedPublicViewName := tableData.Name
	expectedPrivateViewName := fmt.Sprintf("%s_protected", tableData.Name)

	for _, rawView := range tableData.Views {
		v := View{
			FullyQualifiedName: fmt.Sprintf("%s.%s", rawView.Schema, rawView.Name),
			Columns:            rawView.Columns,
			ColumnMap:          map[string]struct{}{},
		}

		for _, col := range v.Columns {
			v.ColumnMap[col] = struct{}{}
		}

		switch rawView.Name {
		case expectedPublicViewName:
			o.Public = &v
		case expectedPrivateViewName:
			o.Protected = &v
		default:
			return o, fmt.Errorf("unable to build views: invalid public view name: %s", rawView.Name)
		}
	}

	if o.Public == nil {
		return o, fmt.Errorf("unable to build views: a public view must be defined")
	}
	return o, nil
}

func buildColumnData(
	tableData *schemarepo.TableSchemaData,
	views Views,
	enumData EnumData,
	relationshipData RelationshipData,
) (ColumnData, error) {
	columnData := ColumnData{
		Map:     map[string]*Column{},
		Ordered: make([]*Column, 0, len(tableData.Columns)),
		All:     make([]*Column, 0, len(tableData.Columns)),
	}

	for _, columnMetadata := range tableData.Columns {
		typeData, err := parseTypeData(relationshipData, enumData, columnMetadata)
		if err != nil {
			return columnData, err
		}

		displayName := snakeToDisplayName(columnMetadata.Name)

		accessLevel := ColumnAccessLevelSystem
		if _, isPublic := views.Public.ColumnMap[columnMetadata.Name]; isPublic {
			accessLevel = ColumnAccessLevelPublic
		} else if views.Protected != nil {
			if _, isProtected := views.Protected.ColumnMap[columnMetadata.Name]; isProtected {
				accessLevel = ColumnAccessLevelProtected
			}
		}

		col := &Column{
			Name:              columnMetadata.Name,
			ColumnAccessLevel: accessLevel,
			Identifiers: ColumnIdentifiers{
				StructProperty: snakeToPascal(columnMetadata.Name),
				Projection:     getColProjectionId(tableData.Name, columnMetadata.Name),
			},
			DisplayName: displayName,
			TypeData:    *typeData,
		}

		columnData.Map[col.Name] = col
		columnData.Ordered = append(columnData.Ordered, col)
		columnData.All = append(columnData.All, col)

		if columnMetadata.PrimaryKeyOrdinal > 0 {
			if columnData.PrimaryKey != nil {
				return columnData, fmt.Errorf(
					"unable to build column data for %s.%s: multiple primary keys are not currently supported",
					tableData.Name,
					columnMetadata.Name,
				)
			}

			columnData.PrimaryKey = col
		}
	}

	for _, relationship := range relationshipData.Ordered {
		columnData.Map[relationship.ExpansionColumn.Name] = relationship.ExpansionColumn
		columnData.All = append(columnData.All, relationship.ExpansionColumn)
	}

	slices.SortFunc(columnData.Ordered, func(a *Column, b *Column) int {
		return strings.Compare(a.Name, b.Name)
	})

	slices.SortFunc(columnData.All, func(a *Column, b *Column) int {
		return strings.Compare(a.Name, b.Name)
	})

	return columnData, nil
}

func validateSchemaRelationshipData(schema *Schema) error {
	for _, table := range schema.TableData.Ordered {
		if err := validateRelationshipData(table.RelationshipData); err != nil {
			return err
		}
	}
	return nil
}

func validateRelationshipData(relationshipData RelationshipData) error {

	for _, nToOneRel := range relationshipData.ManyToOneRelationships {
		if nToOneRel.Column.TypeData.DbType != MsqlTypeUniqueIdentifier {
			return fmt.Errorf(
				"invalid relationship: '%s': local column must be of type '%s'",
				nToOneRel.Id,
				MsqlTypeUniqueIdentifier,
			)
		}
	}

	return nil
}

func validateColumnData(columnData ColumnData) error {
	if columnData.PrimaryKey.TypeData.DbType != MsqlTypeUniqueIdentifier {
		return fmt.Errorf(
			"invalid column data for %s: the primary key must be of type %s",
			columnData.NameColumn.Name,
			MsqlTypeUniqueIdentifier,
		)
	}

	if len(columnData.All) > 64 {
		return fmt.Errorf(
			"this app currently only supports tables with up to 64 columns",
		)
	}

	return nil
}

func parseTypeData(
	relationships RelationshipData,
	enumData EnumData,
	columnSchemaData *schemarepo.ColumnSchemaData,
) (*TypeData, error) {
	switch columnSchemaData.Type {

	case schemarepo.MsqlTypeUniqueIdentifier:
		return parseUniqueIdentifierType(relationships, columnSchemaData)

	case schemarepo.MsqlTypeNvarchar:
		return &TypeData{
			DbType:                   MsqlTypeNvarchar,
			GoTypeIdentifier:         GoColTypeString,
			QueryModelTypeIdentifier: QueryModelTypeString,
			AppType: AppColTypeString{
				MaxLenth: columnSchemaData.MaxLength / 2, // convert from bytes to chars(2 bytes)
			},
		}, nil

	case schemarepo.MsqlTypeInt:
		return &TypeData{
			DbType:                   MsqlTypeInt,
			GoTypeIdentifier:         GoColTypeInt64,
			QueryModelTypeIdentifier: QueryModelTypeInt,
			AppType:                  AppColTypeInteger{},
		}, nil

	case schemarepo.MsqlTypeTinyInt:
		return parseTinyIntType(
			enumData,
			columnSchemaData,
		)

	case schemarepo.MsqlTypeDateTimeOffset:
		return &TypeData{
			DbType:                   MsqlTypeDateTimeOffset,
			GoTypeIdentifier:         GoColTypeTime,
			QueryModelTypeIdentifier: QueryModelTypeDate,
			AppType:                  AppColTypeDate{},
		}, nil

	case schemarepo.MsqlTypeGeography:
		return parseGeographyType(columnSchemaData)

	default:
		return nil, fmt.Errorf("unable to map '%s' to go type", columnSchemaData.Type)
	}
}

func parseTinyIntType(
	enumData EnumData,
	columnData *schemarepo.ColumnSchemaData,
) (*TypeData, error) {

	if columnData.EnumCheck == nil {
		return &TypeData{
			DbType:                   MsqlTypeTinyInt,
			GoTypeIdentifier:         GoColTypeUInt8,
			QueryModelTypeIdentifier: QueryModelTypeInt,
			AppType:                  AppColTypeInteger{},
		}, nil
	}

	enum, exists := enumData.DbNameMap[columnData.EnumCheck.EnumName]
	if !exists {
		return nil, fmt.Errorf(
			"unable to parse column '%s': Unable to access enum '%s'",
			columnData.Name,
			columnData.EnumCheck.EnumName,
		)
	}

	return &TypeData{
		DbType:                   MsqlTypeTinyInt,
		GoTypeIdentifier:         GoColType(enum.TypeName),
		QueryModelTypeIdentifier: QueryModelTypeEnum,
		AppType: AppColTypeEnum{
			EnumData: enum,
		},
	}, nil
}

func parseUniqueIdentifierType(
	relationships RelationshipData,
	columnData *schemarepo.ColumnSchemaData,
) (*TypeData, error) {

	if relationship, exists := relationships.Map[columnData.Name]; exists {
		return &TypeData{
			DbType:                   MsqlTypeUniqueIdentifier,
			GoTypeIdentifier:         GoColTypeId,
			QueryModelTypeIdentifier: QueryModelTypeString,
			AppType: AppColTypeLookup{
				Relationship: relationship,
			},
		}, nil
	}

	return &TypeData{
		DbType:                   MsqlTypeUniqueIdentifier,
		GoTypeIdentifier:         GoColTypeId,
		QueryModelTypeIdentifier: QueryModelTypeString,
		AppType:                  AppColTypeIdentifier{},
	}, nil
}

func parseGeographyType(
	columnData *schemarepo.ColumnSchemaData,
) (*TypeData, error) {

	var geographyTypeRegex = regexp.MustCompile(
		`(?i)STGeometryType\]\(\)\s*=\s*'([^']+)'`,
	)

	geographyType := ""
	for _, currentCheck := range columnData.Checks {
		matches := geographyTypeRegex.FindStringSubmatch(currentCheck.Definition)

		if len(matches) == 2 {
			geographyType = matches[1]
		}
	}
	if geographyType == "" {
		return nil, fmt.Errorf("unable to parse geography type: type check not defined")
	}

	switch geographyType {

	case "Point":
		return &TypeData{
			DbType:                   MsqlTypeGeography,
			GoTypeIdentifier:         GoColTypePoint,
			QueryModelTypeIdentifier: QueryModelTypePoint,
			AppType:                  AppColTypePoint{},
		}, nil

	default:
		return nil, fmt.Errorf(
			"unable to parse geography type: unrecognised type: '%s'",
			geographyType,
		)
	}
}

func getRelationshipType(
	tableData *schemarepo.TableSchemaData,
	relationship *schemarepo.RelationshipSchemaData,
) (relationshipType, error) {
	if relationship.ParentTable == tableData.Name {
		return RelationshipManyToOne, nil
	}

	if relationship.ReferencedTable == tableData.Name {
		return RelationshipOneToMany, nil
	}

	return RelationshipManyToOne, fmt.Errorf(
		"unable to build relationship type: table is not a party to the relationship",
	)
}

func relationshipExpansionColumnName(
	relationshipType relationshipType,
	relationship *schemarepo.RelationshipSchemaData,
) (string, error) {
	switch relationshipType {
	case RelationshipManyToOne:
		col := relationship.ParentColumn
		if !strings.HasSuffix(col, "_id") {
			return "", fmt.Errorf("unable to build relationship: 'N' columns must have a _id suffix")
		}
		return strings.TrimSuffix(col, "_id"), nil

	case RelationshipOneToMany:
		return fmt.Sprintf(
			"%s_%s_%s",
			relationship.ParentTable,
			relationship.ReferencedTable,
			relationship.ParentColumn,
		), nil

	default:
		return "", fmt.Errorf("unable to build relationship: invalid relationship type")
	}
}

func relationshipId(relationship *schemarepo.RelationshipSchemaData) string {
	return fmt.Sprintf(
		"%s_%s_%s_%s",
		relationship.ParentTable,
		relationship.ParentColumn,
		relationship.ReferencedTable,
		relationship.ReferencedColumn,
	)
}

func snakeToDisplayName(s string) string {
	parts := strings.Split(s, "_")

	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}

	return strings.Join(parts, " ")
}

func getColProjectionId(tableName, columnName string) string {
	return fmt.Sprintf("%sProjection%s", snakeToCamel(tableName), snakeToPascal(columnName))
}

func snakeToPascal(s string) string {
	parts := strings.Split(s, "_")

	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}

	return strings.Join(parts, "")
}

func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")

	for i, part := range parts {
		if part == "" {
			continue
		}
		if i == 0 {
			parts[i] = strings.ToLower(part[:1]) + strings.ToLower(part[1:])
		} else {
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		}
	}

	return strings.Join(parts, "")
}
