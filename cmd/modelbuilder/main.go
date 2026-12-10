package main

import (
	"context"
	"log"

	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/builderconfig"
	"github.com/turnerbenjamin/heterogen_portal/cmd/modelbuilder/modelwriter"
	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder"
)

func main() {
	ctx := context.Background()
	defer ctx.Done()

	config, err := builderconfig.GetConfig()
	if err != nil {
		log.Fatal(err)
	}

	doUseCache := true
	schemaData, err := schemabuilder.BuildSchemaModel(
		config.ServerDsn,
		doUseCache,
	)
	if err != nil {
		log.Fatal(err)
	}

	enumWriter := modelwriter.NewEnumWriter(
		config.Paths.Enums,
		schemaData.EnumData,
	)
	enumWriter.Write()

	constantsWriter := modelwriter.NewConstantsWriter(
		config.Paths.Constants,
		schemaData,
	)
	constantsWriter.Write()

	queryModelWriter := modelwriter.NewQueryModelWriter(
		config.Paths.ModelRoot,
		schemaData,
	)
	if err := queryModelWriter.Write(); err != nil {
		log.Fatal(err)
	}

	tableColumnDefinitionWriter := modelwriter.NewTableDefinitionWriter(
		config.BuilderConfig,
		config.Paths.TableColumnDefinitions,
		schemaData,
	)
	if err := tableColumnDefinitionWriter.Write(); err != nil {
		log.Fatal(err)
	}
}
