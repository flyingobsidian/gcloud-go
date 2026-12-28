package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestComposerIsVersion3Compatible(t *testing.T) {
	for v, want := range map[string]bool{
		"composer-3-airflow-2.10.5":               true,
		"composer-3.1.2-airflow-2.10.5":           true,
		"composer-latest-airflow-2":               true,
		"composer-2.9.7-airflow-2.9.3":            false,
		"composer-1.20.12-airflow-1.10.15":        false,
		"composer-3.0.0-preview.1-airflow-2.10.5": true,
		"":                     false,
		"not-an-image-version": false,
	} {
		if got := composerIsVersion3Compatible(v); got != want {
			t.Errorf("composerIsVersion3Compatible(%q) = %v, want %v", v, got, want)
		}
	}
}

// composerRollbackFake serves GET/PATCH for one environment and records the
// PATCH request.
func composerRollbackFake(imageVersion string, targets []string, patch *string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			var ts []any
			for _, v := range targets {
				ts = append(ts, map[string]any{"imageVersion": v})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name": "projects/p/locations/l/environments/e",
				"config": map[string]any{"softwareConfig": map[string]any{
					"imageVersion": imageVersion, "imageVersionRollbackTargets": ts,
				}},
			})
		case http.MethodPatch:
			b, _ := io.ReadAll(r.Body)
			*patch = r.URL.Query().Get("updateMask") + " " + string(b)
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "projects/p/locations/l/operations/op1"})
		}
	})
}

func TestComposerEnvUpdateRollbackImageVersion(t *testing.T) {
	var patch string
	inv, stdout, _ := newFakeAPIInvocation(t, composerRollbackFake("composer-3-airflow-2.10.5-build.9",
		[]string{"composer-3-airflow-2.10.5-build.7", "composer-3-airflow-2.10.5-build.5"}, &patch))
	if err := runInvocation(inv, "composer", "environments", "update", "e", "--location=l", "--project=p",
		"--rollback-image-version", "--quiet"); err != nil {
		t.Fatal(err)
	}
	want := `config.software_config.image_version {"config":{"softwareConfig":{"imageVersion":"composer-3-airflow-2.10.5-build.7"}}}`
	if strings.TrimSpace(patch) != want {
		t.Errorf("patch = %q, want %q", patch, want)
	}
	if !strings.Contains(stdout.String(), "operations/op1") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestComposerEnvUpdateRollbackErrors(t *testing.T) {
	for _, tc := range []struct {
		image   string
		targets []string
		args    []string
		want    string
	}{
		{"composer-2.9.7-airflow-2.9.3", []string{"composer-2.9.5-airflow-2.9.3"}, nil,
			"Cannot specify rollback-image-version. Composer version 3 or greater is required."},
		{"composer-3-airflow-2.10.5", nil, nil, "No rollback targets available for this environment."},
		{"composer-3-airflow-2.10.5", nil, []string{"--config-file=x.yaml"}, "none of the others can be"},
	} {
		var patch string
		inv, _, _ := newFakeAPIInvocation(t, composerRollbackFake(tc.image, tc.targets, &patch))
		args := append([]string{"composer", "environments", "update", "e", "--location=l", "--project=p",
			"--rollback-image-version", "--quiet"}, tc.args...)
		err := runInvocation(inv, args...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %v: err = %v, want %q", tc.image, tc.args, err, tc.want)
		}
		if patch != "" {
			t.Errorf("%s: unexpected PATCH %q", tc.image, patch)
		}
	}
}
