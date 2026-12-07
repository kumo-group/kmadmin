package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/plugin/flow/model"
	flowReq "github.com/kumo-group/kmadmin/plugin/flow/model/request"
	flowResp "github.com/kumo-group/kmadmin/plugin/flow/model/response"
)

type WorkApi struct{}

// Start
// @Tags FlowWork
// @Summary 发起流程实例
// @Security ApiKeyAuth
// @Param data body flowReq.StartWork true "发起请求"
// @Success 200 {object} response.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/start [post]
func (a *WorkApi) Start(c *gin.Context) {
	var req flowReq.StartWork
	if !bindJSON(c, &req) {
		return
	}
	var result model.TransitionExample
	result, err := workService.Start(c.Request.Context(), req)
	respondResult(c, result, err, "发起成功")
}

// GetStartableList
// @Tags FlowWork
// @Summary 获取可发起流程目录
// @Security ApiKeyAuth
// @Success 200 {object} response.Response{data=[]flowResp.StartableFlow,msg=string}
// @Router /flow/work/getStartableList [get]
func (a *WorkApi) GetStartableList(c *gin.Context) {
	var result []flowResp.StartableFlow
	result, err := workService.GetStartableList(c.Request.Context())
	respondResult(c, result, err, "获取成功")
}

// GetFlowOptions
// @Tags FlowWork
// @Summary 获取实例筛选流程选项
// @Security ApiKeyAuth
// @Param view query string true "related 或 management"
// @Success 200 {object} response.Response{data=[]flowResp.FlowOption,msg=string}
// @Router /flow/work/getFlowOptions [get]
func (a *WorkApi) GetFlowOptions(c *gin.Context) {
	var result []flowResp.FlowOption
	result, err := workService.GetFlowOptions(c.Request.Context(), c.Query("view"))
	respondResult(c, result, err, "获取成功")
}

// GetList
// @Tags FlowWork
// @Summary 获取流程实例列表
// @Security ApiKeyAuth
// @Param data query flowReq.WorkSearch true "查询条件"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]flowResp.WorkListItem},msg=string}
// @Router /flow/work/getList [get]
func (a *WorkApi) GetList(c *gin.Context) {
	var info flowReq.WorkSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := workService.GetList(c.Request.Context(), info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, Page: info.Page, PageSize: info.PageSize}, "获取成功", c)
}

// GetDetail
// @Tags FlowWork
// @Summary 获取流程实例详情
// @Security ApiKeyAuth
// @Param data query flowReq.WorkUUID true "实例UUID"
// @Success 200 {object} response.Response{data=flowResp.WorkDetail,msg=string}
// @Router /flow/work/getDetail [get]
func (a *WorkApi) GetDetail(c *gin.Context) {
	workUUID, ok := bindRequiredQueryUUID(c, "workUUID")
	if !ok {
		return
	}
	result, err := workService.GetDetail(c.Request.Context(), workUUID)
	respondResult(c, result, err, "获取成功")
}

// GetTimeline
// @Tags FlowWork
// @Summary 获取流程实例时间轴
// @Security ApiKeyAuth
// @Param data query flowReq.WorkUUID true "实例UUID"
// @Success 200 {object} response.Response{data=[]flowResp.TimelineItem,msg=string}
// @Router /flow/work/getTimeline [get]
func (a *WorkApi) GetTimeline(c *gin.Context) {
	workUUID, ok := bindRequiredQueryUUID(c, "workUUID")
	if !ok {
		return
	}
	result, err := workService.GetTimeline(c.Request.Context(), workUUID)
	respondResult(c, result, err, "获取成功")
}

// Withdraw
// @Tags FlowWork
// @Summary 发起人撤回实例
// @Security ApiKeyAuth
// @Param data body flowReq.WorkAction true "撤回请求"
// @Success 200 {object} response.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/withdraw [post]
func (a *WorkApi) Withdraw(c *gin.Context) {
	var req flowReq.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Withdraw(c.Request.Context(), req)
	respondResult(c, result, err, "撤回成功")
}

// Cancel
// @Tags FlowWork
// @Summary 管理员终止实例
// @Security ApiKeyAuth
// @Param data body flowReq.WorkAction true "终止请求"
// @Success 200 {object} response.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/cancel [post]
func (a *WorkApi) Cancel(c *gin.Context) {
	var req flowReq.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Cancel(c.Request.Context(), req)
	respondResult(c, result, err, "终止成功")
}

// Urge
// @Tags FlowWork
// @Summary 催办实例
// @Security ApiKeyAuth
// @Param data body flowReq.WorkAction true "催办请求"
// @Success 200 {object} response.Response{data=flowResp.UrgeResult,msg=string}
// @Router /flow/work/urge [post]
func (a *WorkApi) Urge(c *gin.Context) {
	var req flowReq.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Urge(c.Request.Context(), req)
	respondResult(c, result, err, "催办成功")
}
