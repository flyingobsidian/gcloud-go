package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// --- compute firewall-rules describe (#2262) ---
//
// After gcloud-python surface/compute/firewall_rules/describe.py.

// firewallResourceArg is the NAME argument: global firewall rules.
func firewallResourceArg() computeResourceArg {
	return computeResourceArg{collection: "firewalls", scopes: []computeScopeKind{computeScopeGlobal}}
}

func (s *computeCmds) newFirewallRulesDescribeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "describe NAME",
		Short: "Describe a Compute Engine firewall rule",
		Long: "Display all data associated with a Compute Engine firewall rule in a project.\n\n" +
			"Examples:\n  gcloud compute firewall-rules describe my-firewall-rule",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runFirewallRulesDescribe(cmd, args[0])
		},
	}
}

func (s *computeCmds) runFirewallRulesDescribe(cmd *cobra.Command, name string) error {
	ref, err := s.resolveComputeRef(name, firewallResourceArg(), computeScopeFlags{})
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	rule, err := svc.Firewalls.Get(ref.project, ref.name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing firewall rule: %w", err)
	}
	return s.inv.emit(rule)
}
