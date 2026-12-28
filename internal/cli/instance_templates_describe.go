package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	compute "google.golang.org/api/compute/v1"
)

// --- compute instance-templates describe (#2260) ---
//
// After gcloud-python surface/compute/instance_templates/describe.py (GA):
// the template is global unless --region (or a regional URL) names a
// regional one; the compute/region property is not consulted, since global
// is the default scope.

// instanceTemplateResourceArg is the NAME argument: global or regional
// instance templates, global by default.
func instanceTemplateResourceArg() computeResourceArg {
	global := computeScopeGlobal
	return computeResourceArg{
		collection:   "instanceTemplates",
		scopes:       []computeScopeKind{computeScopeGlobal, computeScopeRegion},
		defaultScope: &global,
	}
}

func (s *computeCmds) newInstanceTemplatesDescribeCmd() *cobra.Command {
	var flags computeScopeFlags
	cmd := &cobra.Command{
		Use:   "describe NAME",
		Short: "Describe a virtual machine instance template",
		Long: "Display all data associated with a Compute Engine virtual machine instance template.\n\n" +
			"Examples:\n  gcloud compute instance-templates describe INSTANCE-TEMPLATE",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runInstanceTemplatesDescribe(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVar(&flags.region, "region", "",
		"Region of the instance template to describe. If not specified, the instance template is global")
	return cmd
}

func (s *computeCmds) runInstanceTemplatesDescribe(cmd *cobra.Command, name string, flags computeScopeFlags) error {
	ref, err := s.resolveComputeRef(name, instanceTemplateResourceArg(), flags)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	var tmpl *compute.InstanceTemplate
	if ref.scope == computeScopeRegion {
		tmpl, err = svc.RegionInstanceTemplates.Get(ref.project, ref.location, ref.name).Context(ctx).Do()
	} else {
		tmpl, err = svc.InstanceTemplates.Get(ref.project, ref.name).Context(ctx).Do()
	}
	if err != nil {
		return fmt.Errorf("describing instance template: %w", err)
	}
	return s.inv.emit(tmpl)
}
