package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	compute "google.golang.org/api/compute/v1"
)

// --- compute machine-types list and describe (#2263) ---
//
// After gcloud-python surface/compute/machine_types/.

func (s *computeCmds) initComputeMachineTypes() {
	group := &cobra.Command{
		Use:   "machine-types",
		Short: "Read Compute Engine virtual machine types",
		Long: "Read Compute Engine virtual machine types.\n\n" +
			"For more information about machine types, see " +
			"https://cloud.google.com/compute/docs/machine-types.",
	}
	list := newComputeListCmd(s.inv, "List Compute Engine machine types", machineTypesLister())
	list.Long = "List Compute Engine machine types.\n\n" +
		"OBSOLETE machine types are filtered out by default. Use --filter=\"\" to list all " +
		"machine types, or specify your own --filter to override the default."
	group.AddCommand(list, s.newMachineTypesDescribeCmd())
	s.computeCmd.AddCommand(group)
}

func machineTypesLister() computeLister[*compute.MachineType] {
	return computeLister[*compute.MachineType]{
		noun: "machine types",
		aggregated: func(ctx context.Context, svc *compute.Service, project string) ([]*compute.MachineType, error) {
			var out []*compute.MachineType
			err := svc.MachineTypes.AggregatedList(project).Pages(ctx, func(r *compute.MachineTypeAggregatedList) error {
				for _, k := range sortedScopes(r.Items) {
					out = append(out, r.Items[k].MachineTypes...)
				}
				return nil
			})
			return out, err
		},
		zonalList: func(ctx context.Context, svc *compute.Service, project, zone string) ([]*compute.MachineType, error) {
			var out []*compute.MachineType
			err := svc.MachineTypes.List(project, zone).Pages(ctx, func(r *compute.MachineTypeList) error {
				out = append(out, r.Items...)
				return nil
			})
			return out, err
		},
		location:      func(m *compute.MachineType) (string, string) { return m.Zone, "" },
		selfLink:      func(m *compute.MachineType) string { return m.SelfLink },
		defaultFilter: "deprecated.state!=OBSOLETE",
		tableFormat:   "table(name,zone,cpus,memoryGb,deprecated)",
		tableRow: func(m *compute.MachineType) map[string]any {
			deprecated := ""
			if m.Deprecated != nil {
				deprecated = m.Deprecated.State
			}
			return map[string]any{
				"name":       m.Name,
				"zone":       computeBasename(m.Zone),
				"cpus":       strconv.FormatInt(m.GuestCpus, 10),
				"memoryGb":   computeSize(float64(m.MemoryMb), 1<<20, 1<<30, 2),
				"deprecated": deprecated,
			}
		},
	}
}

// computeSize is gcloud's size() transform with units_in and units_out:
// value scaled from unitsIn to unitsOut bytes, with precision decimals, or
// "0" for zero.
func computeSize(value, unitsIn, unitsOut float64, precision int) string {
	if value == 0 {
		return "0"
	}
	return strconv.FormatFloat(value*unitsIn/unitsOut, 'f', precision, 64)
}

// machineTypeResourceArg is the MACHINE_TYPE argument: zonal machine types.
func machineTypeResourceArg() computeResourceArg {
	return computeResourceArg{collection: "machineTypes", scopes: []computeScopeKind{computeScopeZone}}
}

func (s *computeCmds) newMachineTypesDescribeCmd() *cobra.Command {
	var flags computeScopeFlags
	cmd := &cobra.Command{
		Use:   "describe MACHINE_TYPE",
		Short: "Describe a Compute Engine machine type",
		Long: "Display all data associated with a Compute Engine machine type.\n\n" +
			"Examples:\n  gcloud compute machine-types describe MACHINE-TYPE --zone=us-central1-f",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runMachineTypesDescribe(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVar(&flags.zone, "zone", "", "Zone of the machine type to describe")
	return cmd
}

func (s *computeCmds) runMachineTypesDescribe(cmd *cobra.Command, name string, flags computeScopeFlags) error {
	ref, err := s.resolveComputeRef(name, machineTypeResourceArg(), flags)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	mt, err := svc.MachineTypes.Get(ref.project, ref.location, ref.name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing machine type: %w", err)
	}
	return s.inv.emit(mt)
}
