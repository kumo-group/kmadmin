package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/global/logger"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/model/system/request"
	"github.com/kumo-group/kmadmin/plugin/notify/service"
)

var (
	Api = new(apiGroup)

	serviceInbox      = service.Service.Inbox
	serviceTemplate   = service.Service.Template
	serviceChannel    = service.Service.Channel
	servicePreference = service.Service.Preference
	serviceDelivery   = service.Service.Delivery
	serviceConfig     = service.Service.Config
)

type apiGroup struct {
	Inbox      inboxAPI
	Template   templateAPI
	Channel    channelAPI
	Preference preferenceAPI
	Delivery   deliveryAPI
	Config     configAPI
}

// superAdminAuthorityID gin-vue-admin 约定的超级管理员角色
const superAdminAuthorityID uint = 888

func isAdmin(c *gin.Context) bool {
	return request.GetUserAuthorityId(c) == superAdminAuthorityID
}

func respond(c *gin.Context, data any, message string, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithDetailed(data, message, c)
}

func fail(c *gin.Context, err error) {
	logger.WithCtx(c.Request.Context()).Mod("notify").Err(err).Error("通知中心请求失败")
	response.FailWithMessage(err.Error(), c)
}
