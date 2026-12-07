package api

import "github.com/kumo-group/kmadmin/plugin/report/service"

type apiGroup struct{ Report reportAPI }

var API = new(apiGroup)

var (
	reportService = service.Service.Report
	configService = service.Service.Config
)
