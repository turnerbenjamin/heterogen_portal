package modelwriter

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type viewWriter struct {
	metadata *schemabuilder.Schema
	table    *schemabuilder.Table
	wtr      *writer.Writer
}

func WriteViews(metadata *schemabuilder.Schema, rootPath string) error {
	viewDir := fmt.Sprintf("%s/views/", rootPath)

	publicResources := []*schemabuilder.Table{}
	if err := os.MkdirAll(filepath.Dir(viewDir), 0o755); err != nil {
		return err
	}

	for _, table := range metadata.TableData.Ordered {
		if table.Views.Public == nil && table.Views.Protected == nil {
			continue
		}

		if err := WriteMainViewFile(viewDir, metadata, table); err != nil {
			return err
		}

		if err := WritePermissionAwareViewFile(viewDir, metadata, table); err != nil {
			return err
		}
	}

	if err := writePublicResourceStore(viewDir, publicResources); err != nil {
		return err
	}

	return nil
}

func writePublicResourceStore(
	viewDir string,
	publicResources []*schemabuilder.Table,
) error {
	wtr := writer.New()
	wtr.Write(`
package views

import (
	"fmt"

	"github.com/turnerbenjamin/querystack/querymodel"
)

	`)

	wtr.WriteLine("type publicResourceStore struct{}")
	wtr.WriteLine("")

	wtr.WriteLine("func NewPublicResourceStore() *publicResourceStore {")
	wtr.WriteLine("  return &publicResourceStore{}")
	wtr.WriteLine("}")
	wtr.NewLine()

	wtr.WriteLine("func (s *publicResourceStore) GetResource(")
	wtr.WriteLine("  resourceName string,")
	wtr.WriteLine(") (querymodel.Resource, error) {")

	wtr.WriteLine(" switch resourceName {")
	for _, r := range publicResources {
		wtr.WriteLine(" case %s:", writer.StrLit(r.Name))
		wtr.WriteLine(" return %s, nil", r.Views.Identifiers.Public.SingletonVar)
	}

	wtr.WriteLine("  default:")
	wtr.WriteLine(
		"  return nil, fmt.Errorf(%s, resourceName)",
		writer.StrLit("unable to get resource: invalid resource name '%s'"),
	)

	wtr.WriteLine("}")
	wtr.WriteLine("}")

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to build public resource store: %v", err)
	}

	fn := fmt.Sprintf("%s/publicResourceStore.go", viewDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func WriteMainViewFile(
	viewDir string,
	metadata *schemabuilder.Schema,
	table *schemabuilder.Table,
) error {
	vw := &viewWriter{
		metadata: metadata,
		table:    table,
		wtr:      writer.New(),
	}

	publicViewIdentifiers := table.Views.Identifiers.Public

	vw.WritePackageDefinition(false)
	vw.wtr.NewLine()

	if table.Views.Public != nil {

		vw.writePublicViewStruct(publicViewIdentifiers)
		vw.wtr.NewLine()

		vw.writeSharedViewStructFuncs(publicViewIdentifiers.Struct)
		vw.wtr.NewLine()

		vw.writePublicGetMetadataFunc(publicViewIdentifiers)
		vw.wtr.NewLine()

		vw.writePublicGetRelationshipFunc(publicViewIdentifiers)
		vw.wtr.NewLine()

		vw.writeMetadataVar(vw.table.Views.Public)
		vw.wtr.NewLine()
	}

	if vw.table.Views.Protected != nil {
		vw.writeMetadataVar(vw.table.Views.Protected)
		vw.wtr.NewLine()
	}

	raw := vw.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to build main view file: %v", err)
	}

	fn := fmt.Sprintf("%s/%s.go", viewDir, writer.SnakeToCamel(vw.table.Name))
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func WritePermissionAwareViewFile(
	viewDir string,
	metadata *schemabuilder.Schema,
	table *schemabuilder.Table,
) error {
	vw := &viewWriter{
		metadata: metadata,
		table:    table,
		wtr:      writer.New(),
	}

	permissionAwareIdentifiers := vw.table.Views.Identifiers.PermissionAware
	vw.WritePackageDefinition(true)
	vw.wtr.NewLine()

	vw.writePermisisonAwareViewStruct(permissionAwareIdentifiers)
	vw.wtr.NewLine()

	vw.writePermissionAwareStructConstructor(permissionAwareIdentifiers)

	vw.writeSharedViewStructFuncs(permissionAwareIdentifiers.Struct)
	vw.wtr.NewLine()

	vw.writePermissionAwareGetMetadataFunc(permissionAwareIdentifiers)
	vw.wtr.NewLine()

	vw.writePermissionsAwareGetRelationshipFunc(permissionAwareIdentifiers)
	vw.wtr.NewLine()

	raw := vw.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to build permission aware view file: %v", err)
	}

	fn := fmt.Sprintf("%s/%s.go", viewDir, writer.SnakeToCamel(vw.table.Name+"_permission_aware_view"))
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (vw *viewWriter) WritePackageDefinition(isPermissionAware bool) {

	vw.wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package views

import (
`)

	if isPermissionAware {
		vw.wtr.Write(`
	"fmt"
`)
	}

	vw.wtr.Write(`
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)
`)
}

func (vw *viewWriter) writePublicViewStruct(identifiers *schemabuilder.PublicViewIdentifiers) {
	vw.wtr.WriteLine("type %s struct{}", identifiers.Struct)
	vw.wtr.NewLine()
	vw.wtr.WriteLine("var %s = &%s{}", identifiers.SingletonVar, identifiers.Struct)
	vw.wtr.NewLine()
}

func (vw *viewWriter) writePermisisonAwareViewStruct(identifiers *schemabuilder.PermissionAwareViewIdentifiers) {
	vw.wtr.WriteLine("type %s struct{", identifiers.Struct)
	vw.wtr.WriteLine("rootResource entities.ResourceType")
	vw.wtr.WriteLine("rootScope entities.ResourcePermissionScope")
	vw.wtr.WriteLine("permissions *entities.PermissionCollection")
	vw.wtr.WriteLine("resourceStore map[string]querymodel.Resource")
	vw.wtr.WriteLine("}")
	vw.wtr.NewLine()
}

func (vw *viewWriter) writePermissionAwareStructConstructor(identifiers *schemabuilder.PermissionAwareViewIdentifiers) {
	vw.wtr.WriteLine("func %s(", identifiers.Constructor)
	vw.wtr.WriteLine(" rootScope entities.ResourcePermissionScope,")
	vw.wtr.WriteLine(" permissions *entities.PermissionCollection,")
	vw.wtr.WriteLine(") (*%s, error) {", identifiers.Struct)

	if vw.table.Views.Public == nil {
		vw.wtr.WriteLine("if rootScope == entities.ResourcePermissionScopeNil {")
		vw.wtr.WriteLine(
			"return nil, fmt.Errorf(%s)",
			writer.StrLit(
				"unable to build view: root scope cannot be nil as this resource does "+
					"not contain a public view",
			),
		)
		vw.wtr.WriteLine("}")
		vw.wtr.NewLine()
	}

	vw.wtr.WriteLine("if rootScope != entities.ResourcePermissionScopeNil && !permissions.Has(")
	vw.wtr.WriteLine("entities.%s,", vw.table.Identifiers.ResourceTypeConstIdentifier)
	vw.wtr.WriteLine("entities.ResourcePermissionVerbRead,")
	vw.wtr.WriteLine("rootScope,")
	vw.wtr.WriteLine("){")
	vw.wtr.WriteLine(
		"return nil, fmt.Errorf(%s)",
		writer.StrLit(
			"unable to build view: expected permisions to permission matching the "+
				"root scope for the root entity",
		),
	)
	vw.wtr.WriteLine("}")
	vw.wtr.NewLine()

	vw.wtr.WriteLine(" return &%s{", identifiers.Struct)
	vw.wtr.WriteLine("   rootResource: entities.%s,", vw.table.Identifiers.ResourceTypeConstIdentifier)
	vw.wtr.WriteLine("   rootScope: rootScope,")
	vw.wtr.WriteLine("   permissions: permissions,")
	vw.wtr.WriteLine("	 resourceStore: make(map[string]querymodel.Resource),")
	vw.wtr.WriteLine("  }, nil")
	vw.wtr.WriteLine("}")
	vw.wtr.NewLine()
}

func (vw *viewWriter) writeMetadataVar(view *schemabuilder.View) {

	vw.wtr.WriteLine("var %s = querymodel.TableMetadata {", view.MetadataVarIdentifier)

	vw.wtr.WriteLine(" Name: %s,", writer.StrLit(vw.table.Name))
	vw.wtr.WriteLine(" Source: %s,", writer.StrLit(view.FullyQualifiedName))

	vw.wtr.WriteLine(" PrimaryKeyColumns: []querymodel.ColumnMetadata {")
	for _, primaryKeyCol := range vw.table.ColumnData.PrimaryKeys {
		vw.wtr.WriteLine("{")
		vw.wtr.WriteLine("  Name: %s,", writer.StrLit(primaryKeyCol.Name))
		vw.wtr.WriteLine("  Type: querymodel.%s,", primaryKeyCol.TypeData.QueryModelTypeIdentifier)
		vw.wtr.WriteLine("},")
	}
	vw.wtr.WriteLine(" },")

	vw.wtr.WriteLine(" Columns: map[string]querymodel.ColumnMetadata {")
	for _, col := range vw.table.ColumnData.Ordered {
		if _, exists := view.ColumnMap[col.Name]; !exists {
			continue
		}

		vw.wtr.WriteLine("%s: {", writer.StrLit(col.Name))
		vw.wtr.WriteLine("Name: \"%s\",", col.Name)
		vw.wtr.WriteLine("Type: querymodel.%s,", col.TypeData.QueryModelTypeIdentifier)
		vw.wtr.WriteLine("},")
	}
	vw.wtr.WriteLine("},")

	vw.wtr.WriteLine("}")
}

func (vw *viewWriter) writeSharedViewStructFuncs(
	structIdentifier string,
) {
	vw.writeViewInitProjectionFunc(structIdentifier)
	vw.wtr.NewLine()

	vw.writeViewSliceFromJSONFunc(structIdentifier)
	vw.wtr.NewLine()

	vw.writeViewTypedSliceFromJSONFunc(structIdentifier)
	vw.wtr.NewLine()
}

func (vw *viewWriter) writePublicGetMetadataFunc(
	identifiers *schemabuilder.PublicViewIdentifiers,
) {
	vw.wtr.WriteLine(
		"func (v *%s) GetMetadata() querymodel.TableMetadata {",
		identifiers.Struct,
	)

	vw.wtr.WriteLine("return %s", vw.table.Views.Public.MetadataVarIdentifier)
	vw.wtr.WriteLine("}")
}

func (vw *viewWriter) writePermissionAwareGetMetadataFunc(
	identifiers *schemabuilder.PermissionAwareViewIdentifiers,
) {
	vw.wtr.WriteLine(
		"func (v *%s) GetMetadata() querymodel.TableMetadata {",
		identifiers.Struct,
	)

	if vw.table.Views.Protected != nil {
		vw.wtr.WriteLine("if v.rootScope != entities.ResourcePermissionScopeNil{")
		vw.wtr.WriteLine("return %s", vw.table.Views.Protected.MetadataVarIdentifier)
		vw.wtr.WriteLine("}")
		vw.wtr.NewLine()
	}

	if vw.table.Views.Public != nil {
		vw.wtr.WriteLine("return %s", vw.table.Views.Public.MetadataVarIdentifier)
	} else {
		vw.wtr.WriteLine("panic(\"invalid permission aware view: views accepting nil root scope must have a public view \")")
	}
	vw.wtr.WriteLine("}")
	vw.wtr.NewLine()
}

func (vw *viewWriter) writeViewInitProjectionFunc(structIdentifier string) {
	vw.wtr.WriteLine(
		"func (v *%s) InitProjection() querymodel.Projection {",
		structIdentifier,
	)

	vw.wtr.WriteLine("return entities.%s()", vw.table.Identifiers.InitProjectionFunc)
	vw.wtr.WriteLine("}")
}

func (vw *viewWriter) writeViewSliceFromJSONFunc(structIdentifier string) {
	vw.wtr.WriteLine("func (v *%s) SliceFromJSON(", structIdentifier)
	vw.wtr.WriteLine("  jsonData []byte,")
	vw.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	vw.wtr.WriteLine(") ([]querymodel.TableModel, error){")
	vw.wtr.WriteLine("return entities.%s(", vw.table.Identifiers.SliceFromJsonFunc)
	vw.wtr.WriteLine("jsonData,")
	vw.wtr.WriteLine("projectionNode,")
	vw.wtr.WriteLine(")")
	vw.wtr.WriteLine("}")
}

func (vw *viewWriter) writeViewTypedSliceFromJSONFunc(structIdentifier string) {
	vw.wtr.WriteLine("func (v *%s) TypedSliceFromJSON(", structIdentifier)
	vw.wtr.WriteLine("  jsonData []byte,")
	vw.wtr.WriteLine("  projectionNode *querymodel.ProjectionNode,")
	vw.wtr.WriteLine(") ([]*entities.%s, error){", vw.table.Identifiers.ModelStruct)
	vw.wtr.WriteLine("return entities.%s(", vw.table.Identifiers.TypedSliceFromJsonFunc)
	vw.wtr.WriteLine("jsonData,")
	vw.wtr.WriteLine("projectionNode,")
	vw.wtr.WriteLine(")")
	vw.wtr.WriteLine("}")
}

func (vw *viewWriter) writePublicGetRelationshipFunc(identifiers *schemabuilder.PublicViewIdentifiers) {
	viewRelationships := []*schemabuilder.Relationship{}
	for _, r := range vw.table.RelationshipData.Ordered {
		// If column does not exist on current view continue
		if _, exists := vw.table.Views.Public.ColumnMap[r.Column.Name]; !exists {
			continue
		}

		// If related table does not have a public view or the related column is not
		// in that view continue
		if r.RelatedTable.Views.Public == nil {
			continue
		}

		if _, exists := r.RelatedTable.Views.Public.ColumnMap[r.RelatedColumnName]; !exists {
			continue
		}

		viewRelationships = append(viewRelationships, r)
	}

	vw.wtr.WriteLine("func (v *%s) GetRelationship(", identifiers.Struct)
	vw.wtr.WriteLine(" relationshipName string,")
	vw.wtr.WriteLine(") (querymodel.RelationshipMetadata, bool){")

	// Switch on relationship names
	if len(viewRelationships) > 0 {
		vw.wtr.WriteLine("switch relationshipName{")

		for _, r := range viewRelationships {

			vw.wtr.NewLine()
			vw.wtr.WriteLine("case %s:", writer.StrLit(r.ExpansionColumn.Name))

			vw.wtr.WriteLine("return querymodel.RelationshipMetadata{")
			vw.wtr.WriteLine("Id: %s,", writer.StrLit(r.Id))
			vw.wtr.WriteLine("Type: %s,", writer.StrLit(string(r.Type)))
			vw.wtr.WriteLine("ColumnName: %s,", writer.StrLit(r.ColumnName))
			vw.wtr.WriteLine("ExpansionColumnName: %s,", writer.StrLit(r.ExpansionColumn.Name))
			vw.wtr.WriteLine("To: %s,", r.RelatedTable.Views.Identifiers.Public.SingletonVar)
			vw.wtr.WriteLine("FromColumn: querymodel.ColumnMetadata{")
			vw.wtr.WriteLine("  Name: %s,", writer.StrLit(r.Column.Name))
			vw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
			vw.wtr.WriteLine("},")

			vw.wtr.WriteLine("ToColumn: querymodel.ColumnMetadata{")
			vw.wtr.WriteLine("  Name: %s,", writer.StrLit(r.RelatedColumn.Name))
			vw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
			vw.wtr.WriteLine("},")
			vw.wtr.WriteLine("}, true")
		}
		vw.wtr.WriteLine("}")
	}

	vw.wtr.WriteLine("return querymodel.RelationshipMetadata{}, false")
	vw.wtr.WriteLine("}")

	vw.wtr.NewLine()
}

type entities struct {
	*schemabuilder.Table
	hasPublicView          bool
	hasProtectedView       bool
	mayBeGloballyProtected bool
	mayBeRecordProtected   bool
	doesInheritAgency      bool
}

type relationship struct {
	*schemabuilder.Relationship
	doesInheritAgency bool
}

func (vw *viewWriter) writePermissionsAwareGetRelationshipFunc(identifiers *schemabuilder.PermissionAwareViewIdentifiers) {

	viewRelationships := []relationship{}
	relatedEntitiesSeen := map[string]struct{}{}
	relatedEntities := []entities{}
	for _, r := range vw.table.RelationshipData.Ordered {
		// If column does not exist on current view continue
		isAccessibleThroughView := false
		if vw.table.Views.Public != nil {
			if _, exists := vw.table.Views.Public.ColumnMap[r.ColumnName]; exists {
				isAccessibleThroughView = true
			}
		}
		if !isAccessibleThroughView && vw.table.Views.Public != nil {
			if _, exists := vw.table.Views.Public.ColumnMap[r.ColumnName]; exists {
				isAccessibleThroughView = true
			}
		}

		if !isAccessibleThroughView {
			continue
		}

		hasPublicView := false
		if r.RelatedTable.Views.Public != nil {
			if _, exists := r.RelatedTable.Views.Public.ColumnMap[r.RelatedColumnName]; exists {
				hasPublicView = true
			}
		}

		hasProtectedView := false
		if r.RelatedTable.Views.Protected != nil {
			if _, exists := r.RelatedTable.Views.Protected.ColumnMap[r.RelatedColumnName]; exists {
				hasProtectedView = true
			}
		}

		if !hasPublicView && !hasProtectedView {
			continue
		}

		doesInheritAgency :=
			r.RelatedTable.ResourcePermissions.ReadRecord != nil &&
				r.RelatedTable.AgencyData != nil &&
				r.RelatedTable.AgencyData.AgencyTable.FullyQualifiedName == vw.table.FullyQualifiedName

		mayBeGloballyProtected := hasProtectedView && r.RelatedTable.ResourcePermissions.ReadGlobal != nil
		mayBeRecordProtected := hasProtectedView && doesInheritAgency && r.RelatedTable.ResourcePermissions.ReadRecord != nil

		viewRelationships = append(viewRelationships, relationship{r, doesInheritAgency})
		if _, exists := relatedEntitiesSeen[r.RelatedTable.Name]; !exists {
			relatedEntitiesSeen[r.RelatedTable.Name] = struct{}{}
			relatedEntities = append(relatedEntities, entities{
				r.RelatedTable,
				hasPublicView,
				hasProtectedView,
				mayBeGloballyProtected,
				mayBeRecordProtected,
				doesInheritAgency,
			})
		}
	}

	vw.wtr.WriteLine("func (v *%s) GetRelationship(", identifiers.Struct)
	vw.wtr.WriteLine(" relationshipName string,")
	vw.wtr.WriteLine(") (querymodel.RelationshipMetadata, bool){")

	// Switch on relationship names
	if len(viewRelationships) > 0 {
		vw.wtr.WriteLine("switch relationshipName{")

		for _, r := range viewRelationships {
			doesInheritAgency := "false"
			if r.doesInheritAgency &&
				r.RelatedTable.AgencyData.AgencyColumn.Name == r.RelatedColumn.Name {
				doesInheritAgency = "true"
			}

			vw.wtr.NewLine()
			vw.wtr.WriteLine("case %s:", writer.StrLit(r.ExpansionColumn.Name))
			vw.wtr.WriteLine("doesInheritAgency := %s", doesInheritAgency)
			vw.wtr.WriteLine("toResource, exists := v.GetRelatedResource(")
			vw.wtr.WriteLine("%s,", writer.StrLit(r.ExpansionColumn.Name))
			vw.wtr.WriteLine("entities.%s,", r.RelatedTable.Identifiers.ResourceTypeConstIdentifier)
			vw.wtr.WriteLine("doesInheritAgency,")
			vw.wtr.WriteLine(")")
			vw.wtr.WriteLine("if !exists{")
			vw.wtr.WriteLine("return querymodel.RelationshipMetadata{}, false")
			vw.wtr.WriteLine("}")
			vw.wtr.NewLine()

			vw.wtr.WriteLine("return querymodel.RelationshipMetadata{")
			vw.wtr.WriteLine("Id: %s,", writer.StrLit(r.Id))
			vw.wtr.WriteLine("Type: %s,", writer.StrLit(string(r.Type)))
			vw.wtr.WriteLine("ColumnName: %s,", writer.StrLit(r.ColumnName))
			vw.wtr.WriteLine("ExpansionColumnName: %s,", writer.StrLit(r.ExpansionColumn.Name))
			vw.wtr.WriteLine("To: toResource,")
			vw.wtr.WriteLine("FromColumn: querymodel.ColumnMetadata{")
			vw.wtr.WriteLine("  Name: %s,", writer.StrLit(r.Column.Name))
			vw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
			vw.wtr.WriteLine("},")

			vw.wtr.WriteLine("ToColumn: querymodel.ColumnMetadata{")
			vw.wtr.WriteLine("  Name: %s,", writer.StrLit(r.RelatedColumn.Name))
			vw.wtr.WriteLine("  Type: querymodel.DbTypeString,")
			vw.wtr.WriteLine("},")
			vw.wtr.WriteLine("}, true")
		}
		vw.wtr.WriteLine("}")
	}

	vw.wtr.WriteLine("return querymodel.RelationshipMetadata{}, false")
	vw.wtr.WriteLine("}")

	vw.wtr.NewLine()

	vw.writeProtectedGetRelatedResourceFunc(identifiers, relatedEntities)
}

func (vw *viewWriter) writeProtectedGetRelatedResourceFunc(
	identifiers *schemabuilder.PermissionAwareViewIdentifiers,
	relatedEntities []entities,
) {
	vw.wtr.WriteLine("func (v *%s) GetRelatedResource(", identifiers.Struct)
	vw.wtr.WriteLine(" key string,")
	vw.wtr.WriteLine(" resourceType entities.ResourceType,")
	vw.wtr.WriteLine(" doesInheritAgency bool,")
	vw.wtr.WriteLine(") (querymodel.Resource, bool){")

	doCheckGlobalPermissions := false
	doCheckRecordPermissions := false
	for _, e := range relatedEntities {
		if e.mayBeGloballyProtected {
			doCheckGlobalPermissions = true
		}

		if e.mayBeRecordProtected {
			doCheckRecordPermissions = true
		}
	}

	// get stored resource if already computed
	vw.wtr.WriteLine("if r, exists := v.resourceStore[key]; exists {")
	vw.wtr.WriteLine("return r, true")
	vw.wtr.WriteLine("}")
	vw.wtr.NewLine()

	if doCheckGlobalPermissions {
		vw.wtr.WriteLine("hasGlobalPermission := v.permissions.Has(")
		vw.wtr.WriteLine("resourceType,")
		vw.wtr.WriteLine("entities.ResourcePermissionVerbRead,")
		vw.wtr.WriteLine("entities.ResourcePermissionScopeGlobal,")
		vw.wtr.WriteLine(")")
		vw.wtr.NewLine()
	}

	if doCheckRecordPermissions {
		vw.wtr.WriteLine("hasRecordPermission := v.permissions.Has(")
		vw.wtr.WriteLine("resourceType,")
		vw.wtr.WriteLine("entities.ResourcePermissionVerbRead,")
		vw.wtr.WriteLine("entities.ResourcePermissionScopeRecord,")
		vw.wtr.WriteLine(")")
		vw.wtr.NewLine()
	}

	vw.wtr.WriteLine("switch resourceType{")
	for _, e := range relatedEntities {
		if !e.hasPublicView && !e.hasProtectedView {
			continue
		}

		vw.wtr.WriteLine("// %s VIEWS", strings.ToUpper(e.DisplayName))
		vw.wtr.WriteLine("case entities.%s:", e.Identifiers.ResourceTypeConstIdentifier)
		vw.wtr.WriteLine("scope := entities.ResourcePermissionScopeNil")
		if e.mayBeGloballyProtected {
			vw.wtr.WriteLine("if hasGlobalPermission {")
			vw.wtr.WriteLine("scope = entities.ResourcePermissionScopeGlobal")
			vw.wtr.WriteLine("}")
			vw.wtr.NewLine()
		}

		if e.mayBeRecordProtected {
			vw.wtr.WriteLine("if hasGlobalPermission {")
			vw.wtr.WriteLine("scope = entities.ResourcePermissionScopeRecord")
			vw.wtr.WriteLine("}")
			vw.wtr.NewLine()
		}

		if e.Views.Public == nil {
			vw.wtr.WriteLine("if scope = entities.ResourcePermissionScopeNil {")
			vw.wtr.WriteLine("return nil, false")
			vw.wtr.WriteLine("}")
		}

		vw.wtr.WriteLine("r, err := %s(", e.Views.Identifiers.PermissionAware.Constructor)
		vw.wtr.WriteLine("scope,")
		vw.wtr.WriteLine("v.permissions,")
		vw.wtr.WriteLine(")")
		vw.wtr.WriteLine("if err != nil{")
		vw.wtr.WriteLine("return nil, false")
		vw.wtr.WriteLine("}")

		vw.wtr.NewLine()
		vw.wtr.WriteLine("v.resourceStore[key] = r")
		vw.wtr.WriteLine("return r, true")

		vw.wtr.NewLine()
	}

	vw.wtr.WriteLine("}")

	vw.wtr.WriteLine("return nil, false")
	vw.wtr.WriteLine("}")
}
