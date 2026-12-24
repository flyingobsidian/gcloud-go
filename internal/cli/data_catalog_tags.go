package cli

import (
	"github.com/spf13/cobra"
)

// --- gcloud data-catalog tags (#1507) ---

func (s *dataCatalogCmds) initDataCatalogTags() {
	all := []*cobra.Command{s.dcTagCreateCmd, s.dcTagDeleteCmd, s.dcTagListCmd, s.dcTagUpdateCmd}
	for _, c := range all {
		c.Flags().StringVar(&s.flagDCTagLocation, "location", "", "Location that owns the entry group (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagDCTagEntryGroup, "entry-group", "", "Entry group ID (required)")
		_ = c.MarkFlagRequired("entry-group")
		c.Flags().StringVar(&s.flagDCTagEntry, "entry", "",
			"Entry ID (omit to attach the tag to the entry group itself)")
		c.Flags().StringVar(&s.flagDCTagFormat, "format", "", "Output format")
	}
	for _, c := range []*cobra.Command{s.dcTagCreateCmd, s.dcTagUpdateCmd} {
		c.Flags().StringVar(&s.flagDCTagConfigFile, "config-file", "",
			"Path to a YAML/JSON file with the Tag body (required)")
		_ = c.MarkFlagRequired("config-file")
	}
	s.dcTagUpdateCmd.Flags().StringVar(&s.flagDCTagUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")
	s.dcTagListCmd.Flags().Int64Var(&s.flagDCTagPageSize, "page-size", 0, "Maximum results per page")

	s.dcTagsCmd.AddCommand(all...)
	s.dataCatalogCmd.AddCommand(s.dcTagsCmd)
}
