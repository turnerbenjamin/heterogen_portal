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

type GridViewPermisisons struct {
	rootScope           schemabuilder.ResourcePermissionScope
	rootScopeIdentifier string
	permissions         Permissions
}

type Permissions struct {
	Map     map[string]*schemabuilder.ResourcePermission
	Ordered []*schemabuilder.ResourcePermission
}

type GridColumns struct {
	Map     map[string]*columnDefinition
	Ordered []*columnDefinition
}

type ResourceRouteGridDef struct {
}

type ResourceRouteWriter struct {
	identifier        string
	config            builderconfig.ResourceRouteDefinitions
	table             *schemabuilder.Table
	columnDefinitions *GridColumns
	gridPermissions   *GridViewPermisisons
	wtr               *writer.Writer
}

func WriteResourceRoutes(
	config builderconfig.BuilderConfig,
	columnDefinitions map[string][]*columnDefinition,
	path string,
	metadata *schemabuilder.Schema,
) error {
	resourceRouteDir := fmt.Sprintf("%s/resourceroutes/", path)
	if err := os.MkdirAll(filepath.Dir(resourceRouteDir), 0o755); err != nil {
		return err
	}

	for k, c := range config.ResourceRouteDefinitions {
		tableColumns, tableColumnsExist := columnDefinitions[c.TableName]
		if !tableColumnsExist {
			return fmt.Errorf(
				"unable to write resource routes: no table columns found for '%s'",
				c.TableName,
			)
		}

		table, tableExists := metadata.TableData.Map[c.TableName]
		if !tableExists {
			return fmt.Errorf(
				"unable to write resource routes: no table data found for '%s'",
				c.TableName,
			)
		}

		identifier := writer.SnakeToPascal(k)
		if err := writeResourceRouteConfig(
			metadata,
			identifier,
			resourceRouteDir,
			c,
			table,
			tableColumns,
		); err != nil {
			return err
		}
	}

	if len(config.ResourceRouteDefinitions) > 0 {
		if err := writeResourceRouteCommon(resourceRouteDir); err != nil {
			return err
		}
	}

	return nil
}

func writeResourceRouteConfig(
	metadata *schemabuilder.Schema,
	identifier string,
	resourceRouteConfig string,
	config builderconfig.ResourceRouteDefinitions,
	table *schemabuilder.Table,
	tableColumnDefinitions []*columnDefinition,
) error {
	permissions, err := parsePermissions(
		metadata,
		identifier,
		config,
	)
	if err != nil {
		return err
	}

	gridCols, err := parseGridColumnDefinitions(
		identifier,
		config,
		table,
		tableColumnDefinitions,
		permissions,
	)
	if err != nil {
		return err
	}

	w := &ResourceRouteWriter{
		gridPermissions:   permissions,
		config:            config,
		identifier:        identifier,
		table:             table,
		columnDefinitions: gridCols,
		wtr:               writer.New(),
	}

	w.writePackageDefinition()
	if err := w.write(); err != nil {
		return err
	}

	raw := w.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(fmt.Errorf("unable to write resource route: %v", err))
	}

	camelIdentifier := strings.ToLower(string(identifier[:1])) + identifier[1:]
	filePath := fmt.Sprintf(
		"%s/%s.go",
		resourceRouteConfig,
		camelIdentifier,
	)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func parseGridColumnDefinitions(
	identifier string,
	config builderconfig.ResourceRouteDefinitions,
	table *schemabuilder.Table,
	tableColumnDefinitions []*columnDefinition,
	gridViewPermissions *GridViewPermisisons,
) (*GridColumns, error) {
	o := &GridColumns{
		Map:     make(map[string]*columnDefinition),
		Ordered: make([]*columnDefinition, 0),
	}

	var v *schemabuilder.View
	switch gridViewPermissions.rootScope {
	case schemabuilder.ResourcePermissionScopeNil:
		if table.Views.Public == nil {
			return nil, fmt.Errorf(
				"unable to parse grid columns for %s: %s does not have a public view",
				identifier,
				table.Name,
			)
		}
		v = table.Views.Public

	case schemabuilder.ResourcePermissionScopeRecord, schemabuilder.ResourcePermissionScopeGlobal:
		if table.Views.Protected == nil {
			return nil, fmt.Errorf(
				"unable to parse grid columns for %s: %s does not have a protected view",
				identifier,
				table.Name,
			)
		}

		_, tablePermissionExists := gridViewPermissions.permissions.Map[table.Name]
		if !tablePermissionExists {
			return nil, fmt.Errorf(
				"unable to parse grid columns for %s: protected views require a resource permission to be specified for %s",
				identifier,
				table.Name,
			)
		}

		v = table.Views.Protected

	default:
		return nil, fmt.Errorf(
			"unable to parse grid columns for %s: invalid rls scope '%s'",
			identifier,
			config.ViewRlsScope,
		)
	}

	excludeFromGrid := map[string]struct{}{}
	for _, col := range config.ExcludeFromGrid {
		excludeFromGrid[col] = struct{}{}
	}

	for _, col := range tableColumnDefinitions {
		if _, isColInView := v.ColumnMap[col.Name]; !isColInView {
			continue
		}

		if _, isColExcluded := excludeFromGrid[col.Name]; isColExcluded {
			continue
		}

		o.Ordered = append(o.Ordered, col)
		o.Map[col.Name] = col
	}

	slices.SortFunc(o.Ordered, func(a *columnDefinition, b *columnDefinition) int {
		return strings.Compare(a.Identifier, b.Identifier)
	})

	return o, nil
}

