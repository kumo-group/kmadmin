package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/kmadmin/model/common/response"
	"github.com/kumo-group/kmadmin/model/system/request"
	"github.com/kumo-group/kmadmin/pkg/sse"
	notifyReq "github.com/kumo-group/kmadmin/plugin/notify/model/request"
	notifyRes "github.com/kumo-group/kmadmin/plugin/notify/model/response"
	"github.com/kumo-group/kmadmin/plugin/notify/service"
)

type inboxAPI struct{}

// GetMyList 我的站内信
// @Tags Notify
// @Summary 分页获取我的站内信
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query notifyReq.InboxSearch true "站内信查询条件"
// @Success 200 {object} response.Response{data=response.PageResult{list=[]notifyRes.InboxItem},msg=string} "获取成功"
// @Router /notify/inbox/getMyList [get]
func (a *inboxAPI) GetMyList(c *gin.Context) {
	var search notifyReq.InboxSearch
	if err := c.ShouldBindQuery(&search); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceInbox.List(c.Request.Context(), request.GetUserID(c), search)
	if err != nil {
		fail(c, err)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: list, Total: total, Page: search.Page, PageSize: search.PageSize,
	}, "获取成功", c)
}

// GetMyUnreadCount 未读数
// @Tags Notify
// @Summary 获取我的未读消息数量
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=notifyRes.UnreadCount,msg=string} "获取成功"
// @Router /notify/inbox/getMyUnreadCount [get]
func (a *inboxAPI) GetMyUnreadCount(c *gin.Context) {
	count, err := serviceInbox.UnreadCount(c.Request.Context(), request.GetUserID(c))
	respond(c, count, "获取成功", err)
}

// MarkRead 标记已读
// @Tags Notify
// @Summary 标记站内信已读
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.InboxIDs true "站内信ID列表"
// @Success 200 {object} response.Response{data=object{affected=integer},msg=string} "标记成功"
// @Router /notify/inbox/markRead [post]
func (a *inboxAPI) MarkRead(c *gin.Context) {
	var input notifyReq.InboxIDs
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	affected, err := serviceInbox.MarkRead(c.Request.Context(), request.GetUserID(c), input.IDs)
	respond(c, gin.H{"affected": affected}, "标记成功", err)
}

// MarkAllRead 全部已读
// @Tags Notify
// @Summary 全部标记已读
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.InboxMarkAll true "分类,留空表示全部"
// @Success 200 {object} response.Response{data=object{affected=integer},msg=string} "标记成功"
// @Router /notify/inbox/markAllRead [post]
func (a *inboxAPI) MarkAllRead(c *gin.Context) {
	var input notifyReq.InboxMarkAll
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	affected, err := serviceInbox.MarkAllRead(c.Request.Context(), request.GetUserID(c), input.Category)
	respond(c, gin.H{"affected": affected}, "标记成功", err)
}

// Remove 移除站内信
// @Tags Notify
// @Summary 移除我的站内信
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.InboxIDs true "站内信ID列表"
// @Success 200 {object} response.Response{data=object{affected=integer},msg=string} "移除成功"
// @Router /notify/inbox/remove [delete]
func (a *inboxAPI) Remove(c *gin.Context) {
	var input notifyReq.InboxIDs
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	affected, err := serviceInbox.Remove(c.Request.Context(), request.GetUserID(c), input.IDs)
	respond(c, gin.H{"affected": affected}, "移除成功", err)
}

// Recall 撤回消息
// @Tags Notify
// @Summary 撤回消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body notifyReq.MessageRecall true "撤回请求"
// @Success 200 {object} response.Response{data=notifyRes.RecallResult,msg=string} "撤回完成"
// @Router /notify/message/recall [post]
func (a *inboxAPI) Recall(c *gin.Context) {
	var input notifyReq.MessageRecall
	if err := c.ShouldBindJSON(&input); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := service.Recall(c.Request.Context(), input.MessageID, request.GetUserID(c), isAdmin(c), input.Reason)
	respond(c, result, "撤回完成", err)
}

// Stream 订阅站内信实时推送
//
// 该路由绝不能套 TimeoutMiddleware：其 goroutine + AbortWithStatusJSON 模型
// 与流式响应冲突，详见 utils/sse/hub.go Stream 的注释。
// @Tags Notify
// @Summary 订阅站内信实时推送(SSE)
// @Security ApiKeyAuth
// @Produce text/event-stream
// @Success 200 {string} string "SSE 流"
// @Router /notify/stream [get]
func (a *inboxAPI) Stream(c *gin.Context) {
	userID := request.GetUserID(c)
	if userID == 0 {
		response.FailWithMessage("未获取到用户身份", c)
		return
	}
	sse.Default().Stream(c, userID, 0)
}

var (
	_ notifyRes.InboxItem
	_ notifyRes.UnreadCount
	_ notifyRes.RecallResult
)
