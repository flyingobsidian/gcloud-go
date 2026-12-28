package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// --- compute networks describe and networks subnets describe (#2261) ---

// networkResourceArg is the NAME argument of networks describe.
func networkResourceArg() computeResourceArg {
	return computeResourceArg{collection: "networks", scopes: []computeScopeKind{computeScopeGlobal}}
}

// subnetworkResourceArg is the NAME argument of subnets describe.
func subnetworkResourceArg() computeResourceArg {
	return computeResourceArg{collection: "subnetworks", scopes: []computeScopeKind{computeScopeRegion}}
}

func (s *computeCmds) initNetworksDescribe(subnets *cobra.Command) {
	s.networksCmd.AddCommand(&cobra.Command{
		Use:   "describe NAME",
		Short: "Describe a Compute Engine network",
		Long: "Display all data associated with a Compute Engine network in a project.\n\n" +
			"Examples:\n  gcloud compute networks describe network-name",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runNetworksDescribe(cmd, args[0])
		},
	})

	var flags computeScopeFlags
	var views []string
	describe := &cobra.Command{
		Use:   "describe NAME",
		Short: "Describe a Compute Engine subnetwork",
		Long: "Display all data associated with a Compute Engine subnetwork.\n\n" +
			"Examples:\n  gcloud compute networks subnets describe subnet-1",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runSubnetsDescribe(cmd, args[0], flags, views)
		},
	}
	describe.Flags().StringVar(&flags.region, "region", "", "Region of the subnetwork to describe")
	describe.Flags().StringArrayVar(&views, "view", nil,
		"Specifies the information to include in the output. VIEW must be: with-utilization "+
			"(output includes the IP address utilization data of all subnetwork ranges). Repeatable")
	subnets.AddCommand(describe)
}

func (s *computeCmds) runNetworksDescribe(cmd *cobra.Command, name string) error {
	ref, err := s.resolveComputeRef(name, networkResourceArg(), computeScopeFlags{})
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	network, err := svc.Networks.Get(ref.project, ref.name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing network: %w", err)
	}
	// Like gcloud (networks_utils.AddModesForListFormat), add the subnet and
	// BGP routing modes to the resource; a missing routing mode is omitted.
	b, err := json.Marshal(network)
	if err != nil {
		return err
	}
	var res map[string]any
	if err := json.Unmarshal(b, &res); err != nil {
		return err
	}
	res["x_gcloud_subnet_mode"] = networkSubnetMode(network)
	if mode := networkBGPRoutingMode(network); mode != "" {
		res["x_gcloud_bgp_routing_mode"] = mode
	}
	return s.inv.emit(res)
}

// parseSubnetworkViews converts --view values to API enum names, as gcloud's
// arg_utils.ChoiceToEnumName does, and checks them against the choices.
func parseSubnetworkViews(values []string) ([]string, error) {
	var out []string
	for _, v := range values {
		enum := strings.ToUpper(strings.ReplaceAll(v, "-", "_"))
		if enum != "WITH_UTILIZATION" {
			return nil, fmt.Errorf("argument --view: Invalid choice: '%s'.", v)
		}
		out = append(out, enum)
	}
	return out, nil
}

func (s *computeCmds) runSubnetsDescribe(cmd *cobra.Command, name string, flags computeScopeFlags, viewFlags []string) error {
	views, err := parseSubnetworkViews(viewFlags)
	if err != nil {
		return err
	}
	ref, err := s.resolveComputeRef(name, subnetworkResourceArg(), flags)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	call := svc.Subnetworks.Get(ref.project, ref.location, ref.name).Context(ctx)
	if len(views) > 0 {
		call = call.Views(views...)
	}
	subnet, err := call.Do()
	if err != nil {
		return fmt.Errorf("describing subnetwork: %w", err)
	}
	return s.inv.emit(subnet)
}
