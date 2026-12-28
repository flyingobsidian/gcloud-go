package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestBigtableMemoryLayersSubcommands(t *testing.T) {
	g := bigtableSubgroup("memory-layers")
	if g == nil {
		t.Fatal("bigtable memory-layers missing")
	}
	assertSubcommands(t, g, []string{"describe", "list", "update"})
}

// btMLFakeAPI serves memory layer requests.
type btMLFakeAPI struct {
	reqs, bodies []string
}

func (a *btMLFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	a.reqs = append(a.reqs, r.Method+" "+r.URL.Path+"?"+r.URL.Query().Get("updateMask"))
	a.bodies = append(a.bodies, string(b))
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.HasSuffix(r.URL.Path, "/memoryLayers"):
		io.WriteString(w, `{"memoryLayers": [
		  {"name": "projects/p/instances/i/clusters/c2/memoryLayer", "state": "READY"},
		  {"name": "projects/p/instances/i/clusters/c1/memoryLayer", "state": "DISABLED"}]}`)
	case r.Method == http.MethodPatch:
		io.WriteString(w, `{"name": "operations/op1", "done": true,
		  "response": {"name": "projects/p/instances/i/clusters/c1/memoryLayer", "state": "READY", "memoryConfig": {}}}`)
	default:
		io.WriteString(w, `{"name": "projects/p/instances/i/clusters/c1/memoryLayer", "state": "READY"}`)
	}
}

func TestBigtableMemoryLayersList(t *testing.T) {
	api := &btMLFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "bigtable", "memory-layers", "list", "--instance", "i", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "GET /v2/projects/p/instances/i/clusters/-/memoryLayers?"; len(api.reqs) != 1 || api.reqs[0] != want {
		t.Errorf("requests = %v, want %s", api.reqs, want)
	}
	want := "CLUSTER  STATE\nc1       DISABLED\nc2       READY\n"
	if stdout.String() != want {
		t.Errorf("stdout =\n%q\nwant\n%q", stdout, want)
	}
}

func TestBigtableMemoryLayersListNeedsInstance(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "bigtable", "memory-layers", "list", "--project", "p")
	if err == nil || err.Error() != "Invalid value for [--instance]: --instance must be specified" {
		t.Errorf("err = %v", err)
	}
}

func TestBigtableMemoryLayersUpdateEnable(t *testing.T) {
	api := &btMLFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "bigtable", "memory-layers", "update", "c1", "--instance", "i", "--project", "p", "--enable"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v2/projects/p/instances/i/clusters/c1/memoryLayer?memory_config"; len(api.reqs) != 1 || api.reqs[0] != want {
		t.Errorf("requests = %v, want %s", api.reqs, want)
	}
	if strings.TrimSpace(api.bodies[0]) != `{"memoryConfig":{}}` {
		t.Errorf("body = %s", api.bodies[0])
	}
	if !strings.Contains(stderr.String(), "Updating memory layer for cluster [c1]...done.\n") {
		t.Errorf("stderr = %q", stderr)
	}
	if !strings.Contains(stdout.String(), "state: READY") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestBigtableMemoryLayersUpdateDisableAsync(t *testing.T) {
	api := &btMLFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "bigtable", "memory-layers", "update", "c1", "--instance", "i", "--project", "p", "--disable", "--async"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(api.bodies[0]) != `{}` {
		t.Errorf("body = %s", api.bodies[0])
	}
	if want := "Update in progress for memory layer [projects/p/instances/i/clusters/c1/memoryLayer].\n"; stderr.String() != want || stdout.Len() != 0 {
		t.Errorf("stderr = %q, stdout = %q", stderr, stdout)
	}
}

func TestBigtableMemoryLayersUpdateNeedsEnableOrDisable(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	if err := runInvocation(inv, "bigtable", "memory-layers", "update", "c1", "--instance", "i", "--project", "p"); err == nil {
		t.Error("expected an error")
	}
}
