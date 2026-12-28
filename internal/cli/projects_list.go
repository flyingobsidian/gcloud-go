package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/flyingobsidian/gcloud-go/internal/gfilter"
	"github.com/spf13/cobra"
	crmv1 "google.golang.org/api/cloudresourcemanager/v1"
	crm "google.golang.org/api/cloudresourcemanager/v3"
)

// projectsListBatchSize is gcloud-python's projects_api.List batch_size.
const projectsListBatchSize = 500

type projectListOptions struct {
	folder, org      string
	pageSize, limit  int64
	sortBy           []string
	uri, showDeleted bool
}

// newProjectListCmd is gcloud projects list (#2231). --filter and --format
// are the global flags: the filter is split into a v1 projects.list server
// filter and a client-side remainder as gcloud-python's
// surface/projects/list.py does.
func newProjectListCmd(inv *invocation) *cobra.Command {
	var o projectListOptions
	c := &cobra.Command{
		Use:   "list",
		Short: "List projects accessible by the active account",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			return runProjectList(c.Context(), inv, o)
		},
	}
	c.Flags().StringVar(&o.folder, "folder", "", "List projects under this parent folder")
	c.Flags().StringVar(&o.org, "organization", "", "List projects under this parent organization")
	c.Flags().Int64Var(&o.pageSize, "page-size", 0, "Page size for API pagination")
	c.Flags().Int64Var(&o.limit, "limit", 0, "Maximum number of projects to list (0 = no limit)")
	c.Flags().StringSliceVar(&o.sortBy, "sort-by", nil, "Comma-separated list of resource field keys to sort by")
	c.Flags().BoolVar(&o.uri, "uri", false, "Print resource URIs instead of the default output")
	c.Flags().BoolVar(&o.showDeleted, "show-deleted", false, "Include deleted projects (only when listing under a parent)")
	return c
}

func runProjectList(ctx context.Context, inv *invocation, o projectListOptions) error {
	parent, err := projectParent(o.folder, o.org)
	if err != nil {
		return err
	}

	v := strings.ToLower(inv.flags.verbosity)
	verbose := v == "info" || v == "debug"
	var (
		records      []map[string]any
		clientFilter = inv.flags.filter
		uriPrefix    = "https://cloudresourcemanager.googleapis.com/v1/projects/"
	)
	if parent != "" {
		// Listing under a parent (gcloud alpha's projects_api.ListV3):
		// the v3 API has no filter, so --filter is applied client-side.
		svc, err := inv.clients().CloudResourceManager(ctx)
		if err != nil {
			return err
		}
		serverLimit := o.limit
		if clientFilter != "" {
			serverLimit = 0
		}
		projects, err := listProjectsV3(ctx, svc, parent, o.pageSize, serverLimit, o.showDeleted)
		if err != nil {
			return err
		}
		if records, err = toRecords(projects); err != nil {
			return err
		}
		uriPrefix = "https://cloudresourcemanager.googleapis.com/v3/projects/"
	} else {
		frontend, backend, err := gfilter.Rewrite(clientFilter, projectsListRewriteTerm)
		if err != nil {
			return fmt.Errorf("invalid --filter expression: %w", err)
		}
		clientFilter = frontend
		serverFilter := projectsActiveFilter(backend)
		if verbose {
			fmt.Fprintf(inv.stderr, "INFO: client_filter=\"%s\" server_filter=\"%s\"\n", pyNone(frontend), pyNone(backend))
		}
		// Client-side filtering needs client-side limiting.
		serverLimit := o.limit
		if frontend != "" {
			serverLimit = 0
		}
		svc, err := inv.clients().CloudResourceManagerV1(ctx)
		if err != nil {
			return err
		}
		projects, err := listProjectsV1(ctx, svc, serverFilter, o.pageSize, serverLimit)
		if err != nil {
			return err
		}
		if records, err = toRecords(projects); err != nil {
			return err
		}
	}

	if clientFilter != "" {
		f, err := gfilter.Compile(clientFilter)
		if err != nil {
			return fmt.Errorf("invalid --filter expression: %w", err)
		}
		kept := records[:0]
		for _, r := range records {
			if f.Match(r) {
				kept = append(kept, r)
			}
		}
		records = kept
	}
	sortRecordsBy(records, o.sortBy)
	if o.limit > 0 && int64(len(records)) > o.limit {
		records = records[:o.limit]
	}

	format := inv.flags.format
	if o.uri {
		uris := make([]string, 0, len(records))
		for _, r := range records {
			id := fieldValue(r, "projectId")
			if parent != "" {
				id = path.Base(fieldValue(r, "name"))
			}
			uris = append(uris, uriPrefix+id)
		}
		if format == "" {
			for _, u := range uris {
				fmt.Fprintln(inv.stdout, u)
			}
			return nil
		}
		if format == "json" {
			return emitJSON(inv.stdout, uris)
		}
		return emitFormattedTo(inv.stdout, uris, format)
	}
	switch format {
	case "":
	case "yaml":
		return emitPyYAMLDocuments(inv.stdout, records)
	default:
		return emitFormattedTo(inv.stdout, records, format)
	}
	if verbose {
		fmt.Fprintf(inv.stderr, "INFO: Display format: \"%s\"\n", projectsListFormat)
	}
	if len(records) == 0 {
		fmt.Fprintln(inv.stderr, "Listed 0 items.")
		return nil
	}
	return printProjectsTable(inv, records, parent != "")
}

