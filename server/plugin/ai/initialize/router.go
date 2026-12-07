package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/middleware"
	"github.com/kumo-group/kmadmin/plugin/ai/router"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.MustChangePwdGuard()).Use(middleware.CasbinHandler()).Use(middleware.DataScope())

	router.RouterGroupApp.InitCliRouter(private, public)
	router.RouterGroupApp.InitSkillsRouter(private, public)
	router.RouterGroupApp.InitMcpRouter(private)
	router.RouterGroupApp.InitMcpApiRouter(private, public)
}
