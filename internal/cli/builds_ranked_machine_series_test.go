package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuildsRankedMachineSeries(t *testing.T) {
	got, err := buildsRankedMachineSeries([]string{"E", "n", "c"})
	if want := []string{"MACHINE_SERIES_E", "MACHINE_SERIES_N", "MACHINE_SERIES_C"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
	if _, err := buildsRankedMachineSeries([]string{"x"}); err == nil || err.Error() != "argument --worker-ranked-machine-series: x must be one of [e, n, c]" {
		t.Errorf("err = %v", err)
	}
}

// buildsWPFakeAPI records worker pool requests and answers with a pending
// operation.
type buildsWPFakeAPI struct {
	reqs   []string
	bodies []map[string]any
}

func (a *buildsWPFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	body := map[string]any{}
	_ = json.Unmarshal(b, &body)
	a.reqs = append(a.reqs, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	a.bodies = append(a.bodies, body)
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"name": "projects/p/locations/r/operations/op1"}`)
}

func buildsWPConfig(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "wp.yaml")
	if err := os.WriteFile(p, []byte("privatePoolV1Config:\n  workerConfig:\n    machineType: e2-medium\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBuildsWPCreateRankedMachineSeries(t *testing.T) {
	api := &buildsWPFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "builds", "worker-pools", "create", "wp", "--region", "r", "--project", "p",
		"--config-file", buildsWPConfig(t), "--worker-ranked-machine-series", "n,e", "--async"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/projects/p/locations/r/workerPools?workerPoolId=wp"; len(api.reqs) != 1 || api.reqs[0] != want {
		t.Fatalf("requests = %v, want %s", api.reqs, want)
	}
	wc := api.bodies[0]["privatePoolV1Config"].(map[string]any)["workerConfig"].(map[string]any)
	if !reflect.DeepEqual(wc["rankedMachineSeries"], []any{"MACHINE_SERIES_N", "MACHINE_SERIES_E"}) || wc["machineType"] != "e2-medium" {
		t.Errorf("workerConfig = %v", wc)
	}
}

func TestBuildsWPUpdateClearRankedMachineSeries(t *testing.T) {
	api := &buildsWPFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	cfg := filepath.Join(t.TempDir(), "wp.yaml")
	if err := os.WriteFile(cfg, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "builds", "worker-pools", "update", "wp", "--region", "r", "--project", "p",
		"--config-file", cfg, "--clear-worker-ranked-machine-series", "--async"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/projects/p/locations/r/workerPools/wp?updateMask=privatePoolV1Config.workerConfig.rankedMachineSeries"; len(api.reqs) != 1 || api.reqs[0] != want {
		t.Fatalf("requests = %v, want %s", api.reqs, want)
	}
	wc := api.bodies[0]["privatePoolV1Config"].(map[string]any)["workerConfig"].(map[string]any)
	if got, ok := wc["rankedMachineSeries"].([]any); !ok || len(got) != 0 {
		t.Errorf("workerConfig = %v, want empty rankedMachineSeries", wc)
	}
}

func TestBuildsWPRankedSeriesFlagsExclusive(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "builds", "worker-pools", "update", "wp", "--region", "r", "--project", "p", "--config-file", "x",
		"--clear-worker-ranked-machine-series", "--worker-ranked-machine-series", "e")
	if err == nil {
		t.Error("expected mutually exclusive error")
	}
}
