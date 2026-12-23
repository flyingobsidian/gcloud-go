package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func TestSMReposVulnerabilityScanning(t *testing.T) {
	type call struct {
		method, path, query string
		body                map[string]any
	}
	var got []call
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		c := call{method: r.Method, path: r.URL.Path, query: r.URL.Query().Encode()}
		if err := json.Unmarshal(data, &c.body); err != nil {
			t.Errorf("request body %q: %v", data, err)
		}
		got = append(got, c)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"projects/p/locations/us-central1/operations/op1","done":true}`))
	})
	newInv := newFakeAPIFactory(t, api)
	const loc = "/v1/projects/p/locations/us-central1"
	on := map[string]any{"vulnerabilityScanConfig": map[string]any{"enabled": true}}
	off := map[string]any{"vulnerabilityScanConfig": map[string]any{"enabled": false}}
	for _, tc := range []struct {
		name string
		args []string
		want call
	}{
		{"create", []string{"create", "r1", "--instance", "i1", "--enable-vulnerability-scanning"},
			call{http.MethodPost, loc + "/repositories", "repositoryId=r1", map[string]any{
				"instance": "projects/p/locations/us-central1/instances/i1", "scanConfig": on,
			}}},
		{"create without flag", []string{"create", "r1", "--instance", "i1"},
			call{http.MethodPost, loc + "/repositories", "repositoryId=r1", map[string]any{
				"instance": "projects/p/locations/us-central1/instances/i1",
			}}},
		{"update off", []string{"update", "r1", "--no-enable-vulnerability-scanning"},
			call{http.MethodPatch, loc + "/repositories/r1", "updateMask=scanConfig.vulnerabilityScanConfig.enabled", map[string]any{
				"scanConfig": off,
			}}},
		{"update both", []string{"update", "r1", "--description", "d", "--enable-vulnerability-scanning"},
			call{http.MethodPatch, loc + "/repositories/r1", "updateMask=description%2CscanConfig.vulnerabilityScanConfig.enabled", map[string]any{
				"description": "d", "scanConfig": on,
			}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			inv, _, _ := newInv()
			args := append([]string{"source-manager", "repos"}, tc.args...)
			if err := runInvocation(inv, append(args, "--region", "us-central1", "--project", "p")...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, []call{tc.want}) {
				t.Errorf("requests = %+v\nwant       %+v", got, []call{tc.want})
			}
		})
	}
}
