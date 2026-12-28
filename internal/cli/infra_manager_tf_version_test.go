package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// imApplyFake serves deployments (404 unless existingConstraint is set),
// terraformVersions/{v} with state, and create/patch operations.
func imApplyFake(existingConstraint, state string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/terraformVersions/"):
			if state == "" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"not found"}}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": r.URL.Path, "state": state})
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/deployments/"):
			if existingConstraint == "" {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"not found"}}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"name": r.URL.Path, "tfVersionConstraint": existingConstraint})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "op1", "done": true})
		}
	})
}

func TestIMApplyTfVersionWarnings(t *testing.T) {
	const paid = "WARNING: Terraform version %s is a paid version and will incur charges for deployments. To avoid charges, use an earlier supported version (such as 1.5.7)"
	for _, tc := range []struct {
		name, constraint, existing, state string
		want                              []string
	}{
		{"paid", "1.6.0", "", "ACTIVE", []string{strings.Replace(paid, "%s", "1.6.0", 1)}},
		{"paid with =", "= 1.9.2", "", "ACTIVE", []string{strings.Replace(paid, "%s", "1.9.2", 1)}},
		{"free", "1.5.7", "", "ACTIVE", nil},
		{"deprecated and paid", "1.7.0", "", "DEPRECATED",
			[]string{"WARNING: Terraform version 1.7.0 is DEPRECATED.", strings.Replace(paid, "%s", "1.7.0", 1)}},
		{"range constraint", ">= 1.6.0", "", "ACTIVE", nil},
		{"unknown version", "1.8.0", "", "", nil},
		{"existing deployment's constraint", "", "1.6.1", "ACTIVE", []string{strings.Replace(paid, "%s", "1.6.1", 1)}},
	} {
		inv, _, stderr := newFakeAPIInvocation(t, imApplyFake(tc.existing, tc.state))
		cfg := filepath.Join(t.TempDir(), "d.yaml")
		body := "terraformBlueprint:\n  gcsSource: gs://b/o\n"
		if tc.constraint != "" {
			body += "tfVersionConstraint: \"" + tc.constraint + "\"\n"
		}
		if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := runInvocation(inv, "infra-manager", "deployments", "apply", "d", "--project=p", "--location=us-central1",
			"--config-file="+cfg); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var got []string
		for _, l := range strings.Split(stderr.String(), "\n") {
			if strings.HasPrefix(l, "WARNING: ") {
				got = append(got, l)
			}
		}
		if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%s: warnings = %q, want %q", tc.name, got, tc.want)
		}
	}
}
