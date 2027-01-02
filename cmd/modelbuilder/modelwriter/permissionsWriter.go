package modelwriter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"

	"github.com/turnerbenjamin/heterogen_portal/tools/routebuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type permissionSet struct {
	MaxRouteOffset             int
	ResourcePermissionsOrdered []*schemabuilder.ResourcePermission
	MiscPermissionsOrdered     []*schemabuilder.MiscPermission
	RoutesOrdered              []*routebuilder.Route
}

func (p permissionSet) HashPermissions() (string, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func WritePermissions(
	metadata *schemabuilder.Schema,
	appRouteData *routebuilder.AppRoutes,
	rootPath string,
) error {
	permissionsDir := fmt.Sprintf("%s/permissions/", rootPath)
	if err := os.MkdirAll(filepath.Dir(permissionsDir), 0o755); err != nil {
		return err
	}

	permissions, err := writePermissionsConstantFile(
		permissionsDir,
		metadata,
		appRouteData,
	)
	if err != nil {
		return err
	}

	if err := writeRoutePermissions(
		permissionsDir,
		appRouteData,
	); err != nil {
		return err
	}

	if err := writePermissionsSetFile(permissionsDir, permissions); err != nil {
		return err
	}

	if err := writeRoutePermissionsSet(
		permissionsDir,
		permissions,
	); err != nil {
		return err
	}

	if err := writeResourcePermissionsFile(
		permissionsDir,
		metadata,
	); err != nil {
		return err
	}

	if err := writeGridPermissionContext(
		permissionsDir,
		metadata,
		appRouteData,
	); err != nil {
		return err
	}

	return nil
}

func writePermissionsConstantFile(
	permissionsDir string,
	metadata *schemabuilder.Schema,
	appRoutes *routebuilder.AppRoutes,
) (permissionSet, error) {
	wtr := writer.New()
	wtr.Write(`
package permissions

`)
	orderedResourcePermissions := []*schemabuilder.ResourcePermission{}
	for _, t := range metadata.TableData.Ordered {
		orderedResourcePermissions = append(orderedResourcePermissions, t.ResourcePermissions.Ordered...)
	}
	slices.SortFunc(
		orderedResourcePermissions,
		func(a *schemabuilder.ResourcePermission, b *schemabuilder.ResourcePermission) int {
			return int(a.Offset) - int(b.Offset)
		},
	)

	permissions := permissionSet{
		ResourcePermissionsOrdered: orderedResourcePermissions,
		MiscPermissionsOrdered:     metadata.MiscPermissions.Ordered,
		RoutesOrdered:              appRoutes.AllRoutes.Ordered,
	}
	hash, err := permissions.HashPermissions()
	if err != nil {
		return permissionSet{}, err
	}
	wtr.WriteLine("const permissionSetVersion = %s", writer.StrLit(hash))
	wtr.NewLine()

	wtr.Write(`
type MiscPermissionKey int16

type ResourcePermissionKey int16

type AppRouteKey int16

type LogicalOperator uint16

const (
	LogicalOperatorNil LogicalOperator = iota
	LogicalOperatorAnd
	LogicalOperatorOr
)

type PermissionGroup struct {
	LogicalOperator     LogicalOperator
	NestedGroups        []*PermissionGroup
	Permissions     PermissionsSet
}


type RouteDefinition struct {
	key         						AppRouteKey
	doRequireAuthentication bool
	permissions 						*PermissionGroup
}
	`)

	wtr.WriteLine("// Misc Permissions")
	wtr.WriteLine("const (")
	for _, p := range metadata.MiscPermissions.Ordered {
		wtr.WriteLine("%s MiscPermissionKey = %d", p.ConstIdentifier, p.Offset)
	}
	wtr.WriteLine(")")

	wtr.WriteLine("// Resource Permissions")
	wtr.WriteLine("const (")
	for _, p := range orderedResourcePermissions {
		wtr.WriteLine("%s ResourcePermissionKey = %d", p.ConstIdentifier, p.Offset)
	}
	wtr.WriteLine(")")

	wtr.WriteLine("// App Route Keys")
	wtr.WriteLine("const (")

	lastOffset := -1
	for _, r := range appRoutes.AllRoutes.Ordered {
		wtr.WriteLine("%s AppRouteKey = %d", r.Id, r.Offset)
		if r.Offset-lastOffset != 1 {
			return permissionSet{}, fmt.Errorf(
				"unable to write permission constants: expected route offsets to be " +
					"sequential",
			)
		}
		lastOffset = r.Offset
	}
	wtr.WriteLine(")")
	permissions.MaxRouteOffset = lastOffset

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return permissionSet{}, fmt.Errorf("unable to write permission constants: %v", err)
	}

	fn := fmt.Sprintf("%sconstants.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return permissionSet{}, err
	}

	return permissions, nil
}

