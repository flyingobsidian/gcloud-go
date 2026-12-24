package cli

// --- gcloud data-catalog search (#1506) ---

func (s *dataCatalogCmds) initDataCatalogSearch() {
	s.dataCatalogSearchCmd.Flags().StringVar(&s.flagDCSearchQuery, "query", "", "Search query (alternative to positional arg)")
	s.dataCatalogSearchCmd.Flags().StringSliceVar(&s.flagDCSearchProjects, "include-project-ids", nil, "Projects to include in the search")
	s.dataCatalogSearchCmd.Flags().StringSliceVar(&s.flagDCSearchOrgIds, "include-organization-ids", nil, "Organizations to include in the search")
	s.dataCatalogSearchCmd.Flags().BoolVar(&s.flagDCSearchGCPPublic, "include-gcp-public-datasets", false, "Include Google Cloud public datasets in results")
	s.dataCatalogSearchCmd.Flags().BoolVar(&s.flagDCSearchIncludeTagsPT, "include-public-tag-templates", false, "Deprecated: include public tag templates in results")
	s.dataCatalogSearchCmd.Flags().StringVar(&s.flagDCSearchOrderBy, "order-by", "", "Sort order (default: relevance desc)")
	s.dataCatalogSearchCmd.Flags().Int64Var(&s.flagDCSearchPageSize, "page-size", 0, "Maximum results per page")
	s.dataCatalogSearchCmd.Flags().BoolVar(&s.flagDCSearchAdminSearch, "admin-search", false, "Use searchAll permission on the provided scope")
	s.dataCatalogSearchCmd.Flags().StringVar(&s.flagDCSearchFormat, "format", "", "Output format")

	s.dataCatalogCmd.AddCommand(s.dataCatalogSearchCmd)
}
