package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// redisTokenAuthFake records requests and serves token auth users, auth
// tokens and completed operations.
func redisTokenAuthFake(reqs *[]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*reqs = append(*reqs, strings.TrimSpace(r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery+" "+string(b)))
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/tokenAuthUsers"):
			_ = json.NewEncoder(w).Encode(map[string]any{"tokenAuthUsers": []any{
				map[string]any{"name": strings.TrimPrefix(p, "/v1/") + "/u1", "state": "ACTIVE"},
			}})
		case r.Method == http.MethodGet && strings.HasSuffix(p, "/authTokens"):
			_ = json.NewEncoder(w).Encode(map[string]any{"authTokens": []any{
				map[string]any{"name": strings.TrimPrefix(p, "/v1/") + "/t2", "token": "s2", "createTime": "2026-12-02T00:00:00Z", "state": "ACTIVE"},
				map[string]any{"name": strings.TrimPrefix(p, "/v1/") + "/t1", "token": "s1", "createTime": "2026-12-01T00:00:00Z", "state": "ACTIVE"},
			}})
		case r.Method == http.MethodGet && strings.Contains(p, "/authTokens/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"name": strings.TrimPrefix(p, "/v1/"), "token": "s1"})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "projects/p/locations/r/operations/op1", "done": true})
		}
	})
}

func TestRedisTokenAuthCommands(t *testing.T) {
	const cluster = "/v1/projects/p/locations/us-central1/clusters/c"
	for _, tc := range []struct {
		args    []string
		wantReq string
		wantOut []string
	}{
		{[]string{"create-token-auth-user", "c", "--token-auth-user=alice"},
			"POST " + cluster + ":addTokenAuthUser?alt=json&prettyPrint=false {\"tokenAuthUser\":\"alice\"}", nil},
		{[]string{"token-auth-users", "list", "--cluster=c"},
			"GET " + cluster + "/tokenAuthUsers?alt=json&prettyPrint=false", []string{"TOKEN_AUTH_USER_NAME STATE", "u1 ACTIVE"}},
		{[]string{"token-auth-users", "delete", "u1", "--cluster=c", "--quiet"},
			"DELETE " + cluster + "/tokenAuthUsers/u1?alt=json&force=true&prettyPrint=false", nil},
		{[]string{"token-auth-users", "create-auth-token", "u1", "--cluster=c"},
			"POST " + cluster + "/tokenAuthUsers/u1:addAuthToken?alt=json&prettyPrint=false {}", nil},
		{[]string{"token-auth-users", "auth-tokens", "list", "--cluster=c", "--token-auth-user=u1"},
			"GET " + cluster + "/tokenAuthUsers/u1/authTokens?alt=json&prettyPrint=false",
			[]string{"AUTH_TOKEN_NAME TOKEN CREATE_TIME STATE", "t1 s1 2026-12-01T00:00:00Z ACTIVE", "t2 s2 2026-12-02T00:00:00Z ACTIVE"}},
		{[]string{"token-auth-users", "auth-tokens", "describe", "t1", "--cluster=c", "--token-auth-user=u1"},
			"GET " + cluster + "/tokenAuthUsers/u1/authTokens/t1?alt=json&prettyPrint=false", []string{"token: s1"}},
	} {
		var reqs []string
		inv, stdout, _ := newFakeAPIInvocation(t, redisTokenAuthFake(&reqs))
		args := append([]string{"redis", "clusters"}, tc.args...)
		args = append(args, "--region=us-central1", "--project=p")
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if len(reqs) == 0 || reqs[0] != tc.wantReq {
			t.Errorf("%v: requests = %q, want first %q", tc.args, reqs, tc.wantReq)
		}
		var lines []string
		for _, l := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
			lines = append(lines, strings.Join(strings.Fields(l), " "))
		}
		for _, w := range tc.wantOut {
			if !slices.Contains(lines, w) {
				t.Errorf("%v: output = %q, want line %q", tc.args, lines, w)
			}
		}
		if len(tc.wantOut) > 1 && lines[0] != tc.wantOut[0] {
			t.Errorf("%v: header = %q, want %q", tc.args, lines[0], tc.wantOut[0])
		}
	}
}