func writeRoutePermissions(
	permissionsDir string,
	appRoutes *routebuilder.AppRoutes,
) error {
	wtr := writer.New()
	wtr.Write(`
package permissions

type RoutePermissionConfig struct {
	DoRequireAuthentication bool
	DoRequireAuthorisation bool
	CheckUserPermission     func(userPermissions PermissionsSet) bool
}

func GetRoutePermissionConfig(key AppRouteKey) (RoutePermissionConfig, bool) {
	route, exists := routeDefinitions[key]
	if !exists {
		return RoutePermissionConfig{}, false
	}
	return RoutePermissionConfig{
		DoRequireAuthentication: route.doRequireAuthentication,
		DoRequireAuthorisation: route.permissions != nil,
		CheckUserPermission: func(userPermissions PermissionsSet) bool {
			return CheckUserPermission(userPermissions, route.permissions)
		},
	}, true
}

`)

	// route permission definitions
	wtr.WriteLine("var routeDefinitions = map[AppRouteKey]RouteDefinition{")
	for _, rr := range appRoutes.AllRoutes.Ordered {
		doRequireAuthentication := "false"
		if rr.RequireAuthentication || rr.RequiredPermissions.PermissionsGroup != nil {
			doRequireAuthentication = "true"
		}

		wtr.WriteLine("%s:{", rr.Id)
		wtr.WriteLine("key: %s,", rr.Id)
		wtr.WriteLine("permissions: %s,", rr.RequiredPermissions.PermissionSetId)
		wtr.WriteLine("doRequireAuthentication: %s,", doRequireAuthentication)
		wtr.WriteLine("},")
	}
	wtr.WriteLine("}")

	// required route permissions
	for _, p := range appRoutes.AllRoutes.Ordered {
		wtr.WriteLine("// %s", p.RequiredPermissions.PermissionSetId)
		if err := writeRoutePermissionGroup(
			wtr,
			p.RequiredPermissions.PermissionSetId,
			p.RequiredPermissions.PermissionsGroup,
			0,
		); err != nil {
			return err
		}
		wtr.NewLine()
	}

	// form permissions
	for _, r := range appRoutes.FormConfig.Ordered {
		readProtectedP := r.ReadEdit.RequiredPermissionsReadProtected
		wtr.WriteLine("// %s", readProtectedP.PermissionSetId)
		if err := writeRoutePermissionGroup(
			wtr,
			readProtectedP.PermissionSetId,
			readProtectedP.PermissionsGroup,
			0,
		); err != nil {
			return err
		}
		wtr.NewLine()

		editP := r.ReadEdit.RequiredPermissionsEdit
		wtr.WriteLine("// %s", editP.PermissionSetId)
		if err := writeRoutePermissionGroup(
			wtr,
			editP.PermissionSetId,
			editP.PermissionsGroup,
			0,
		); err != nil {
			return err
		}
		wtr.NewLine()
	}

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write route permisions: %v", err)
	}

	fn := fmt.Sprintf("%sroutePermissions.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func writeRoutePermissionGroup(
	wtr *writer.Writer,
	permissionsId string,
	pg *routebuilder.PermissionsGroup,
	depth int,
) error {
	if pg == nil {
		if depth == 0 {
			wtr.WriteLine("var %s *PermissionGroup", permissionsId)
		} else {
			wtr.WriteLine("nil,")
		}
		return nil
	}

	if depth == 0 {
		wtr.WriteLine("var %s = &PermissionGroup{", permissionsId)
	} else {
		wtr.WriteLine("{")
	}

	switch pg.LogicalOperator {
	case routebuilder.LogicalOperatorAnd:
		wtr.WriteLine("LogicalOperator: LogicalOperatorAnd,")
	case routebuilder.LogicalOperatorOr:
		wtr.WriteLine("LogicalOperator: LogicalOperatorOr,")
	default:
		return fmt.Errorf(
			"unable to write route permissions group: invalid operator: %d",
			pg.LogicalOperator,
		)
	}

	wtr.WriteLine("Permissions: NewPermissionsSet(")
	wtr.WriteLine("[]ResourcePermissionKey{")
	for _, rp := range pg.ResourcePermissions {
		wtr.WriteLine("%s,", rp.ConstIdentifier)
	}
	wtr.WriteLine("},")

	wtr.WriteLine("[]MiscPermissionKey{")
	for _, mp := range pg.MiscPermissions {
		wtr.WriteLine("%s,", mp.ConstIdentifier)
	}
	wtr.WriteLine("},")
	wtr.WriteLine("),")

	wtr.WriteLine("NestedGroups: []*PermissionGroup{")
	for _, npg := range pg.NestedGroups {
		if err := writeRoutePermissionGroup(
			wtr,
			permissionsId,
			npg,
			depth+1,
		); err != nil {
			return err
		}
	}
	wtr.WriteLine("},")

	if depth == 0 {
		wtr.WriteLine("}")
	} else {
		wtr.WriteLine("},")
	}

	return nil
}

