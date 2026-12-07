package ast

import (
	"path/filepath"

	"github.com/kumo-group/kmadmin/global"
)

func init() {
	global.GVA_CONFIG.AutoCode.Root, _ = filepath.Abs("../../../")
	global.GVA_CONFIG.AutoCode.Server = "server"
}
