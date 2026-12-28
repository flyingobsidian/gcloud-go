package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// fsDBFakeAPI records a database patch and answers with a done operation.
type fsDBFakeAPI struct {
	path, mask string
	body       map[string]any
}

func (a *fsDBFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	a.path, a.mask = r.Method+" "+r.URL.Path, r.URL.Query().Get("updateMask")
	a.body = map[string]any{}
	_ = json.Unmarshal(b, &a.body)
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"name": "projects/p/databases/d/operations/op1", "done": true, "response": {"name": "projects/p/databases/d"}}`)
}

func TestFirestoreDatabasesUpdateDataAccessFlags(t *testing.T) {
	api := &fsDBFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "firestore", "databases", "update", "d", "--project", "p", "--async",
		"--enable-firestore-data-access", "--no-enable-mongodb-compatible-data-access", "--enable-realtime-updates"); err != nil {
		t.Fatal(err)
	}
	if api.path != "PATCH /v1/projects/p/databases/d" {
		t.Errorf("request = %s", api.path)
	}
	if want := "mongodbCompatibleDataAccessMode,firestoreDataAccessMode,realtimeUpdatesMode"; api.mask != want {
		t.Errorf("mask = %q, want %q", api.mask, want)
	}
	want := map[string]any{
		"firestoreDataAccessMode":         "DATA_ACCESS_MODE_ENABLED",
		"mongodbCompatibleDataAccessMode": "DATA_ACCESS_MODE_DISABLED",
		"realtimeUpdatesMode":             "REALTIME_UPDATES_MODE_ENABLED",
	}
	for k, v := range want {
		if api.body[k] != v {
			t.Errorf("body[%s] = %v, want %v", k, api.body[k], v)
		}
	}
}

func TestFirestoreDatabasesUpdateNeedsAField(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	if err := runInvocation(inv, "firestore", "databases", "update", "d", "--project", "p"); err == nil {
		t.Error("expected an error without --config-file or a flag")
	}
}
