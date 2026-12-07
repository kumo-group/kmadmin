package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/plugin/flow/model"
	flowReq "github.com/kumo-group/kmadmin/plugin/flow/model/request"
	flowResp "github.com/kumo-group/kmadmin/plugin/flow/model/response"
)

type CheckupApi struct{}

// GetGraphIssues
// @Tags FlowCheckup
// @Summary 获取流程定义体检问题
// @Security ApiKeyAuth
// @Param data query flowReq.CheckupSearch true "体检筛选"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]flowResp.CheckupIssue},msg=string}
// @Router /flow/checkup/getGraphIssues [get]
func (a *CheckupApi) GetGraphIssues(c *gin.Context) {
	var info flowReq.CheckupSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := checkupService.GetGraphIssues(c.Request.Context(), info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: info.Page, PageSize: info.PageSize,
	}, "获取成功", c)
}

// GetRuntimeIssues
// @Tags FlowCheckup
// @Summary 获取流程运行体检问题
// @Security ApiKeyAuth
// @Param data query flowReq.CheckupSearch true "体检筛选"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]flowResp.CheckupIssue},msg=string}
// @Router /flow/checkup/getRuntimeIssues [get]
func (a *CheckupApi) GetRuntimeIssues(c *gin.Context) {
	var info flowReq.CheckupSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := checkupService.GetRuntimeIssues(c.Request.Context(), info, time.Now().UTC())
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: info.Page, PageSize: info.PageSize,
	}, "获取成功", c)
}

// RetryNotification
// @Tags FlowCheckup
// @Summary 重新补偿最终失败的流程通知
// @Security ApiKeyAuth
// @Param data body flowReq.RetryNotification true "重试请求"
// @Success 200 {object} response.Response{data=flowResp.NotificationRetryResult,msg=string}
// @Router /flow/checkup/retryNotification [post]
func (a *CheckupApi) RetryNotification(c *gin.Context) {
	var req flowReq.RetryNotification
	if !bindJSON(c, &req) {
		return
	}
	result, err := checkupService.RetryNotification(c.Request.Context(), req)
	respondResult(c, result, err, "已重置为待补偿")
}

var (
	_ = model.FlowTask{}
	_ = flowResp.CheckupIssue{}
	_ = flowResp.NotificationRetryResult{}
)
