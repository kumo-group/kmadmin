package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/plugin/notify/model"
	notifyReq "github.com/kumo-group/kmadmin/plugin/notify/model/request"
	notifyRes "github.com/kumo-group/kmadmin/plugin/notify/model/response"
)

type deliveryAPI struct{}

// List 投递审计
// @Tags Notify
// @Summary 分页获取投递记录
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query notifyReq.DeliverySearch true "投递查询条件"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]notifyRes.DeliveryItem},msg=string} "获取成功"
// @Router /notify/deliveries [get]
func (a *deliveryAPI) List(c *gin.Context) {
	var search notifyReq.DeliverySearch
	if err := c.ShouldBindQuery(&search); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceDelivery.List(c.Request.Context(), search)
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: search.Page, PageSize: search.PageSize,
	}, "获取成功", c)
}

// Resend 手工重发
// @Tags Notify
// @Summary 重发失败的投递记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.DeliveryResend true "投递记录ID列表"
// @Success 200 {object} response.Response{data=object{affected=integer},msg=string} "已重新入队"
// @Router /notify/delivery/resend [post]
func (a *deliveryAPI) Resend(c *gin.Context) {
	var input notifyReq.DeliveryResend
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	affected, err := serviceDelivery.Resend(c.Request.Context(), input.IDs)
	respond(c, gin.H{"affected": affected}, "已重新入队", err)
}

type configAPI struct{}

// Get 读取运行配置
// @Tags Notify
// @Summary 获取通知中心运行配置
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=model.NotifyConfig,msg=string} "获取成功"
// @Router /notify/config [get]
func (a *configAPI) Get(c *gin.Context) {
	record, err := serviceConfig.GetConfig(c.Request.Context())
	respond(c, record, "获取成功", err)
}

// Update 更新运行配置
// @Tags Notify
// @Summary 更新通知中心运行配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.ConfigInput true "运行配置"
// @Success 200 {object} response.Response{data=model.NotifyConfig,msg=string} "保存成功"
// @Router /notify/config [put]
func (a *configAPI) Update(c *gin.Context) {
	var input notifyReq.ConfigInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	record, err := serviceConfig.UpdateConfig(c.Request.Context(), input)
	respond(c, record, "保存成功", err)
}

var (
	_ model.NotifyConfig
	_ notifyRes.DeliveryItem
)
