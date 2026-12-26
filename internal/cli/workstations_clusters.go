package cli

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
	workstations "google.golang.org/api/workstations/v1"
)

// --- gcloud workstations clusters (#1259) ---
//
// create, describe, list and update use raw REST (#2354): the vendored
// workstations/v1 client lacks consoleBaseUrl (GA in gcloud-python 595.0.0,
// `--console-base-url`), so its typed WorkstationCluster would drop it from
// the --config-file body and from the output.

func (s *workstationsCmds) initWorkstationsClusters() {
	all := []*cobra.Command{
		s.workstationsClCreateCmd, s.workstationsClDeleteCmd,
		s.workstationsClDescribeCmd, s.workstationsClListCmd,
		s.workstationsClUpdateCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagWsClLocation, "location", "", "Location (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagWsClFormat, "format", "", "Output format")
		s.addWsEndpointModeFlag(c)
	}
	s.workstationsClCreateCmd.Flags().StringVar(&s.flagWsClConfigFile, "config-file", "", "YAML/JSON file with the WorkstationCluster body (required)")
	_ = s.workstationsClCreateCmd.MarkFlagRequired("config-file")
	s.workstationsClListCmd.Flags().Int64Var(&s.flagWsClPageSize, "page-size", 0, "Maximum results per page")
	s.workstationsClUpdateCmd.Flags().StringVar(&s.flagWsClConfigFile, "config-file", "", "YAML/JSON file with fields to update (required)")
	_ = s.workstationsClUpdateCmd.MarkFlagRequired("config-file")
	s.workstationsClUpdateCmd.Flags().StringVar(&s.flagWsClUpdateMask, "update-mask", "", "Field mask (defaults to populated fields)")

	s.workstationsClustersCmd.AddCommand(all...)
	s.workstationsCmd.AddCommand(s.workstationsClustersCmd)
}

func (s *workstationsCmds) runWsClCreate(cmd *cobra.Command, args []string) error {
	parent, err := s.wsLocationParent(s.flagWsClLocation)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(s.flagWsClConfigFile, &body); err != nil {
		return err
	}
	rc, err := s.wsRESTClient(parent)
	if err != nil {
		return err
	}
	op := &workstations.Operation{}
	q := url.Values{"workstationClusterId": {args[0]}}
	if err := rc.do(cmd.Context(), http.MethodPost, "/"+parent+"/workstationClusters", q, body, op); err != nil {
		return fmt.Errorf("creating workstation cluster: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Create workstation cluster [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsClFormat)
}

func (s *workstationsCmds) runWsClDelete(cmd *cobra.Command, args []string) error {
	name, err := s.wsClusterName(s.flagWsClLocation, args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, name)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.WorkstationClusters.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting workstation cluster: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Delete workstation cluster [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsClFormat)
}

func (s *workstationsCmds) runWsClDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.wsClusterName(s.flagWsClLocation, args[0])
	if err != nil {
		return err
	}
	rc, err := s.wsRESTClient(name)
	if err != nil {
		return err
	}
	got := map[string]any{}
	if err := rc.do(cmd.Context(), http.MethodGet, "/"+name, nil, nil, &got); err != nil {
		return fmt.Errorf("describing workstation cluster: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagWsClFormat)
}

func (s *workstationsCmds) runWsClList(cmd *cobra.Command, args []string) error {
	parent, err := s.wsLocationParent(s.flagWsClLocation)
	if err != nil {
		return err
	}
	rc, err := s.wsRESTClient(parent)
	if err != nil {
		return err
	}
	var all []map[string]any
	pageToken := ""
	for {
		q := url.Values{}
		if s.flagWsClPageSize > 0 {
			q.Set("pageSize", fmt.Sprint(s.flagWsClPageSize))
		}
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		var resp struct {
			WorkstationClusters []map[string]any `json:"workstationClusters"`
			NextPageToken       string           `json:"nextPageToken"`
		}
		if err := rc.do(cmd.Context(), http.MethodGet, "/"+parent+"/workstationClusters", q, nil, &resp); err != nil {
			return fmt.Errorf("listing workstation clusters: %w", err)
		}
		all = append(all, resp.WorkstationClusters...)
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagWsClFormat)
}

func (s *workstationsCmds) runWsClUpdate(cmd *cobra.Command, args []string) error {
	name, err := s.wsClusterName(s.flagWsClLocation, args[0])
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(s.flagWsClConfigFile, &body); err != nil {
		return err
	}
	body["name"] = name
	mask := s.flagWsClUpdateMask
	if mask == "" {
		mask = joinMask(nonEmptyJSONFields(body))
	}
	rc, err := s.wsRESTClient(name)
	if err != nil {
		return err
	}
	q := url.Values{}
	if mask != "" {
		q.Set("updateMask", mask)
	}
	op := &workstations.Operation{}
	if err := rc.do(cmd.Context(), http.MethodPatch, "/"+name, q, body, op); err != nil {
		return fmt.Errorf("updating workstation cluster: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Update workstation cluster [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsClFormat)
}
