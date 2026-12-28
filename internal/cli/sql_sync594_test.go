package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/api/option"
	sqladmin "google.golang.org/api/sqladmin/v1"
)

// sqlFakeRequest is one request the fake Cloud SQL API received.
type sqlFakeRequest struct {
	method, path, query string
	body                map[string]any
}

// newSQLFakeInvocation returns an invocation whose sqladmin/v1 client and
// v1beta4 REST calls (api_endpoint_overrides/sql) both go to a fake API, and
// a func returning the requests made so far.
func newSQLFakeInvocation(t *testing.T) (*invocation, *bytes.Buffer, *bytes.Buffer, func() []sqlFakeRequest) {
	t.Helper()
	var mu sync.Mutex
	var reqs []sqlFakeRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := sqlFakeRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		if data, _ := io.ReadAll(r.Body); len(data) > 0 {
			_ = json.Unmarshal(data, &req.body)
		}
		mu.Lock()
		reqs = append(reqs, req)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		var resp any
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/blueGreenDeployments"):
			resp = map[string]any{"blueGreenDeployments": []any{map[string]any{
				"name":                     "projects/p/locations/us-central1/blueGreenDeployments/d1",
				"sourceInstance":           "projects/p/instances/src",
				"switchoverTargetInstance": "projects/p/instances/tgt",
				"createTime":               "2026-10-21T10:00:00.5Z",
			}}}
		case r.Method == http.MethodGet && strings.Contains(p, "/blueGreenDeployments/"):
			resp = map[string]any{"name": strings.TrimPrefix(p, "/v1/"), "sourceInstance": "projects/p/instances/src"}
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/customerManagedCertificates"):
			resp = map[string]any{"customerManagedCertificates": []any{map[string]any{
				"bundle": "b1", "intent": "PG_LOGICAL",
				"primaryDnsRecord": map[string]any{"dns": "primary.example.com", "ipv4Address": "10.0.0.1"},
				"customerManagedCertificates": []any{
					map[string]any{"certificateType": "CERTIFICATE_TYPE_PEER_SERVER_CA", "filePath": "gs://b/ca.pem"},
					map[string]any{"certificateType": "CERTIFICATE_TYPE_PEER_CLIENT_KEY", "filePath": "gs://b/key.pem"},
				},
			}}}
		default:
			resp = map[string]any{"kind": "sql#operation", "name": "op1", "status": "DONE"}
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	inv, stdout, stderr := newFakeAPIInvocation(t, http.NotFoundHandler())
	inv.clientOptions = []option.ClientOption{option.WithEndpoint(srv.URL + "/")}
	inv.restUserProject = func() string { return "p" }
	if err := inv.env.SetProperty("api_endpoint_overrides", "sql", srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	return inv, stdout, stderr, func() []sqlFakeRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]sqlFakeRequest(nil), reqs...)
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSQLNewSubcommands(t *testing.T) {
	assertSubcommands(t, sqlSubgroup("blue-green-deployments"), []string{"create", "delete", "describe", "list", "switchover"})
	assertSubcommands(t, findSub(sqlSubgroup("ssl"), "customer-managed-certs"), []string{"delete", "list", "update"})
	if findSub(sqlSubgroup("instances"), "reconcile-networking") == nil {
		t.Error("sql instances reconcile-networking missing")
	}
}

func TestSQLBlueGreenDeployments(t *testing.T) {
	const parent = "/v1/projects/p/locations/us-central1"
	for _, tc := range []struct {
		args       []string
		wantMethod string
		wantPath   string
		wantQuery  string
		wantBody   string
		wantStderr string
	}{
		{[]string{"create", "d1", "--source-instance=src", "--description=desc", "--target-database-version=MYSQL_8_4"},
			"POST", parent + "/blueGreenDeployments", "blueGreenDeploymentId=d1",
			`{"description":"desc","requestedConfig":{"databaseVersion":"MYSQL_8_4"},"sourceInstance":"src"}`,
			"Creating blue-green deployment...done.\n"},
		{[]string{"delete", "d1", "--delete-old-source"},
			"DELETE", parent + "/blueGreenDeployments/d1", "deleteOldSource=true", "",
			"Deleting blue-green deployment...done.\nDeleted blue-green deployment [projects/p/locations/us-central1/blueGreenDeployments/d1].\n"},
		{[]string{"describe", "d1", "--show-config-diff"},
			"GET", parent + "/blueGreenDeployments/d1", "view=DETAILED", "", ""},
		{[]string{"describe", "d1"},
			"GET", parent + "/blueGreenDeployments/d1", "view=BASIC", "", ""},
		{[]string{"switchover", "d1"},
			"POST", parent + "/blueGreenDeployments/d1:switchover", "", `{}`,
			"Switching over blue-green deployment...done.\n"},
		{[]string{"list", "--filter=state=ACTIVE", "--sort-by=name"},
			"GET", parent + "/blueGreenDeployments", "filter=state%3DACTIVE&orderBy=name", "", ""},
	} {
		inv, _, stderr, reqs := newSQLFakeInvocation(t)
		args := append([]string{"sql", "blue-green-deployments"}, tc.args...)
		args = append(args, "--region=us-central1", "--project=p", "--quiet")
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) == 0 {
			t.Fatalf("%v: no requests", tc.args)
		}
		r := got[0]
		if r.method != tc.wantMethod || r.path != tc.wantPath || !strings.Contains(r.query, tc.wantQuery) {
			t.Errorf("%v: request = %s %s?%s, want %s %s with %s", tc.args, r.method, r.path, r.query, tc.wantMethod, tc.wantPath, tc.wantQuery)
		}
		if tc.wantBody != "" && jsonOf(t, r.body) != tc.wantBody {
			t.Errorf("%v: body = %s, want %s", tc.args, jsonOf(t, r.body), tc.wantBody)
		}
		if tc.wantStderr != "" && stderr.String() != tc.wantStderr {
			t.Errorf("%v: stderr = %q, want %q", tc.args, stderr.String(), tc.wantStderr)
		}
	}
}

