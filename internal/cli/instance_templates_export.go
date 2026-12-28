package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	compute "google.golang.org/api/compute/v1"
)

// --- compute instance-templates export|import (#2177) ---
//
// After gcloud-python 590.0.0 surface/compute/instance_templates/export.py
// and import.py: the template is global unless --region (or a regional URL)
// names a regional one. export writes the template as YAML, without the
// fields the compute v1 InstanceTemplate export schema disallows; import
// validates YAML against that schema, sets the name from the argument and
// inserts the template (it never updates an existing one).

// instanceTemplateIOFlags are the scope flags of export and import.
type instanceTemplateIOFlags struct {
	global bool
	computeScopeFlags
}

func addInstanceTemplateIOScopeFlags(cmd *cobra.Command, f *instanceTemplateIOFlags, verb string) {
	cmd.Flags().BoolVar(&f.global, "global", false,
		fmt.Sprintf("If set, the instance template to %s is global", verb))
	cmd.Flags().StringVar(&f.region, "region", "",
		fmt.Sprintf("Region of the instance template to %s. If not specified, the instance template is global", verb))
}

// resolve returns the template's ref, rejecting --global with --region as
// gcloud's mutually exclusive scope group does.
func (f instanceTemplateIOFlags) resolve(s *computeCmds, name string) (computeRef, error) {
	if f.global && f.region != "" {
		return computeRef{}, fmt.Errorf("argument --global: At most one of --global | --region can be specified.")
	}
	return s.resolveComputeRef(name, instanceTemplateResourceArg(), f.computeScopeFlags)
}

func (s *computeCmds) newInstanceTemplatesExportCmd() *cobra.Command {
	var flags instanceTemplateIOFlags
	var destination string
	cmd := &cobra.Command{
		Use:   "export NAME",
		Short: "Export an instance template",
		Long: "Exports an instance template's configuration to a file. This configuration can be imported at a later time.\n\n" +
			"Examples:\n  gcloud compute instance-templates export my-template --destination=my-template.yaml",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runInstanceTemplatesExport(cmd, args[0], flags, destination)
		},
	}
	addInstanceTemplateIOScopeFlags(cmd, &flags, "export")
	cmd.Flags().StringVar(&destination, "destination", "",
		"Path to a YAML file where the configuration will be exported. Alternatively, you may omit this flag to write to standard output")
	return cmd
}

func (s *computeCmds) runInstanceTemplatesExport(cmd *cobra.Command, name string, flags instanceTemplateIOFlags, destination string) error {
	ref, err := flags.resolve(s, name)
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
		return fmt.Errorf("exporting instance template: %w", err)
	}
	exported, warnings, err := exportResource(tmpl, "compute", "v1", "InstanceTemplate")
	if err != nil {
		return err
	}
	for _, w := range warnings {
		fmt.Fprintf(s.inv.stderr, "WARNING: %s\n", w)
	}
	if destination == "" {
		return emitPyYAML(s.inv.stdout, exported)
	}
	f, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("creating destination: %w", err)
	}
	if err := emitPyYAML(f, exported); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func (s *computeCmds) newInstanceTemplatesImportCmd() *cobra.Command {
	var flags instanceTemplateIOFlags
	var source string
	cmd := &cobra.Command{
		Use:   "import NAME",
		Short: "Import an instance template",
		Long: "Imports an instance template's configuration from a file.\n\n" +
			"Examples:\n  gcloud compute instance-templates import my-template --source=my-template.yaml",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runInstanceTemplatesImport(cmd, args[0], flags, source)
		},
	}
	addInstanceTemplateIOScopeFlags(cmd, &flags, "import")
	cmd.Flags().StringVar(&source, "source", "",
		"Path to a YAML file containing configuration export data. Alternatively, you may omit this flag to read from standard input")
	return cmd
}

func (s *computeCmds) runInstanceTemplatesImport(cmd *cobra.Command, name string, flags instanceTemplateIOFlags, source string) error {
	ref, err := flags.resolve(s, name)
	if err != nil {
		return err
	}
	var data []byte
	if source == "" || source == "-" {
		data, err = io.ReadAll(s.inv.stdin)
	} else {
		data, err = os.ReadFile(source)
	}
	if err != nil {
		return fmt.Errorf("reading --source: %w", err)
	}
	tmpl := &compute.InstanceTemplate{}
	if err := importResource(data, tmpl, "compute", "v1", "InstanceTemplate"); err != nil {
		return err
	}
	tmpl.Name = ref.name
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	var created *compute.InstanceTemplate
	if ref.scope == computeScopeRegion {
		op, err := svc.RegionInstanceTemplates.Insert(ref.project, ref.location, tmpl).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("importing instance template: %w", err)
		}
		if err := waitForRegionOp(ctx, svc, ref.project, ref.location, op.Name); err != nil {
			return err
		}
		created, err = svc.RegionInstanceTemplates.Get(ref.project, ref.location, ref.name).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("importing instance template: %w", err)
		}
	} else {
		op, err := svc.InstanceTemplates.Insert(ref.project, tmpl).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("importing instance template: %w", err)
		}
		if err := waitForGlobalOp(ctx, svc, ref.project, op.Name); err != nil {
			return err
		}
		created, err = svc.InstanceTemplates.Get(ref.project, ref.name).Context(ctx).Do()
		if err != nil {
			return fmt.Errorf("importing instance template: %w", err)
		}
	}
	// Python returns MakeRequests' list of resources, which the default
	// YAML printer writes as one "---" document per resource.
	if s.inv.flags.format != "" {
		return s.inv.emit([]*compute.InstanceTemplate{created})
	}
	b, err := json.Marshal(created)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	return emitPyYAMLDocuments(s.inv.stdout, []map[string]any{m})
}
