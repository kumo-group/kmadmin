package dashboard

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/plugin/dashboard/initialize"
	dashboardService "github.com/kumo-group/kmadmin/plugin/dashboard/service"
	interfaces "github.com/kumo-group/kmadmin/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	if err := dashboardService.Service.Config.Load(ctx); err != nil {
		panic(fmt.Sprintf("dashboard runtime config load failed: %v", err))
	}
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
	dashboardService.Service.Config.StartReloader(ctx)
}
