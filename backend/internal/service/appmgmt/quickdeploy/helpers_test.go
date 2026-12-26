package quickdeploy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dougong/dougong/backend/internal/adapter/dockerx"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/service/audit"
	authsvc "github.com/dougong/dougong/backend/internal/service/auth"
	"github.com/dougong/dougong/backend/internal/store"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// ---- 测试替身（全注入，无外部进程/网络依赖）----

type composeCall struct {
	verb string
	fact dockerx.ComposeProjectFact
}

type fakeCompose struct {
	runs         []composeCall
	runErrByVerb map[string]error
	facts        []dockerx.ComposeProjectFact
	listErr      error
	logsLines    []string
	logsErr      error
	logsCalls    int
	logsFact     dockerx.ComposeProjectFact
	logsTail     int
	// v1.8 扩展（Pull / ConfigCheck）。
	pullCalls        []string
	pullErr          error
	configCheckCalls int
	configInvalid    bool
	configOutput     string
	configErr        error
}

func (f *fakeCompose) Pull(_ context.Context, fact dockerx.ComposeProjectFact) error {
	f.pullCalls = append(f.pullCalls, fact.Project)
	return f.pullErr
}

func (f *fakeCompose) ConfigCheck(_ context.Context, composeYAML string) (bool, string, error) {
	f.configCheckCalls++
	if f.configErr != nil {
		return false, f.configOutput, f.configErr
	}
	return !f.configInvalid, f.configOutput, nil
}

func (f *fakeCompose) Run(_ context.Context, fact dockerx.ComposeProjectFact, verb string) error {
	f.runs = append(f.runs, composeCall{verb: verb, fact: fact})
	if f.runErrByVerb != nil {
		if err, ok := f.runErrByVerb[verb]; ok {
			return err
		}
	}
	return nil
}

func (f *fakeCompose) ListProjectFacts(_ context.Context) ([]dockerx.ComposeProjectFact, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.facts, nil
}

func (f *fakeCompose) Logs(_ context.Context, fact dockerx.ComposeProjectFact, tail int) ([]string, error) {
	f.logsCalls++
	f.logsFact = fact
	f.logsTail = tail
	if f.logsErr != nil {
		return nil, f.logsErr
	}
	return f.logsLines, nil
}

func (f *fakeCompose) verbs() []string {
	out := make([]string, 0, len(f.runs))
	for _, r := range f.runs {
		out = append(out, r.verb)
	}
	return out
}

type dbCall struct {
	op         string
	instanceID int64
	name       string
	user       string
	host       string
	password   string
	charset    string
	level      string
	database   string
}

type fakeDB struct {
	validated   []int64
	target      DatabaseInstance
	validateErr error
	calls       []dbCall
	errByOp     map[string]error
	// v1.8 DumpStream 替身。
	dumpData  string
	dumpErr   error
	dumpCalls int
}

func (f *fakeDB) DumpStream(_ context.Context, _ int64, database string) (io.ReadCloser, error) {
	f.dumpCalls++
	if f.dumpErr != nil {
		return nil, f.dumpErr
	}
	if f.dumpData == "" {
		return io.NopCloser(strings.NewReader("SQLDUMP:" + database)), nil
	}
	return io.NopCloser(strings.NewReader(f.dumpData)), nil
}

func (f *fakeDB) ValidateInstance(_ context.Context, instanceID int64) (DatabaseInstance, error) {
	f.validated = append(f.validated, instanceID)
	if f.validateErr != nil {
		return DatabaseInstance{}, f.validateErr
	}
	if f.target.Port == 0 {
		return DatabaseInstance{ID: instanceID, Port: 3306, Engine: "mysql"}, nil
	}
	return f.target, nil
}

func (f *fakeDB) errFor(op string) error {
	if f.errByOp == nil {
		return nil
	}
	return f.errByOp[op]
}

func (f *fakeDB) CreateDatabase(_ context.Context, _ *authsvc.Identity, instanceID int64, name, charset string) error {
	f.calls = append(f.calls, dbCall{op: "create_db", instanceID: instanceID, name: name, charset: charset})
	return f.errFor("create_db")
}

func (f *fakeDB) CreateDBUser(_ context.Context, _ *authsvc.Identity, instanceID int64, username, host, password string) error {
	f.calls = append(f.calls, dbCall{op: "create_user", instanceID: instanceID, user: username, host: host, password: password})
	return f.errFor("create_user")
}

func (f *fakeDB) GrantDBUser(_ context.Context, _ *authsvc.Identity, instanceID int64, username, host, database, level string) error {
	f.calls = append(f.calls, dbCall{op: "grant", instanceID: instanceID, user: username, host: host, database: database, level: level})
	return f.errFor("grant")
}

func (f *fakeDB) DeleteDBUser(_ context.Context, _ *authsvc.Identity, instanceID int64, username, host string) error {
	f.calls = append(f.calls, dbCall{op: "delete_user", instanceID: instanceID, user: username, host: host})
	return f.errFor("delete_user")
}

func (f *fakeDB) DeleteDatabase(_ context.Context, _ *authsvc.Identity, instanceID int64, name string) error {
	f.calls = append(f.calls, dbCall{op: "delete_db", instanceID: instanceID, name: name})
	return f.errFor("delete_db")
}

func (f *fakeDB) ops() []string {
	out := make([]string, 0, len(f.calls))
	for _, c := range f.calls {
		out = append(out, c.op)
	}
	return out
}

