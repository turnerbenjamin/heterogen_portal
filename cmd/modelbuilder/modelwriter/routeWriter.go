package modelwriter

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"

	"github.com/turnerbenjamin/heterogen_portal/tools/routebuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

func WriteRoutes(
	columnDefinitions map[string][]*columnDefinition,
	appRoutes *routebuilder.AppRoutes,
	path string,
	metadata *schemabuilder.Schema,
) error {
	routesDir := fmt.Sprintf("%s/routes/", path)
	if err := os.MkdirAll(filepath.Dir(routesDir), 0o755); err != nil {
		return err
	}

	columnDefinitionMap := map[string]map[string]*columnDefinition{}
	for k, cols := range columnDefinitions {
		columnDefinitionMap[k] = make(map[string]*columnDefinition, len(cols))
		for _, c := range cols {
			columnDefinitionMap[k][c.Name] = c
		}
	}

	if err := writeMainGridRoutes(
		appRoutes.MainGridRoutes,
		columnDefinitionMap,
		routesDir,
	); err != nil {
		return err
	}

	if err := writeFormRoutes(
		appRoutes.FormConfig,
		routesDir,
	); err != nil {
		return err
	}

	return nil
}

func writeFormRoutes(
	formConfig *routebuilder.FormConfig,
	routesDir string,
) error {
	wtr := writer.New()
	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package routes

import "github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"

type FormMode uint8

const (
	FormModeUnauthorised FormMode = iota
	FormModeCreate
	FormModePublicRead
	FormModeProtectedRead
	FormModeEdit
)

type FormRoute struct {
	Key      		 permissions.AppRouteKey
	FormMode     func(userPermissions permissions.PermissionsSet) FormMode
}

type FormRoutes struct {
	EntityDisplayName string
	ResourceRoot      string
	Create            FormRoute
	ReadEdit          FormRoute
}
`)

	for _, fc := range formConfig.Ordered {
		// Create Route
		wtr.WriteLine("// %s", fc.Id)
		wtr.WriteLine("var %s = FormRoutes{", fc.Id)
		wtr.WriteLine("  ResourceRoot: %s,", writer.StrLit(fc.Table.Identifiers.ResourceRoot))
		wtr.WriteLine("  EntityDisplayName: %s,", writer.StrLit(fc.Table.DisplayName))
		wtr.WriteLine("  Create: FormRoute{")
		wtr.WriteLine("    Key: permissions.%s,", fc.Create.Id)
		wtr.WriteLine("    FormMode: func(userPermissions permissions.PermissionsSet) FormMode{")
		wtr.WriteLine("      if !permissions.CheckUserPermission(")
		wtr.WriteLine("        userPermissions,")
		wtr.WriteLine("        permissions.%s,", fc.Create.RequiredPermissions.PermissionSetId)
		wtr.WriteLine("      ){")
		wtr.WriteLine("        return FormModeUnauthorised")
		wtr.WriteLine("      }")
		wtr.WriteLine("        return FormModeCreate")
		wtr.WriteLine("    },")
		wtr.WriteLine("  },")

		// Read/Edit Route
		wtr.WriteLine("  ReadEdit: FormRoute{")
		wtr.WriteLine("    Key: permissions.%s,", fc.ReadEdit.Id)
		wtr.WriteLine("    FormMode: func(userPermissions permissions.PermissionsSet) FormMode{")
		wtr.WriteLine("      if !permissions.CheckUserPermission(")
		wtr.WriteLine("        userPermissions,")
		wtr.WriteLine("        permissions.%s,", fc.ReadEdit.RequiredPermissions.PermissionSetId)
		wtr.WriteLine("      ){")
		wtr.WriteLine("        return FormModeUnauthorised")
		wtr.WriteLine("      }")
		wtr.NewLine()
		wtr.WriteLine("      hasEditPermission := permissions.CheckUserPermission(")
		wtr.WriteLine("        userPermissions,")
		wtr.WriteLine("        permissions.%s,", fc.ReadEdit.RequiredPermissionsEdit.PermissionSetId)
		wtr.WriteLine("      )")
		wtr.NewLine()
		wtr.WriteLine("      hasReadProtectedPermission := permissions.CheckUserPermission(")
		wtr.WriteLine("        userPermissions,")
		wtr.WriteLine("        permissions.%s,", fc.ReadEdit.RequiredPermissionsReadProtected.PermissionSetId)
		wtr.WriteLine("      )")
		wtr.NewLine()
		wtr.WriteLine("      if hasEditPermission && hasReadProtectedPermission {")
		wtr.WriteLine("        return FormModeEdit")
		wtr.WriteLine("      }")
		wtr.NewLine()
		wtr.WriteLine("      if hasReadProtectedPermission {")
		wtr.WriteLine("        return FormModeProtectedRead")
		wtr.WriteLine("      }")
		wtr.NewLine()
		wtr.WriteLine("        return FormModePublicRead")
		wtr.WriteLine("    },")
		wtr.WriteLine("  },")
		wtr.WriteLine("}")
	}

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write form routes: %v", err)
	}

	filePath := fmt.Sprintf("%s/formRoutes.go", routesDir)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		return err
	}
	return nil
}

func writeMainGridRoutes(
	mainGridRoutes *routebuilder.MainGridRoutes,
	columnDefinitions map[string]map[string]*columnDefinition,
	path string,
) error {
	wtr := writer.New()
	wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package routes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/enums"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/views"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type Columns[T querymodel.TableModel] struct{
	Ordered []columndefinitions.TableColumn[T]
	Map map[string]columndefinitions.TableColumn[T]
}

type MainGridRoute[T querymodel.TableModel]  struct{
	Key 								permissions.AppRouteKey
	ResourceRoot 				string
	GridView            querymodel.TypedResource[T]
	DisplayName         string
	PluralDisplayName   string
	Columns     				Columns[T]
	DefaultSelect       []columndefinitions.TableColumn[T]
	EnumTypes           []columndefinitions.AppColTypeEnum
}

type MainNavigationRoute struct{
	Key  permissions.AppRouteKey
	Label string
	Path string
}
`)

	wtr.WriteLine("var SystemAdminRoutes = []MainNavigationRoute{")
	for _, r := range mainGridRoutes.SystemAdmin {
		wtr.WriteLine("{")
		wtr.WriteLine("  Key: permissions.%s,", r.Id)
		wtr.WriteLine("  Path: %s,", writer.StrLit(r.Table.Identifiers.ResourceRoot))
		wtr.WriteLine("  Label: %s,", writer.StrLit(r.Table.DisplayName))
		wtr.WriteLine("},")
	}
	wtr.WriteLine("}")
	wtr.NewLine()

	wtr.WriteLine("var AppAdminRoutes = []MainNavigationRoute{")
	for _, r := range mainGridRoutes.AppAdmin {
		wtr.WriteLine("{")
		wtr.WriteLine("  Key: permissions.%s,", r.Id)
		wtr.WriteLine("  Path: %s,", writer.StrLit(r.Table.Identifiers.ResourceRoot))
		wtr.WriteLine("  Label: %s,", writer.StrLit(r.Table.DisplayName))
		wtr.WriteLine("},")
	}
	wtr.WriteLine("}")
	wtr.NewLine()

	wtr.WriteLine("var AgentRoutes = []MainNavigationRoute{")
	for _, r := range mainGridRoutes.Agent {
		wtr.WriteLine("{")
		wtr.WriteLine("  Key: permissions.%s,", r.Id)
		wtr.WriteLine("  Path: %s,", writer.StrLit(r.Table.Identifiers.ResourceRoot))
		wtr.WriteLine("  Label: %s,", writer.StrLit(r.Table.DisplayName))
		wtr.WriteLine("},")
	}
	wtr.WriteLine("}")
	wtr.NewLine()

	if len(mainGridRoutes.SystemAdmin) > 0 {
		wtr.WriteLine("// ** SYSTEM ADMIN ROUTES **")
		for _, r := range mainGridRoutes.SystemAdmin {
			scope := "permissions.ResourcePermissionScopeGlobal"
			if r.View.Type == schemabuilder.ViewTypePublic {
				scope = "permissions.ResourcePermissionScopeNil"
			}

			wtr.WriteLine("// %s", r.Id)
			if err := writeMainGridRoute(
				wtr,
				r,
				scope,
				columnDefinitions,
			); err != nil {
				return err
			}
		}
	}

	if len(mainGridRoutes.AppAdmin) > 0 {
		wtr.WriteLine("// ** APP ADMIN ROUTES **")
		for _, r := range mainGridRoutes.AppAdmin {
			scope := "permissions.ResourcePermissionScopeGlobal"
			if r.View.Type == schemabuilder.ViewTypePublic {
				scope = "permissions.ResourcePermissionScopeNil"
			}

			wtr.WriteLine("// %s", r.Id)
			if err := writeMainGridRoute(
				wtr,
				r,
				scope,
				columnDefinitions,
			); err != nil {
				return err
			}
		}
	}

	if len(mainGridRoutes.Agent) > 0 {
		wtr.WriteLine("// ** AGENT ROUTES **")
		for _, r := range mainGridRoutes.Agent {
			scope := "permissions.ResourcePermissionScopeRecord"
			if r.View.Type == schemabuilder.ViewTypePublic {
				scope = "permissions.ResourcePermissionScopeNil"
			}

			wtr.WriteLine("// %s", r.Id)
			if err := writeMainGridRoute(
				wtr,
				r,
				scope,
				columnDefinitions,
			); err != nil {
				return err
			}
		}
	}

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write main grid routes: %v", err)
	}

	filePath := fmt.Sprintf("%s/mainGridRoutes.go", path)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		return err
	}
	return nil
}

