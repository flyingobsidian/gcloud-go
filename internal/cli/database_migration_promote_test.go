package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDatabaseMigrationPromoteFailback(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "{}"},
		{[]string{"--failback"}, `{"failback":true}`},
	} {
		var reqs, bodies []string
		api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			reqs = append(reqs, r.Method+" "+r.URL.Path)
			bodies = append(bodies, strings.TrimSpace(string(b)))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"projects/p/locations/us-central1/operations/op1"}`))
		})
		inv, _, _ := newFakeAPIInvocation(t, api)
		args := append([]string{"database-migration", "migration-jobs", "promote", "mj1", "--region", "us-central1", "--project", "p", "--async"}, c.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatal(err)
		}
		if want := "POST /v1/projects/p/locations/us-central1/migrationJobs/mj1:promote"; len(reqs) != 1 || reqs[0] != want {
			t.Errorf("%v: requests = %v, want [%s]", c.args, reqs, want)
		}
		if len(bodies) == 1 && bodies[0] != c.want {
			t.Errorf("%v: body = %s, want %s", c.args, bodies[0], c.want)
		}
	}
}
