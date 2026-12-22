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

// TestNCConfigFileFieldsPassThrough checks that network-connectivity create
// and update send --config-file fields the vendored networkconnectivity/v1
// structs lack, such as a hub's exportPscConfig (#2191), and use the right
// resource paths for global resources.
func TestNCConfigFileFieldsPassThrough(t *testing.T) {
	type call struct {
		method, path, query string
		body                map[string]any
	}
	var got []call
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		c := call{method: r.Method, path: r.URL.Path, query: r.URL.Query().Encode()}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &c.body); err != nil {
				t.Errorf("request body %q: %v", data, err)
			}
		}
		got = append(got, c)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			w.Write([]byte(`{"name":"projects/p/locations/global/hubs/h1"}`))
		default:
			w.Write([]byte(`{"name":"operations/op1","done":true,"response":{"name":"projects/p/locations/global/hubs/h1"}}`))
		}
	})
	newInv := newFakeAPIFactory(t, api)
	path := filepath.Join(t.TempDir(), "hub.yaml")
	if err := os.WriteFile(path, []byte("exportPscConfig:\n  globalGoogleApis: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	psc := map[string]any{"exportPscConfig": map[string]any{"globalGoogleApis": true}}
	const hub = "/v1/projects/p/locations/global/hubs"
	for _, tc := range []struct {
		name string
		args []string
		want []call
	}{
		{"create", []string{"hubs", "create", "h1", "--config-file", path, "--request-id", "r1"},
			[]call{{http.MethodPost, hub, "hubId=h1&requestId=r1", psc}}},
		{"update", []string{"hubs", "update", "h1", "--config-file", path},
			[]call{{http.MethodPatch, hub + "/h1", "updateMask=exportPscConfig", psc}}},
		{"describe", []string{"hubs", "describe", "h1"},
			[]call{{http.MethodGet, hub + "/h1", "alt=json&prettyPrint=false", nil}}},
		{"policy-based-routes describe", []string{"policy-based-routes", "describe", "r1"},
			[]call{{http.MethodGet, "/v1/projects/p/locations/global/policyBasedRoutes/r1", "alt=json&prettyPrint=false", nil}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			inv, _, _ := newInv()
			args := append([]string{"network-connectivity"}, tc.args...)
			if err := runInvocation(inv, append(args, "--project", "p")...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("requests = %+v\nwant       %+v", got, tc.want)
			}
		})
	}
}
