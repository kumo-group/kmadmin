package system

import (
	"github.com/kumo-group/kmadmin/pkg/gorm"
)

type JwtBlacklist struct {
	gorm.KMA_MODEL
	Jwt string `gorm:"type:text;comment:jwt"`
}
