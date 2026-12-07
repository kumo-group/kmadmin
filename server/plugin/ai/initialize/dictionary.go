package initialize

import (
	"context"

	model "github.com/kumo-group/kmadmin/model/system"
	"github.com/kumo-group/kmadmin/plugin/plugin-tool/utils"
)

func Dictionary(ctx context.Context) {
	entities := []model.SysDictionary{}
	utils.RegisterDictionaries(entities...)
}
