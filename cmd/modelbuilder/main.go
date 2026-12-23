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

	if err := modelwriter.WriteEntities(
		schemaData,
		config.Paths.ModelRoot,
	); err != nil {
		log.Fatal(err)
	}

	if err := modelwriter.WriteViews(
		schemaData,
		config.Paths.ModelRoot,
	); err != nil {
		log.Fatal(err)
	}

	columnDefinitions, err := modelwriter.WriteColumnDefinitions(
		config.BuilderConfig,
		config.Paths.ModelRoot,
		schemaData,
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := modelwriter.WriteResourceRoutes(
		config.BuilderConfig,
		columnDefinitions,
		config.Paths.ModelRoot,
		schemaData,
	); err != nil {
		log.Fatal(err)
	}
}
