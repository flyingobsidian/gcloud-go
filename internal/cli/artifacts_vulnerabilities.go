package cli

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

// --- gcloud artifacts vulnerabilities (#1086) ---

func (s *artifactsCmds) initArtifactsVulnerabilities() {
	list := s.artifactsVulnerabilitiesListCmd
	list.Flags().StringVar(&s.flagArtVulnListLocation, "location", "",
		"If specified, all requests to Artifact Analysis for occurrences will go to location specified")
	list.Flags().StringVar(&s.flagArtVulnOccurrenceFilter, "occurrence-filter", "",
		"A filter for the occurrences which will be summarized. See link for officially supported filters: "+
			"https://cloud.google.com/container-analysis/docs/os-scanning-automatically#filtering")
	list.Flags().IntVar(&s.flagArtVulnLimit, "limit", 0, "Maximum number of resources to list")
	list.Flags().IntVar(&s.flagArtVulnPageSize, "page-size", 0, "Some services group resource list output into pages")
	list.Flags().StringSliceVar(&s.flagArtVulnSortBy, "sort-by", nil,
		"Comma-separated list of resource field key names to sort by (prefix with ~ to reverse)")
	list.Flags().BoolVar(&s.flagArtVulnURI, "uri", false, "Print a list of resource URIs instead of the default output")

	vex := s.artifactsVulnerabilitiesLoadVexCmd
	vex.Flags().StringVar(&s.flagArtVulnLocation, "location", "", "Repository location (required)")
	vex.Flags().StringVar(&s.flagArtVulnRepository, "repository", "", "Repository name (required)")
	vex.Flags().StringVar(&s.flagArtVulnFormat, "format", "", "Output format")
	_ = vex.MarkFlagRequired("location")
	_ = vex.MarkFlagRequired("repository")
	vex.Flags().StringVar(&s.flagArtVulnConfigFile, "config-file", "",
		"YAML/JSON body with the VEX statement URI (required)")
	_ = vex.MarkFlagRequired("config-file")

	s.artifactsVulnerabilitiesCmd.AddCommand(s.artifactsVulnerabilitiesListCmd, s.artifactsVulnerabilitiesLoadVexCmd)
	s.artifactsCmd.AddCommand(s.artifactsVulnerabilitiesCmd)
}

func (s *artifactsCmds) runArtifactsVulnerabilitiesLoadVex(cmd *cobra.Command, args []string) error {
	project, err := s.inv.project()
	if err != nil {
		return err
	}
	var body map[string]any
	if err := loadYAMLOrJSONInto(s.flagArtVulnConfigFile, &body); err != nil {
		return err
	}
	parent := artRepoParent(project, s.flagArtVulnLocation, s.flagArtVulnRepository)
	var out map[string]any
	if err := s.inv.rest(artifactsRest()).do(cmd.Context(), http.MethodPost, "/"+parent+":loadVex", nil, body, &out); err != nil {
		return fmt.Errorf("loading VEX: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, out, s.flagArtVulnFormat)
}