func TestSQLBlueGreenDeploymentsRequiresRegion(t *testing.T) {
	inv, _, _, _ := newSQLFakeInvocation(t)
	err := runInvocation(inv, "sql", "blue-green-deployments", "list", "--project=p")
	want := "Missing required argument [--region]: Region not chosen. Specify command-line flag --region or region property."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestSQLBlueGreenTable(t *testing.T) {
	var out, errOut bytes.Buffer
	deps := []*sqladmin.BlueGreenDeployment{{
		Name:                     "projects/p/locations/us-central1/blueGreenDeployments/d1",
		SourceInstance:           "projects/p/instances/src",
		SwitchoverTargetInstance: "projects/p/instances/tgt",
		CreateTime:               "2026-10-21T10:00:00.5Z",
	}}
	if err := emitSQLBGDTable(&out, &errOut, deps, time.UTC); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		lines = append(lines, strings.Join(strings.Fields(l), " "))
	}
	want := []string{"NAME PROJECT_ID SOURCE_INSTANCE TARGET_INSTANCE CREATE_TIME", "d1 p src tgt 2026-10-21T10:00:00.500+00:00"}
	if !slices.Equal(lines, want) {
		t.Errorf("table = %q, want %q", lines, want)
	}
	out.Reset()
	if err := emitSQLBGDTable(&out, &errOut, nil, time.UTC); err != nil || out.Len() != 0 || errOut.String() != "Listed 0 items.\n" {
		t.Errorf("empty: out %q, stderr %q, err %v", out.String(), errOut.String(), err)
	}
}

