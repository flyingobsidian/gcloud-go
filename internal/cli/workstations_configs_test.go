package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// wsCfgFakeAPI records workstation config requests (method, path and query,
// body) and answers with an operation.
func wsCfgFakeAPI(t *testing.T) (*invocation, *bytes.Buffer, func() []string, func() []map[string]any) {
	t.Helper()
	var reqs []string
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs = append(reqs, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		var body map[string]any
		if data, _ := io.ReadAll(r.Body); len(data) > 0 {
			_ = json.Unmarshal(data, &body)
		}
		bodies = append(bodies, body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"projects/p/locations/us-central1/operations/op1"}`))
	}))
	t.Cleanup(srv.Close)
	inv, stdout, _ := newFakeAPIInvocation(t, http.NotFoundHandler())
	inv.restUserProject = func() string { return "p" }
	if err := inv.env.SetProperty("api_endpoint_overrides", "workstations", srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	return inv, stdout, func() []string { return reqs }, func() []map[string]any { return bodies }
}

// wsCfgHyperdiskConfig sets fields the vendored workstations/v1 client
// doesn't have (provisionedIops, provisionedThroughput,
// enableAutomaticFailover), which must reach the API.
const wsCfgHyperdiskConfig = `persistentDirectories:
- mountPath: /home
  gceHd:
    sizeGb: 100
    provisionedIops: 3000
    provisionedThroughput: 140
host:
  gceInstance:
    machineType: e2-standard-4
    boostConfigs:
    - id: boost1
      enableAutomaticFailover: true
`

func writeWsCfg(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(wsCfgHyperdiskConfig), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkWsCfgBody(t *testing.T, body map[string]any) {
	t.Helper()
	got, _ := json.Marshal(body)
	for _, want := range []string{`"provisionedIops":3000`, `"provisionedThroughput":140`, `"enableAutomaticFailover":true`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("body = %s, want %s", got, want)
		}
	}
}

func TestWorkstationsConfigsCreateSendsAllFields(t *testing.T) {
	inv, stdout, reqs, bodies := wsCfgFakeAPI(t)
	if err := runInvocation(inv, "workstations", "configs", "create", "cfg1", "--cluster", "cl", "--location", "us-central1", "--project", "p",
		"--config-file", writeWsCfg(t), "--format", "value(name)"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/projects/p/locations/us-central1/workstationClusters/cl/workstationConfigs?workstationConfigId=cfg1"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	checkWsCfgBody(t, bodies()[0])
	want := "Create workstation configuration [cfg1] initiated (operation: projects/p/locations/us-central1/operations/op1).\nprojects/p/locations/us-central1/operations/op1\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestWorkstationsConfigsUpdateSendsAllFields(t *testing.T) {
	inv, _, reqs, bodies := wsCfgFakeAPI(t)
	if err := runInvocation(inv, "workstations", "configs", "update", "cfg1", "--cluster", "cl", "--location", "us-central1", "--project", "p",
		"--config-file", writeWsCfg(t), "--update-mask", "persistentDirectories,host.gceInstance.boostConfigs"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/projects/p/locations/us-central1/workstationClusters/cl/workstationConfigs/cfg1?updateMask=persistentDirectories%2Chost.gceInstance.boostConfigs"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	checkWsCfgBody(t, bodies()[0])
	if bodies()[0]["name"] != "projects/p/locations/us-central1/workstationClusters/cl/workstationConfigs/cfg1" {
		t.Errorf("body name = %v", bodies()[0]["name"])
	}
}

func TestWorkstationsConfigsUpdateDefaultMask(t *testing.T) {
	inv, _, reqs, _ := wsCfgFakeAPI(t)
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte("idleTimeout: 600s\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "workstations", "configs", "update", "cfg1", "--cluster", "cl", "--location", "us-central1", "--project", "p", "--config-file", path); err != nil {
		t.Fatal(err)
	}
	// The mask defaults to the populated top-level fields, name included.
	if len(reqs()) != 1 || (!strings.HasSuffix(reqs()[0], "updateMask=idleTimeout%2Cname") && !strings.HasSuffix(reqs()[0], "updateMask=name%2CidleTimeout")) {
		t.Errorf("requests = %v, want the idleTimeout,name mask", reqs())
	}
}
