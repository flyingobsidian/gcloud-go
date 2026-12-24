package cli

import (
	"github.com/spf13/cobra"
)

// --- gcloud data-catalog tag-templates (#1508) ---

func (s *dataCatalogCmds) initDataCatalogTagTemplates() {
	all := []*cobra.Command{
		s.dcTTCreateCmd, s.dcTTDeleteCmd, s.dcTTDescribeCmd, s.dcTTUpdateCmd,
		s.dcTTGetIamCmd, s.dcTTSetIamCmd, s.dcTTAddIamCmd, s.dcTTRemoveIamCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagDCTTLocation, "location", "", "Location for the tag template (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagDCTTFormat, "format", "", "Output format")
	}
	for _, c := range []*cobra.Command{s.dcTTCreateCmd, s.dcTTUpdateCmd} {
		c.Flags().StringVar(&s.flagDCTTConfigFile, "config-file", "",
			"Path to a YAML/JSON file with the TagTemplate body (required)")
		_ = c.MarkFlagRequired("config-file")
	}
	s.dcTTUpdateCmd.Flags().StringVar(&s.flagDCTTUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")
	s.dcTTDeleteCmd.Flags().BoolVar(&s.flagDCTTForce, "force", false, "Force delete even if the template has tags")

	for _, c := range []*cobra.Command{s.dcTTAddIamCmd, s.dcTTRemoveIamCmd} {
		dcIamMemberFlags(c, &s.flagDCTTIamMember, &s.flagDCTTIamRole, &s.flagDCTTIamCondExpr, &s.flagDCTTIamCondT, &s.flagDCTTIamCondD)
	}
	s.dcTTRemoveIamCmd.Flags().BoolVar(&s.flagDCTTIamAllCond, "all", false,
		"Remove the member from all bindings for the role, regardless of condition")

	s.dcTTCmd.AddCommand(all...)
	s.dcTTCmd.AddCommand(s.dcTTFieldsCmd)
	s.dataCatalogCmd.AddCommand(s.dcTTCmd)
}

// --- tag-templates fields subgroup ---

func (s *dataCatalogCmds) initDataCatalogTagTemplates5() {
	all := []*cobra.Command{s.dcTTFieldCreateCmd, s.dcTTFieldDeleteCmd, s.dcTTFieldUpdateCmd, s.dcTTFieldRenameCmd, s.dcTTFieldRenameEnumCmd}
	for _, c := range all {
		c.Flags().StringVar(&s.flagDCTTLocation, "location", "", "Location for the tag template (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagDCTTFieldTemplate, "template", "", "Tag template ID that owns the field (required)")
		_ = c.MarkFlagRequired("template")
		c.Flags().StringVar(&s.flagDCTTFormat, "format", "", "Output format")
	}
	for _, c := range []*cobra.Command{s.dcTTFieldCreateCmd, s.dcTTFieldUpdateCmd} {
		c.Flags().StringVar(&s.flagDCTTFieldConfigFile, "config-file", "",
			"Path to a YAML/JSON file with the TagTemplateField body (required)")
		_ = c.MarkFlagRequired("config-file")
	}
	s.dcTTFieldUpdateCmd.Flags().StringVar(&s.flagDCTTFieldUpdateMask, "update-mask", "",
		"Comma-separated list of fields to update (defaults to every populated field)")
	s.dcTTFieldRenameCmd.Flags().StringVar(&s.flagDCTTFieldNewID, "new-id", "", "New tag template field ID (required)")
	_ = s.dcTTFieldRenameCmd.MarkFlagRequired("new-id")
	s.dcTTFieldRenameEnumCmd.Flags().StringVar(&s.flagDCTTFieldEnumRename, "new-display-name", "",
		"New display name for the enum value (required)")
	_ = s.dcTTFieldRenameEnumCmd.MarkFlagRequired("new-display-name")

	s.dcTTFieldsCmd.AddCommand(all...)
}
