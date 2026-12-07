package router

import "github.com/kumo-group/kmadmin/plugin/report/api"

type routerGroup struct{ Report reportRouter }

var Router = new(routerGroup)

var reportAPI = api.API.Report
