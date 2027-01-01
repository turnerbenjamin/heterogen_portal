package schemabuilder

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder/schemarepo"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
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
	MsqlTypeDateTimeBool     MsqlDataTypeName = "bool"
)

type GoColType string

const (
	GoColTypeId     GoColType = "mssql.UniqueIdentifier"
	GoColTypeString GoColType = "string"
	GoColTypeUInt8  GoColType = "uint8"
	GoColTypeInt16  GoColType = "int16"
	GoColTypeInt32  GoColType = "int32"
	GoColTypeTime   GoColType = "*time.Time"
	GoColTypePoint  GoColType = "*querymodel.Point"
	GoColTypeBool   GoColType = "bool"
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
	QueryModelTypeBit    QueryModelType = "DbTypeBit"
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

type AppColTypeBool struct{}

func (t AppColTypeBool) IsAppColType() {}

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
	CamelName                   string
	PascalName                  string
	ResourceRoot                string
	ModelStruct                 string
	CollectionType              string
	Projection                  string
	InitProjectionFunc          string
	ResourceTypeConstIdentifier string
	SliceFromJsonFunc           string
	TypedSliceFromJsonFunc      string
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

	PrimaryKeys []*Column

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

type PublicViewIdentifiers struct {
	Struct       string
	SingletonVar string
}

type PermissionAwareViewIdentifiers struct {
	Struct      string
	Constructor string
}

type ViewType uint8

const (
	ViewTypePublic ViewType = iota
	ViewTypeProtected
)

type View struct {
	Name                  string
	Type                  ViewType
	MetadataVarIdentifier string
	FullyQualifiedName    string
	Columns               []string
	ColumnMap             map[string]struct{}
}

type ViewsIdentifiers struct {
	Public          *PublicViewIdentifiers
	PermissionAware *PermissionAwareViewIdentifiers
}

type Views struct {
	Public      *View
	Protected   *View
	Identifiers ViewsIdentifiers
}

type TableType uint8

const (
	TableTypeEntity    TableType = 1
	TableTypeIntersect TableType = 2
)

type ResourcePermissionScope uint8

const (
	ResourcePermissionScopeNil    ResourcePermissionScope = 0
	ResourcePermissionScopeGlobal ResourcePermissionScope = 1
	ResourcePermissionScopeRecord ResourcePermissionScope = 2
)

type ResourcePermissionVerb uint8

const (
	ResourcePermissionVerbNil    ResourcePermissionVerb = 0
	ResourcePermissionVerbRead   ResourcePermissionVerb = 1
	ResourcePermissionVerbCreate ResourcePermissionVerb = 2
	ResourcePermissionVerbUpdate ResourcePermissionVerb = 3
	ResourcePermissionVerbDelete ResourcePermissionVerb = 4
)

type ResourcePermission struct {
	VarIdentifier   string
	ConstIdentifier string
	Offset          int16
	ResourceName    string
	DisplayName     string
	ScopeIdentifier string
	VerbIdentifier  string
}

type MiscPermission struct {
	Id              string
	ConstIdentifier string
	DisplayName     string
	Offset          int16
}

type MiscPermissions struct {
	Map     map[string]*MiscPermission
	Ordered []*MiscPermission
}

func NewResourcePermission(t *schemarepo.TableSchemaData, p schemarepo.ResourcePermission) (*ResourcePermission, error) {
	scopeString := ""
	switch p.Scope {
	case uint8(ResourcePermissionScopeGlobal):
		scopeString = "Global"
	case uint8(ResourcePermissionScopeRecord):
		scopeString = "Record"
	default:
		return nil, fmt.Errorf("unable to write entity permissions: unrecognised scope: %d", p.Scope)
	}

	verbString := ""
	switch p.Verb {
	case uint8(ResourcePermissionVerbRead):
		verbString = "Read"
	case uint8(ResourcePermissionVerbCreate):
		verbString = "Create"
	case uint8(ResourcePermissionVerbUpdate):
		verbString = "Update"
	case uint8(ResourcePermissionVerbDelete):
		verbString = "Delete"
	default:
		return nil, fmt.Errorf("unable to write entity permissions: unrecognised scope: %d", p.Scope)
	}

	permissionIdentifier := writer.SnakeToPascal(fmt.Sprintf(
		"%s_%s_%s",
		t.Name,
		verbString,
		scopeString,
	))

	return &ResourcePermission{
		VarIdentifier:   fmt.Sprintf("ResourcePermission%s", permissionIdentifier),
		ConstIdentifier: fmt.Sprintf("ResourcePermissionKey%s", permissionIdentifier),
		ResourceName:    p.PermissionName,
		Offset:          p.Offset,
		DisplayName: fmt.Sprintf(
			"%s %s: %s",
			snakeToDisplayName(t.Name),
			verbString,
			scopeString,
		),
		ScopeIdentifier: fmt.Sprintf("ResourcePermissionScope%s", scopeString),
		VerbIdentifier:  fmt.Sprintf("ResourcePermissionVerb%s", verbString),
	}, nil
}

type ResourcePermissions struct {
	Ordered []*ResourcePermission

	ReadGlobal *ResourcePermission
	ReadRecord *ResourcePermission

	CreateGlobal *ResourcePermission
	CreateRecord *ResourcePermission

	UpdateGlobal *ResourcePermission
	UpdateRecord *ResourcePermission

	DeleteGlobal *ResourcePermission
	DeleteRecord *ResourcePermission
}

type AgencyData struct {
	AgencyTable  *Table
	AgencyColumn *Column
}

type Table struct {
	metadata *schemarepo.TableSchemaData

	// Name is the database name of the table
	Name string

	// Type is the table type
	Type TableType

	// FullyQualifiedName is the full database name of the table including the
	// schema
	FullyQualifiedName string

	// DisplayName is the display name of the table
	DisplayName string

	// PluralName is the plural display name for the table
	PluralDisplayName string

	// PrimaryColumn is the column used as a display name for individual records,
	// e.g. to use in place of the raw id for lookup columns. This will be nil for
	// intersect tables
	PrimaryColumn *Column

	// Identifiers is the collection of identifiers used when building models and
	// data structures for the table
	Identifiers TableIdentifiers

	ColumnData       ColumnData
	RelationshipData RelationshipData
	Enums            map[string]*Enum

	AgencyData          *AgencyData
	Views               Views
	ResourcePermissions ResourcePermissions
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
	TableData             TableData
	EnumData              EnumData
	ResourcePermissionMap map[string]map[ResourcePermissionVerb]map[ResourcePermissionScope]*ResourcePermission
	MiscPermissions       MiscPermissions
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

	schemaNames := schemarepo.SchemaNames{
		Model:  "hg",
		Enum:   "hg_enum",
		System: "hg_system",
		Api:    "hg_api",
	}

	tableData, err := repo.GetTableData(cachePath, doUseCache, schemaNames)
	if err != nil {
		return nil, err
	}

	return buildModel(schemaNames, tableData)
}

func buildModel(
	schemaNames schemarepo.SchemaNames,
	metadata *schemarepo.DatabaseSchema,
) (*Schema, error) {
	permissionData, err := buildResourcePermissionData(metadata)
	if err != nil {
		return nil, err
	}

	enumData := buildEnumData(metadata)

	schema := &Schema{
		TableData: TableData{
			Map:     make(map[string]*Table),
			Ordered: make([]*Table, 0),
		},
		EnumData:              enumData,
		ResourcePermissionMap: permissionData,
		MiscPermissions:       buildMiscPermissionsData(metadata),
	}

	// Build Table
	for _, tableData := range metadata.Tables {
		if tableData.ResourceData == nil {
			return nil, fmt.Errorf(
				"invalid table data for %s: all tables must have a resource entry",
				tableData.Name,
			)
		}

		table, err := buildTable(
			schemaNames,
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

	if err := schema.enrichAgencyData(); err != nil {
		return nil, err
	}

	if err := schema.enrichRelationshipData(); err != nil {
		return nil, err
	}

	if err := validateSchemaRelationshipData(schema); err != nil {
		return nil, err
	}

	return schema, nil
}

func buildResourcePermissionData(
	metadata *schemarepo.DatabaseSchema,
) (map[string]map[ResourcePermissionVerb]map[ResourcePermissionScope]*ResourcePermission, error) {
	o := map[string]map[ResourcePermissionVerb]map[ResourcePermissionScope]*ResourcePermission{}
	var err error

	for _, t := range metadata.Tables {
		for _, p := range t.ResourceData.ResourcePermissions {
			if _, exists := o[t.Name]; !exists {
				o[t.Name] = map[ResourcePermissionVerb]map[ResourcePermissionScope]*ResourcePermission{}
			}

			v := ResourcePermissionVerb(p.Verb)
			if _, exists := o[t.Name][v]; !exists {
				o[t.Name][v] = map[ResourcePermissionScope]*ResourcePermission{}
			}

			s := ResourcePermissionScope(p.Scope)

			o[t.Name][v][s], err = NewResourcePermission(t, p)
			if err != nil {
				return nil, err
			}
		}
	}
	return o, nil
}

func buildMiscPermissionsData(
	metadata *schemarepo.DatabaseSchema,
) MiscPermissions {
	o := MiscPermissions{
		Map:     map[string]*MiscPermission{},
		Ordered: []*MiscPermission{},
	}

	for _, p := range metadata.MiscPermissions {
		constId := fmt.Sprintf("MiscPermission%s", writer.SnakeToPascal(p.DisplayName))

		p := &MiscPermission{
			Id:              writer.SnakeToCamel(p.DisplayName),
			ConstIdentifier: constId,
			Offset:          p.Offset,
			DisplayName:     p.DisplayName,
		}

		o.Ordered = append(o.Ordered, p)
		o.Map[p.DisplayName] = p
	}

	slices.SortFunc(o.Ordered, func(a *MiscPermission, b *MiscPermission) int {
		return int(a.Offset) - int(b.Offset)
	})
	return o
}

func (s Schema) enrichAgencyData() error {
	for _, t := range s.TableData.Ordered {
		agencyResource := t.metadata.AgencyResource
		if agencyResource == nil || agencyResource.ResourceName == "" {
			continue
		}

		agencyTable, exists := s.TableData.Map[agencyResource.ResourceName]
		if !exists {
			return fmt.Errorf(
				"unable to enrich agency data: cannot find table '%s'",
				agencyResource.ResourceName,
			)
		}

		agencyColumn, exists := t.ColumnData.Map[agencyResource.ColumnName]
		if !exists {
			return fmt.Errorf(
				"unable to enrich agency data: cannot find column '%s' on table '%s'",
				agencyResource.ColumnName,
				agencyResource.ResourceName,
			)
		}

		t.AgencyData = &AgencyData{
			AgencyTable:  agencyTable,
			AgencyColumn: agencyColumn,
		}

	}

	return nil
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

			goType := foreignTable.Identifiers.ModelStruct
			if relationship.Type == RelationshipOneToMany {
				goType = foreignTable.Identifiers.CollectionType
			}

			relationship.ExpansionColumn.TypeData = TypeData{
				DbType: MsqlTypeNvarchar,
				GoTypeIdentifier: GoColType(
					fmt.Sprintf("*%s", goType),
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
	schemaNames schemarepo.SchemaNames,
	schema *schemarepo.DatabaseSchema,
	enumData EnumData,
	tableData *schemarepo.TableSchemaData,
) (*Table, error) {

	tableType, err := getTableType(tableData.ResourceData.TableType)
	if err != nil {
		return nil, err
	}

	relationshipData, err := buildRelationshipData(
		schema,
		tableData,
	)
	if err != nil {
		return nil, err
	}

	views, err := buildViews(schemaNames, tableData)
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
	if primaryColumnName == "" && tableType != TableTypeIntersect {
		return nil, fmt.Errorf(
			"unable to build table '%s': primary column is required for entity types",
			tableData.Name,
		)
	}

	var primaryColumn *Column
	if tableType != TableTypeIntersect {
		c, exists := columnData.Map[primaryColumnName]
		if !exists {
			return nil, fmt.Errorf(
				"unable to build table '%s': primary column '%s' does not exist",
				tableData.Name,
				primaryColumnName,
			)
		}
		primaryColumn = c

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
	}

	permissions, err := buildPermissions(tableData)
	if err != nil {
		return nil, err
	}

	enums := map[string]*Enum{}
	for _, col := range columnData.Ordered {
		switch t := col.TypeData.AppType.(type) {
		case AppColTypeEnum:
			enums[t.EnumData.TypeName] = t.EnumData
		}
	}

	return &Table{
		metadata:           tableData,
		Name:               tableData.Name,
		FullyQualifiedName: fmt.Sprintf("%s.%s", tableData.Schema, tableData.Name),

		Type: tableType,

		DisplayName:       displayName,
		PluralDisplayName: pluralName,
		PrimaryColumn:     primaryColumn,

		Views: views,

		Identifiers: TableIdentifiers{
			PascalName:                  tableNamePascal,
			CamelName:                   tableNameCamel,
			ResourceRoot:                fmt.Sprintf("/%s", strings.ReplaceAll(tableData.Name, "_", "-")),
			ModelStruct:                 fmt.Sprintf("%sModel", tableNamePascal),
			CollectionType:              fmt.Sprintf("%sModels", tableNamePascal),
			Projection:                  fmt.Sprintf("%sProjection", tableNamePascal),
			InitProjectionFunc:          fmt.Sprintf("Init%sProjection", tableNamePascal),
			ResourceTypeConstIdentifier: fmt.Sprintf("ResourceType%s", tableNamePascal),
			SliceFromJsonFunc:           fmt.Sprintf("%sSliceFromJson", tableNamePascal),
			TypedSliceFromJsonFunc:      fmt.Sprintf("Typed%sSliceFromJson", tableNamePascal),
		},

		ColumnData:       columnData,
		RelationshipData: relationshipData,
		Enums:            enums,

		ResourcePermissions: permissions,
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
				Projection:     getColProjectionId(tableSchemaData.Name, expansionColName),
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
				ColumnName:        metadata.ReferencedColumn,
				ExpansionColumn:   expansionColumn,
				RelatedTableName:  metadata.ParentTable,
				RelatedColumnName: metadata.ParentColumn,
			}
			data.OneToManyRelationships = append(data.OneToManyRelationships, relationship)
		}

		data.Map[relationship.ExpansionColumn.Name] = relationship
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
	schemaNames schemarepo.SchemaNames,
	tableData *schemarepo.TableSchemaData,
) (Views, error) {
	o := Views{}

	expectedPublicViewName := tableData.Name
	expectedProtectedViewName := fmt.Sprintf("%s_protected", tableData.Name)

	for _, rawView := range tableData.Views {
		slices.Sort(rawView.Columns)

		pascalTableName := writer.SnakeToPascal(tableData.Name)

		v := View{
			Name:                  rawView.Name,
			MetadataVarIdentifier: fmt.Sprintf("%sMetadata", writer.SnakeToPascal(rawView.Name)),
			FullyQualifiedName:    fmt.Sprintf("%s.%s", rawView.Schema, rawView.Name),
			Columns:               rawView.Columns,
			ColumnMap:             map[string]struct{}{},
		}

		for _, col := range v.Columns {
			v.ColumnMap[col] = struct{}{}
		}

		switch rawView.Name {
		case expectedPublicViewName:
			v.Type = ViewTypePublic
			o.Identifiers.Public = &PublicViewIdentifiers{
				Struct:       fmt.Sprintf("%sViewPublic", pascalTableName),
				SingletonVar: fmt.Sprintf("%sViewPublicSingleton", pascalTableName),
			}
			o.Identifiers.PermissionAware = &PermissionAwareViewIdentifiers{
				Struct:      fmt.Sprintf("%sPermissionAwareView", pascalTableName),
				Constructor: fmt.Sprintf("New%sPermissionAwareView", pascalTableName),
			}
			o.Public = &v

		case expectedProtectedViewName:
			v.Type = ViewTypeProtected
			o.Identifiers.PermissionAware = &PermissionAwareViewIdentifiers{
				Struct:      fmt.Sprintf("%sPermissionAwareView", pascalTableName),
				Constructor: fmt.Sprintf("New%sPermissionAwareView", pascalTableName),
			}

			o.Protected = &v

		default:
			return o, fmt.Errorf("unable to build views: invalid view name: %s", rawView.Name)
		}
	}

	if o.Public == nil && tableData.Schema == schemaNames.Model {
		return o, fmt.Errorf(
			"unable to build views for table %s: a public view must be defined for "+
				"all entities in %s",
			tableData.Name,
			tableData.Schema,
		)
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

	slices.SortFunc(tableData.Columns, func(a *schemarepo.ColumnSchemaData, b *schemarepo.ColumnSchemaData) int {
		return int(a.PrimaryKeyOrdinal) - int(b.PrimaryKeyOrdinal)
	})
	lastPrimaryKey := 0
	for _, columnMetadata := range tableData.Columns {
		typeData, err := parseTypeData(relationshipData, enumData, columnMetadata)
		if err != nil {
			return columnData, err
		}

		displayName := snakeToDisplayName(columnMetadata.Name)

		accessLevel := getColumnAccessLevel(columnMetadata, views)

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
			if columnMetadata.PrimaryKeyOrdinal != int64(lastPrimaryKey)+1 {
				return columnData, fmt.Errorf(
					"invalid primary key ordinal: expected sequential keys starting at 1",
				)
			}
			lastPrimaryKey = int(columnMetadata.PrimaryKeyOrdinal)
			columnData.PrimaryKeys = append(columnData.PrimaryKeys, col)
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
	if len(columnData.PrimaryKeys) == 0 {
		return fmt.Errorf(
			"invalid column data for %s: all tables must have a primary key",
			columnData.NameColumn.Name,
		)
	}

	if len(columnData.All) > 64 {
		return fmt.Errorf(
			"this app currently only supports tables with up to 64 columns",
		)
	}

	return nil
}

func buildPermissions(tableData *schemarepo.TableSchemaData) (ResourcePermissions, error) {
	o := ResourcePermissions{
		Ordered: make([]*ResourcePermission, 0, len(tableData.ResourceData.ResourcePermissions)),
	}

	for _, p := range tableData.ResourceData.ResourcePermissions {
		rp, err := NewResourcePermission(tableData, p)
		if err != nil {
			return o, err
		}

		o.Ordered = append(o.Ordered, rp)

		switch p.Scope {
		case uint8(ResourcePermissionScopeRecord):
			switch p.Verb {
			case uint8(ResourcePermissionVerbRead):
				o.ReadRecord = rp
			case uint8(ResourcePermissionVerbCreate):
				o.CreateRecord = rp
			case uint8(ResourcePermissionVerbUpdate):
				o.UpdateRecord = rp
			case uint8(ResourcePermissionVerbDelete):
				o.DeleteRecord = rp
			default:
				return o, fmt.Errorf("unable to build permissions: unrecognised verb: %d", p.Verb)
			}
		case uint8(ResourcePermissionScopeGlobal):
			switch p.Verb {
			case uint8(ResourcePermissionVerbRead):
				o.ReadGlobal = rp
			case uint8(ResourcePermissionVerbCreate):
				o.CreateGlobal = rp
			case uint8(ResourcePermissionVerbUpdate):
				o.UpdateGlobal = rp
			case uint8(ResourcePermissionVerbDelete):
				o.DeleteGlobal = rp
			default:
				return o, fmt.Errorf("unable to build permissions: unrecognised verb: %d", p.Verb)
			}
		default:
			return o, fmt.Errorf("unable to build permissions: unrecognised scope: %d", p.Scope)
		}
	}

	slices.SortFunc(o.Ordered, func(a *ResourcePermission, b *ResourcePermission) int {
		return strings.Compare(a.DisplayName, b.DisplayName)
	})

	return o, nil
}

func parseTypeData(
	relationships RelationshipData,
	enumData EnumData,
	columnSchemaData *schemarepo.ColumnSchemaData,
) (*TypeData, error) {
	switch columnSchemaData.Type {

	case schemarepo.MsqlTypeUniqueIdentifier:
		return parseUniqueIdentifierType(relationships, columnSchemaData)

	case schemarepo.MsqlTypeNvarchar, schemarepo.MsqlTypeSysName:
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
			GoTypeIdentifier:         GoColTypeInt32,
			QueryModelTypeIdentifier: QueryModelTypeInt,
			AppType:                  AppColTypeInteger{},
		}, nil

	case schemarepo.MsqlTypeSmallInt:
		return &TypeData{
			DbType:                   MsqlTypeInt,
			GoTypeIdentifier:         GoColTypeInt16,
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

	case schemarepo.MsqlTypeBit:
		return &TypeData{
			DbType:                   MsqlTypeDateTimeBool,
			GoTypeIdentifier:         GoColTypeBool,
			QueryModelTypeIdentifier: QueryModelTypeBit,
			AppType:                  AppColTypeBool{},
		}, nil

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
	var relationship *Relationship
	for _, r := range relationships.ManyToOneRelationships {
		if r.ColumnName == columnData.Name {
			relationship = r
			break
		}
	}

	if relationship != nil {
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

func getColumnAccessLevel(columnMetadata *schemarepo.ColumnSchemaData, views Views) ColumnAccessLevel {
	if views.Public != nil {
		if _, isPublic := views.Public.ColumnMap[columnMetadata.Name]; isPublic {
			return ColumnAccessLevelPublic
		}
	}

	if views.Protected != nil {
		if _, isProtected := views.Protected.ColumnMap[columnMetadata.Name]; isProtected {
			return ColumnAccessLevelProtected
		}
	}

	return ColumnAccessLevelSystem
}

func getTableType(raw uint8) (TableType, error) {
	switch raw {
	case uint8(TableTypeEntity):
		return TableTypeEntity, nil
	case uint8(TableTypeIntersect):
		return TableTypeIntersect, nil
	default:
		return TableType(0), fmt.Errorf("invalid table type: %d", raw)
	}
}