type siteCall struct {
	op     string
	domain string
	port   int
	siteID string
	listen []string
	certID int64
}

type fakeSite struct {
	calls         []siteCall
	createSiteID  string
	createErr     error
	certs         []CertInfo
	certListErr   error
	updateErr     error
	certDeployErr error
	deleteErr     error
}

func (f *fakeSite) CreateReverseProxySite(_ context.Context, _ *authsvc.Identity, p SiteCreateParams) (string, error) {
	f.calls = append(f.calls, siteCall{op: "create_site", domain: p.Domain, port: p.HostPort})
	if f.createErr != nil {
		return "", f.createErr
	}
	if f.createSiteID != "" {
		return f.createSiteID, nil
	}
	return "site-1", nil
}

func (f *fakeSite) CertList(_ context.Context) ([]CertInfo, error) {
	f.calls = append(f.calls, siteCall{op: "cert_list"})
	if f.certListErr != nil {
		return nil, f.certListErr
	}
	return f.certs, nil
}

func (f *fakeSite) UpdateSite(_ context.Context, _ *authsvc.Identity, p SiteUpdateParams) error {
	f.calls = append(f.calls, siteCall{op: "update_site", siteID: p.SiteID, domain: p.Domain, listen: append([]string(nil), p.Listen...)})
	return f.updateErr
}

func (f *fakeSite) CertDeploy(_ context.Context, _ *authsvc.Identity, certID int64, siteID string) error {
	f.calls = append(f.calls, siteCall{op: "cert_deploy", certID: certID, siteID: siteID})
	return f.certDeployErr
}

func (f *fakeSite) DeleteSite(_ context.Context, _ *authsvc.Identity, siteID string) error {
	f.calls = append(f.calls, siteCall{op: "delete_site", siteID: siteID})
	return f.deleteErr
}

func (f *fakeSite) ops() []string {
	out := make([]string, 0, len(f.calls))
	for _, c := range f.calls {
		out = append(out, c.op)
	}
	return out
}

type memAudit struct{ entries []audit.Entry }

func (m *memAudit) Record(_ context.Context, e audit.Entry) error {
	m.entries = append(m.entries, e)
	return nil
}

// failingStore 在真实 sqlite 仓储上叠加错误注入（记录插入/删除失败场景）。
type failingStore struct {
	*storequick.Store
	createErr error
	deleteErr error
}

func (f *failingStore) Create(ctx context.Context, a storequick.App) (int64, error) {
	if f.createErr != nil {
		return 0, f.createErr
	}
	return f.Store.Create(ctx, a)
}

func (f *failingStore) DeleteByProject(ctx context.Context, project string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.Store.DeleteByProject(ctx, project)
}

// ---- 通用辅助 ----

func testActor() *authsvc.Identity {
	return &authsvc.Identity{UserID: 1, Username: "admin", Role: authsvc.RoleAdmin}
}

func newQuickStore(t *testing.T) *storequick.Store {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return storequick.New(db)
}

func newSQLDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newBase(t *testing.T) (base, panelDir string) {
	t.Helper()
	base = t.TempDir()
	panelDir = filepath.Join(base, "panel-data")
	return base, panelDir
}

func runningFact(project, dir string) dockerx.ComposeProjectFact {
	return dockerx.ComposeProjectFact{
		Project: project, WorkingDir: dir, ConfigFile: composeFilePath(dir),
		Locatable: true,
		Containers: []dockerx.ComposeContainerRef{
			{ContainerID: "c-" + project, Name: project + "-app-1", State: dockerx.StatusRunning},
		},
	}
}

func wantSymbol(t *testing.T, err error, symbol string) *errcode.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %s, got nil", symbol)
	}
	var ec *errcode.Error
	if !errors.As(err, &ec) {
		t.Fatalf("expected errcode %s, got %T: %v", symbol, err, err)
	}
	if ec.Symbol() != symbol {
		t.Fatalf("symbol = %s, want %s (msg=%s)", ec.Symbol(), symbol, ec.Error())
	}
	return ec
}

func reasonOf(ec *errcode.Error) string {
	if ec == nil {
		return ""
	}
	if m, ok := ec.Data().(map[string]any); ok {
		if s, ok := m["reason"].(string); ok {
			return s
		}
	}
	return ""
}

func validationFields(t *testing.T, ec *errcode.Error) map[string]string {
	t.Helper()
	if ec == nil {
		t.Fatal("nil errcode")
	}
	vd, ok := ec.Data().(errcode.ValidationData)
	if !ok {
		t.Fatalf("data = %T, want ValidationData", ec.Data())
	}
	out := map[string]string{}
	for _, f := range vd.Fields {
		out[f.Field] = f.Message
	}
	return out
}

func auditDetailJSON(t *testing.T, e audit.Entry) string {
	t.Helper()
	b, err := json.Marshal(e.Detail)
	if err != nil {
		t.Fatalf("marshal detail: %v", err)
	}
	return string(b)
}

func requireNoPassword(t *testing.T, blob string, secrets ...string) {
	t.Helper()
	lower := strings.ToLower(blob)
	if strings.Contains(lower, "password") {
		t.Fatalf("blob must not contain password fields: %s", blob)
	}
	for _, s := range secrets {
		if s != "" && strings.Contains(blob, s) {
			t.Fatalf("blob leaked secret %q: %s", s, blob)
		}
	}
}

func isStrongPassword(s string) bool {
	if len(s) != 24 {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}