func parsePermissions(
	metadata *schemabuilder.Schema,
	identifier string,
	config builderconfig.ResourceRouteDefinitions,
) (*GridViewPermisisons, error) {
	if config.Permissions == nil {
		config.Permissions = map[string]string{}
	}

	o := &GridViewPermisisons{
		permissions: Permissions{
			Map:     make(map[string]*schemabuilder.ResourcePermission),
			Ordered: make([]*schemabuilder.ResourcePermission, 0),
		},
	}

	switch strings.ToLower(config.ViewRlsScope) {
	case "global":
		o.rootScopeIdentifier = "entities.ResourcePermissionScopeGlobal"
		o.rootScope = schemabuilder.ResourcePermissionScopeGlobal
	case "record":
		o.rootScopeIdentifier = "entities.ResourcePermissionScopeRecord"
		o.rootScope = schemabuilder.ResourcePermissionScopeRecord
	case "nil":
		o.rootScopeIdentifier = "entities.ResourcePermissionScopeNil"
		o.rootScope = schemabuilder.ResourcePermissionScopeNil
	default:
		return nil, fmt.Errorf(
			"unable to parse resource route permissions: invalid rls scope %s",
			config.ViewRlsScope,
		)
	}

	for r, s := range config.Permissions {
		var scope schemabuilder.ResourcePermissionScope
		switch s {
		case "global":
			scope = schemabuilder.ResourcePermissionScopeGlobal
		case "record":
			scope = schemabuilder.ResourcePermissionScopeRecord
		default:
			return nil, fmt.Errorf(
				"unable to parse permissions for %s: invalid scope for resource %s",
				identifier,
				r,
			)
		}

		if _, exists := metadata.ResourcePermissionMap[r]; !exists {
			return nil, fmt.Errorf(
				"unable to parse permissions for %s: no permissions found for resource %s",
				identifier,
				r,
			)
		}

		if _, exists := metadata.ResourcePermissionMap[r][schemabuilder.ResourcePermissionVerbRead]; !exists {
			return nil, fmt.Errorf(
				"unable to parse permissions for %s: no read permissions found for resource %s",
				identifier,
				r,
			)
		}

		p, exists := metadata.ResourcePermissionMap[r][schemabuilder.ResourcePermissionVerbRead][scope]
		if !exists {
			return nil, fmt.Errorf(
				"unable to parse permissions for %s: no %s scoped read permissions found for resource %s",
				identifier,
				s,
				r,
			)
		}
		o.permissions.Map[r] = p
		o.permissions.Ordered = append(o.permissions.Ordered, p)
	}

	slices.SortFunc(o.permissions.Ordered, func(a *schemabuilder.ResourcePermission, b *schemabuilder.ResourcePermission) int {
		return strings.Compare(a.VarIdentifier, b.VarIdentifier)
	})

	return o, nil
}