func TestSQLReconcileNetworking(t *testing.T) {
	inv, _, stderr, reqs := newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "instances", "reconcile-networking", "i1", "--project=p"); err == nil ||
		err.Error() != "Invalid value for [--psc-dns]: Must specify --psc-dns to reconcile PSC DNS records." {
		t.Errorf("without --psc-dns: err = %v", err)
	}
	if err := runInvocation(inv, "sql", "instances", "reconcile-networking", "i1", "--project=p",
		"--psc-dns", "--force", "--networks=projects/c/global/networks/n1,projects/c/global/networks/n2"); err != nil {
		t.Fatal(err)
	}
	r := reqs()[0]
	if r.method != "POST" || r.path != "/sql/v1beta4/projects/p/instances/i1:reconcileNetworking" {
		t.Errorf("request = %s %s", r.method, r.path)
	}
	if got, want := jsonOf(t, r.body), `{"pscDns":{"force":true,"networks":["projects/c/global/networks/n1","projects/c/global/networks/n2"]}}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if !strings.HasSuffix(stderr.String(), "Reconciling Cloud SQL instance networking...done.\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
	if err := runInvocation(inv, "sql", "instances", "reconcile-networking", "p2:i1", "--psc-dns"); err == nil ||
		!strings.HasPrefix(err.Error(), "Instance names cannot contain the ':' character. If you meant to indicate the\nproject for [i1], use only 'i1'") {
		t.Errorf("p2:i1: err = %v", err)
	}
}

func TestSQLCustomerManagedCerts(t *testing.T) {
	const base = "/sql/v1beta4/projects/p/instances/i1/customerManagedCertificates"
	inv, stdout, _, reqs := newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "ssl", "customer-managed-certs", "list", "--instance=i1", "--project=p"); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		lines = append(lines, strings.Join(strings.Fields(l), " "))
	}
	want := []string{"BUNDLE INTENT PRIMARY_DNS PRIMARY_IPV4_ADDRESS FILE_PATHS",
		"b1 PG_LOGICAL primary.example.com 10.0.0.1 gs://b/ca.pem,gs://b/key.pem"}
	if !slices.Equal(lines, want) {
		t.Errorf("list = %q, want %q", lines, want)
	}
	if r := reqs()[0]; r.method != "GET" || r.path != base {
		t.Errorf("list request = %s %s", r.method, r.path)
	}

	inv, _, stderr, reqs := newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "ssl", "customer-managed-certs", "delete", "b1", "--instance=i1", "--project=p", "--quiet"); err != nil {
		t.Fatal(err)
	}
	if r := reqs()[0]; r.method != "DELETE" || r.path != base+"/b1" {
		t.Errorf("delete request = %s %s", r.method, r.path)
	}
	if want := "Deleting customer managed certificate...done.\nDeleted customer managed certificate bundle [b1].\n"; stderr.String() != want {
		t.Errorf("delete stderr = %q, want %q", stderr.String(), want)
	}

	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, []byte("PEM"), 0600); err != nil {
		t.Fatal(err)
	}
	inv, _, stderr, reqs = newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "ssl", "customer-managed-certs", "update", "b1", "--instance=i1", "--project=p",
		"--server-ca-file="+ca, "--primary-ipv4-address=10.0.0.2", "--allow-missing", "--update-mask=primary_dns_record.ipv4_address"); err != nil {
		t.Fatal(err)
	}
	r := reqs()[0]
	if r.method != "PATCH" || r.path != base+"/b1" {
		t.Errorf("update request = %s %s", r.method, r.path)
	}
	wantBody := `{"allowMissing":true,"customerManagedCertificateConfig":{"customerManagedCertificates":[{"certificateType":"CERTIFICATE_TYPE_PEER_SERVER_CA","content":"UEVN"}],"intent":"PG_LOGICAL","primaryDnsRecord":{"ipv4Address":"10.0.0.2"}},"updateMask":"primary_dns_record.ipv4_address"}`
	if got := jsonOf(t, r.body); got != wantBody {
		t.Errorf("update body = %s, want %s", got, wantBody)
	}
	if !strings.HasSuffix(stderr.String(), "Updated customer managed certificate bundle [b1].\n") {
		t.Errorf("update stderr = %q", stderr.String())
	}
}

func TestSQLInstancesMsdtcAndSkipPrecheck(t *testing.T) {
	inv, _, stderr, reqs := newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "instances", "patch", "i1", "--project=p", "--quiet",
		"--msdtc-enabled", "--msdtc-rpc-auth-mode=turn-off-rpc-security"); err != nil {
		t.Fatal(err)
	}
	r := reqs()[0]
	if r.method != "PATCH" || r.path != "/sql/v1beta4/projects/p/instances/i1" {
		t.Errorf("patch request = %s %s", r.method, r.path)
	}
	if got, want := jsonOf(t, r.body["settings"]), `{"msdtcEnabled":true,"msdtcRpcAuthMode":"TURN_OFF_RPC_SECURITY"}`; got != want {
		t.Errorf("settings = %s, want %s", got, want)
	}
	if !strings.HasPrefix(stderr.String(), "WARNING: With --msdtc-rpc-auth-mode=turn-off-rpc-security, MSDTC accepts RPC calls") {
		t.Errorf("stderr = %q", stderr.String())
	}

	inv, _, _, reqs = newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "instances", "create", "i1", "--project=p", "--no-msdtc-enabled"); err != nil {
		t.Fatal(err)
	}
	r = reqs()[0]
	if r.method != "POST" || r.path != "/sql/v1beta4/projects/p/instances" || jsonOf(t, r.body["settings"]) != `{"msdtcEnabled":false}` {
		t.Errorf("create request = %s %s %s", r.method, r.path, jsonOf(t, r.body))
	}

	inv, _, _, reqs = newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "instances", "patch", "i1", "--project=p", "--msdtc-rpc-auth-mode=bogus"); err == nil ||
		!strings.HasPrefix(err.Error(), "argument --msdtc-rpc-auth-mode: Invalid choice: 'bogus'.") {
		t.Errorf("bogus mode: err = %v", err)
	}

	inv, _, _, reqs = newSQLFakeInvocation(t)
	if err := runInvocation(inv, "sql", "instances", "patch", "i1", "--project=p", "--skip-precheck"); err != nil {
		t.Fatal(err)
	}
	r = reqs()[0]
	if r.method != "PATCH" || r.path != "/v1/projects/p/instances/i1" || r.body["skipPrecheck"] != true {
		t.Errorf("skip-precheck request = %s %s %s", r.method, r.path, jsonOf(t, r.body))
	}
}
