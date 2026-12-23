// GENERATED CODE]
// see cmd/modelbuilder/
package resourceroutes

import (
	"github.com/turnerbenjamin/heterogen_portal/internal/model/columndefinitions"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/querystack/querymodel"
)

type GridConfig[T querymodel.TableModel] struct {
	GridView            querymodel.TypedResource[T]
	DisplayName         string
	PluralDisplayName   string
	MainGridColumns     []columndefinitions.TableColumn[T]
	MainGridColumnsMap  map[string]columndefinitions.TableColumn[T]
	EnumTypes           []columndefinitions.AppColTypeEnum
	ResourcePermissions []entities.ResourcePermission
	DefaultSelect       []columndefinitions.TableColumn[T]
}