func writeMainGridRoute(
	wtr *writer.Writer,
	r *routebuilder.MainGridRoute,
	scopeIdentifier string,
	columnDefinitions map[string]map[string]*columnDefinition,
) error {
	// Route Struct
	wtr.WriteLine("var %s = MainGridRoute[*entities.%s]{", r.Id, r.Table.Identifiers.ModelStruct)
	wtr.WriteLine("Key: permissions.%s,", r.Id)
	wtr.WriteLine("ResourceRoot: %s,", writer.StrLit(r.Table.Identifiers.ResourceRoot))
	wtr.WriteLine("GridView: views.%s(", r.Table.Views.Identifiers.PermissionAware.Constructor)
	wtr.WriteLine(" %s,", scopeIdentifier)
	wtr.WriteLine(" permissions.%s,", r.GridPermissionContextIdentifier)
	wtr.WriteLine("),")
	wtr.WriteLine("DisplayName: %s,", writer.StrLit(r.Table.DisplayName))
	wtr.WriteLine("PluralDisplayName: %s,", writer.StrLit(r.Table.PluralDisplayName))
	wtr.WriteLine("Columns: Columns[*entities.%s]{", r.Table.Identifiers.ModelStruct)

	// COLUMNS MAP
	wtr.WriteLine("Map: map[string]columndefinitions.TableColumn[*entities.%s]{", r.Table.Identifiers.ModelStruct)
	for _, c := range r.Columns {
		colDef, err := getColumnDefinition(columnDefinitions, r.Table.Name, c.Name)
		if err != nil {
			return err
		}

		wtr.WriteLine(
			"%s: columndefinitions.%s,",
			writer.StrLit(c.Name),
			colDef.Identifier,
		)
	}
	wtr.WriteLine("},")

	// COLUMNS ORDERED
	wtr.WriteLine("Ordered: []columndefinitions.TableColumn[*entities.%s]{", r.Table.Identifiers.ModelStruct)
	for _, c := range r.Columns {
		colDef, err := getColumnDefinition(columnDefinitions, r.Table.Name, c.Name)
		if err != nil {
			return err
		}

		wtr.WriteLine("columndefinitions.%s,", colDef.Identifier)
	}
	wtr.WriteLine("},")
	wtr.WriteLine("},")

	// DEFAULT SELECT
	wtr.WriteLine("DefaultSelect: []columndefinitions.TableColumn[*entities.%s]{", r.Table.Identifiers.ModelStruct)
	for _, c := range r.DefaultSelect {
		colDef, err := getColumnDefinition(columnDefinitions, r.Table.Name, c.Name)
		if err != nil {
			return err
		}

		wtr.WriteLine("columndefinitions.%s,", colDef.Identifier)
	}
	wtr.WriteLine("},")

	// ENUMS
	wtr.WriteLine("EnumTypes: []columndefinitions.AppColTypeEnum{")
	for _, e := range r.Table.Enums {
		wtr.WriteLine("{")
		wtr.WriteLine("TypeName: %s,", writer.StrLit(e.TypeName))
		wtr.WriteLine("Options: enums.%s,", e.OptionSetName)
		wtr.WriteLine("},")
	}
	wtr.WriteLine("},")

	wtr.WriteLine("}")

	return nil
}

func getColumnDefinition(
	columnDefinitions map[string]map[string]*columnDefinition,
	tableName string,
	columnName string,
) (*columnDefinition, error) {
	if _, exists := columnDefinitions[tableName]; !exists {
		return nil, fmt.Errorf("unable to access column definitions for %s", tableName)
	}

	colDef, exists := columnDefinitions[tableName][columnName]
	if !exists {
		return nil, fmt.Errorf("unable to access column definition for %s.%s", tableName, columnName)
	}

	return colDef, nil
}
