package initialize

import (
	"testing"

	"github.com/kumo-group/kmadmin/core/config"
	"github.com/kumo-group/kmadmin/core/global"
)

func TestGormSelectsDomesticDatabaseConfig(t *testing.T) {
	oldConfig := global.GVA_CONFIG
	oldActiveDBName := global.GVA_ACTIVE_DBNAME
	t.Cleanup(func() {
		global.GVA_CONFIG = oldConfig
		global.GVA_ACTIVE_DBNAME = oldActiveDBName
	})

	tests := []struct {
		name   string
		config config.Server
		active func() *string
	}{
		{
			name: "dm",
			config: config.Server{
				System: config.System{DbType: "dm"},
				Dm:     config.Dm{},
			},
			active: func() *string { return &global.GVA_CONFIG.Dm.Dbname },
		},
		{
			name: "kingbase",
			config: config.Server{
				System:   config.System{DbType: "kingbase"},
				Kingbase: config.Kingbase{},
			},
			active: func() *string { return &global.GVA_CONFIG.Kingbase.Dbname },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			global.GVA_CONFIG = tt.config
			if db := Gorm(); db != nil {
				t.Fatal("Gorm() should skip an empty database name")
			}
			if global.GVA_ACTIVE_DBNAME != tt.active() {
				t.Fatalf("Gorm() selected the wrong active database config for %s", tt.name)
			}
		})
	}
}
