package routebuilder

import (
	"fmt"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
)

type LogicalOperator uint8

const (
	LogicalOperatorNull LogicalOperator = iota
	LogicalOperatorAnd
	LogicalOperatorOr
)

type Route struct {
	Id                    string
	RequireAuthentication bool
	RequiredPermissions   *RoutePermissions
	Offset                int
}

type RoutePermissions struct {
	PermissionSetId  string
	PermissionsGroup *PermissionsGroup
}

type PermissionsGroup struct {
	LogicalOperator     LogicalOperator
	NestedGroups        []*PermissionsGroup
	ResourcePermissions []*schemabuilder.ResourcePermission
	MiscPermissions     []*schemabuilder.MiscPermission
}

type Routes struct {
	Map     map[string]*Route
	Ordered []*Route
}

type AppRoutes struct {
	MainGridRoutes *MainGridRoutes
	MiscRoutes     *MiscRoutes
	FormConfig     *FormConfig
	AllRoutes      *Routes
}

func BuildRouteModel(
	routeConfig *builderconfig.AppRoutesConfig,
	schema *schemabuilder.Schema,
) (*AppRoutes, error) {

	miscRoutes, err := InitMiscRoutes(
		routeConfig.MiscRouteConfig,
		schema,
	)
	if err != nil {
		return nil, err
	}

	mainGridRoutes, err := InitMainGridRoutes(
		routeConfig.MainGridConfig,
		schema,
	)
	if err != nil {
		return nil, err
	}

	formConfig, err := InitFormConfig(
		routeConfig.MainFormConfig,
		schema,
	)
	if err != nil {
		return nil, err
	}

	allRoutes := &Routes{
		Map:     map[string]*Route{},
		Ordered: []*Route{},
	}

	if err := allRoutes.AddRoutes(
		miscRoutes,
		mainGridRoutes,
		formConfig,
	); err != nil {
		return nil, err
	}

	return &AppRoutes{
		MiscRoutes:     miscRoutes,
		MainGridRoutes: mainGridRoutes,
		FormConfig:     formConfig,
		AllRoutes:      allRoutes,
	}, nil
}

func (rs *Routes) AddRoutes(
	miscRoutes *MiscRoutes,
	mainGridRoutes *MainGridRoutes,
	formConfig *FormConfig,
) error {
	// Add miosc routes to all routes
	for _, mr := range miscRoutes.Ordered {
		r := &mr.Route
		if err := rs.AddRoute(r); err != nil {
			return err
		}
	}

	// Add main grid routes to all routes
	for _, mgr := range mainGridRoutes.Ordered {
		r := &mgr.Route
		if err := rs.AddRoute(r); err != nil {
			return err
		}
	}

	// Add form routes to all routes
	for _, fc := range formConfig.Ordered {
		cr := &fc.Create.Route
		if err := rs.AddRoute(cr); err != nil {
			return err
		}

		rer := &fc.ReadEdit.Route
		if err := rs.AddRoute(rer); err != nil {
			return err
		}
	}

	return nil
}

func (rs *Routes) AddRoute(r *Route) error {
	if _, exists := rs.Map[r.Id]; exists {
		return fmt.Errorf(
			"unable to build route model: duplicate route key found: '%s'",
			r.Id,
		)
	}

	rs.Map[r.Id] = r

	r.Offset = len(rs.Ordered)
	rs.Ordered = append(rs.Ordered, r)

	return nil
}

func parsePermissionsConfig(
	schema *schemabuilder.Schema,
	permissionsConfig string,
) (*PermissionsGroup, error) {
	t := NewTokeniser(permissionsConfig)

	permissionsGroup, err := parsePermissionsGroup(schema, t)
	if err != nil {
		return nil, err
	}

	return permissionsGroup, err
}

func parsePermissionsGroup(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	return parseOr(s, t)
}

func parseOr(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	left, err := parseAnd(s, t)
	if err != nil {
		return nil, err
	}

	for {
		tkn := t.Peek()
		if tkn.Type != TokenLogicalOperator || tkn.Value != "or" {
			break
		}
		t.Next()

		right, err := parseAnd(s, t)
		if err != nil {
			return nil, err
		}

		left = NewPermissionsGroup(
			left,
			LogicalOperatorOr,
			right,
		)
	}

	return left, nil
}

func parseAnd(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	left, err := parsePrimary(s, t)
	if err != nil {
		return nil, err
	}

	for {
		tkn := t.Peek()
		if tkn.Type != TokenLogicalOperator || tkn.Value != "and" {
			break
		}
		t.Next()

		right, err := parsePrimary(s, t)
		if err != nil {
			return nil, err
		}

		left = NewPermissionsGroup(
			left,
			LogicalOperatorAnd,
			right,
		)
	}

	return left, nil
}

func parsePrimary(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	tkn := t.Next()

	switch tkn.Type {

	case TokenParenL:
		expression, err := parsePermissionsGroup(s, t)
		if err != nil {
			return nil, err
		}

		// consume closing parenthesis
		close := t.Next()
		if close.Type != TokenParenR {
			return nil, t.TknErr(close, "expected ')' but received '%s'", close.Value)
		}

		return expression, nil

	default:
		if tkn.Type != TokenIdentifier {
			return nil, t.TknErr(tkn, "expected identifier but received '%s'", tkn.Value)
		}

		switch tkn.Value {
		case "resource":
			return parseResourceRoute(s, t)
		case "misc":
			return parseMiscRoute(s, t)
		default:
			return nil, t.TknErr(tkn, "expected 'resource' or 'misc' but received '%s'", tkn.Value)
		}
	}
}

