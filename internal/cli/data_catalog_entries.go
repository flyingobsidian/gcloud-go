package cli

import (
	"github.com/spf13/cobra"
)

// --- gcloud data-catalog entries (#1504) ---

func (s *dataCatalogCmds) initDataCatalogEntries() {
	scoped := []*cobra.Command{
		s.dcEntriesCreateCmd, s.dcEntriesDeleteCmd, s.dcEntriesDescribeCmd,
		s.dcEntriesListCmd, s.dcEntriesUpdateCmd, s.dcEntriesStarCmd, s.dcEntriesUnstarCmd,
	}
	for _, c := range scoped {
		c.Flags().StringVar(&s.flagDCEntryLocation, "location", "", "Location that owns the entry group (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagDCEntryGroup, "entry-group", "", "Entry group ID (required)")
		_ = c.MarkFlagRequired("entry-group")
		c.Flags().StringVar(&s.flagDCEntryFormat, "format", "", "Output format")
	}
	for _, c := range []*cobra.Command{s.dcEntriesCreateCmd, s.dcEntriesUpdateCmd} {
		c.Flags().StringVar(&s.flagDCEntryConfigFile, "config-file", "",
			"Path to a YAML/JSON file with the Entry body (required)")
		_ = c.MarkFlagRequired("config-file")
	}
	s.dcEntriesUpdateCmd.Flags().StringVar(&s.flagDCEntryUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")
	s.dcEntriesListCmd.Flags().Int64Var(&s.flagDCEntryPageSize, "page-size", 0, "Maximum results per page")

	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryLookupSql, "sql-resource", "", "SQL resource path")
	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryLookupLinked, "linked-resource", "", "Linked resource name")
	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryLookupFQN, "fully-qualified-name", "", "Fully-qualified name")
	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryLookupProject, "project-id", "",
		"Project ID for the resource (for fully-qualified-name lookups)")
	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryLookupLoc, "location-id", "",
		"Location ID for the resource (for fully-qualified-name lookups)")
	s.dcEntriesLookupCmd.Flags().StringVar(&s.flagDCEntryFormat, "format", "", "Output format")

	s.dcEntriesCmd.AddCommand(append(scoped, s.dcEntriesLookupCmd)...)
	s.dataCatalogCmd.AddCommand(s.dcEntriesCmd)
}
