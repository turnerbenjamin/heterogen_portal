package builderconfig

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path"
	"path/filepath"
)

type MiscRouteDefinition struct {
	Id                    string `json:"id"`
	RequireAuthentication bool   `json:"required-authentication"`
	RequiredPermissions   string `json:"required-permissions"`
}

type MainGridDefinition struct {
	TableName              string   `json:"table-name"`
	CustomPermissionConfig string   `json:"custom-permission-config"`
	ExcludeColumns         []string `json:"exclude-columns"`
	DefaultSelect          []string `json:"default-select"`
}

type MainGridConfig struct {
	SystemAdminGrids []MainGridDefinition `json:"system-admin"`
	AppAdminGrids    []MainGridDefinition `json:"app-admin"`
	AgentGrids       []MainGridDefinition `json:"agent"`
}

type MainFormCustomPermissionConfig struct {
	Create        string `json:"create"`
	Edit          string `json:"edit"`
	ReadProtected string `json:"read-protected"`
}

type MainFormDefinition struct {
	TableName              string                          `json:"table-name"`
	CustomPermissionConfig *MainFormCustomPermissionConfig `json:"custom-permission-config"`
}

type AppRoutesConfig struct {
	MiscRouteConfig []MiscRouteDefinition `json:"misc-route-config"`
	MainGridConfig  *MainGridConfig       `json:"main-grid-config"`
	MainFormConfig  []MainFormDefinition  `json:"main-form-config"`
}

type SchemaNames struct {
	Model  string `json:"model"`
	Enum   string `json:"enum"`
	System string `json:"system"`
	Api    string `json:"api"`
}

type BuilderConfig struct {
	SchemaNames    SchemaNames      `json:"schema-names"`
	AppRouteConfig *AppRoutesConfig `json:"route-config"`
}

type Paths struct {
	ModelRoot              string
	Enums                  string
	Constants              string
	TableColumnDefinitions string
}

type Config struct {
	ServerDsn     string
	ModelDir      string
	DoUseCache    bool
	BuilderConfig BuilderConfig
	Paths         Paths
}

func GetConfig() (Config, error) {
	serverDsn := flag.String("dsn", "", "server dsn")
	modelDir := flag.String("model-dir", "", "directory to write model to")
	builderConfigPath := flag.String("builder-config", "", "path to builder config")
	useCache := flag.Bool("use-cache", false, "use cached model data")

	flag.Parse()

	if *serverDsn == "" {
		return Config{}, errors.New("invalid command: -dsn flag must be set")
	}

	if *modelDir == "" {
		return Config{}, errors.New("invalid command: -model-dir flag must be set")
	}

	if *builderConfigPath == "" {
		return Config{}, errors.New("invalid command: -builder-config flag must be set")
	}

	paths, err := getPaths(*modelDir)
	if err != nil {
		return Config{}, err
	}

	builderConfig, err := parseBuilderConfig(*builderConfigPath)
	if err != nil {
		return Config{}, err
	}

	return Config{
		ServerDsn:     *serverDsn,
		ModelDir:      *modelDir,
		BuilderConfig: builderConfig,
		DoUseCache:    *useCache,
		Paths:         paths,
	}, nil
}

func parseBuilderConfig(builderConfig string) (config BuilderConfig, err error) {
	p, err := filepath.Abs(builderConfig)
	if err != nil {
		return BuilderConfig{}, err
	}

	configData, err := os.ReadFile(p)
	if err != nil {
		return BuilderConfig{}, err
	}

	var out BuilderConfig
	err = json.Unmarshal(configData, &out)
	if err != nil {
		return BuilderConfig{}, err
	}

	if out.SchemaNames.Model == "" {
		return out, errors.New("invalid config: model-schema-name is required")
	}

	if out.SchemaNames.Enum == "" {
		return out, errors.New("invalid config: enum-schema-name is required")
	}

	return out, nil
}

func getPaths(modelDir string) (Paths, error) {
	d, err := filepath.Abs(modelDir)
	if err != nil {
		return Paths{}, err
	}

	return Paths{
		ModelRoot:              d,
		Enums:                  path.Join(d, "/enums/enums.go"),
		Constants:              path.Join(d, "constants.go"),
		TableColumnDefinitions: path.Join(d, "tableDefinitions.go"),
	}, nil
}
