package schemarepo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	_ "github.com/microsoft/go-mssqldb/azuread"
)

type SchemaNames struct {
	Model  string `json:"model"`
	Enum   string `json:"enum"`
	System string `json:"system"`
	Api    string `json:"api"`
}

type MsqlDataTypeName string

const (
	MsqlTypeUniqueIdentifier MsqlDataTypeName = "uniqueidentifier"
	MsqlTypeTinyInt          MsqlDataTypeName = "tinyint"
	MsqlTypeSmallInt         MsqlDataTypeName = "smallint"
	MsqlTypeInt              MsqlDataTypeName = "int"
	MsqlTypeNvarchar         MsqlDataTypeName = "nvarchar"
	MsqlTypeGeography        MsqlDataTypeName = "geography"
	MsqlTypeDateTimeOffset   MsqlDataTypeName = "datetimeoffset"
	MsqlTypeSysName          MsqlDataTypeName = "sysname"
	MsqlTypeBit              MsqlDataTypeName = "bit"
)

type schemaRepo struct {
	db *sql.DB
}

func NewSchemaRepo(connectionString string) (*schemaRepo, error) {
	db, err := connectToDb(connectionString)
	if err != nil {
		return nil, err
	}

	return &schemaRepo{
		db: db,
	}, nil
}

type DatabaseSchema struct {
	Tables          []*TableSchemaData        `json:"tables"`
	Relationships   []*RelationshipSchemaData `json:"relationships"`
	Enums           []*EnumData               `json:"enums"`
	MiscPermissions []MiscPermission          `json:"miscPermissions"`
}

type ResourcePermission struct {
	Offset         int16  `json:"offset"`
	Resource       string `json:"resource"`
	PermissionName string `json:"name"`
	Scope          uint8  `json:"scope"`
	Verb           uint8  `json:"verb"`
}

type MiscPermission struct {
	Offset      int16  `json:"offset"`
	DisplayName string `json:"display_name"`
	Scope       uint8  `json:"scope"`
	Verb        uint8  `json:"verb"`
}

type ResourceData struct {
	TableType           uint8
	DisplayName         string               `json:"displayName"`
	PluralName          string               `json:"pluralName"`
	PrimaryColumnName   string               `json:"primaryColumnName"`
	ResourcePermissions []ResourcePermission `json:"resourcePermissions"`
	AgencyResource
}

type ViewModel struct {
	Name    string   `json:"name"`
	Schema  string   `json:"schema"`
	Columns []string `json:"Columns"`
}

type AgencyResource struct {
	ResourceName string `json:"resourceName"`
	ColumnName   string `json:"columnName"`
}

type TableSchemaData struct {
	Schema         string              `json:"schema"`
	Name           string              `json:"name"`
	ResourceData   *ResourceData       `json:"resourceData"`
	Columns        []*ColumnSchemaData `json:"columns"`
	Views          []ViewModel         `json:"views"`
	AgencyResource *AgencyResource     `json:"agencyResource"`
}

type ColumnSchemaData struct {
	Name              string           `json:"name"`
	Type              MsqlDataTypeName `json:"type"`
	PrimaryKeyOrdinal int64            `json:"primaryKeyOrdinal"`
	MaxLength         int16            `json:"maxLength"`
	IsNullable        bool             `json:"isNullable"`
	Checks            []Check          `json:"checks"`
	EnumCheck         *EnumCheckData   `json:"enum_check"`
}

type Check struct {
	Name         string `json:"name"`
	Definition   string `json:"definition"`
	IsDisabled   bool   `json:"isDisabled"`
	IsNotTrusted bool   `json:"isNotTrusted"`
}

type RelationshipSchemaData struct {
	Name             string `json:"name"`
	ParentSchema     string `json:"parentSchema"`
	ParentTable      string `json:"parentTable"`
	ParentColumn     string `json:"parentColumn"`
	ReferencedSchema string `json:"referencedSchema"`
	ReferencedTable  string `json:"referencedTable"`
	ReferencedColumn string `json:"referencedColumn"`
}

type EnumCheckData struct {
	EnumName string `json:"enumName"`
}

type EnumData struct {
	Name   string       `json:"name"`
	Values []*EnumValue `json:"values"`
}

type EnumValue struct {
	Value       uint8  `json:"value"`
	DisplayName string `json:"displayName"`
}

func (r *schemaRepo) GetTableData(
	cachePath string,
	doUseCache bool,
	schemaNames SchemaNames,
) (*DatabaseSchema, error) {
	var schema *DatabaseSchema = nil
	var err error

	if doUseCache {
		schema, err = readFromCache(cachePath)
		if err != nil {
			return nil, err
		}
	}

	if schema == nil {
		schema, err = r.getTableData(schemaNames)
		if err != nil {
			return nil, fmt.Errorf("unable to get schema data: %v", err)
		}

		err = writeToCache(cachePath, schema)
		if err != nil {
			return nil, err
		}
	}
	return schema, nil
}

