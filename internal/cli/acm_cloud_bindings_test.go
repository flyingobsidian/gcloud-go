package cli

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestACMCBListSendsFilter checks cloud-bindings list sends --filter to the
// server, like gcloud-python's ProcessFilter hook (#2149).
func TestACMCBListSendsFilter(t *testing.T) {
	for _, tc := range []struct {
		args       []string
		wantFilter string
	}{
		{nil, ""},
		{[]string{"--filter=principal:federatedPrincipal"}, "principal:federatedPrincipal"},
	} {
		var gotPath, gotFilter string
		inv, stdout, _ := newFakeAPIInvocation(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath, gotFilter = r.URL.Path, r.URL.Query().Get("filter")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"gcpUserAccessBindings": []any{
				map[string]any{"name": "organizations/1/gcpUserAccessBindings/b1"},
			}})
		}))
		args := append([]string{"access-context-manager", "cloud-bindings", "list", "--organization=1"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if gotPath != "/v1/organizations/1/gcpUserAccessBindings" || gotFilter != tc.wantFilter {
			t.Errorf("%v: request %s filter=%q, want filter=%q", tc.args, gotPath, gotFilter, tc.wantFilter)
		}
		if !strings.Contains(stdout.String(), "gcpUserAccessBindings/b1") {
			t.Errorf("%v: output = %q", tc.args, stdout.String())
		}
	}
}
