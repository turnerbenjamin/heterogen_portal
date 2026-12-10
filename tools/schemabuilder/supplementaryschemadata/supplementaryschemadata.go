package supplementaryschemadata

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/turnerbenjamin/heterogen_portal/tools/schemabuilder/schemarepo"
)

type ColumnOverride struct {
	DisplayName string `json:"display_name"`
}

type EntityData struct {
	DisplayNameSingular string                    `json:"display_name_singular"`
	DisplayNamePlural   string                    `json:"display_name_plural"`
	PrimaryColumn       string                    `json:"primary_column"`
	IsReadOnly          bool                      `json:"is_read_only"`
	PermissionsRoot     string                    `json:"permission_root_table"`
	PermissionsRootKey  string                    `json:"permissions_root_key"`
	RecordAgencyTable   string                    `json:"record_agency_table"`
	ColumnOverrides     map[string]ColumnOverride `json:"column_overrides"`
}

type IntersectData struct {
	DisplayName string `json:"display_name"`
}

type SupplementarySchemaData struct {
	SchemaNames schemarepo.SchemaNames   `json:"schema_names"`
	Entities    map[string]EntityData    `json:"entities"`
	Intersects  map[string]IntersectData `json:"intersects"`
}

func ParseSupplementaryData(configPath string) (config SupplementarySchemaData, err error) {
	p, err := filepath.Abs(configPath)
	if err != nil {
		return SupplementarySchemaData{}, err
	}

	configData, err := os.ReadFile(p)
	if err != nil {
		return SupplementarySchemaData{}, err
	}

	var out SupplementarySchemaData
	err = json.Unmarshal(configData, &out)
	if err != nil {
		return SupplementarySchemaData{}, err
	}

	return out, nil
}
