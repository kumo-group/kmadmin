package initialize

import (
	"context"

	"github.com/kumo-group/kmadmin/global"
	"github.com/kumo-group/kmadmin/plugin/customform/model"
	"github.com/kumo-group/kmadmin/utils/logger"
)

func Gorm(ctx context.Context) {
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		new(model.Definition),
		new(model.Version),
		new(model.Submission),
	); err != nil {
		logger.WithCtx(ctx).Mod("custom-form").Err(err).Error("注册自定义表单数据表失败")
	}
}
