package cli

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/spf13/cobra"
	securesourcemanager "google.golang.org/api/securesourcemanager/v1"
)

// --- source-manager repos --enable-vulnerability-scanning (#2198) ---
//
// gcloud-python 593.0.0 added --[no-]enable-vulnerability-scanning to `repos
// create|update`, setting scanConfig.vulnerabilityScanConfig.enabled. The
// vendored securesourcemanager/v1 Repository has no scanConfig, so these
// commands send the repository as a JSON object through rawConfigCall.

func addSMVulnScanFlags(c *cobra.Command) {
	c.Flags().Bool("enable-vulnerability-scanning", false, "Enable vulnerability scanning on the repository.")
	c.Flags().Bool("no-enable-vulnerability-scanning", false, "Disable vulnerability scanning on the repository.")
	c.MarkFlagsMutuallyExclusive("enable-vulnerability-scanning", "no-enable-vulnerability-scanning")
}

func smVulnScanChanged(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("enable-vulnerability-scanning") || cmd.Flags().Changed("no-enable-vulnerability-scanning")
}

// smRepoBody returns repo as a JSON object with the scanConfig the flags set.
func smRepoBody(cmd *cobra.Command, repo *securesourcemanager.Repository) (map[string]any, error) {
	data, err := json.Marshal(repo)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	if smVulnScanChanged(cmd) {
		on, _ := cmd.Flags().GetBool("enable-vulnerability-scanning")
		if no, _ := cmd.Flags().GetBool("no-enable-vulnerability-scanning"); no {
			on = false
		}
		body["scanConfig"] = map[string]any{"vulnerabilityScanConfig": map[string]any{"enabled": on}}
	}
	return body, nil
}

// smRawOp sends body with method to the Secure Source Manager API v1 path.
func (s *sourceManagerCmds) smRawOp(ctx context.Context, method, path string, query url.Values, body any) (*securesourcemanager.Operation, error) {
	op := &securesourcemanager.Operation{}
	if err := s.inv.rawConfigCall(ctx, "https://securesourcemanager.googleapis.com/", method, "v1/"+path, query, body, op); err != nil {
		return nil, err
	}
	return op, nil
}
