package initialize

import (
	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/core/logger"
	"github.com/kumo-group/kmadmin/pkg/kma_cache"
	"github.com/kumo-group/kmadmin/pkg/timeutil"
)

// InitGvaCache 初始化通用缓存句柄 global.GVA_CACHE。
// 必须在 Redis 初始化之后调用：有 Redis 用 Redis 后端，否则用内存后端。
func InitGvaCache() {
	if global.GVA_REDIS != nil {
		global.GVA_CACHE = kma_cache.NewRedisCache(global.GVA_REDIS)
		logger.Bg().Mod("system").Info("GVA_CACHE 使用 Redis 后端")
		return
	}
	dr, err := timeutil.ParseDuration(global.GVA_CONFIG.JWT.ExpiresTime)
	if err != nil {
		// JWT 过期配置非法应在启动期暴露
		panic(err)
	}
	global.GVA_CACHE = kma_cache.NewMemoryCache(dr)
	logger.Bg().Mod("system").Field("defaultExpire", dr).Info("GVA_CACHE 使用内存后端")
}