func parseResourceRoute(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	tkn := t.Next()
	if tkn.Type != TokenParenL {
		return nil, t.TknErr(tkn, "expected '(' but received '%s'", tkn.Value)
	}

	tkn = t.Next()
	if tkn.Type != TokenIdentifier {
		return nil, t.TknErr(tkn, "expected resource name but received '%s'", tkn.Value)
	}
	resource, exists := s.TableData.Map[tkn.Value]
	if !exists {
		return nil, fmt.Errorf("invalid resource received: %s", tkn.Value)
	}

	tkn = t.Next()
	if tkn.Type != TokenComma {
		return nil, t.TknErr(tkn, "expected comma but received '%s'", tkn.Value)
	}

	tkn = t.Next()
	if tkn.Type != TokenIdentifier {
		return nil, t.TknErr(tkn, "expected permission verb but received '%s'", tkn.Value)
	}
	verb := tkn.Value

	tkn = t.Next()
	if tkn.Type != TokenComma {
		return nil, t.TknErr(tkn, "expected comma but received '%s'", tkn.Value)
	}

	tkn = t.Next()
	if tkn.Type != TokenIdentifier {
		return nil, t.TknErr(tkn, "expected permission scope but received '%s'", tkn.Value)
	}
	scope := tkn.Value

	tkn = t.Next()
	if tkn.Type != TokenParenR {
		return nil, t.TknErr(tkn, "expected ')' but received '%s'", tkn.Value)
	}

	var p *schemabuilder.ResourcePermission
	switch scope {
	case "global":
		switch verb {
		case "create":
			p = resource.ResourcePermissions.CreateGlobal
		case "read":
			p = resource.ResourcePermissions.ReadGlobal
		case "update":
			p = resource.ResourcePermissions.UpdateGlobal
		case "delete":
			p = resource.ResourcePermissions.DeleteGlobal
		default:
			return nil, fmt.Errorf("invalid verb received: '%s'", verb)
		}
	case "record":
		switch verb {
		case "create":
			p = resource.ResourcePermissions.CreateRecord
		case "read":
			p = resource.ResourcePermissions.ReadRecord
		case "update":
			p = resource.ResourcePermissions.UpdateRecord
		case "delete":
			p = resource.ResourcePermissions.DeleteRecord
		default:
			return nil, fmt.Errorf("invalid verb received: '%s'", verb)
		}
	default:
		return nil, fmt.Errorf("invalid scope received: '%s'", scope)
	}

	if p == nil {
		return nil, fmt.Errorf(
			"unable to find permission (%s, %s, %s)",
			resource.Name,
			verb,
			scope,
		)
	}

	return &PermissionsGroup{
		LogicalOperator:     LogicalOperatorAnd,
		ResourcePermissions: []*schemabuilder.ResourcePermission{p},
		MiscPermissions:     []*schemabuilder.MiscPermission{},
		NestedGroups:        []*PermissionsGroup{},
	}, nil
}

func parseMiscRoute(
	s *schemabuilder.Schema,
	t *Tokeniser,
) (*PermissionsGroup, error) {
	tkn := t.Next()
	if tkn.Type != TokenParenL {
		return nil, t.TknErr(tkn, "expected '(' but received '%s'", tkn.Value)
	}

	permissionsIdentifierWords := []string{}
	for {
		tkn = t.Next()
		if tkn.Type == TokenParenR {
			break
		}

		if tkn.Type != TokenIdentifier {
			return nil, t.TknErr(
				tkn,
				"expected token identifier or ')' but received '%s'",
				tkn.Value,
			)
		}
		permissionsIdentifierWords = append(permissionsIdentifierWords, tkn.Value)
	}

	permissionsIdentifier := strings.Join(permissionsIdentifierWords, " ")
	p, exists := s.MiscPermissions.Map[permissionsIdentifier]
	if !exists {
		return nil, fmt.Errorf("invalid misc permission id '%s'", permissionsIdentifier)
	}

	return &PermissionsGroup{
		LogicalOperator:     LogicalOperatorAnd,
		ResourcePermissions: []*schemabuilder.ResourcePermission{},
		MiscPermissions:     []*schemabuilder.MiscPermission{p},
		NestedGroups:        []*PermissionsGroup{},
	}, nil
}

func NewPermissionsGroup(
	left *PermissionsGroup,
	logicalOperator LogicalOperator,
	right *PermissionsGroup,
) *PermissionsGroup {

	o := &PermissionsGroup{
		LogicalOperator:     logicalOperator,
		ResourcePermissions: []*schemabuilder.ResourcePermission{},
		MiscPermissions:     []*schemabuilder.MiscPermission{},
		NestedGroups:        []*PermissionsGroup{},
	}

	if left.LogicalOperator == logicalOperator ||
		(len(left.ResourcePermissions)+len(left.MiscPermissions)+len(left.NestedGroups) == 1) {
		o.ResourcePermissions = append(o.ResourcePermissions, left.ResourcePermissions...)

		o.MiscPermissions = append(o.MiscPermissions, left.MiscPermissions...)
	} else {
		o.NestedGroups = append(o.NestedGroups, left)
	}

	if right.LogicalOperator == logicalOperator ||
		(len(right.ResourcePermissions)+len(right.MiscPermissions)+len(right.NestedGroups) == 1) {
		o.ResourcePermissions = append(o.ResourcePermissions, right.ResourcePermissions...)
		o.MiscPermissions = append(o.MiscPermissions, right.MiscPermissions...)

	} else {
		o.NestedGroups = append(o.NestedGroups, right)
	}
	return o
}
