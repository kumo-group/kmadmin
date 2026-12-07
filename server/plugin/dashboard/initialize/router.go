package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/middleware"
	"github.com/kumo-group/kmadmin/plugin/dashboard/router"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.MustChangePwdGuard()).Use(middleware.CasbinHandler()).Use(middleware.DataScope())
	router.Router.Dashboard.Init(public, private)
}
