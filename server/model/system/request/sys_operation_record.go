package request

import (
	"github.com/kumo-group/kmadmin/model/common/request"
	"github.com/kumo-group/kmadmin/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	request.PageInfo
}
