package response

import "github.com/kumo-group/kmadmin/plugin/flow/model"

type FlowDefinitionPermissions struct {
	CanStart  bool `json:"canStart"`
	CanView   bool `json:"canView"`
	CanEdit   bool `json:"canEdit"`
	CanManage bool `json:"canManage"`
}

type FlowDefinitionDetail struct {
	Reflow      model.Flow                `json:"reflow"`
	Permissions FlowDefinitionPermissions `json:"permissions"`
}

type FlowDefinitionListItem struct {
	model.Flow
	ActiveWorkCount     int64                     `json:"activeWorkCount"`
	CheckupErrorCount   int64                     `json:"checkupErrorCount"`
	CheckupWarningCount int64                     `json:"checkupWarningCount"`
	Permissions         FlowDefinitionPermissions `json:"permissions"`
}
