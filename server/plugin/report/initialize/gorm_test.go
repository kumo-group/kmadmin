package initialize

import (
	"context"
	"testing"

	"github.com/kumo-group/kmadmin/core/global"
	"github.com/kumo-group/kmadmin/internal/testutil"
	"github.com/kumo-group/kmadmin/plugin/report/model"
	"github.com/stretchr/testify/require"
)

func TestGormMigratesReportTables(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	Gorm(context.Background())
	for _, entity := range model.AllModels() {
		require.True(t, db.Migrator().HasTable(entity))
	}
	require.True(t, db.Migrator().HasIndex(&model.Run{}, "idx_gva_report_runs_idempotency_key"))
	require.True(t, db.Migrator().HasIndex(&model.DeliveryLog{}, "idx_report_delivery_recipient"))
}

func TestGormRejectsMissingReportSchemaWhenMigrationDisabled(t *testing.T) {
	testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	old := global.GVA_CONFIG.System.DisableAutoMigrate
	global.GVA_CONFIG.System.DisableAutoMigrate = true
	t.Cleanup(func() { global.GVA_CONFIG.System.DisableAutoMigrate = old })
	require.Panics(t, func() { Gorm(context.Background()) })
}

func TestGormAcceptsPreparedReportSchema(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	for _, entity := range model.AllModels() {
		require.NoError(t, db.Migrator().CreateTable(entity))
	}
	old := global.GVA_CONFIG.System.DisableAutoMigrate
	global.GVA_CONFIG.System.DisableAutoMigrate = true
	t.Cleanup(func() { global.GVA_CONFIG.System.DisableAutoMigrate = old })
	require.NotPanics(t, func() { Gorm(context.Background()) })
}

func TestGormRemovesLegacyCreatorColumn(t *testing.T) {
	db := testutil.NewMemoryDB(t, testutil.WithoutAutoMigrate())
	for _, entity := range model.AllModels() {
		require.NoError(t, db.Migrator().CreateTable(entity))
	}
	require.NoError(t, db.Exec("ALTER TABLE gva_reports ADD COLUMN creator_user_id integer NOT NULL DEFAULT 0").Error)
	require.True(t, db.Migrator().HasColumn(&model.Report{}, "creator_user_id"))

	old := global.GVA_CONFIG.System.DisableAutoMigrate
	global.GVA_CONFIG.System.DisableAutoMigrate = false
	t.Cleanup(func() { global.GVA_CONFIG.System.DisableAutoMigrate = old })
	require.NotPanics(t, func() { Gorm(context.Background()) })
	require.False(t, db.Migrator().HasColumn(&model.Report{}, "creator_user_id"))
}
