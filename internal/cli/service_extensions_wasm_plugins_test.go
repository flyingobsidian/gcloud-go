package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// seWasmFakeAPI serves wasm plugins with kmsKeyName (absent from the vendored
// networkservices/v1 client). exists says whether GETs of plugin p1 succeed.
type seWasmFakeAPI struct {
	exists   bool
	requests []string
	bodies   []map[string]any
}

const seWasmPlugin = `{"name":"projects/p/locations/global/wasmPlugins/p1","kmsKeyName":"projects/p/locations/global/keyRings/r/cryptoKeys/k"}`

func (f *seWasmFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	var body map[string]any
	_ = json.Unmarshal(data, &body)
	f.bodies = append(f.bodies, body)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/wasmPlugins"):
		fmt.Fprintf(w, `{"wasmPlugins":[%s]}`, seWasmPlugin)
	case r.Method == http.MethodGet && !f.exists:
		http.Error(w, `{"error":{"code":404,"message":"not found"}}`, http.StatusNotFound)
	case r.Method == http.MethodGet:
		fmt.Fprint(w, seWasmPlugin)
	default:
		fmt.Fprint(w, `{"name":"projects/p/locations/global/operations/op1"}`)
	}
}

func seWasmSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.yaml")
	if err := os.WriteFile(path, []byte("kmsKeyName: projects/p/locations/global/keyRings/r/cryptoKeys/k\ndescription: d\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestServiceExtensionsWasmImportCreateSendsKmsKeyName(t *testing.T) {
	api := &seWasmFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "service-extensions", "wasm-plugins", "import", "p1", "--location", "global", "--project", "p",
		"--source", seWasmSource(t), "--format", "value(name)"); err != nil {
		t.Fatal(err)
	}
	last := len(api.requests) - 1
	if want := "POST /v1/projects/p/locations/global/wasmPlugins?wasmPluginId=p1"; api.requests[last] != want {
		t.Errorf("requests = %v, want last %q", api.requests, want)
	}
	if got := api.bodies[last]["kmsKeyName"]; got != "projects/p/locations/global/keyRings/r/cryptoKeys/k" {
		t.Errorf("body kmsKeyName = %v", got)
	}
	if !strings.HasPrefix(stdout.String(), "Create wasm plugin [p1] initiated (operation: projects/p/locations/global/operations/op1).\n") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestServiceExtensionsWasmImportUpdateSendsKmsKeyName(t *testing.T) {
	api := &seWasmFakeAPI{exists: true}
	inv, _, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "service-extensions", "wasm-plugins", "import", "p1", "--location", "global", "--project", "p",
		"--source", seWasmSource(t)); err != nil {
		t.Fatal(err)
	}
	last := len(api.requests) - 1
	if want := "PATCH /v1/projects/p/locations/global/wasmPlugins/p1?updateMask=description%2CkmsKeyName%2Cname"; api.requests[last] != want {
		t.Errorf("requests = %v, want last %q", api.requests, want)
	}
	if got := api.bodies[last]["kmsKeyName"]; got != "projects/p/locations/global/keyRings/r/cryptoKeys/k" {
		t.Errorf("body kmsKeyName = %v", got)
	}
}

func TestServiceExtensionsWasmDescribeListExportShowKmsKeyName(t *testing.T) {
	api := &seWasmFakeAPI{exists: true}
	newInv := newFakeAPIFactory(t, api)
	for _, args := range [][]string{
		{"describe", "p1", "--format", "value(kmsKeyName)"},
		{"list", "--format", "value(kmsKeyName)"},
	} {
		inv, stdout, _ := newInv()
		if err := runInvocation(inv, append(append([]string{"service-extensions", "wasm-plugins"}, args...), "--location", "global", "--project", "p")...); err != nil {
			t.Fatal(err)
		}
		if got := stdout.String(); got != "projects/p/locations/global/keyRings/r/cryptoKeys/k\n" {
			t.Errorf("%v: stdout = %q", args, got)
		}
	}
	dest := filepath.Join(t.TempDir(), "out.yaml")
	inv, _, _ := newInv()
	if err := runInvocation(inv, "service-extensions", "wasm-plugins", "export", "p1", "--location", "global", "--project", "p", "--destination", dest); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || !strings.Contains(string(data), "kmsKeyName: projects/p/locations/global/keyRings/r/cryptoKeys/k") {
		t.Errorf("export = %q, %v", data, err)
	}
}
