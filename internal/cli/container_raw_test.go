package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestContainerConfigFileFieldsPassThrough checks that container create and
// update send --config-file fields the vendored container/v1 structs don't
// have (#2186), such as scale-to-zero and kubeletConfig.reservedSystemCpus.
func TestContainerConfigFileFieldsPassThrough(t *testing.T) {
	type call struct {
		method, path string
		body         map[string]any
	}
	var got call
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got = call{method: r.Method, path: r.URL.Path}
		if err := json.Unmarshal(data, &got.body); err != nil {
			t.Errorf("request body %q: %v", data, err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"operation-1","operationType":"CREATE_CLUSTER","status":"RUNNING"}`))
	})
	newInv := newFakeAPIFactory(t, api)
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const loc = "/v1/projects/p/locations/us-central1/clusters/"
	for _, tc := range []struct {
		name   string
		args   []string
		config string
		want   call
	}{
		{
			name:   "clusters create",
			args:   []string{"container", "clusters", "create", "c1"},
			config: "initialNodeCount: 0\nautoscaling:\n  scaleToZeroConfig:\n    enabled: true\n    delay: 600s\n",
			want: call{http.MethodPost, "/v1/projects/p/locations/us-central1/clusters", map[string]any{
				"cluster": map[string]any{
					"name": "c1", "initialNodeCount": float64(0),
					"autoscaling": map[string]any{"scaleToZeroConfig": map[string]any{"enabled": true, "delay": "600s"}},
				},
			}},
		},
		{
			name:   "clusters update",
			args:   []string{"container", "clusters", "update", "c1"},
			config: "desiredClusterAutoscaling:\n  scaleToZeroConfig:\n    enabled: false\n",
			want: call{http.MethodPut, loc + "c1", map[string]any{
				"update": map[string]any{"desiredClusterAutoscaling": map[string]any{"scaleToZeroConfig": map[string]any{"enabled": false}}},
			}},
		},
		{
			name:   "node-pools create",
			args:   []string{"container", "node-pools", "create", "np1", "--cluster", "c1"},
			config: "config:\n  kubeletConfig:\n    reservedSystemCpus: 0-1\n",
			want: call{http.MethodPost, loc + "c1/nodePools", map[string]any{
				"nodePool": map[string]any{
					"name":   "np1",
					"config": map[string]any{"kubeletConfig": map[string]any{"reservedSystemCpus": "0-1"}},
				},
			}},
		},
		{
			name:   "node-pools update",
			args:   []string{"container", "node-pools", "update", "np1", "--cluster", "c1"},
			config: "nodeConfigUpdateMode: LIVE_UPDATE_WITHOUT_DRAIN\nnodeNetworkConfig:\n  datapathProvider: ADVANCED_DATAPATH\n",
			want: call{http.MethodPut, loc + "c1/nodePools/np1", map[string]any{
				"nodeConfigUpdateMode": "LIVE_UPDATE_WITHOUT_DRAIN",
				"nodeNetworkConfig":    map[string]any{"datapathProvider": "ADVANCED_DATAPATH"},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = call{}
			inv, stdout, _ := newInv()
			args := append(tc.args, "--location", "us-central1", "--project", "p",
				"--config-file", write(strings.ReplaceAll(tc.name, " ", "-")+".yaml", tc.config))
			if err := runInvocation(inv, args...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("request = %+v\nwant      %+v", got, tc.want)
			}
			if !strings.Contains(stdout.String(), "initiated (operation: operation-1).") {
				t.Errorf("stdout = %q", stdout.String())
			}
		})
	}
}

// TestContainerRawOperationError checks that API errors keep their status
// for the ERROR line.
func TestContainerRawOperationError(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":400,"message":"Invalid JSON payload received. Unknown name \"bogus\"","status":"INVALID_ARGUMENT"}}`))
	})
	inv, _, _ := newFakeAPIInvocation(t, api)
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte("bogus: 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	err := runInvocation(inv, "container", "clusters", "create", "c1", "--location", "us-central1",
		"--project", "p", "--config-file", path)
	if err == nil {
		t.Fatal("want error")
	}
	if got, want := inv.formatError(nil, err), `ERROR: (gcloud) INVALID_ARGUMENT: Invalid JSON payload received. Unknown name "bogus".`; !strings.HasPrefix(got, want) {
		t.Errorf("formatError = %q, want prefix %q", got, want)
	}
}
