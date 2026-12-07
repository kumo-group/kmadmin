package customform

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/plugin/customform/initialize"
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
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Dictionary(ctx)
	initialize.Gorm(ctx)
	initialize.Router(engine)
}
