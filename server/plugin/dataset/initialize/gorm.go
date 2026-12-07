package initialize

import (
	"context"

	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/core/logger"
	"github.com/kumo-group/kmadmin/plugin/dataset/model"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		logger.WithCtx(ctx).Mod("dataset").Error("Dataset 表迁移失败: 数据库尚未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		logger.WithCtx(ctx).Mod("dataset").Err(err).Error("Dataset 表迁移失败")
	}
}