// projectsListFormat is gcloud-python's command_lib/projects/util.LIST_FORMAT.
const projectsListFormat = `
    table(
      projectId:sort=1,
      name,
      projectNumber,
      tags.environment:label='ENVIRONMENT'
    )
`

// printProjectsTable prints gcloud-python's projects list default format,
// table(projectId:sort=1, name, projectNumber, tags.environment:label=
// 'ENVIRONMENT'). v3 projects (listed under a parent) carry the display
// name in displayName and the number in name.
func printProjectsTable(inv *invocation, records []map[string]any, v3 bool) error {
	rows := make([][]string, 0, len(records))
	for _, r := range records {
		name, number := fieldValue(r, "name"), fieldValue(r, "projectNumber")
		if v3 {
			name, number = fieldValue(r, "displayName"), path.Base(fieldValue(r, "name"))
		}
		rows = append(rows, []string{fieldValue(r, "projectId"), name, number, fieldValue(r, "tags.environment")})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	header := []string{"PROJECT_ID", "NAME", "PROJECT_NUMBER", "ENVIRONMENT"}
	widths := make([]int, len(header))
	for _, row := range append([][]string{header}, rows...) {
		for i, c := range row {
			widths[i] = max(widths[i], len(c))
		}
	}
	for _, row := range append([][]string{header}, rows...) {
		if err := writePadded(inv.stdout, row, widths); err != nil {
			return err
		}
	}
	return nil
}

// projectsListQuoteRE matches values gcloud-python's ListRewriter.Quote
// always quotes.
var projectsListQuoteRE = regexp.MustCompile(`[^-@.\p{L}\p{N}_]`)

// projectsListRewriteTerm is gcloud-python's
// api_lib/cloudresourcemanager/filter_rewrite.ListRewriter.RewriteTerm: it
// maps a --filter term onto the v1 projects.list filter syntax, or returns
// "" for terms the server cannot evaluate.
func projectsListRewriteTerm(key, op, operand string) string {
	if !strings.HasPrefix(key, "labels.") {
		// Support OnePlatform aliases.
		key = strings.ToLower(key)
		switch key {
		case "createtime", "create_time":
			key = "createTime"
		case "lifecyclestate", "lifecycle_state":
			key = "lifecycleState"
		case "projectid", "project_id":
			key = "id"
		case "projectname", "project_name":
			key = "name"
		case "projectnumber", "project_number":
			key = "projectNumber"
		case "id", "name", "parent.id", "parent.type":
		default:
			return ""
		}
	}
	quoted := gfilter.Quote(operand, projectsListQuoteRE.MatchString(operand))
	switch op {
	case ":", "=":
		return key + op + quoted
	case "!=":
		return "NOT (" + key + "=" + quoted + ")"
	}
	return ""
}

// projectsActiveFilter is gcloud-python's
// projects_api._AddActiveProjectFilterIfNotSpecified.
func projectsActiveFilter(filter string) string {
	switch {
	case filter == "":
		return "lifecycleState:ACTIVE"
	case strings.Contains(filter, "lifecycleState"):
		return filter
	}
	return "lifecycleState:ACTIVE AND (" + filter + ")"
}

// errProjectsLimit stops paging once enough projects have been listed.
var errProjectsLimit = errors.New("limit reached")

// listProjectsV1 pages through v1 projects.list with filter. limit caps the
// number of returned projects (0 = no cap).
func listProjectsV1(ctx context.Context, svc *crmv1.Service, filter string, pageSize, limit int64) ([]*crmv1.Project, error) {
	if pageSize <= 0 {
		pageSize = projectsListBatchSize
	}
	if limit > 0 && limit < pageSize {
		pageSize = limit
	}
	all := []*crmv1.Project{}
	err := svc.Projects.List().Filter(filter).PageSize(pageSize).Pages(ctx, func(resp *crmv1.ListProjectsResponse) error {
		all = append(all, resp.Projects...)
		if limit > 0 && int64(len(all)) >= limit {
			return errProjectsLimit
		}
		return nil
	})
	if err != nil && !errors.Is(err, errProjectsLimit) {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	if limit > 0 && int64(len(all)) > limit {
		all = all[:limit]
	}
	return all, nil
}

// listProjectsV3 pages through v3 projects.list under parent. limit caps the
// number of returned projects (0 = no cap).
func listProjectsV3(ctx context.Context, svc *crm.Service, parent string, pageSize, limit int64, showDeleted bool) ([]*crm.Project, error) {
	all := []*crm.Project{}
	call := svc.Projects.List().Parent(parent).ShowDeleted(showDeleted)
	if pageSize > 0 {
		call = call.PageSize(pageSize)
	}
	err := call.Pages(ctx, func(resp *crm.ListProjectsResponse) error {
		all = append(all, resp.Projects...)
		if limit > 0 && int64(len(all)) >= limit {
			return errProjectsLimit
		}
		return nil
	})
	if err != nil && !errors.Is(err, errProjectsLimit) {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	if limit > 0 && int64(len(all)) > limit {
		all = all[:limit]
	}
	return all, nil
}

// pyNone returns s, or "None" as Python prints an unset string.
func pyNone(s string) string {
	if s == "" {
		return "None"
	}
	return s
}

// toRecords converts API resources to their JSON representation.
func toRecords(v any) ([]map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	records := []map[string]any{}
	if err := json.Unmarshal(b, &records); err != nil {
		return nil, err
	}
	return records, nil
}
