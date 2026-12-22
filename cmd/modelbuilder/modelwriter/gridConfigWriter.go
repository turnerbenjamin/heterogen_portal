package modelwriter

import (
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type gridConfigWriter struct {
	config            builderconfig.TableDefinition
	table             *schemabuilder.Table
	columnDefinitions []*columnDefinition
	wtr               *writer.Writer
}

func WriteGridConfigs(
	config builderconfig.BuilderConfig,
	columnDefinitions map[string][]*columnDefinition,
	path string,
	metadata *schemabuilder.Schema,
) error {
	gridConfigDir := fmt.Sprintf("%s/gridconfig/", path)
	if err := os.MkdirAll(filepath.Dir(gridConfigDir), 0o755); err != nil {
		return err
	}

	for _, c := range config.TableDefinitions {
		tableColumns, tableColumnsExist := columnDefinitions[c.TableName]
		if !tableColumnsExist {
			return fmt.Errorf(
				"unable to write grid config: no table columns found for '%s'",
				c.TableName,
			)
		}

		table, tableExists := metadata.TableData.Map[c.TableName]
		if !tableExists {
			return fmt.Errorf(
				"unable to write grid config: no table data found for '%s'",
				c.TableName,
			)
		}

		if err := writeGridConfig(
			gridConfigDir,
			c,
			table,
			tableColumns,
		); err != nil {
			return err
		}
	}

	if len(config.TableDefinitions) > 0 {
		if err := writeGridConfigCommon(gridConfigDir); err != nil {
			return err
		}
	}

	return nil
}

func writeGridConfig(
	gridConfigDir string,
	config builderconfig.TableDefinition,
	table *schemabuilder.Table,
	columnDefinitions []*columnDefinition,
) error {

	w := &gridConfigWriter{
		config:            config,
		table:             table,
		columnDefinitions: columnDefinitions,
		wtr:               writer.New(),
	}

	w.writePackageDefinition()
	if err := w.write(); err != nil {
		return err
	}

	raw := w.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(err)
	}

	fileName := strings.ToLower(string(config.Identifier[0])) + config.Identifier[1:]
	filePath := fmt.Sprintf(
		"%s/%s.go",
		gridConfigDir,
		fileName,
	)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func (w *gridConfigWriter) writePackageDefinition() {

	deps := []string{
		"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions",
		"github.com/turnerbenjamin/heterogen_portal/internal/model/entities",
	}

	doUseEnums := false
	for _, cd := range w.columnDefinitions {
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
package gridconfig

import (
`)

	for _, dep := range deps {
		w.wtr.WriteLine("%s", writer.StrLit(dep))
	}

	w.wtr.WriteLine(")")
	w.wtr.NewLine()
}

func writeGridConfigCommon(gridConfigDir string) error {
	wtr := writer.New()
	wtr.Write(`
// GENERATED CODE
// see cmd/modelbuilder/
package gridconfig

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type GridConfig[T querymodel.TableModel] struct {
	DisplayName        string
	PluralDisplayName  string
	MainGridColumns    []columndefinitions.TableColumn[T]
	MainGridColumnsMap map[string]columndefinitions.TableColumn[T]
	EnumTypes          []columndefinitions.AppColTypeEnum
}
`)

	raw := wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(err)
	}

	filePath := fmt.Sprintf("%s/gridConfigsCommon.go", gridConfigDir)

	err = os.WriteFile(filePath, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func (w *gridConfigWriter) write() error {
	excludeFromGrid := map[string]struct{}{}
	for _, col := range w.config.ExcludeFromGrid {
		excludeFromGrid[col] = struct{}{}
	}

	w.wtr.WriteLine(
		"var %s = GridConfig[*entities.%s] {",
		w.config.Identifier,
		w.table.Identifiers.ModelStruct,
	)
	w.wtr.WriteLine("DisplayName: %s,", writer.StrLit(w.table.DisplayName))
	w.wtr.WriteLine("PluralDisplayName: %s,", writer.StrLit(w.table.PluralDisplayName))

	w.wtr.WriteLine(
		"MainGridColumnsMap: map[string]columndefinitions.TableColumn[*entities.%s]{",
		w.table.Identifiers.ModelStruct,
	)
	for _, col := range w.columnDefinitions {
		if _, exists := excludeFromGrid[col.ValuePath]; exists {
			continue
		}
		w.wtr.WriteLine("%s: columndefinitions.%s,", writer.StrLit(col.ValuePath), col.Identifier)
	}
	w.wtr.WriteLine("},")

	w.wtr.WriteLine(
		"MainGridColumns: []columndefinitions.TableColumn[*entities.%s]{",
		w.table.Identifiers.ModelStruct,
	)
	for _, col := range w.columnDefinitions {
		if _, exists := excludeFromGrid[col.ValuePath]; exists {
			continue
		}
		w.wtr.WriteLine("columndefinitions.%s,", col.Identifier)
	}
	w.wtr.WriteLine("},")

	w.wtr.WriteLine("EnumTypes: []columndefinitions.AppColTypeEnum{")
	for _, e := range w.table.Enums {
		w.wtr.WriteLine("{")
		w.wtr.WriteLine("TypeName: %s,", writer.StrLit(e.TypeName))
		w.wtr.WriteLine("Options: enums.%s,", e.OptionSetName)
		w.wtr.Write("},")
	}
	w.wtr.WriteLine("},")
	w.wtr.WriteLine("}")
	w.wtr.NewLine()

	return nil
}
