package initialize

import (
	comReq "github.com/kumo-group/kmadmin/model/common/request"
)

func init() {
	_ = comReq.RegisterRule("PageVerify",
		comReq.Rules{
			"Page":     {comReq.NotEmpty()},
			"PageSize": {comReq.NotEmpty()},
		},
	)
	_ = comReq.RegisterRule("IdVerify",
		comReq.Rules{
			"Id": {comReq.NotEmpty()},
		},
	)
	_ = comReq.RegisterRule("AuthorityIdVerify",
		comReq.Rules{
			"AuthorityId": {comReq.NotEmpty()},
		},
	)
}