func writePermissionsSetFile(
	permissionsDir string,
	permissionsSet permissionSet,
) error {
	wtr := writer.New()
	wtr.Write(`
package permissions

`)

	wtr.WriteLine(
		"const maxResourcePermissionOffset = %d",
		permissionsSet.ResourcePermissionsOrdered[len(permissionsSet.ResourcePermissionsOrdered)-1].Offset,
	)
	// write block sizes
	wtr.WriteLine(
		"const maxMiscPermissionOffset = %d",
		permissionsSet.MiscPermissionsOrdered[len(permissionsSet.MiscPermissionsOrdered)-1].Offset,
	)
	wtr.WriteLine("const blockWidth = 64")
	wtr.NewLine()

	wtr.WriteLine("const resourcePermissionsBlockCount = (maxResourcePermissionOffset / blockWidth) + 1")
	wtr.WriteLine("const miscPermissionsBlockCount = (maxMiscPermissionOffset / blockWidth) + 1")

	wtr.Write(`
type PermissionsSet struct {
	Version string
	ResourcePermissions [resourcePermissionsBlockCount]uint64
	MiscPermissions     [miscPermissionsBlockCount]uint64
}

func NewPermissionsSet(
	resourcePermissions []ResourcePermissionKey,
	miscPermissions []MiscPermissionKey,
) PermissionsSet {
	s := PermissionsSet{
		Version: permissionSetVersion,
	}

	for _, pOffset := range resourcePermissions {
		b := pOffset / blockWidth
		s.ResourcePermissions[b] = s.ResourcePermissions[b] | 1<<(pOffset%%blockWidth)
	}

	for _, pOffset := range miscPermissions {
		b := pOffset / blockWidth
		s.MiscPermissions[b] = s.MiscPermissions[b] | 1<<(pOffset%%blockWidth)
	}
	return s
}

func (ps PermissionsSet) Equals(other PermissionsSet) bool {
	if ps.Version != other.Version{
		return false
	}

	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	return true
}

func (ps PermissionsSet) IncludesAll(other PermissionsSet) bool {
	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i]&other.ResourcePermissions[i] != other.ResourcePermissions[i] {
			return false
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.MiscPermissions[i]&other.MiscPermissions[i] != other.MiscPermissions[i] {
			return false
		}
	}

	return true
}

func (ps PermissionsSet) IncludesAny(other PermissionsSet) bool {
	for i := range resourcePermissionsBlockCount {
		if ps.ResourcePermissions[i]&other.ResourcePermissions[i] > 0 {
			return true
		}
	}

	for i := range miscPermissionsBlockCount {
		if ps.MiscPermissions[i]&other.MiscPermissions[i] > 0 {
			return true
		}
	}

	return false
}

func (ps PermissionsSet) IncludesResourcePermission(p ResourcePermissionKey) bool {
	b := p / blockWidth
	m := 1 << (p %% blockWidth)

	return (ps.ResourcePermissions[b] & uint64(m)) > uint64(0)
}

func (ps PermissionsSet) Validate() bool {
	return ps.Version == permissionSetVersion
}
`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write permission set file: %v", err)
	}

	fn := fmt.Sprintf("%spermissionsSet.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func writeRoutePermissionsSet(
	permissionsDir string,
	permissionsSet permissionSet,
) error {
	wtr := writer.New()
	wtr.Write(`
package permissions

`)

	wtr.WriteLine("const maxRoutePermissionsOffset = %d", permissionsSet.MaxRouteOffset)
	wtr.WriteLine("const routePermissionsBlockCount = (maxRoutePermissionsOffset / blockWidth) + 1")

	wtr.WriteLine(`
type RoutePermissionSet struct {
	Version     string
	Permissions [routePermissionsBlockCount]uint64
}

func NewRoutePermissionSet(
	userPermissions PermissionsSet,
) RoutePermissionSet {
	s := RoutePermissionSet{
		Version: permissionSetVersion,
	}

	for rOffset, routeDefinition := range routeDefinitions {
		if !CheckUserPermission(
			userPermissions,
			routeDefinition.permissions,
		) {
			continue
		}

		b := rOffset / blockWidth
		s.Permissions[b] = s.Permissions[b] | 1<<(rOffset%%blockWidth)
	}

	return s
}

func (ps RoutePermissionSet) Has(routeKey AppRouteKey) bool {
	b := routeKey / blockWidth
	m := uint64(1) << (routeKey %% blockWidth)
	return (m & ps.Permissions[b]) > uint64(0)
}

func CheckUserPermission(
	userPermissions PermissionsSet,
	permissionGroup *PermissionGroup,
) bool {
  if permissionGroup == nil{
		return true
	}

	switch permissionGroup.LogicalOperator {
	case LogicalOperatorAnd:
		hasTopLevelPermissions := userPermissions.IncludesAll(permissionGroup.Permissions)
		if !hasTopLevelPermissions {
			return false
		}

		if len(permissionGroup.NestedGroups) > 0 {
			for _, ng := range permissionGroup.NestedGroups {
				if !CheckUserPermission(userPermissions, ng) {
					return false
				}
			}
		}

		return true

	case LogicalOperatorOr:
		hasTopLevelPermission := userPermissions.IncludesAny(permissionGroup.Permissions)
		if !hasTopLevelPermission {
			return true
		}

		if len(permissionGroup.NestedGroups) > 0 {
			for _, ng := range permissionGroup.NestedGroups {
				if CheckUserPermission(userPermissions, ng) {
					return true
				}
			}
		}

		return false

	default:
		panic("unable to determine route permissions: invalid logical operator")
	}
}

func (ps RoutePermissionSet) Equals(other RoutePermissionSet) bool {
	if ps.Version != other.Version{
		return false
	}

	for i := range routePermissionsBlockCount {
		if ps.Permissions[i] != other.Permissions[i] {
			return false
		}
	}

	return true
}

func (rps RoutePermissionSet) Validate() bool {
	return rps.Version == permissionSetVersion
}
`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write route permissions set file: %v", err)
	}

	fn := fmt.Sprintf("%sroutePermissionsSet.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func writeResourcePermissionsFile(
	permissionsDir string,
	metadata *schemabuilder.Schema,
) error {
	wtr := writer.New()
	wtr.Write(`
package permissions

`)

	wtr.WriteLine("type ResourceType string")
	wtr.NewLine()
	wtr.WriteLine("const(")
	for _, t := range metadata.TableData.Ordered {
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
	Key 				string
	DisplayName string
	Resource 		ResourceType
	Scope       ResourcePermissionScope
	Verb        ResourcePermissionVerb
}
`)

	for _, t := range metadata.TableData.Ordered {
		if len(t.ResourcePermissions.Ordered) == 0 {
			continue
		}

		wtr.WriteLine("// %s Table Resource Permissions", t.DisplayName)
		for _, p := range t.ResourcePermissions.Ordered {
			wtr.WriteLine("var %s = ResourcePermission {", p.VarIdentifier)
			wtr.WriteLine("  DisplayName: %s,", writer.StrLit(p.DisplayName))
			wtr.WriteLine("  Resource: %s,", t.Identifiers.ResourceTypeConstIdentifier)
			wtr.WriteLine("  Scope: %s,", p.ScopeIdentifier)
			wtr.WriteLine("  Verb: %s,", p.VerbIdentifier)
			wtr.WriteLine("}")
			wtr.NewLine()
		}
	}

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write resource permissions: %v", err)
	}

	fn := fmt.Sprintf("%sresourcePermissions.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}

func writeGridPermissionContext(
	permissionsDir string,
	metadata *schemabuilder.Schema,
	appRoutes *routebuilder.AppRoutes,
) error {

	wtr := writer.New()
	wtr.Write(`
package permissions

type GridPermissionContext struct {
	permissions PermissionsSet
}

func (ps *GridPermissionContext) Has(
	resource ResourceType,
	scope ResourcePermissionScope,
) bool {
`)

	wtr.WriteLine("switch scope {")
	wtr.WriteLine("case ResourcePermissionScopeGlobal:")
	wtr.WriteLine("switch resource{")
	for _, t := range metadata.TableData.Ordered {
		if t.ResourcePermissions.ReadGlobal == nil {
			continue
		}
		wtr.WriteLine("case %s:", t.Identifiers.ResourceTypeConstIdentifier)
		wtr.WriteLine(
			"return ps.permissions.IncludesResourcePermission(%s)",
			t.ResourcePermissions.ReadGlobal.ConstIdentifier,
		)
	}
	wtr.WriteLine("}")
	wtr.WriteLine("case ResourcePermissionScopeRecord:")
	wtr.WriteLine("switch resource{")
	for _, t := range metadata.TableData.Ordered {
		if t.ResourcePermissions.ReadRecord == nil {
			continue
		}
		wtr.WriteLine("case %s:", t.Identifiers.ResourceTypeConstIdentifier)
		wtr.WriteLine(
			"return ps.permissions.IncludesResourcePermission(%s)",
			t.ResourcePermissions.ReadRecord.ConstIdentifier,
		)
	}
	wtr.WriteLine("}")
	wtr.WriteLine("}")
	wtr.WriteLine("return false")
	wtr.WriteLine("}")
	wtr.NewLine()

	for _, r := range appRoutes.MainGridRoutes.Ordered {
		wtr.WriteLine("// %s Grid Permission Context", r.Id)
		wtr.WriteLine("var %s = &GridPermissionContext{", r.GridPermissionContextIdentifier)
		wtr.WriteLine("permissions: NewPermissionsSet (")
		// resource permissions
		wtr.WriteLine("[]ResourcePermissionKey{")
		for _, rp := range r.ResourcePermissions {
			wtr.WriteLine("%s,", rp.ConstIdentifier)
		}
		wtr.WriteLine("},")
		// misc permissions
		wtr.WriteLine("[]MiscPermissionKey{")
		for _, mp := range r.MiscPermissions {
			wtr.WriteLine("%s,", mp.ConstIdentifier)
		}
		wtr.WriteLine("},")
		wtr.WriteLine("),")
		wtr.WriteLine("}")
	}

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write resource permissions: %v", err)
	}

	fn := fmt.Sprintf("%sgridPermissionsContext.go", permissionsDir)
	err = os.WriteFile(fn, formatted, 0644)
	if err != nil {
		return err
	}

	return nil
}
