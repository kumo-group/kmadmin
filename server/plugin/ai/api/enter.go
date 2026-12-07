package api

import aiService "github.com/kumo-group/kmadmin/plugin/ai/service"

type ApiGroup struct {
	CliApi
	McpApi
}

var ApiGroupApp = new(ApiGroup)

var cliService = aiService.ServiceGroupApp.CliService
var mcpService = aiService.ServiceGroupApp.McpService