func (r *schemaRepo) getTableData(
	schemaNames SchemaNames,
) (*DatabaseSchema, error) {

	q := `
SELECT CAST(
(
    SELECT
        JSON_QUERY((
            SELECT
                s.name AS [schema],
                t.name AS [name],
                JSON_QUERY((
                    SELECT
                        c.name AS [name],
                        ty.name AS [type],
                        c.max_length AS [maxLength],
                        c.is_nullable AS [isNullable],
                        ISNULL((
                            SELECT ic.key_ordinal
                            FROM sys.indexes AS i
                            INNER JOIN sys.index_columns AS ic
                                    ON ic.object_id = i.object_id
                                    AND ic.index_id = i.index_id
                            WHERE i.object_id = c.object_id
                                    AND i.is_primary_key = 1
                                    AND ic.column_id = c.column_id
                        ), 0) AS [primaryKeyOrdinal],

                    JSON_QUERY((
                        SELECT
                            cc.name AS [name],
                            cc.definition AS [definition],
                            cc.is_disabled AS [isDisabled],
                            cc.is_not_trusted AS [isNotTrusted]
                        FROM sys.check_constraints AS cc
                        WHERE cc.parent_object_id = c.object_id
                        AND cc.parent_column_id = c.column_id
                        FOR JSON PATH
                    )) AS [checks],

                    JSON_QUERY((
                        SELECT
                                rt.name AS [enumName]
                        FROM sys.foreign_keys AS fk
                        INNER JOIN sys.foreign_key_columns AS fkc
                                ON fk.object_id = fkc.constraint_object_id
                        INNER JOIN sys.tables AS pt
                                ON pt.object_id = fk.parent_object_id
                        INNER JOIN sys.schemas AS ps
                                ON ps.schema_id = pt.schema_id
                        INNER JOIN sys.columns AS pc
                                ON pc.object_id = pt.object_id
                            AND pc.column_id = fkc.parent_column_id
                        INNER JOIN sys.tables AS rt
                                ON rt.object_id = fk.referenced_object_id
                        INNER JOIN sys.schemas AS rs
                                ON rs.schema_id = rt.schema_id
                        INNER JOIN sys.columns AS rc
                                ON rc.object_id = rt.object_id
                            AND rc.column_id = fkc.referenced_column_id
                        WHERE fk.parent_object_id = c.object_id
                            AND fkc.parent_column_id = c.column_id
                            AND rs.name = @enumSchemaName
                        ORDER BY fk.name
                        FOR JSON PATH, WITHOUT_ARRAY_WRAPPER
                    )) AS [enum_check]

                    FROM sys.columns AS c
                        INNER JOIN sys.types AS ty
                            ON ty.user_type_id = c.user_type_id
                            AND ty.system_type_id = c.system_type_id
                    WHERE c.object_id = t.object_id
                    ORDER BY c.column_id
                    FOR JSON PATH
                )) AS [columns],

            JSON_QUERY((
                SELECT 
                    resources.display_name AS [displayName],
                    resources.plural_name AS [pluralName],
                    resources.primary_column_name AS [primaryColumnName],
                    resources.table_type AS [tableType],

										JSON_QUERY((
												SELECT 
														rp.display_name AS [name],
														rp.offset AS [offset],
														resources.table_name AS [resource],
														rp.scope AS [scope],
														rp.verb AS [verb]
												FROM hg_system.resource_permissions AS rp
												WHERE rp.resource_id = resources.id
												FOR JSON PATH
										)) AS [resourcePermissions]

								FROM hg_system.resources AS resources
								WHERE resources.table_name = t.name AND resources.schema_name = s.name
								FOR JSON PATH, WITHOUT_ARRAY_WRAPPER
						)) AS [resourceData],

						JSON_QUERY((
								SELECT
										v.name  AS [name],
										vs.name AS [schema],
										JSON_QUERY(
												N'[' + ISNULL((
														SELECT STRING_AGG(
																N'"' + STRING_ESCAPE(vc.name, 'json') + N'"', N',')
																WITHIN GROUP (ORDER BY vc.column_id)
														FROM sys.columns AS vc
														WHERE vc.object_id = v.object_id
												), N'') + N']'
										) AS [columns]
								FROM sys.views AS v
								INNER JOIN sys.schemas AS vs
										ON vs.schema_id = v.schema_id
								WHERE vs.name = @apiSchemaName
									AND (v.name = t.name OR v.name = t.name + N'_protected')
								ORDER BY v.name
								FOR JSON PATH
						)) AS [views],
						
						JSON_QUERY((
							SELECT
									ar.table_name        AS [resourceName],
									r.agency_column_name AS [columnName]
							FROM hg_system.resources AS r
							INNER JOIN hg_system.resources AS ar
									ON ar.id = r.agency_resource_id
							WHERE r.schema_name = s.name
								AND r.table_name  = t.name
							FOR JSON PATH, WITHOUT_ARRAY_WRAPPER
						)) AS [agencyResource]
								
            FROM sys.tables AS t
            INNER JOIN sys.schemas AS s
                ON s.schema_id = t.schema_id
                        WHERE t.is_ms_shipped = 0
                            AND (s.name = @modelSchemaName OR s.name = @systemSchemaName) 
            ORDER BY
                s.name,
                t.name
            FOR JSON PATH
        )) AS [tables],
				 
        JSON_QUERY((
            SELECT
                fk.name AS [name],
                ps.name AS [parentSchema],
                pt.name AS [parentTable],
                pc.name AS [parentColumn],
                rs.name AS [referencedSchema],
                rt.name AS [referencedTable],
                rc.name AS [referencedColumn]
            FROM sys.foreign_keys AS fk
            INNER JOIN sys.foreign_key_columns AS fkc
                ON fk.object_id = fkc.constraint_object_id
            INNER JOIN sys.tables AS pt
                ON pt.object_id = fk.parent_object_id
            INNER JOIN sys.schemas AS ps
                ON ps.schema_id = pt.schema_id
            INNER JOIN sys.columns AS pc
                ON pc.object_id = pt.object_id
               AND pc.column_id = fkc.parent_column_id
            INNER JOIN sys.tables AS rt
                ON rt.object_id = fk.referenced_object_id
            INNER JOIN sys.schemas AS rs
                ON rs.schema_id = rt.schema_id
            INNER JOIN sys.columns AS rc
                ON rc.object_id = rt.object_id
               AND rc.column_id = fkc.referenced_column_id
			WHERE (ps.name = @modelSchemaName OR ps.name = @systemSchemaName)
      		AND (rs.name = @modelSchemaName OR rs.name = @systemSchemaName)
            ORDER BY
                ps.name,
                pt.name,
                fk.name
            FOR JSON PATH
        )) AS [relationships],
			
		JSON_QUERY((
				SELECT 
						mp.display_name AS [display_name],
						mp.offset AS [offset]
				FROM hg_system.misc_permissions AS mp
				FOR JSON PATH
		)) AS [miscPermissions]


    FOR JSON PATH, WITHOUT_ARRAY_WRAPPER
) AS nvarchar(max))
`

	var raw string
	if err := r.db.QueryRow(
		q,
		sql.Named("modelSchemaName", schemaNames.Model),
		sql.Named("enumSchemaName", schemaNames.Enum),
		sql.Named("apiSchemaName", schemaNames.Api),
		sql.Named("systemSchemaName", schemaNames.System),
	).Scan(&raw); err != nil {
		return nil, err
	}

	var schema DatabaseSchema
	if err := json.Unmarshal([]byte(raw), &schema); err != nil {
		return nil, err
	}

	enums, err := r.getEnumData(schemaNames.Enum)
	if err != nil {
		return nil, err
	}
	schema.Enums = enums

	return &schema, nil
}

