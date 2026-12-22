package main

import (
	"fmt"
	"go/format"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type accessLevel uint8

const (
	accessLevelPublic accessLevel = iota
	accessLevelProtected
	accessLevelPrivileged
)

var accessLevels = map[string]accessLevel{
	"public":     accessLevelPublic,
	"protected":  accessLevelProtected,
	"privileged": accessLevelPrivileged,
}

type query struct {
	name        string
	accessLevel accessLevel
	content     string
}

type queryPackage struct {
	path    string
	name    string
	queries []query
}

func main() {
	const queryStorePath = "internal/db/queries"
	queries, err := parsePackages(queryStorePath)
	if err != nil {
		log.Fatal(err)
	}

	err = writePackage(queryPackage{
		path:    queryStorePath,
		name:    "queries",
		queries: queries,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func writePackage(pkg queryPackage) error {
	wtr := writer.New()
	writePackageDefinition(wtr, pkg)

	for _, query := range pkg.queries {
		switch query.accessLevel {
		case accessLevelPublic:
			wtr.WriteLine("var %s = NewPublicQuery(%s)", query.name, queryStr(query.content))
		case accessLevelProtected:
			wtr.WriteLine("var %s = NewProtectedQueryWithUserContext(%s)", query.name, queryStr(query.content))
		case accessLevelPrivileged:
			wtr.WriteLine("var %s = NewPrivilegedQuery(%s)", query.name, queryStr(query.content))
		}
	}
	wtr.NewLine()

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		return fmt.Errorf("unable to write query builder file: %v", err)
	}

	resourcePath := fmt.Sprintf("%s/queryStore.go", pkg.path)
	return os.WriteFile(resourcePath, formatted, 0644)
}

func parsePackages(queryStorePath string) ([]query, error) {
	queries := []query{}

	err := filepath.WalkDir(queryStorePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".sql" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		fullQueryName := strings.TrimSuffix(
			strings.TrimPrefix(path, queryStorePath),
			filepath.Ext(path),
		)
		query, err := parseQuery(fullQueryName, data)
		if err != nil {
			return err
		}

		queries = append(queries, query)
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(queries, func(a query, b query) int {
		return strings.Compare(a.name, b.name)
	})

	return queries, nil
}

func parseQuery(fullQueryName string, data []byte) (query, error) {
	parts := strings.Split(strings.ToLower(fullQueryName), ".")
	if len(parts) != 2 {
		return query{}, fmt.Errorf(
			"invalid filename '%s': expect a query name and access level "+
				"separated with a '.', e.g. users_read.protected",
			fullQueryName,
		)
	}

	accessLevelRaw := parts[1]
	queryNameRaw := parts[0] + "_" + accessLevelRaw

	accessLevel, exists := accessLevels[accessLevelRaw]
	if !exists {
		return query{}, fmt.Errorf("invalid access level %s", accessLevelRaw)
	}

	words := strings.FieldsFunc(queryNameRaw, func(r rune) bool {
		return r == '_' || r == '/'
	})
	queryNameBytes := make([]byte, 0, len(queryNameRaw))

	for _, w := range words {
		for i := 0; i < len(w); i++ {
			b := w[i]
			if b < 'a' || b > 'z' {
				return query{}, fmt.Errorf("invalid query name: '%s': only letters and underscores are supported", queryNameRaw)
			}

			if i == 0 {
				b = strings.ToUpper(string(b))[0]
			}
			queryNameBytes = append(queryNameBytes, b)
		}
	}

	return query{
		name:        string(queryNameBytes),
		accessLevel: accessLevel,
		content:     string(data),
	}, nil
}

func writePackageDefinition(wtr *writer.Writer, pkg queryPackage) {
	wtr.Write(`
// CODE AUTO GENERATED FROM SQL FILES IN INTERNAL/DB/QUERIES SEE
// CMD/QUERYBUILDER
	`)

	wtr.WriteLine("package %s", pkg.name)

	wtr.Write(`

import (
	"database/sql"
	"fmt"
)

const (
	setUserParam = "system_userId"
	setUser      = "EXEC sp_set_session_context @key=N'UserId', @value=@" + setUserParam + ";\n"
)

type ProtectedQueryWithUserContext string

func (q ProtectedQueryWithUserContext) Str() string {
	return string(q)
}

type PublicQuery string

func (q PublicQuery) Str() string {
	return string(q)
}

type PrivilegedQuery string

func (q PrivilegedQuery) Str() string {
	return string(q)
}

func NewPublicQuery(q string) PublicQuery {
	return PublicQuery(q)
}

func NewProtectedQueryWithUserContext(q string) ProtectedQueryWithUserContext {
	return ProtectedQueryWithUserContext(setUser + q)
}

func NewPrivilegedQuery(q string) PrivilegedQuery {
	return PrivilegedQuery(q)
}

func ArgsWithUserNamed(userID string, args []sql.NamedArg) []any {
	out := make([]any, len(args)+1)

	out[0] = sql.Named(setUserParam, userID)
	for i, na := range args {
		out[i+1] = na
	}
	return out
}

func ArgsWithUserPositional(userID string, args []any) []any {
	out := make([]any, len(args)+1)

	out[0] = sql.Named(setUserParam, userID)

	for i, arg := range args {
		out[i+1] = sql.Named(
			fmt.Sprintf("p%%d", i+1),
			arg,
		)
	}

	return out
}
	
	`)
}

func queryStr(s string) string {
	escaped := strings.ReplaceAll(s, `"`, `\"`)
	return fmt.Sprintf("`%s`", escaped)
}
