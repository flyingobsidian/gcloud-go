package cli

import (
	"github.com/spf13/cobra"
)

// --- gcloud data-catalog entry-groups (#1505) ---

func (s *dataCatalogCmds) initDataCatalogEntryGroups() {
	all := []*cobra.Command{
		s.dcEGCreateCmd, s.dcEGDeleteCmd, s.dcEGDescribeCmd, s.dcEGListCmd, s.dcEGUpdateCmd,
		s.dcEGGetIamCmd, s.dcEGSetIamCmd, s.dcEGAddIamCmd, s.dcEGRemoveIamCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagDCEGLocation, "location", "", "Location for the entry group (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagDCEGFormat, "format", "", "Output format")
	}
	for _, c := range []*cobra.Command{s.dcEGCreateCmd, s.dcEGUpdateCmd} {
		c.Flags().StringVar(&s.flagDCEGConfigFile, "config-file", "",
			"Path to a YAML/JSON file with the EntryGroup body (required)")
		_ = c.MarkFlagRequired("config-file")
	}
	s.dcEGUpdateCmd.Flags().StringVar(&s.flagDCEGUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")
	s.dcEGListCmd.Flags().Int64Var(&s.flagDCEGPageSize, "page-size", 0, "Maximum results per page")

	for _, c := range []*cobra.Command{s.dcEGAddIamCmd, s.dcEGRemoveIamCmd} {
		dcIamMemberFlags(c, &s.flagDCEGIamMember, &s.flagDCEGIamRole, &s.flagDCEGIamCondExpr, &s.flagDCEGIamCondT, &s.flagDCEGIamCondD)
	}
	s.dcEGRemoveIamCmd.Flags().BoolVar(&s.flagDCEGIamAllCond, "all", false,
		"Remove the member from all bindings for the role, regardless of condition")

	s.dcEntryGroupsCmd.AddCommand(all...)
	s.dataCatalogCmd.AddCommand(s.dcEntryGroupsCmd)
}
