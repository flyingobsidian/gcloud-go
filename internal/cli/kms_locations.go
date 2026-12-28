package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	cloudkms "google.golang.org/api/cloudkms/v1"
)

// --- gcloud kms locations (#1108) ---

func (s *kmsCmds) initKmsLocations() {
	s.kmsLocListCmd.Flags().StringVar(&s.flagKmsLocFormat, "format", "", "Output format")
	s.kmsLocListCmd.Flags().StringVar(&s.flagKmsLocFilter, "filter", "", "Filter expression")
	s.kmsLocListCmd.Flags().Int64Var(&s.flagKmsLocPageSize, "page-size", 0, "Page size")
	s.kmsLocationsCmd.AddCommand(s.kmsLocListCmd)
	s.kmsCmd.AddCommand(s.kmsLocationsCmd)
}

func (s *kmsCmds) runKmsLocList(cmd *cobra.Command, args []string) error {
	project, err := s.inv.project()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().KMS(ctx)
	if err != nil {
		return err
	}
	name := "projects/" + project
	var all []*cloudkms.Location
	token := ""
	for {
		call := svc.Projects.Locations.List(name).Context(ctx)
		if s.flagKmsLocFilter != "" {
			call = call.Filter(s.flagKmsLocFilter)
		}
		if s.flagKmsLocPageSize > 0 {
			call = call.PageSize(s.flagKmsLocPageSize)
		}
		if token != "" {
			call = call.PageToken(token)
		}
		resp, err := call.Do()
		if err != nil {
			return fmt.Errorf("listing locations: %w", err)
		}
		all = append(all, resp.Locations...)
		if resp.NextPageToken == "" {
			break
		}
		token = resp.NextPageToken
	}
	if s.flagKmsLocFormat != "" {
		return emitFormattedTo(s.inv.stdout, all, s.flagKmsLocFormat)
	}
	return emitKmsLocationsTable(s.inv.stdout, s.inv.stderr, all)
}

// kmsLocationsColumns returns the metadata keys of gcloud-python's default
// `kms locations list` columns; HSM_SINGLE_TENANT_AVAILABLE was added in
// 593.0.0 (#2162).
func kmsLocationsColumns() []string {
	return []string{"hsmAvailable", "ekmAvailable", "hsmSingleTenantAvailable"}
}

// emitKmsLocationsTable prints gcloud-python's default table:
// table(locationId, metadata.hsmAvailable, metadata.ekmAvailable,
// metadata.hsmSingleTenantAvailable), with booleans as True/False.
func emitKmsLocationsTable(w, errW io.Writer, all []*cloudkms.Location) error {
	if len(all) == 0 {
		_, err := fmt.Fprintln(errW, "Listed 0 items.")
		return err
	}
	rows := make([]map[string]any, 0, len(all))
	for _, l := range all {
		var md map[string]any
		if len(l.Metadata) > 0 {
			if err := json.Unmarshal(l.Metadata, &md); err != nil {
				return fmt.Errorf("decoding location metadata: %w", err)
			}
		}
		meta := map[string]any{}
		for _, k := range kmsLocationsColumns() {
			if b, ok := md[k].(bool); ok {
				meta[k] = map[bool]string{true: "True", false: "False"}[b]
			}
		}
		rows = append(rows, map[string]any{"locationId": l.LocationId, "metadata": meta})
	}
	return emitFormattedTo(w, rows, "table(locationId, metadata.hsmAvailable, metadata.ekmAvailable, metadata.hsmSingleTenantAvailable)")
}
