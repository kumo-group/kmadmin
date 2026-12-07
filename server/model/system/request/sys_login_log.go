package request

import (
	"github.com/kumo-group/kmadmin/model/common/request"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysLoginLogSearch struct {
	system.SysLoginLog
	request.PageInfo
}
