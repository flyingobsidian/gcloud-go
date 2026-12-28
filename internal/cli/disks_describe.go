package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	compute "google.golang.org/api/compute/v1"
)

// --- compute disks describe (#2259) ---
//
// After gcloud-python surface/compute/disks/describe.py: the disk is zonal
// or regional, chosen by --zone/--region, a resource URL, or the
// compute/zone then compute/region properties.

// diskResourceArg is the DISK_NAME argument: zonal or regional disks.
func diskResourceArg() computeResourceArg {
	return computeResourceArg{
		collection: "disks",
		scopes:     []computeScopeKind{computeScopeZone, computeScopeRegion},
	}
}

func (s *computeCmds) initDisksDescribe() {
	var flags computeScopeFlags
	cmd := &cobra.Command{
		Use:   "describe DISK_NAME",
		Short: "Describe a Compute Engine disk",
		Long: "Display all data associated with a Compute Engine disk in a project.\n\n" +
			"Examples:\n  gcloud compute disks describe my-disk --zone=us-east1-a",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.runDisksDescribe(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVar(&flags.zone, "zone", "", "Zone of the disk to describe")
	cmd.Flags().StringVar(&flags.region, "region", "", "Region of the disk to describe")
	cmd.MarkFlagsMutuallyExclusive("zone", "region")
	s.disksCmd.AddCommand(cmd)
}

func (s *computeCmds) runDisksDescribe(cmd *cobra.Command, name string, flags computeScopeFlags) error {
	ref, err := s.resolveComputeRef(name, diskResourceArg(), flags)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().Compute(ctx)
	if err != nil {
		return err
	}
	var disk *compute.Disk
	if ref.scope == computeScopeZone {
		disk, err = svc.Disks.Get(ref.project, ref.location, ref.name).Context(ctx).Do()
	} else {
		disk, err = svc.RegionDisks.Get(ref.project, ref.location, ref.name).Context(ctx).Do()
	}
	if err != nil {
		return fmt.Errorf("describing disk: %w", err)
	}
	return s.inv.emit(disk)
}
