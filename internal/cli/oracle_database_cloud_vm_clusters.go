package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// --- gcloud oracle-database cloud-vm-clusters (#1265) ---

func (s *oracleDatabaseCmds) initOracleDatabaseCloudVmClusters() {
	all := []*cobra.Command{
		s.oracleVmClCreateCmd, s.oracleVmClDeleteCmd,
		s.oracleVmClDescribeCmd, s.oracleVmClListCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagOdbVmClLocation, "location", "", "Location (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagOdbVmClFormat, "format", "", "Output format")
	}
	s.oracleVmClCreateCmd.Flags().StringVar(&s.flagOdbVmClConfigFile, "config-file", "", "YAML/JSON file with cloud VM cluster body (required)")
	_ = s.oracleVmClCreateCmd.MarkFlagRequired("config-file")
	s.oracleVmClListCmd.Flags().Int64Var(&s.flagOdbVmClPageSize, "page-size", 0, "Maximum results per page")
	s.oracleVmClListCmd.Flags().StringVar(&s.flagOdbVmClFilter, "filter", "", "Server-side filter expression")

	s.oracleCloudVmClustersCmd.AddCommand(all...)
	s.oracleDatabaseCmd.AddCommand(s.oracleCloudVmClustersCmd)
}

func (s *oracleDatabaseCmds) oracleVmClName(id string) (string, error) {
	return s.odbResource(s.flagOdbVmClLocation, "cloudVmClusters", id)
}

func (s *oracleDatabaseCmds) runOracleVmClCreate(cmd *cobra.Command, args []string) error {
	return s.odbRawCreate(cmd, odbRawCreateTargets()["cloud-vm-clusters"], s.flagOdbVmClLocation, s.flagOdbVmClConfigFile, s.flagOdbVmClFormat, args[0], "cloud VM cluster")
}

func (s *oracleDatabaseCmds) runOracleVmClDelete(cmd *cobra.Command, args []string) error {
	name, err := s.oracleVmClName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().OracleDatabase(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.CloudVmClusters.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting cloud VM cluster: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Delete cloud VM cluster [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagOdbVmClFormat)
}

func (s *oracleDatabaseCmds) runOracleVmClDescribe(cmd *cobra.Command, args []string) error {
	return s.odbRawDescribe(cmd.Context(), odbRawCreateTargets()["cloud-vm-clusters"], s.flagOdbVmClLocation, args[0], s.flagOdbVmClFormat)
}

func (s *oracleDatabaseCmds) runOracleVmClList(cmd *cobra.Command, args []string) error {
	return s.odbRawListTarget(cmd.Context(), odbRawCreateTargets()["cloud-vm-clusters"], s.flagOdbVmClLocation, s.flagOdbVmClFilter, s.flagOdbVmClPageSize, s.flagOdbVmClFormat)
}
