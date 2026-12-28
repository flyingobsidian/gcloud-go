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

// wsClFakeAPI records workstation cluster requests and answers GETs with a
// cluster that has consoleBaseUrl (absent from the vendored workstations/v1
// client), list GETs with one page of that cluster, and anything else with an
// operation.
func wsClFakeAPI(t *testing.T) (*invocation, *bytes.Buffer, func() []string, func() []map[string]any) {
	t.Helper()
	const cluster = `{"name":"projects/p/locations/us-central1/workstationClusters/cl1","consoleBaseUrl":"https://console.example.com"}`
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
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/workstationClusters"):
			_, _ = w.Write([]byte(`{"workstationClusters":[` + cluster + `]}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(cluster))
		default:
			_, _ = w.Write([]byte(`{"name":"projects/p/locations/us-central1/operations/op1"}`))
		}
	}))
	t.Cleanup(srv.Close)
	inv, stdout, _ := newFakeAPIInvocation(t, http.NotFoundHandler())
	inv.restUserProject = func() string { return "p" }
	if err := inv.env.SetProperty("api_endpoint_overrides", "workstations", srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	return inv, stdout, func() []string { return reqs }, func() []map[string]any { return bodies }
}

func writeWsCl(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cluster.yaml")
	if err := os.WriteFile(path, []byte("consoleBaseUrl: https://console.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWorkstationsClustersCreateSendsConsoleBaseURL(t *testing.T) {
	inv, stdout, reqs, bodies := wsClFakeAPI(t)
	if err := runInvocation(inv, "workstations", "clusters", "create", "cl1", "--location", "us-central1", "--project", "p",
		"--config-file", writeWsCl(t), "--format", "value(name)"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/projects/p/locations/us-central1/workstationClusters?workstationClusterId=cl1"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	if got := bodies()[0]["consoleBaseUrl"]; got != "https://console.example.com" {
		t.Errorf("body consoleBaseUrl = %v", got)
	}
	want := "Create workstation cluster [cl1] initiated (operation: projects/p/locations/us-central1/operations/op1).\nprojects/p/locations/us-central1/operations/op1\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestWorkstationsClustersUpdateSendsConsoleBaseURL(t *testing.T) {
	inv, _, reqs, bodies := wsClFakeAPI(t)
	if err := runInvocation(inv, "workstations", "clusters", "update", "cl1", "--location", "us-central1", "--project", "p",
		"--config-file", writeWsCl(t), "--update-mask", "consoleBaseUrl"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/projects/p/locations/us-central1/workstationClusters/cl1?updateMask=consoleBaseUrl"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	if got := bodies()[0]["consoleBaseUrl"]; got != "https://console.example.com" {
		t.Errorf("body consoleBaseUrl = %v", got)
	}
	if got := bodies()[0]["name"]; got != "projects/p/locations/us-central1/workstationClusters/cl1" {
		t.Errorf("body name = %v", got)
	}
}

func TestWorkstationsClustersUpdateDefaultMask(t *testing.T) {
	inv, _, reqs, _ := wsClFakeAPI(t)
	if err := runInvocation(inv, "workstations", "clusters", "update", "cl1", "--location", "us-central1", "--project", "p",
		"--config-file", writeWsCl(t)); err != nil {
		t.Fatal(err)
	}
	if len(reqs()) != 1 || (!strings.HasSuffix(reqs()[0], "updateMask=consoleBaseUrl%2Cname") && !strings.HasSuffix(reqs()[0], "updateMask=name%2CconsoleBaseUrl")) {
		t.Errorf("requests = %v, want the consoleBaseUrl,name mask", reqs())
	}
}

func TestWorkstationsClustersDescribeShowsConsoleBaseURL(t *testing.T) {
	inv, stdout, reqs, _ := wsClFakeAPI(t)
	if err := runInvocation(inv, "workstations", "clusters", "describe", "cl1", "--location", "us-central1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "GET /v1/projects/p/locations/us-central1/workstationClusters/cl1?"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	want := "consoleBaseUrl: https://console.example.com\nname: projects/p/locations/us-central1/workstationClusters/cl1\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestWorkstationsClustersListShowsConsoleBaseURL(t *testing.T) {
	inv, stdout, reqs, _ := wsClFakeAPI(t)
	if err := runInvocation(inv, "workstations", "clusters", "list", "--location", "us-central1", "--project", "p",
		"--page-size", "5", "--format", "value(name,consoleBaseUrl)"); err != nil {
		t.Fatal(err)
	}
	if want := "GET /v1/projects/p/locations/us-central1/workstationClusters?pageSize=5"; len(reqs()) != 1 || reqs()[0] != want {
		t.Errorf("requests = %v, want [%s]", reqs(), want)
	}
	want := "projects/p/locations/us-central1/workstationClusters/cl1\thttps://console.example.com\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}
