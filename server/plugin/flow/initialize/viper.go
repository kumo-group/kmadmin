package initialize

import (
	"fmt"

	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/plugin/flow/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Viper() {
	if global.GVA_VP == nil {
		return
	}
	if err := global.GVA_VP.UnmarshalKey("flow", &plugin.Config); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "初始化 flow 配置失败")))
	}
}
