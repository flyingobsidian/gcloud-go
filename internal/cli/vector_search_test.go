package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// vsFakeAPI records Vector Search requests and answers with an operation.
func vsFakeAPI(t *testing.T) (func() *invocation, *[]string, *[]map[string]any) {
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
	newInv := newFakeAPIFactory(t, http.NotFoundHandler())
	return func() *invocation {
		inv, _, _ := newInv()
		inv.restUserProject = func() string { return "p" }
		if err := inv.env.SetProperty("api_endpoint_overrides", "vectorsearch", srv.URL+"/"); err != nil {
			t.Fatal(err)
		}
		return inv
	}, &reqs, &bodies
}

func TestVectorSearchCollectionsDeleteForce(t *testing.T) {
	newInv, reqs, _ := vsFakeAPI(t)
	for args, want := range map[string]string{
		"":        "DELETE /v1/projects/p/locations/us-central1/collections/c1?",
		"--force": "DELETE /v1/projects/p/locations/us-central1/collections/c1?force=true",
	} {
		*reqs = nil
		cmd := []string{"vector-search", "collections", "delete", "c1", "--location", "us-central1", "--project", "p"}
		if args != "" {
			cmd = append(cmd, args)
		}
		if err := runInvocation(newInv(), cmd...); err != nil {
			t.Fatal(err)
		}
		if len(*reqs) != 1 || (*reqs)[0] != want {
			t.Errorf("%q: requests = %v, want [%s]", args, *reqs, want)
		}
	}
}

func TestVectorSearchCollectionsExportFieldFilter(t *testing.T) {
	newInv, _, bodies := vsFakeAPI(t)
	cfg := filepath.Join(t.TempDir(), "e.yaml")
	if err := os.WriteFile(cfg, []byte("gcsDestination:\n  exportUri: gs://b/out\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		flags []string
		want  string
	}{
		{[]string{"--included-fields", "id,data"}, `{"includedFields":{"fields":["id","data"]}}`},
		{[]string{"--excluded-fields", "vectors"}, `{"excludedFields":{"fields":["vectors"]}}`},
	} {
		*bodies = nil
		args := append([]string{"vector-search", "collections", "export-data-objects", "c1", "--location", "us-central1",
			"--project", "p", "--config-file", cfg}, tc.flags...)
		if err := runInvocation(newInv(), args...); err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal((*bodies)[0]["fieldFilter"])
		if string(got) != tc.want {
			t.Errorf("%v: fieldFilter = %s, want %s", tc.flags, got, tc.want)
		}
		if (*bodies)[0]["gcsDestination"] == nil {
			t.Errorf("%v: body lost gcsDestination: %v", tc.flags, (*bodies)[0])
		}
	}
	err := runInvocation(newInv(), "vector-search", "collections", "export-data-objects", "c1", "--location", "us-central1",
		"--project", "p", "--config-file", cfg, "--included-fields", "id", "--excluded-fields", "data")
	if want := "argument --excluded-fields: At most one of --excluded-fields | --included-fields can be specified."; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
