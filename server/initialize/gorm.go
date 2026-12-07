package initialize

import (
	"os"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/kmadmin/global"
	"github.com/kumo-group/kmadmin/global/logger"
	"github.com/kumo-group/kmadmin/model/example"
	"github.com/kumo-group/kmadmin/model/media"
	"github.com/kumo-group/kmadmin/model/system"
	systemService "github.com/kumo-group/kmadmin/service/system"
	"github.com/kumo-group/kmadmin/utils"
	"gorm.io/gorm"
)

func Gorm() *gorm.DB {
	switch global.GVA_CONFIG.System.DbType {
	case "mysql":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Mysql.Dbname
		return GormMysql()
	case "pgsql":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Pgsql.Dbname
		return GormPgSql()
	case "oracle":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Oracle.Dbname
		return GormOracle()
	case "mssql":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Mssql.Dbname
		return GormMssql()
	case "sqlite":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Sqlite.Dbname
		return GormSqlite()
	case "dm":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Dm.Dbname
		return GormDm()
	case "kingbase":
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Kingbase.Dbname
		return GormKingbase()
	default:
		global.GVA_ACTIVE_DBNAME = &global.GVA_CONFIG.Mysql.Dbname
		return GormMysql()
	}
}

func RegisterTables() {
	if global.GVA_CONFIG.System.DisableAutoMigrate {
		logger.Bg().Mod("system").Info("auto-migrate is disabled, skipping table registration")
		ensurePermissionMetadata()
		return
	}

	db := global.GVA_DB
	tables := []interface{}{
		adapter.CasbinRule{},

		system.SysApi{},
		system.SysIgnoreApi{},
		system.SysUser{},
		system.SysBaseMenu{},
		system.JwtBlacklist{},
		system.SysAuthority{},
		system.SysDepartment{},
		system.SysPosition{},
		system.SysDataAccessLog{},
		system.SysAuthorityDepartment{},
		system.SysDictionary{},
		system.SysOperationRecord{},
		system.SysAutoCodeHistory{},
		system.SysDictionaryDetail{},
		system.SysBaseMenuParameter{},
		system.SysBaseMenuBtn{},
		system.SysAuthorityBtn{},
		system.SysAutoCodePackage{},
		system.SysExportTemplate{},
		system.Condition{},
		system.JoinTemplate{},
		system.SysParams{},
		system.SysSecurityConfig{},
		system.SysVersion{},
		system.SysError{},
		system.SysApiToken{},
		system.SysLoginLog{},
		system.SysTimedTask{},
		system.SysTimedTaskLog{},

		example.ExaCustomer{},
		media.MediaUpload{},
		media.MediaUploadChunk{},
		media.FileUploadAndDownload{},
		media.AttachmentCategory{},
	}
	tables = append(tables, systemService.PermissionSourceModels()...)
	err := db.AutoMigrate(tables...)
	if err != nil {
		logger.Bg().Mod("system").Err(err).Error("register table failed")
		os.Exit(1)
	}

	err = bizModel()

	if err != nil {
		logger.Bg().Mod("system").Err(err).Error("register biz_table failed")
		os.Exit(1)
	}
	ensurePermissionMetadata()
	logger.Bg().Mod("system").Info("register table success")
}

func ensureLogViewerMetadata() {
	if err := EnsureLogViewerData(); err != nil {
		logger.Bg().Mod("log-viewer").Err(err).Warn("log viewer metadata seed skipped")
	}
}

func ensurePermissionMetadata() {
	if global.GVA_DB == nil {
		return
	}
	ensureLogViewerMetadata()
	if err := EnsurePermissionGroupData(); err != nil {
		logger.Bg().Mod("permission").Err(err).Error("permission group metadata initialization failed; startup blocked")
		os.Exit(1)
	}
	if _, err := utils.ReloadCasbinPolicyIfInitialized(); err != nil {
		logger.Bg().Mod("permission").Err(err).Error("casbin reload after metadata initialization failed")
	}
}
