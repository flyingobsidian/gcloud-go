package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAIEndpointFor(t *testing.T) {
	g := newAgentIdentityCmds(legacyTestInvocation())
	cases := []struct {
		mode, location, want string
	}{
		{"", "us-central1", ""},
		{"global", "us-central1", ""},
		{"regional-preferred", "us-central1", "https://agentidentity.us-central1.rep.googleapis.com/"},
		{"regional-preferred", "eu", "https://agentidentity.eu.rep.googleapis.com/"},
		{"regional-preferred", "asia-east1", ""},
		{"regional", "asia-east1", "https://agentidentity.asia-east1.rep.googleapis.com/"},
	}
	for _, c := range cases {
		got, err := g.aiEndpointFor(c.mode, c.location)
		if err != nil || got != c.want {
			t.Errorf("mode %q, location %q: got %q, %v; want %q", c.mode, c.location, got, err, c.want)
		}
	}
	if _, err := g.aiEndpointFor("bogus", "us-central1"); err == nil {
		t.Error("expected error for invalid endpoint mode")
	}
}

func TestAgentIdentityEndpointModeFlag(t *testing.T) {
	g := newAgentIdentityCmds(legacyTestInvocation())
	for _, grp := range []string{"auth-providers", "access-summaries"} {
		parent, _, err := g.agentIdentityCmd.Find([]string{grp})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range parent.Commands() {
			if c.HasSubCommands() {
				continue
			}
			if c.Flags().Lookup("endpoint-mode") == nil {
				t.Errorf("%s %s: missing --endpoint-mode", grp, c.Name())
			}
		}
	}
}

// aiResolveFakeAPI answers resolveAuthorization and records the request.
type aiResolveFakeAPI struct {
	method, path, body string
}

func (a *aiResolveFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	a.method, a.path, a.body = r.Method, r.URL.Path, string(b)
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"authorization": "projects/p/locations/us-central1/authProviders/ap/authorizations/az"}`)
}

func TestAgentIdentityResolveAuthorization(t *testing.T) {
	api := &aiResolveFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "agent-identity", "auth-providers", "resolve-authorization", "ap",
		"--client-user-id", "u1", "--location", "us-central1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "/v1/projects/p/locations/us-central1/authProviders/ap:resolveAuthorization"; api.method != "POST" || api.path != want {
		t.Errorf("request = %s %s, want POST %s", api.method, api.path, want)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(api.body), &body); err != nil || body["clientUserId"] != "u1" || len(body) != 1 {
		t.Errorf("body = %s, want clientUserId u1", api.body)
	}
	if want := "authorization: projects/p/locations/us-central1/authProviders/ap/authorizations/az\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestAgentIdentityResolveAuthorizationRequiresClientUser(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "agent-identity", "auth-providers", "resolve-authorization", "ap", "--location", "l", "--project", "p")
	if err == nil || !strings.Contains(err.Error(), "client-user-id") {
		t.Errorf("err = %v, want a missing --client-user-id error", err)
	}
}
