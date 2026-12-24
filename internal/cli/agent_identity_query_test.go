package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// aiQueryFakeAPI answers authProviders query/queryWorkloads/revokeAuthorization
// and records the last request.
type aiQueryFakeAPI struct {
	host, method, path, query, body string
}

func (a *aiQueryFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	a.host, a.method, a.path, a.query, a.body = r.Host, r.Method, r.URL.Path, r.URL.RawQuery, string(b)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.HasSuffix(r.URL.Path, "/authProviders:query"):
		io.WriteString(w, `{"authProviderNames": ["projects/p/locations/us-central1/authProviders/a1", "projects/p/locations/us-central1/authProviders/a2"]}`)
	case strings.HasSuffix(r.URL.Path, ":queryWorkloads"):
		io.WriteString(w, `{"workloadIds": ["principal://w1"]}`)
	case strings.HasSuffix(r.URL.Path, ":revokeAuthorization"):
		io.WriteString(w, `{}`)
	default:
		http.NotFound(w, r)
	}
}

func TestAgentIdentityQuery(t *testing.T) {
	api := &aiQueryFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "agent-identity", "auth-providers", "query",
		"--workload-id", "my-workload", "--location", "us-central1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "/v1/projects/p/locations/us-central1/authProviders:query"; api.method != "GET" || api.path != want {
		t.Errorf("request = %s %s, want GET %s", api.method, api.path, want)
	}
	if !strings.Contains(api.query, "workloadId=my-workload") || strings.Contains(api.query, "pageSize") {
		t.Errorf("query = %q, want workloadId=my-workload and no paging", api.query)
	}
	want := "authProviderNames:\n- projects/p/locations/us-central1/authProviders/a1\n- projects/p/locations/us-central1/authProviders/a2\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestAgentIdentityQueryWorkloads(t *testing.T) {
	api := &aiQueryFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "agent-identity", "auth-providers", "query-workloads", "ap",
		"--location", "us-central1", "--project", "p", "--format", "json"); err != nil {
		t.Fatal(err)
	}
	if want := "/v1/projects/p/locations/us-central1/authProviders/ap:queryWorkloads"; api.method != "GET" || api.path != want {
		t.Errorf("request = %s %s, want GET %s", api.method, api.path, want)
	}
	var got map[string][]string
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || len(got["workloadIds"]) != 1 || got["workloadIds"][0] != "principal://w1" {
		t.Errorf("stdout = %q, %v; want workloadIds [principal://w1]", stdout, err)
	}
}

func TestAgentIdentityRevokeAuthorization(t *testing.T) {
	api := &aiQueryFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "agent-identity", "auth-providers", "revoke-authorization", "ap",
		"--user-id", "my-user", "--location", "global", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "/v1/projects/p/locations/global/authProviders/ap:revokeAuthorization"; api.method != "POST" || api.path != want {
		t.Errorf("request = %s %s, want POST %s", api.method, api.path, want)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(api.body), &body); err != nil || body["userId"] != "my-user" || len(body) != 1 {
		t.Errorf("body = %s, want {\"userId\": \"my-user\"}", api.body)
	}
	if stdout.String() != "{}\n" {
		t.Errorf("stdout = %q, want %q", stdout, "{}\n")
	}
}

func TestAgentIdentityQueryRequiredFlags(t *testing.T) {
	cases := []struct {
		args []string
		flag string
	}{
		{[]string{"query", "--location", "l"}, "workload-id"},
		{[]string{"revoke-authorization", "ap", "--location", "l"}, "user-id"},
		{[]string{"query-workloads", "ap"}, "location"},
	}
	for _, c := range cases {
		inv, _, _ := newTestInvocation(t, nil, "")
		args := append([]string{"agent-identity", "auth-providers"}, c.args...)
		args = append(args, "--project", "p")
		err := runInvocation(inv, args...)
		if err == nil || !strings.Contains(err.Error(), c.flag) {
			t.Errorf("%v: err = %v, want a missing --%s error", c.args, err, c.flag)
		}
	}
}

func TestAgentIdentityQueryNoPagingFlags(t *testing.T) {
	g := newAgentIdentityCmds(legacyTestInvocation())
	for _, name := range []string{"query", "query-workloads"} {
		c, _, err := g.agentIdentityAuthProvidersCmd.Find([]string{name})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"limit", "page-size", "filter", "sort-by"} {
			if c.Flags().Lookup(f) != nil {
				t.Errorf("%s: unexpected --%s", name, f)
			}
		}
	}
}
