package service

import (
	"context"
	"reflect"
	"testing"

	"github.com/kumo-group/kmadmin/core/config"
	"github.com/kumo-group/kmadmin/core/global"
)

func TestListConnectionsReturnsOnlyEnabledAliases(t *testing.T) {
	old := global.GVA_CONFIG.DBList
	t.Cleanup(func() { global.GVA_CONFIG.DBList = old })
	global.GVA_CONFIG.DBList = []config.SpecializedDB{
		{AliasName: "analytics"},
		{AliasName: "disabled", Disable: true},
	}

	connections := DatasetService{}.ListConnections(context.Background())
	want := []string{"system", "analytics"}
	if !reflect.DeepEqual(connections, want) {
		t.Fatalf("ListConnections() = %#v, want %#v", connections, want)
	}
}