func (w *ResourceRouteWriter) writePackageDefinition() {

	deps := []string{
		"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions",
		"github.com/turnerbenjamin/heterogen_portal/internal/model/entities",
		"github.com/turnerbenjamin/heterogen_portal/internal/model/views",
	}

	doUseEnums := false
	for _, cd := range w.columnDefinitions.Ordered {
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
package resourceroutes

import (
`)

	for _, dep := range deps {
		w.wtr.WriteLine("%s", writer.StrLit(dep))
	}

	w.wtr.WriteLine(")")
	w.wtr.NewLine()
}

func writeResourceRouteCommon(gridConfigDir string) error {
	wtr := writer.New()
	wtr.Write(`
// GENERATED CODE]
// see cmd/modelbuilder/
package resourceroutes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type GridConfig[T querymodel.TableModel] struct {
	GridView 					 querymodel.TypedResource[T]
	DisplayName        string
	PluralDisplayName  string
	MainGridColumns    []columndefinitions.TableColumn[T]
	MainGridColumnsMap map[string]columndefinitions.TableColumn[T]
	EnumTypes          []columndefinitions.AppColTypeEnum
	ResourcePermissions []entities.ResourcePermission
	DefaultSelect       []columndefinitions.TableColumn[T]
}
`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(fmt.Errorf("unable to write resource routes common: %v", err))

	}

	filePath := fmt.Sprintf("%s/resourceRoutesCommon.go", gridConfigDir)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func (w *ResourceRouteWriter) write() error {
	gridViewIdentifier := fmt.Sprintf("%sGridView", w.identifier)

	w.wtr.WriteLine(
		"var %s = views.%s(",
		gridViewIdentifier,
		w.table.Views.Identifiers.PermissionAware.Constructor,
	)
	w.wtr.WriteLine("  %s,", w.gridPermissions.rootScopeIdentifier)
	w.wtr.WriteLine("  entities.NewPermissionCollection([]entities.ResourcePermission{")
	for _, p := range w.gridPermissions.permissions.Ordered {
		w.wtr.WriteLine("entities.%s,", p.VarIdentifier)
	}
	w.wtr.WriteLine("  }),")
	w.wtr.WriteLine(")")
	w.wtr.NewLine()

	w.wtr.WriteLine(
		"var %s = GridConfig[*entities.%s] {",
		w.identifier,
		w.table.Identifiers.ModelStruct,
	)
	w.wtr.WriteLine("GridView: %s,", gridViewIdentifier)
	w.wtr.WriteLine("DisplayName: %s,", writer.StrLit(w.table.DisplayName))
	w.wtr.WriteLine("PluralDisplayName: %s,", writer.StrLit(w.table.PluralDisplayName))
	w.wtr.NewLine()

	// Main Grid Columns Map
	w.wtr.WriteLine(
		"MainGridColumnsMap: map[string]columndefinitions.TableColumn[*entities.%s]{",
		w.table.Identifiers.ModelStruct,
	)
	for _, col := range w.columnDefinitions.Ordered {
		w.wtr.WriteLine("%s: columndefinitions.%s,", writer.StrLit(col.ValuePath), col.Identifier)
	}
	w.wtr.WriteLine("},")
	w.wtr.NewLine()

	// Main Grid Columns Ordered
	w.wtr.WriteLine(
		"MainGridColumns: []columndefinitions.TableColumn[*entities.%s]{",
		w.table.Identifiers.ModelStruct,
	)
	for _, col := range w.columnDefinitions.Ordered {
		w.wtr.WriteLine("columndefinitions.%s,", col.Identifier)
	}
	w.wtr.WriteLine("},")
	w.wtr.NewLine()

	// Enums
	w.wtr.WriteLine("EnumTypes: []columndefinitions.AppColTypeEnum{")
	for _, e := range w.table.Enums {
		w.wtr.WriteLine("{")
		w.wtr.WriteLine("TypeName: %s,", writer.StrLit(e.TypeName))
		w.wtr.WriteLine("Options: enums.%s,", e.OptionSetName)
		w.wtr.Write("},")
	}
	w.wtr.WriteLine("},")
	w.wtr.NewLine()

	// Resource Permissions
	w.wtr.WriteLine("ResourcePermissions: []entities.ResourcePermission{")
	for _, e := range w.gridPermissions.permissions.Ordered {
		w.wtr.WriteLine("entities.%s,", e.VarIdentifier)
	}
	w.wtr.WriteLine("},")
	w.wtr.NewLine()

	// Default Select
	w.wtr.WriteLine(
		"DefaultSelect: []columndefinitions.TableColumn[*entities.%s]{",
		w.table.Identifiers.ModelStruct,
	)
	for _, colname := range w.config.DefaultSelect {
		col, exists := w.columnDefinitions.Map[colname]
		if !exists {
			return fmt.Errorf(
				"unable to write default selects: unable to find col definition for %s",
				colname,
			)
		}
		w.wtr.WriteLine("columndefinitions.%s,", col.Identifier)
	}
	w.wtr.WriteLine("},")
	w.wtr.NewLine()

	w.wtr.WriteLine("}")

	return nil
}
