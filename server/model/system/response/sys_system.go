package response

import "github.com/kumo-group/kmadmin/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
