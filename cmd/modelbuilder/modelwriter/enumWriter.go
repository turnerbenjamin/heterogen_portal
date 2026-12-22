package modelwriter

import (
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"

	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
	"github.com/turnerbenjamin/heterogen_portal/tools/writer"
)

type enumWriter struct {
	path     string
	wtr      writer.Writer
	enumData schemabuilder.EnumData
}

func NewEnumWriter(
	path string,
	enumData schemabuilder.EnumData,
) *enumWriter {
	return &enumWriter{
		path:     path,
		wtr:      writer.Writer{},
		enumData: enumData,
	}
}

func (w *enumWriter) Write() {
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		log.Fatal(err)
	}

	w.writePackageDefinition()

	for i, enum := range w.enumData.Ordered {
		if i > 0 {
			w.wtr.NewLine()
		}
		w.writeEnum(enum)
	}

	raw := w.wtr.String()
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		log.Fatal(fmt.Errorf("unable to write enums: %v", err))

	}

	err = os.WriteFile(w.path, formatted, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func (w *enumWriter) writePackageDefinition() {
	w.wtr.Write(`//GENERATED CODE
// see cmd/modelbuilder/
package enums

type EnumOption struct {
	DisplayName string
	Value       uint8
}

type Enum interface {
	String() (string, bool)
	Options() []EnumOption
}

`)
}

func (w *enumWriter) writeEnum(enum *schemabuilder.Enum) {
	// Type
	w.wtr.WriteLine("type %s uint8", enum.TypeName)
	w.wtr.NewLine()

	// Constants
	w.wtr.WriteLine("const (")
	for _, val := range enum.Options {
		w.wtr.WriteLine("%s %s = %d", val.ConstantName, enum.TypeName, val.Value)
	}
	w.wtr.WriteLine(")")
	w.wtr.NewLine()

	// String Getter
	w.wtr.WriteLine("func (e %s) String() (string, bool) {", enum.TypeName)
	w.wtr.WriteLine("switch e {")
	for _, val := range enum.Options {
		w.wtr.WriteLine("case %d:", val.Value)
		w.wtr.WriteLine("return \"%s\", true", val.Label)
	}
	w.wtr.WriteLine("default:")
	w.wtr.WriteLine("return \"\", false")
	w.wtr.WriteLine("}")
	w.wtr.WriteLine("}")
	w.wtr.NewLine()

	// Options
	w.wtr.WriteLine("var %s = []EnumOption {", enum.OptionSetName)
	for _, val := range enum.Options {
		w.wtr.WriteLine("{")
		w.wtr.WriteLine("DisplayName: %s,", writer.StrLit(val.Label))
		w.wtr.WriteLine("Value: %d,", val.Value)
		w.wtr.WriteLine("},")
	}
	w.wtr.WriteLine("}")
	w.wtr.NewLine()

	// Options Getter
	w.wtr.WriteLine("func (e %s) Options() []EnumOption{", enum.TypeName)
	w.wtr.WriteLine("  return %s", enum.OptionSetName)
	w.wtr.WriteLine("}")
}
