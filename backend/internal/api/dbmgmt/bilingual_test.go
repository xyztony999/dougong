package dbmgmt

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	"github.com/dougong/dougong/backend/internal/i18n"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

type langResolver struct{ panel string }

func (r *langResolver) PanelLanguage(context.Context) string { return r.panel }
func (r *langResolver) UserLanguage(context.Context, int64) string {
	return r.panel
}

type bmFieldsData struct {
	Fields []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"fields"`
}

type bmReasonData struct {
	Reason string `json:"reason"`
}

// TestDBMErrorsBilingualHTTP：DBM 错误码 message 与 data.reason / data.fields
// 在 en-US 请求下输出英文，zh-CN 请求保持中文原文。
func TestDBMErrorsBilingualHTTP(t *testing.T) {
	app := newTestApp(t)
	resolver := &langResolver{panel: i18n.LangEnUS}
	app.auth.SetLanguageResolver(resolver)
	admin := initWizardAndLogin(t, app)
	mysqlID := app.seedInstance(t, storedb.EngineMySQL)
	mongoID := app.seedInstance(t, storedb.EngineMongoDB)
	app.my.dbs = []dbmysql.DatabaseInfo{{Name: "appdb", Charset: "utf8mb4"}}
	itoa := func(id int64) string { return fmt.Sprint(id) }

	// DBM_018 引擎不匹配（message 映射）。
	env := get(t, app, admin, "/db/redis/info?instanceId="+itoa(mysqlID))
	wantCode(t, env, "DBM_018")
	if env.Message != "Endpoint does not match the instance engine" {
		t.Fatalf("en DBM_018 message = %q", env.Message)
	}

	// DBM_026 文档 JSON 非法（data.reason）。
	mongoBody := map[string]any{
		"instanceId": mongoID, "database": "appdb", "collection": "orders",
		"document": []any{},
	}
	env = postJSON(t, app, admin, "/db/mdoc/insert", mongoBody, true)
	wantCode(t, env, "DBM_026")
	var rd bmReasonData
	if err := json.Unmarshal(env.Data, &rd); err != nil || rd.Reason != "document must be a valid JSON object" {
		t.Fatalf("en DBM_026 reason = %s (%v)", env.Data, err)
	}

	// DBM_023 行写需单列主键（data.reason 动态构造）。
	app.my.structures["appdb.nopk"] = []dbmysql.ColumnInfo{
		{Column: "id", Type: "int", Key: ""},
		{Column: "name", Type: "text", Key: ""},
	}
	updateBody := map[string]any{
		"instanceId": mysqlID, "database": "appdb", "table": "nopk",
		"pkValue": "1", "values": map[string]any{"name": "x"},
	}
	env = postJSON(t, app, admin, "/db/row/update", updateBody, true)
	wantCode(t, env, "DBM_023")
	rd = bmReasonData{}
	if err := json.Unmarshal(env.Data, &rd); err != nil ||
		rd.Reason != "Table has no primary key; rows cannot be reliably located" {
		t.Fatalf("en DBM_023 reason = %s (%v)", env.Data, err)
	}

	// AUTH_012 建表逐字段校验（DBM 域字段说明）。
	env = postJSON(t, app, admin, "/db/table/create", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "table": "t1", "columns": []any{},
	}, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "Invalid parameters" {
		t.Fatalf("en table-create AUTH_012 message = %q", env.Message)
	}
	var fd bmFieldsData
	if err := json.Unmarshal(env.Data, &fd); err != nil || len(fd.Fields) != 1 ||
		fd.Fields[0].Field != "columns" || fd.Fields[0].Message != "Provide 1 to 64 columns" {
		t.Fatalf("en table-create fields = %s (%v)", env.Data, err)
	}

	// 切回中文：message / reason / fields 与原有中文原文一致。
	resolver.panel = i18n.LangZhCN
	env = get(t, app, admin, "/db/redis/info?instanceId="+itoa(mysqlID))
	wantCode(t, env, "DBM_018")
	if env.Message != "接口与实例引擎不符" {
		t.Fatalf("zh DBM_018 message = %q", env.Message)
	}
	env = postJSON(t, app, admin, "/db/mdoc/insert", mongoBody, true)
	wantCode(t, env, "DBM_026")
	rd = bmReasonData{}
	if err := json.Unmarshal(env.Data, &rd); err != nil || rd.Reason != "document 须为合法 JSON 对象" {
		t.Fatalf("zh DBM_026 reason = %s (%v)", env.Data, err)
	}
	env = postJSON(t, app, admin, "/db/row/update", updateBody, true)
	wantCode(t, env, "DBM_023")
	rd = bmReasonData{}
	if err := json.Unmarshal(env.Data, &rd); err != nil || rd.Reason != "该表无主键，无法稳定定位行" {
		t.Fatalf("zh DBM_023 reason = %s (%v)", env.Data, err)
	}
	env = postJSON(t, app, admin, "/db/table/create", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "table": "t1", "columns": []any{},
	}, true)
	wantCode(t, env, "AUTH_012")
	if env.Message != "参数错误" {
		t.Fatalf("zh table-create AUTH_012 message = %q", env.Message)
	}
	fd = bmFieldsData{}
	if err := json.Unmarshal(env.Data, &fd); err != nil || len(fd.Fields) != 1 ||
		fd.Fields[0].Message != "请添加 1 到 64 列" {
		t.Fatalf("zh table-create fields = %s (%v)", env.Data, err)
	}
}
