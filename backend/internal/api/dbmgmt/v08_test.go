package dbmgmt

import (
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dbmysql"
	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

func TestV08WriteRoutes(t *testing.T) {
	app := newTestApp(t)
	admin := initWizardAndLogin(t, app)
	ro := loginReadonly(t, app, admin)
	mysqlID := app.seedInstance(t, storedb.EngineMySQL)
	redisID := app.seedInstance(t, storedb.EngineRedis)
	app.my.dbs = []dbmysql.DatabaseInfo{{Name: "appdb", Charset: "utf8mb4"}}

	env := postJSON(t, app, admin, "/db/sql/exec", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "sql": "SELECT 1; SELECT 2",
	}, true)
	wantCode(t, env, "DBM_032")

	env = postJSON(t, app, admin, "/db/sql/exec", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "sql": "SELECT 1",
	}, false)
	wantCode(t, env, "AUTH_003")

	env = postJSON(t, app, ro, "/db/sql/exec", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "sql": "SELECT 1",
	}, true)
	wantCode(t, env, "AUTH_008")

	env = postJSON(t, app, ro, "/db/table/create", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "table": "t",
		"columns": []any{map[string]any{"name": "id", "type": "int", "primaryKey": true}},
	}, true)
	wantCode(t, env, "AUTH_008")

	env = postJSON(t, app, admin, "/db/sql/exec", map[string]any{
		"instanceId": redisID, "database": "appdb", "sql": "SELECT 1",
	}, true)
	wantCode(t, env, "DBM_018")

	env = postJSON(t, app, admin, "/db/sql/exec", map[string]any{
		"instanceId": mysqlID, "database": "appdb", "sql": "SELECT 1",
	}, true)
	wantCode(t, env, "0")

	env = postJSON(t, app, admin, "/db/key/set", map[string]any{
		"instanceId": redisID, "key": "k", "value": "v",
	}, true)
	wantCode(t, env, "0")

	env = postJSON(t, app, ro, "/db/key/delete", map[string]any{
		"instanceId": redisID, "key": "k",
	}, true)
	wantCode(t, env, "AUTH_008")
}
