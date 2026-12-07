package request

import (
	"github.com/kumo-group/kmadmin/model/common/request"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	request.PageInfo
	Status *bool `json:"status" form:"status"`
}
