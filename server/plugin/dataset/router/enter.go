package router

import "github.com/kumo-group/kmadmin/plugin/dataset/api"

var (
	Router     = new(router)
	datasetAPI = api.Api.Dataset
)

type router struct {
	Dataset datasetRouter
}
