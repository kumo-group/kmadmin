package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/global"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/plugin/flow/model"
	flowReq "github.com/kumo-group/kmadmin/plugin/flow/model/request"
	flowResp "github.com/kumo-group/kmadmin/plugin/flow/model/response"
	"go.uber.org/zap"
)

type FlowApi struct {
}

// CreateFlow 创建流程定义
// @Tags Flow
// @Summary 创建流程定义
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body flowReq.FlowCreate true "流程定义"
// @Success 200 {object} response.Response{data=model.Flow,msg=string} "创建成功"
// @Router /flow/createFlow [post]
func (flowApi *FlowApi) CreateFlow(c *gin.Context) {
	var req flowReq.FlowCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	flow, err := req.Model()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := flowService.CreateFlow(c.Request.Context(), &flow); err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败", c)
	} else {
		response.OkWithDetailed(flow, "创建成功", c)
	}
}

// DeleteFlow 删除流程定义
// @Tags Flow
// @Summary 删除流程定义
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param ID query string true "流程定义 ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /flow/deleteFlow [delete]
func (flowApi *FlowApi) DeleteFlow(c *gin.Context) {
	ID := c.Query("ID")
	if err := flowService.DeleteFlow(c.Request.Context(), ID); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败", c)
	} else {
		response.OkWithMessage("删除成功", c)
	}
}

// DeleteFlowByIds 批量删除流程定义
// @Tags Flow
// @Summary 批量删除流程定义
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param IDs[] query []string true "流程定义 ID" collectionFormat(multi)
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /flow/deleteFlowByIds [delete]
func (flowApi *FlowApi) DeleteFlowByIds(c *gin.Context) {
	IDs := c.QueryArray("IDs[]")
	if err := flowService.DeleteFlowByIds(c.Request.Context(), IDs); err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败", c)
	} else {
		response.OkWithMessage("批量删除成功", c)
	}
}

// UpdateFlow 更新流程定义
// @Tags Flow
// @Summary 更新流程定义
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.Flow true "流程定义"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /flow/updateFlow [put]
func (flowApi *FlowApi) UpdateFlow(c *gin.Context) {
	var flow model.Flow
	err := c.ShouldBindJSON(&flow)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := flowService.UpdateFlow(c.Request.Context(), flow); err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败", c)
	} else {
		response.OkWithMessage("更新成功", c)
	}
}

// SaveGraph 保存流程图草稿
// @Tags Flow
// @Summary 保存流程图草稿
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body model.Graph true "流程图草稿"
// @Success 200 {object} response.Response{msg=string} "保存成功"
// @Router /flow/saveGraph [post]
func (flowApi *FlowApi) SaveGraph(c *gin.Context) {
	var graph model.Graph
	e := c.ShouldBindJSON(&graph)
	if e != nil {
		response.FailWithMessage(e.Error(), c)
		return
	}
	if err := flowService.SaveGraph(c.Request.Context(), graph); err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("保存流程图失败: "+err.Error(), c)
	} else {
		response.Ok(c)
	}
}

// FindFlow 获取流程定义详情
// @Tags Flow
// @Summary 获取流程定义详情
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param ID query string false "流程定义 ID"
// @Param uuid query string false "流程 UUID"
// @Success 200 {object} response.Response{data=flowResp.FlowDefinitionDetail,msg=string} "查询成功"
// @Router /flow/findFlow [get]
func (flowApi *FlowApi) FindFlow(c *gin.Context) {
	ID := c.Query("ID")
	uuid := c.Query("uuid")
	if detail, err := flowService.GetFlowDefinitionDetail(c.Request.Context(), ID, uuid); err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败", c)
	} else {
		response.OkWithData(detail, c)
	}
}

// FindGraph 获取流程图草稿
// @Tags Flow
// @Summary 获取流程图草稿
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param uuid query string true "流程 UUID"
// @Success 200 {object} response.Response{data=object{reflow=model.Graph},msg=string} "查询成功"
// @Router /flow/findGraph [get]
func (flowApi *FlowApi) FindGraph(c *gin.Context) {
	uuid := c.Query("uuid")
	if reflow, err := flowService.FindGraph(c.Request.Context(), uuid); err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败", c)
	} else {
		response.OkWithData(gin.H{"reflow": reflow}, c)
	}
}

// GetFlowList 分页获取流程定义列表
// @Tags Flow
// @Summary 分页获取流程定义列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query flowReq.FlowSearch true "流程定义查询条件"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]flowResp.FlowDefinitionListItem},msg=string} "获取成功"
// @Router /flow/getFlowList [get]
func (flowApi *FlowApi) GetFlowList(c *gin.Context) {
	var pageInfo flowReq.FlowSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if list, total, err := flowService.GetFlowInfoList(c.Request.Context(), pageInfo); err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "获取成功", c)
	}
}

var _ = flowResp.FlowDefinitionListItem{}
