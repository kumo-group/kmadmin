package initialize

import (
	"context"
	"fmt"

	"github.com/kumo-group/kmadmin/core/global"
	autoModel "github.com/kumo-group/kmadmin/plugin/auto/model"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.KMA_DB.WithContext(ctx).AutoMigrate(
		new(autoModel.SysAutoCodeHistory),
		new(autoModel.SysAutoCodePackage),
	)
	if err != nil {
		err = errors.Wrap(err, "register auto plugin tables failed")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
}
