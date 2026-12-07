package response

import (
	dashboardReq "github.com/kumo-group/kmadmin/plugin/dashboard/model/request"
	datasetRes "github.com/kumo-group/kmadmin/plugin/dataset/model/response"
)

type PanelResult struct {
	PanelID   uint                     `json:"panelID"`
	ChartType string                   `json:"chartType"`
	Chart     dashboardReq.ChartConfig `json:"chart"`
	Result    datasetRes.DatasetResult `json:"result"`
	Error     string                   `json:"error,omitempty"`
}

type DashboardResult struct {
	DashboardID uint          `json:"dashboardID"`
	Results     []PanelResult `json:"results"`
}
