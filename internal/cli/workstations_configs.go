package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
	workstations "google.golang.org/api/workstations/v1"
)

// --- gcloud workstations configs (#1260) ---
//
// configs create and update send the --config-file body with raw REST
// (#2174): the vendored workstations/v1 client lacks fields gcloud-python
// sets, such as persistentDirectories[].gceHd.provisionedIops and
// provisionedThroughput (GA in 593.0.0) and boostConfigs[].enableAutomaticFailover,
// and its typed WorkstationConfig would drop them.

func (s *workstationsCmds) initWorkstationsConfigs() {
	all := []*cobra.Command{
		s.workstationsCfgCreateCmd, s.workstationsCfgDeleteCmd,
		s.workstationsCfgDescribeCmd, s.workstationsCfgListCmd,
		s.workstationsCfgUpdateCmd, s.workstationsCfgGetIamCmd,
		s.workstationsCfgSetIamCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagWsCfgLocation, "location", "", "Location (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagWsCfgCluster, "cluster", "", "Workstation cluster (required)")
		_ = c.MarkFlagRequired("cluster")
		c.Flags().StringVar(&s.flagWsCfgFormat, "format", "", "Output format")
		s.addWsEndpointModeFlag(c)
	}
	s.workstationsCfgCreateCmd.Flags().StringVar(&s.flagWsCfgConfigFile, "config-file", "", "YAML/JSON file with the WorkstationConfig body (required)")
	_ = s.workstationsCfgCreateCmd.MarkFlagRequired("config-file")
	s.workstationsCfgListCmd.Flags().Int64Var(&s.flagWsCfgPageSize, "page-size", 0, "Maximum results per page")
	s.workstationsCfgUpdateCmd.Flags().StringVar(&s.flagWsCfgConfigFile, "config-file", "", "YAML/JSON file with fields to update (required)")
	_ = s.workstationsCfgUpdateCmd.MarkFlagRequired("config-file")
	s.workstationsCfgUpdateCmd.Flags().StringVar(&s.flagWsCfgUpdateMask, "update-mask", "", "Field mask (defaults to populated fields)")

	s.workstationsConfigsCmd.AddCommand(all...)
	s.workstationsCmd.AddCommand(s.workstationsConfigsCmd)
}

func (s *workstationsCmds) runWsCfgCreate(cmd *cobra.Command, args []string) error {
	parent, err := s.wsClusterName(s.flagWsCfgLocation, s.flagWsCfgCluster)
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(s.flagWsCfgConfigFile, &body); err != nil {
		return err
	}
	rc, err := s.wsRESTClient(parent)
	if err != nil {
		return err
	}
	op := &workstations.Operation{}
	q := url.Values{"workstationConfigId": {args[0]}}
	if err := rc.do(cmd.Context(), http.MethodPost, "/"+parent+"/workstationConfigs", q, body, op); err != nil {
		return fmt.Errorf("creating workstation configuration: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Create workstation configuration [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgDelete(cmd *cobra.Command, args []string) error {
	name, err := s.wsConfigName(s.flagWsCfgLocation, s.flagWsCfgCluster, args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, name)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.WorkstationClusters.WorkstationConfigs.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting workstation configuration: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Delete workstation configuration [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.wsConfigName(s.flagWsCfgLocation, s.flagWsCfgCluster, args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, name)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.WorkstationClusters.WorkstationConfigs.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing workstation configuration: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgList(cmd *cobra.Command, args []string) error {
	parent, err := s.wsClusterName(s.flagWsCfgLocation, s.flagWsCfgCluster)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, parent)
	if err != nil {
		return err
	}
	var all []*workstations.WorkstationConfig
	pageToken := ""
	for {
		call := svc.Projects.Locations.WorkstationClusters.WorkstationConfigs.List(parent).Context(ctx)
		if s.flagWsCfgPageSize > 0 {
			call = call.PageSize(s.flagWsCfgPageSize)
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Do()
		if err != nil {
			return fmt.Errorf("listing workstation configurations: %w", err)
		}
		all = append(all, resp.WorkstationConfigs...)
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgUpdate(cmd *cobra.Command, args []string) error {
	name, err := s.wsConfigName(s.flagWsCfgLocation, s.flagWsCfgCluster, args[0])
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(s.flagWsCfgConfigFile, &body); err != nil {
		return err
	}
	body["name"] = name
	mask := s.flagWsCfgUpdateMask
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
		return fmt.Errorf("updating workstation configuration: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Update workstation configuration [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgGetIam(cmd *cobra.Command, args []string) error {
	name, err := s.wsConfigName(s.flagWsCfgLocation, s.flagWsCfgCluster, args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, name)
	if err != nil {
		return err
	}
	policy, err := svc.Projects.Locations.WorkstationClusters.WorkstationConfigs.GetIamPolicy(name).OptionsRequestedPolicyVersion(3).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("getting IAM policy: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, policy, s.flagWsCfgFormat)
}

func (s *workstationsCmds) runWsCfgSetIam(cmd *cobra.Command, args []string) error {
	name, err := s.wsConfigName(s.flagWsCfgLocation, s.flagWsCfgCluster, args[0])
	if err != nil {
		return err
	}
	policy := &workstations.Policy{}
	if err := loadYAMLOrJSONInto(args[1], policy); err != nil {
		return err
	}
	policy.Version = 3
	ctx := cmd.Context()
	svc, err := s.wsService(ctx, name)
	if err != nil {
		return err
	}
	updated, err := svc.Projects.Locations.WorkstationClusters.WorkstationConfigs.SetIamPolicy(name, &workstations.SetIamPolicyRequest{Policy: policy}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("setting IAM policy: %w", err)
	}
	fmt.Fprintf(s.inv.stderr, "Updated IAM policy for workstation configuration [%s].\n", args[0])
	return emitFormattedTo(s.inv.stdout, updated, s.flagWsCfgFormat)
}

// wsRESTClient returns a REST client for the workstations v1 API at the
// api_endpoint_overrides/workstations property, else the endpoint
// --endpoint-mode selects for the location of resource.
func (s *workstationsCmds) wsRESTClient(resource string) (*restClient, error) {
	base, err := s.inv.env.Property("api_endpoint_overrides", "workstations")
	if err != nil {
		return nil, err
	}
	if base == "" {
		location := ""
		if parts := strings.Split(resource, "/"); len(parts) >= 4 && parts[2] == "locations" {
			location = parts[3]
		}
		if base, err = s.wsEndpoint(location); err != nil {
			return nil, err
		}
	}
	if base == "" {
		base = "https://workstations.googleapis.com/"
	}
	return s.inv.restClient(strings.TrimRight(base, "/") + "/v1"), nil
}