func (r *schemaRepo) getEnumData(
	schemaName string,
) ([]*EnumData, error) {
	rows, err := r.db.Query(`
        SELECT t.name
        FROM sys.tables AS t
        INNER JOIN sys.schemas AS s
            ON s.schema_id = t.schema_id
        WHERE s.name = @schemaName
        ORDER BY t.name
    `, sql.Named("schemaName", schemaName))
	if err != nil {
		return nil, err
	}
	defer func() {
		err := rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	var enumTables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, err
		}

		enumTables = append(enumTables, tableName)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	enums := make([]*EnumData, 0, len(enumTables))
	for _, tableName := range enumTables {
		values, err := r.getEnumValues(schemaName, tableName)
		if err != nil {
			return nil, err
		}

		enums = append(enums, &EnumData{
			Name:   tableName,
			Values: values,
		})
	}

	return enums, nil
}

func (r *schemaRepo) getEnumValues(
	schemaName string,
	tableName string,
) ([]*EnumValue, error) {
	query := fmt.Sprintf(`
        SELECT
            enum_value,
            display_name
        FROM %s.%s
        ORDER BY enum_value
    `,
		schemaName,
		tableName,
	)

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer func() {
		err := rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	values := make([]*EnumValue, 0)

	for rows.Next() {
		value := &EnumValue{}

		if err := rows.Scan(
			&value.Value,
			&value.DisplayName,
		); err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return values, nil
}

func writeToCache(cachePath string, schema *DatabaseSchema) (err error) {
	f, err := os.Create(cachePath)
	if err != nil {
		return err
	}
	defer func() {
		err = f.Close()
	}()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(schema)
	if err != nil {
		return err
	}

	return nil
}

func readFromCache(cachePath string) (*DatabaseSchema, error) {
	println("** READING SCHEMA FROM CACHE **")
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var out *DatabaseSchema
	err = json.Unmarshal(data, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func connectToDb(dsn string) (*sql.DB, error) {
	db, err := sql.Open("azuresql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		cerr := db.Close()
		if cerr != nil {
			return nil, cerr
		}

		return nil, err
	}
	return db, nil
}
