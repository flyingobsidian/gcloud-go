package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	securesourcemanager "google.golang.org/api/securesourcemanager/v1"
	"gopkg.in/yaml.v3"
)

// --- gcloud source-manager branch-rules, hooks, issues (and issues
// comments), pull-requests (and pull-requests comments) (#2377) ---
//
// gcloud-python 595.0.0 promoted these groups to GA. Like `repos
// create|update`, they send and read resources as JSON objects through
// rawConfigCall, so every field the API returns is kept.

const smEndpoint = "https://securesourcemanager.googleapis.com/"

// smKind describes one resource type: its gcloud-python concept name (used
// in errors), the noun of its wait messages, its collection below its parent
// and the attribute flags of its parents below the repository.
type smKind struct {
	concept    string // e.g. "branch_rule"
	noun       string // e.g. "branch rule"
	collection string // e.g. "branchRules"
	positional string // e.g. "BRANCH_RULE"
	parent     *smKind
	flag       string // the attribute flag naming this kind as a parent, e.g. "issue"
}

func smRepositoryKind() *smKind {
	return &smKind{concept: "repository", noun: "repository", collection: "repositories", positional: "REPOSITORY", flag: "repository"}
}

func smBranchRuleKind() *smKind {
	return &smKind{concept: "branch_rule", noun: "branch rule", collection: "branchRules", positional: "BRANCH_RULE", parent: smRepositoryKind()}
}

func smHookKind() *smKind {
	return &smKind{concept: "hook", noun: "hook", collection: "hooks", positional: "HOOK", parent: smRepositoryKind()}
}

func smIssueKind() *smKind {
	return &smKind{concept: "issue", noun: "issue", collection: "issues", positional: "ISSUE", parent: smRepositoryKind(), flag: "issue"}
}

func smIssueComKind() *smKind {
	return &smKind{concept: "issue_comment", noun: "issue comment", collection: "issueComments", positional: "ISSUE_COMMENT", parent: smIssueKind()}
}

func smPullRequestKind() *smKind {
	return &smKind{concept: "pull_request", noun: "pull request", collection: "pullRequests", positional: "PULL_REQUEST", parent: smRepositoryKind(), flag: "pull-request"}
}

func smPRComKind() *smKind {
	return &smKind{concept: "pull_request_comment", noun: "pull request comment", collection: "pullRequestComments", positional: "PULL_REQUEST_COMMENT", parent: smPullRequestKind()}
}

// smResFlags holds a command's resource attribute flags.
type smResFlags struct {
	region, repository, issue, pullRequest string
	async                                  bool
}

func (f *smResFlags) attr(flag string) string {
	switch flag {
	case "repository":
		return f.repository
	case "issue":
		return f.issue
	case "pull-request":
		return f.pullRequest
	}
	return ""
}

// add registers --region and the parent attribute flags of k (k's own flag
// too when self).
func (f *smResFlags) add(c *cobra.Command, k *smKind, self bool) {
	c.Flags().StringVar(&f.region, "region", "", "Secure Source Manager location.")
	start := k.parent
	if self {
		start = k
	}
	for p := start; p != nil; p = p.parent {
		switch p.flag {
		case "repository":
			c.Flags().StringVar(&f.repository, "repository", "", "Secure Source Manager repository.")
		case "issue":
			c.Flags().StringVar(&f.issue, "issue", "", "Secure Source Manager issue.")
		case "pull-request":
			c.Flags().StringVar(&f.pullRequest, "pull-request", "", "Secure Source Manager pull request.")
		}
	}
}

func (f *smResFlags) addAsync(c *cobra.Command) {
	c.Flags().BoolVar(&f.async, "async", false, "Return immediately, without waiting for the operation in progress to complete.")
}

// smNotSpecified is gcloud-python's error for a resource argument with a
// missing attribute.
func smNotSpecified(concept, arg, attr string) error {
	return verbatimErrorf("Error parsing [%s].\nThe [%s] resource is not properly specified.\n"+
		"Failed to find attribute [%s]. The attribute can be set in the following ways:\n"+
		"- provide the argument `%s` on the command line with a fully specified name\n"+
		"- provide the argument `--%s` on the command line", concept, concept, attr, arg, attr)
}

// name resolves the resource of kind k called id (a full name, or an ID with
// the attribute flags). arg is how the anchor is given (`ISSUE` or
// `--issue`).
func (s *sourceManagerCmds) smName(k *smKind, id, arg string, f *smResFlags) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	if f.region == "" {
		return "", smNotSpecified(k.concept, arg, "region")
	}
	var chain []*smKind
	for p := k.parent; p != nil; p = p.parent {
		chain = append([]*smKind{p}, chain...)
	}
	project, err := s.inv.project()
	if err != nil {
		return "", err
	}
	name := smParent(project, f.region)
	for _, p := range chain {
		v := f.attr(p.flag)
		if v == "" {
			return "", smNotSpecified(k.concept, arg, p.flag)
		}
		name += "/" + p.collection + "/" + v
	}
	return name + "/" + k.collection + "/" + id, nil
}

// anchorName resolves a resource given by its own attribute flag (`issues
// create --repository`).
func (s *sourceManagerCmds) smAnchorName(k *smKind, f *smResFlags) (string, error) {
	v := f.attr(k.flag)
	if v == "" {
		return "", verbatimErrorf("argument --%s: Must be specified.", k.flag)
	}
	return s.smName(k, v, "--"+k.flag, f)
}

func (s *sourceManagerCmds) smCall(ctx context.Context, method, name string, query url.Values, body, out any) error {
	return s.inv.rawConfigCall(ctx, smEndpoint, method, "v1/"+name, query, body, out)
}

func (s *sourceManagerCmds) smCallOp(ctx context.Context, method, name string, query url.Values, body any) (*securesourcemanager.Operation, error) {
	op := &securesourcemanager.Operation{}
	if err := s.smCall(ctx, method, name, query, body, op); err != nil {
		return nil, err
	}
	return op, nil
}

// smOpResult is GetOperationResult: the response of an operation that is
// already done, or else the result of waiting for it with message. With
// hasResult the result is the resource the response names (fetched again,
// as CloudOperationPoller does); otherwise it is the response.
func (s *sourceManagerCmds) smOpResult(ctx context.Context, op *securesourcemanager.Operation, message string, hasResult bool) (map[string]any, error) {
	if op.Done || op.Name == "" {
		if op.Error != nil {
			fmt.Fprintf(s.inv.stderr, "ERROR: Operation failed: %s\n", apitoolsStatusRepr(op.Error.Code, op.Error.Message, op.Error.Details))
			if op.Error.Message != "" {
				return nil, verbatimErrorf("%s", op.Error.Message)
			}
			return nil, verbatimErrorf("%s", apitoolsStatusRepr(op.Error.Code, op.Error.Message, op.Error.Details))
		}
		return smDecode(op.Response), nil
	}
	fmt.Fprintf(s.inv.stderr, "%s...", message)
	interval := time.Second
	for !op.Done {
		select {
		case <-ctx.Done():
			fmt.Fprintln(s.inv.stderr, "failed.")
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		if interval *= 2; interval > 10*time.Second {
			interval = 10 * time.Second
		}
		got := &securesourcemanager.Operation{}
		if err := s.smCall(ctx, http.MethodGet, op.Name, nil, nil, got); err != nil {
			fmt.Fprintln(s.inv.stderr, "failed.")
			return nil, fmt.Errorf("polling operation %s: %w", op.Name, err)
		}
		op = got
	}
	if op.Error != nil {
		fmt.Fprintln(s.inv.stderr, "failed.")
		return nil, newOperationError(op.Error)
	}
	fmt.Fprintln(s.inv.stderr, "done.")
	resp := smDecode(op.Response)
	if !hasResult {
		return resp, nil
	}
	name, _ := resp["name"].(string)
	got := map[string]any{}
	if err := s.smCall(ctx, http.MethodGet, name, nil, nil, &got); err != nil {
		return nil, err
	}
	return got, nil
}

func smDecode(raw []byte) map[string]any {
	m := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &m)
	}
	return m
}

// smEmit prints a command's result: nothing for an empty response (such as
// google.protobuf.Empty), else v in the --format output format.
func (s *sourceManagerCmds) smEmit(v map[string]any) error {
	if len(v) == 0 || (len(v) == 1 && v["@type"] != nil) {
		return nil
	}
	return emitFormattedTo(s.inv.stdout, v, s.inv.flags.format)
}

// smMutation describes how a mutating command reports itself.
type smMutation struct {
	wait      string // the wait message, e.g. "Waiting for hook to be created"
	asyncMsg  string // printed with --async
	doneMsg   string // printed when done ("" for none)
	hasResult bool
	// doneFromResult, when set, returns doneMsg from the result (for
	// creates whose resource name the server assigns).
	doneFromResult func(result map[string]any) string
}

// smFinish completes a mutation started by op.
func (s *sourceManagerCmds) smFinish(ctx context.Context, op *securesourcemanager.Operation, async bool, m smMutation) error {
	if async {
		fmt.Fprintln(s.inv.stderr, m.asyncMsg)
		return emitFormattedTo(s.inv.stdout, op, s.inv.flags.format)
	}
	result, err := s.smOpResult(ctx, op, m.wait, m.hasResult)
	if err != nil {
		return err
	}
	msg := m.doneMsg
	if m.doneFromResult != nil {
		msg = m.doneFromResult(result)
	}
	if msg != "" {
		fmt.Fprintln(s.inv.stderr, msg)
	}
	return s.smEmit(result)
}

// smCreatedFromResult is log.CreatedResource(GetResourceNameFromResponse).
func smCreatedFromResult(result map[string]any) string {
	if name, _ := result["name"].(string); name != "" {
		return "Created [" + name + "]."
	}
	return ""
}

func smCreated(name string) smMutation {
	return smMutation{asyncMsg: "Create request issued for [" + name + "].", doneMsg: "Created [" + name + "].", hasResult: true}
}

func smUpdated(name string) smMutation {
	return smMutation{asyncMsg: "Update request issued for [" + name + "].", doneMsg: "Updated [" + name + "].", hasResult: true}
}

func smDeleted(name string) smMutation {
	return smMutation{asyncMsg: "Delete request issued for [" + name + "].", doneMsg: "Deleted [" + name + "]."}
}

// smAction is the custom-verb mutation message pattern ("Close request
// issued for [NAME]." / "Close request completed for [NAME].").
func smAction(verb, name string, hasResult bool) smMutation {
	return smMutation{asyncMsg: verb + " request issued for [" + name + "].",
		doneMsg: verb + " request completed for [" + name + "].", hasResult: hasResult}
}

// smAddTriBool registers --NAME and --no-NAME (arg_parsers.StoreTrueFalseAction).
func smAddTriBool(c *cobra.Command, name, help string) {
	c.Flags().Bool(name, false, help)
	c.Flags().Bool("no-"+name, false, "")
	_ = c.Flags().MarkHidden("no-" + name)
}

// smTriBool returns whether --NAME or --no-NAME was given, and its value.
func smTriBool(cmd *cobra.Command, name string) (set, value bool) {
	if cmd.Flags().Changed("no-" + name) {
		return true, false
	}
	if cmd.Flags().Changed(name) {
		v, _ := cmd.Flags().GetBool(name)
		return true, v
	}
	return false, false
}

func smMinimumArgs(flags []string, message string) error {
	if message != "" {
		message = ": " + message
	}
	return verbatimErrorf("One of [%s] must be supplied%s.", strings.Join(flags, ", "), message)
}

// --- generic commands ---

// smDescribeCmd is the declarative describe command of k.
func (s *sourceManagerCmds) smDescribeCmd(k *smKind) *cobra.Command {
	f := &smResFlags{}
	c := &cobra.Command{
		Use: "describe " + k.positional, Short: "Describe a Secure Source Manager " + k.noun,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			got := map[string]any{}
			if err := s.smCall(cmd.Context(), http.MethodGet, name, nil, nil, &got); err != nil {
				return err
			}
			return emitFormattedTo(s.inv.stdout, got, s.inv.flags.format)
		},
	}
	f.add(c, k, false)
	return c
}

// smDeleteCmd is the delete command of k.
func (s *sourceManagerCmds) smDeleteCmd(k *smKind) *cobra.Command {
	f := &smResFlags{}
	c := &cobra.Command{
		Use: "delete " + k.positional, Short: "Delete a Secure Source Manager " + k.noun,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodDelete, name, nil, nil)
			if err != nil {
				return err
			}
			m := smDeleted(name)
			m.wait = "Waiting for " + k.noun + " to be deleted"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	return c
}

// smListTable is a default list table: the column keys (whose snake case is
// the heading) and the row projection.
type smListTable struct {
	columns []string
	row     func(r map[string]any) map[string]any
}

// smListFlags holds the list flags of gcloud-python's declarative lists.
type smListFlags struct {
	limit, pageSize int64
	sortBy          []string
	uri             bool
}

func (l *smListFlags) add(c *cobra.Command) {
	c.Flags().Int64Var(&l.limit, "limit", 0, "Maximum number of resources to list")
	c.Flags().Int64Var(&l.pageSize, "page-size", 0, "Some services group resource list output into pages")
	c.Flags().StringSliceVar(&l.sortBy, "sort-by", nil, "Comma-separated list of resource field key names to sort by")
	c.Flags().BoolVar(&l.uri, "uri", false, "Print a list of resource URIs instead of the default output")
}

// smListCmd lists k below its parent, given by the parent's attribute flag.
func (s *sourceManagerCmds) smListCmd(k *smKind, table *smListTable) *cobra.Command {
	f := &smResFlags{}
	l := &smListFlags{}
	c := &cobra.Command{
		Use: "list", Short: "List Secure Source Manager " + k.noun + "s",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			parent, err := s.smAnchorName(k.parent, f)
			if err != nil {
				return err
			}
			q := url.Values{}
			if l.pageSize > 0 {
				q.Set("pageSize", fmt.Sprint(l.pageSize))
			}
			items, err := s.inv.rawList(cmd.Context(), smEndpoint, "v1/"+parent+"/"+k.collection, q, k.collection)
			if err != nil {
				return err
			}
			return s.smEmitList(items, table, "name", l)
		},
	}
	f.add(c, k, false)
	l.add(c)
	return c
}

// smEmitList applies --filter, --sort-by and --limit, then prints the
// records: the default table if there is one and no --format, or as
// emitRESTList does.
func (s *sourceManagerCmds) smEmitList(items []map[string]any, table *smListTable, uriField string, l *smListFlags) error {
	if table == nil || s.inv.flags.format != "" || l.uri {
		return s.inv.emitRESTList(newRESTClient(smEndpoint+"v1"), items, l.sortBy, int(l.limit), l.uri)
	}
	records, err := filterRecords(items, s.inv.flags.filter)
	if err != nil {
		return err
	}
	rows := make([]map[string]any, 0, len(records))
	for _, r := range records {
		rows = append(rows, table.row(r))
	}
	// The table's first column is its sort key (sort=1); --sort-by applies
	// after it.
	sort.SliceStable(rows, func(a, b int) bool {
		return fieldValue(rows[a], table.columns[0]) < fieldValue(rows[b], table.columns[0])
	})
	sortRecordsBy(rows, l.sortBy)
	if l.limit > 0 && int64(len(rows)) > l.limit {
		rows = rows[:l.limit]
	}
	if len(rows) == 0 {
		fmt.Fprintln(s.inv.stderr, "Listed 0 items.")
		return nil
	}
	return emitTable(s.inv.stdout, rows, table.columns)
}

// smDate is gcloud's date() transform.
func smDate(v any) string {
	ts, _ := v.(string)
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return ""
	}
	return t.Format("2006-01-02T15:04:05")
}

// smSegment3 is name.segment(3), the location of a resource name.
func smSegment3(r map[string]any) string {
	name, _ := r["name"].(string)
	if parts := strings.Split(name, "/"); len(parts) > 3 {
		return parts[3]
	}
	return ""
}

func smBasename(r map[string]any) string {
	name, _ := r["name"].(string)
	return path.Base(name)
}

func smString(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func smIDTable(idLabel string, cols []string, extra func(r map[string]any, row map[string]any)) *smListTable {
	return &smListTable{
		columns: append([]string{idLabel, "location"}, append(cols, "createTime")...),
		row: func(r map[string]any) map[string]any {
			row := map[string]any{idLabel: smBasename(r), "location": smSegment3(r), "createTime": smDate(r["createTime"])}
			extra(r, row)
			return row
		},
	}
}

// --- branch-rules ---

type smBranchRuleFlags struct {
	smResFlags
	includePattern                                                          string
	minApprovals, minReviews                                                int64
	requirePR, requireResolved, requireOwner, requireLinear, stale, disable bool
}

func smBranchRuleBools() []struct{ flag, field, help string } {
	return []struct{ flag, field, help string }{
		{"require-pull-request", "requirePullRequest", "Determines if a pull request is required."},
		{"require-comments-resolved", "requireCommentsResolved", "Determines if comments must be resolved."},
		{"require-code-owner-approval", "requireCodeOwnerApproval", "Determines if code owners must approve."},
		{"require-linear-history", "requireLinearHistory", "Requires linear history."},
		{"allow-stale-reviews", "allowStaleReviews", "Allows stale reviews or approvals."},
		{"disabled", "disabled", "Determines if the branch rule is disabled."},
	}
}

func (f *smBranchRuleFlags) bools() []*bool {
	return []*bool{&f.requirePR, &f.requireResolved, &f.requireOwner, &f.requireLinear, &f.stale, &f.disable}
}

func (f *smBranchRuleFlags) addCommon(c *cobra.Command, tri bool) {
	c.Flags().Int64Var(&f.minApprovals, "minimum-approvals-count", 0, "The minimum number of approvals required.")
	c.Flags().Int64Var(&f.minReviews, "minimum-reviews-count", 0, "The minimum number of reviews required.")
	for i, b := range smBranchRuleBools() {
		if tri {
			smAddTriBool(c, b.flag, b.help)
		} else {
			c.Flags().BoolVar(f.bools()[i], b.flag, false, b.help)
		}
	}
}

func (s *sourceManagerCmds) smBranchRuleCreateCmd() *cobra.Command {
	k := smBranchRuleKind()
	f := &smBranchRuleFlags{}
	c := &cobra.Command{
		Use: "create BRANCH_RULE", Short: "Create a Secure Source Manager branch rule",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, &f.smResFlags)
			if err != nil {
				return err
			}
			// apitools sends the boolean flags even when false.
			body := map[string]any{"includePattern": f.includePattern}
			for i, b := range smBranchRuleBools() {
				body[b.field] = *f.bools()[i]
			}
			if cmd.Flags().Changed("minimum-approvals-count") {
				body["minimumApprovalsCount"] = f.minApprovals
			}
			if cmd.Flags().Changed("minimum-reviews-count") {
				body["minimumReviewsCount"] = f.minReviews
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, path.Dir(path.Dir(name))+"/branchRules",
				url.Values{"branchRuleId": {path.Base(name)}}, body)
			if err != nil {
				return err
			}
			m := smCreated(name)
			m.wait = "Waiting for branch rule to be created"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&f.includePattern, "include-pattern", "", "The pattern of the branch that can match to this branch rule.")
	_ = c.MarkFlagRequired("include-pattern")
	f.addCommon(c, false)
	return c
}

func (s *sourceManagerCmds) smBranchRuleUpdateCmd() *cobra.Command {
	k := smBranchRuleKind()
	f := &smBranchRuleFlags{}
	c := &cobra.Command{
		Use: "update BRANCH_RULE", Short: "Update a Secure Source Manager branch rule",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, &f.smResFlags)
			if err != nil {
				return err
			}
			changed := cmd.Flags().Changed
			body := map[string]any{"name": name}
			var mask []string
			if changed("include-pattern") {
				body["includePattern"] = f.includePattern
				mask = append(mask, "includePattern")
			}
			if changed("minimum-approvals-count") {
				body["minimumApprovalsCount"] = f.minApprovals
				mask = append(mask, "minimumApprovalsCount")
			}
			if changed("minimum-reviews-count") {
				body["minimumReviewsCount"] = f.minReviews
				mask = append(mask, "minimumReviewsCount")
			}
			for _, b := range smBranchRuleBools() {
				if set, v := smTriBool(cmd, b.flag); set {
					body[b.field] = v
					mask = append(mask, b.field)
				}
			}
			if len(mask) == 0 {
				flags := []string{"--include-pattern", "--minimum-approvals-count", "--minimum-reviews-count"}
				for _, b := range smBranchRuleBools() {
					flags = append(flags, "--"+b.flag)
				}
				return smMinimumArgs(flags, "At least one argument is required.")
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPatch, name, url.Values{"updateMask": {strings.Join(mask, ",")}}, body)
			if err != nil {
				return err
			}
			m := smUpdated(name)
			m.wait = "Waiting for branch rule to be updated"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&f.includePattern, "include-pattern", "", "The pattern of the branch that can match to this branch rule.")
	f.addCommon(c, true)
	return c
}

// --- hooks ---

func smHookEvents() []string { return []string{"PULL_REQUEST", "PULL_REQUEST_COMMENT", "PUSH"} }

func (s *sourceManagerCmds) smHookCreateCmd() *cobra.Command {
	k := smHookKind()
	f := &smResFlags{}
	var targetURI string
	var events []string
	var disabled bool
	c := &cobra.Command{
		Use: "create HOOK", Short: "Create a Secure Source Manager hook",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, e := range events {
				if !slices.Contains(smHookEvents(), e) {
					return verbatimErrorf("argument --events: %s must be one of [%s]", e, strings.Join(smHookEvents(), ", "))
				}
			}
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			body := map[string]any{"targetUri": targetURI, "disabled": disabled}
			if len(events) > 0 {
				body["events"] = events
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, path.Dir(path.Dir(name))+"/hooks",
				url.Values{"hookId": {path.Base(name)}}, body)
			if err != nil {
				return err
			}
			m := smCreated(name)
			m.wait = "Waiting for hook to be created"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&targetURI, "target-uri", "", "The target URI to which the payloads will be delivered.")
	_ = c.MarkFlagRequired("target-uri")
	c.Flags().StringSliceVar(&events, "events", nil, "The events that trigger hook on. Can be PUSH, PULL_REQUEST, or PULL_REQUEST_COMMENT.")
	c.Flags().BoolVar(&disabled, "disabled", false, "Determines if the hook is disabled.")
	return c
}

func (s *sourceManagerCmds) smHookUpdateCmd() *cobra.Command {
	k := smHookKind()
	f := &smResFlags{}
	var targetURI string
	var events []string
	c := &cobra.Command{
		Use: "update HOOK", Short: "Update a Secure Source Manager hook",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			changed := cmd.Flags().Changed
			body := map[string]any{"name": name}
			var mask []string
			// gcloud-python's hook update mask uses target_uri.
			if changed("target-uri") {
				body["targetUri"] = targetURI
				mask = append(mask, "target_uri")
			}
			if changed("events") {
				if len(events) > 0 {
					body["events"] = events
				}
				mask = append(mask, "events")
			}
			if set, v := smTriBool(cmd, "disabled"); set {
				body["disabled"] = v
				mask = append(mask, "disabled")
			}
			if len(mask) == 0 {
				return smMinimumArgs([]string{"--target-uri", "--events", "--disabled"}, "At least one argument is required.")
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPatch, name, url.Values{"updateMask": {strings.Join(mask, ",")}}, body)
			if err != nil {
				return err
			}
			m := smUpdated(name)
			m.wait = "Waiting for hook to be updated"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&targetURI, "target-uri", "", "The target URI to which the payloads will be delivered.")
	c.Flags().StringSliceVar(&events, "events", nil, "The events that trigger hook on. Can be PUSH, PULL_REQUEST, or PULL_REQUEST_COMMENT.")
	smAddTriBool(c, "disabled", "Determines if the hook is disabled.")
	return c
}

// --- issues ---

func (s *sourceManagerCmds) smIssueCreateCmd() *cobra.Command {
	f := &smResFlags{}
	var title, body string
	c := &cobra.Command{
		Use: "create", Short: "Create a Secure Source Manager issue",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repo, err := s.smAnchorName(smRepositoryKind(), f)
			if err != nil {
				return err
			}
			req := map[string]any{"title": title}
			if cmd.Flags().Changed("body") {
				req["body"] = body
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, repo+"/issues", nil, req)
			if err != nil {
				return err
			}
			return s.smFinish(cmd.Context(), op, f.async, smMutation{
				wait:     "Waiting for issue to be created",
				asyncMsg: "Create request issued for issue in repository [" + repo + "].", hasResult: true,
				doneFromResult: smCreatedFromResult,
			})
		},
	}
	f.add(c, smRepositoryKind(), true)
	f.addAsync(c)
	c.Flags().StringVar(&title, "title", "", "The title of the issue.")
	_ = c.MarkFlagRequired("title")
	c.Flags().StringVar(&body, "body", "", "The body of the issue.")
	return c
}

// smTitleBodyUpdateCmd is `issues update` or `pull-requests update`.
func (s *sourceManagerCmds) smTitleBodyUpdateCmd(k *smKind, noChanges string) *cobra.Command {
	f := &smResFlags{}
	var title, body string
	c := &cobra.Command{
		Use: "update " + k.positional, Short: "Update a Secure Source Manager " + k.noun,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			req := map[string]any{"name": name}
			var mask []string
			if cmd.Flags().Changed("title") {
				req["title"] = title
				mask = append(mask, "title")
			}
			if cmd.Flags().Changed("body") {
				req["body"] = body
				mask = append(mask, "body")
			}
			if len(mask) == 0 {
				return smMinimumArgs([]string{"--title", "--body"}, fmt.Sprintf(noChanges, path.Base(name)))
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPatch, name, url.Values{"updateMask": {strings.Join(mask, ",")}}, req)
			if err != nil {
				return err
			}
			m := smUpdated(name)
			m.wait = "Waiting for " + k.noun + " to be updated"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&title, "title", "", "The title of the "+k.noun+".")
	bodyHelp := "The body of the issue."
	if k.concept == "pull_request" {
		bodyHelp = "The description of the pull request."
	}
	c.Flags().StringVar(&body, "body", "", bodyHelp)
	return c
}

// smActionCmd is a custom-verb command (`issues open`, `pull-requests
// merge`, ...): POST NAME:VERB with a request body.
func (s *sourceManagerCmds) smActionCmd(k *smKind, verb, title string, withEtag bool) *cobra.Command {
	f := &smResFlags{}
	var etag string
	past := map[string]string{"open": "opened", "close": "closed", "merge": "merged"}[verb]
	c := &cobra.Command{
		Use: verb + " " + k.positional, Short: title + " a Secure Source Manager " + k.noun,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			req := map[string]any{}
			if withEtag && cmd.Flags().Changed("etag") {
				req["etag"] = etag
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, name+":"+verb, nil, req)
			if err != nil {
				return err
			}
			m := smAction(title, name, true)
			m.wait = "Waiting for " + k.noun + " to be " + past
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	if withEtag {
		c.Flags().StringVar(&etag, "etag", "", "The current etag of the "+k.noun+".")
	}
	return c
}

// --- issue comments and pull request comments ---

// smCommentCreateCmd is `issues comments create` or `pull-requests
// comments create`.
func (s *sourceManagerCmds) smCommentCreateCmd(k *smKind) *cobra.Command {
	f := &smResFlags{}
	var body string
	c := &cobra.Command{
		Use: "create", Short: "Create a Secure Source Manager " + k.noun,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			parent, err := s.smAnchorName(k.parent, f)
			if err != nil {
				return err
			}
			req := map[string]any{"body": body}
			if k.concept == "pull_request_comment" {
				req = map[string]any{"comment": map[string]any{"body": body}}
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, parent+"/"+k.collection, nil, req)
			if err != nil {
				return err
			}
			return s.smFinish(cmd.Context(), op, f.async, smMutation{
				wait:     "Waiting for " + k.noun + " to be created",
				asyncMsg: "Create request issued for comment in " + k.parent.noun + " [" + parent + "].", hasResult: true,
				doneFromResult: smCreatedFromResult,
			})
		},
	}
	f.add(c, k.parent, true)
	f.addAsync(c)
	c.Flags().StringVar(&body, "body", "", "The body of the "+k.noun+".")
	_ = c.MarkFlagRequired("body")
	return c
}

func (s *sourceManagerCmds) smCommentUpdateCmd(k *smKind) *cobra.Command {
	f := &smResFlags{}
	var body string
	c := &cobra.Command{
		Use: "update " + k.positional, Short: "Update a Secure Source Manager " + k.noun,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			req := map[string]any{"name": name, "body": body}
			mask := "body"
			if k.concept == "pull_request_comment" {
				req = map[string]any{"name": name, "comment": map[string]any{"body": body}}
				mask = "comment.body"
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPatch, name, url.Values{"updateMask": {mask}}, req)
			if err != nil {
				return err
			}
			m := smUpdated(name)
			m.wait = "Waiting for " + k.noun + " to be updated"
			return s.smFinish(cmd.Context(), op, f.async, m)
		},
	}
	f.add(c, k, false)
	f.addAsync(c)
	c.Flags().StringVar(&body, "body", "", "The new body of the "+k.noun+".")
	_ = c.MarkFlagRequired("body")
	return c
}

func (s *sourceManagerCmds) smPRCommentsBatchCreateCmd() *cobra.Command {
	f := &smResFlags{}
	var file string
	c := &cobra.Command{
		Use: "batch-create", Short: "Batch create Secure Source Manager pull request comments",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			pr, err := s.smAnchorName(smPullRequestKind(), f)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return verbatimErrorf("Invalid value for [--comments-file]: Failed to read file: %v", err)
			}
			var parsed any
			if err := yaml.Unmarshal(data, &parsed); err != nil {
				return verbatimErrorf("Invalid value for [--comments-file]: Failed to parse YAML/JSON from file: %v", err)
			}
			list, ok := convertYAMLKeys(parsed).([]any)
			if !ok {
				return verbatimErrorf("Invalid value for [--comments-file]: The comments file must contain a list of comments.")
			}
			requests := make([]any, 0, len(list))
			for _, item := range list {
				m, _ := item.(map[string]any)
				if _, ok := m["pullRequestComment"]; ok {
					if p, _ := m["parent"].(string); p == "" {
						m["parent"] = pr
					}
					requests = append(requests, m)
					continue
				}
				requests = append(requests, map[string]any{"parent": pr, "pullRequestComment": item})
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, pr+"/pullRequestComments:batchCreate", nil, map[string]any{"requests": requests})
			if err != nil {
				return err
			}
			return s.smFinish(cmd.Context(), op, f.async, smMutation{
				wait:     "Waiting for pull request comments to be created",
				asyncMsg: "Batch create comments request issued for [" + pr + "].",
				doneMsg:  "Batch create comments request completed for [" + pr + "].",
			})
		},
	}
	f.add(c, smPullRequestKind(), true)
	f.addAsync(c)
	c.Flags().StringVar(&file, "comments-file", "", "Path to a YAML or JSON file containing a list of pull request comments to create.")
	_ = c.MarkFlagRequired("comments-file")
	return c
}

// smPRCommentsResolveCmd is `pull-requests comments resolve|unresolve`.
func (s *sourceManagerCmds) smPRCommentsResolveCmd(verb, title string) *cobra.Command {
	f := &smResFlags{}
	var comments []string
	var autoFill bool
	c := &cobra.Command{
		Use: verb, Short: title + " Secure Source Manager pull request comments",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			pr, err := s.smAnchorName(smPullRequestKind(), f)
			if err != nil {
				return err
			}
			names := make([]string, 0, len(comments))
			for _, id := range comments {
				if strings.HasPrefix(id, "projects/") {
					names = append(names, id)
				} else {
					names = append(names, pr+"/pullRequestComments/"+id)
				}
			}
			req := map[string]any{"names": names}
			if autoFill {
				req["autoFill"] = true
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, pr+"/pullRequestComments:"+verb, nil, req)
			if err != nil {
				return err
			}
			return s.smFinish(cmd.Context(), op, f.async, smMutation{
				wait:     "Waiting for pull request comments to be " + verb + "d",
				asyncMsg: title + " comments request issued for [" + pr + "].",
				doneMsg:  title + " comments request completed for [" + pr + "].",
			})
		},
	}
	f.add(c, smPullRequestKind(), true)
	f.addAsync(c)
	c.Flags().StringSliceVar(&comments, "comments", nil, "The list of pull request comment IDs to "+verb+".")
	_ = c.MarkFlagRequired("comments")
	c.Flags().BoolVar(&autoFill, "auto-fill", false, "If set, at least one comment in a thread is required, and rest of the "+
		"comments in the same thread will be automatically updated to "+verb+"d. If unset, all comments in the same thread need to be present.")
	return c
}

// --- pull requests ---

func (s *sourceManagerCmds) smPRCreateCmd() *cobra.Command {
	f := &smResFlags{}
	var title, body, base, head string
	c := &cobra.Command{
		Use: "create", Short: "Create a Secure Source Manager pull request",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repo, err := s.smAnchorName(smRepositoryKind(), f)
			if err != nil {
				return err
			}
			req := map[string]any{"title": title, "base": map[string]any{"ref": base}, "head": map[string]any{"ref": head}}
			if cmd.Flags().Changed("body") {
				req["body"] = body
			}
			op, err := s.smCallOp(cmd.Context(), http.MethodPost, repo+"/pullRequests", nil, req)
			if err != nil {
				return err
			}
			return s.smFinish(cmd.Context(), op, f.async, smMutation{
				wait:     "Waiting for pull request to be created",
				asyncMsg: "Create request issued for pull request in repository [" + repo + "].", hasResult: true,
				doneFromResult: smCreatedFromResult,
			})
		},
	}
	f.add(c, smRepositoryKind(), true)
	f.addAsync(c)
	c.Flags().StringVar(&title, "title", "", "The title of the pull request.")
	_ = c.MarkFlagRequired("title")
	c.Flags().StringVar(&body, "body", "", "The description of the pull request.")
	c.Flags().StringVar(&base, "base-branch", "", "The branch to merge changes in.")
	_ = c.MarkFlagRequired("base-branch")
	c.Flags().StringVar(&head, "head-branch", "", "The branch containing the changes to be merged.")
	_ = c.MarkFlagRequired("head-branch")
	return c
}

func (s *sourceManagerCmds) smPRListFileDiffsCmd() *cobra.Command {
	k := smPullRequestKind()
	f := &smResFlags{}
	l := &smListFlags{}
	c := &cobra.Command{
		Use: "list-file-diffs PULL_REQUEST", Short: "List the file diffs of a Secure Source Manager pull request",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := s.smName(k, args[0], k.positional, f)
			if err != nil {
				return err
			}
			q := url.Values{}
			if l.pageSize > 0 {
				q.Set("pageSize", fmt.Sprint(l.pageSize))
			}
			items, err := s.inv.rawList(cmd.Context(), smEndpoint, "v1/"+name+":listFileDiffs", q, "fileDiffs")
			if err != nil {
				return err
			}
			return s.smEmitList(items, &smListTable{
				columns: []string{"filePath", "action", "sha"},
				row: func(r map[string]any) map[string]any {
					return map[string]any{"filePath": smString(r["name"]), "action": smString(r["action"]), "sha": smString(r["sha"])}
				},
			}, "", l)
		},
	}
	f.add(c, k, false)
	c.Flags().Int64Var(&l.limit, "limit", 0, "Maximum number of resources to list")
	c.Flags().Int64Var(&l.pageSize, "page-size", 0, "Some services group resource list output into pages")
	c.Flags().StringSliceVar(&l.sortBy, "sort-by", nil, "Comma-separated list of resource field key names to sort by")
	return c
}

// --- registration ---

func (s *sourceManagerCmds) initSourceManagerGroups() {
	hooksTable := smIDTable("hookId", []string{"targetUri", "disabled"}, func(r, row map[string]any) {
		row["targetUri"] = smString(r["targetUri"])
		row["disabled"] = "False"
		if b, _ := r["disabled"].(bool); b {
			row["disabled"] = "True"
		}
	})
	titled := func(id string) *smListTable {
		return smIDTable(id, []string{"title", "state"}, func(r, row map[string]any) {
			row["title"] = smString(r["title"])
			row["state"] = smString(r["state"])
		})
	}
	issueComments := smIDTable("commentId", []string{"body"}, func(r, row map[string]any) {
		row["body"] = smString(r["body"])
	})
	prComments := smIDTable("commentId", []string{"body"}, func(r, row map[string]any) {
		if c, ok := r["comment"].(map[string]any); ok {
			row["body"] = smString(c["body"])
		} else {
			row["body"] = ""
		}
	})

	branchRules := &cobra.Command{Use: "branch-rules", Short: "Manage Secure Source Manager branch rules"}
	branchRules.AddCommand(s.smBranchRuleCreateCmd(), s.smDeleteCmd(smBranchRuleKind()), s.smDescribeCmd(smBranchRuleKind()),
		s.smListCmd(smBranchRuleKind(), nil), s.smBranchRuleUpdateCmd())

	hooks := &cobra.Command{Use: "hooks", Short: "Manage Secure Source Manager hooks"}
	hooks.AddCommand(s.smHookCreateCmd(), s.smDeleteCmd(smHookKind()), s.smDescribeCmd(smHookKind()),
		s.smListCmd(smHookKind(), hooksTable), s.smHookUpdateCmd())

	issueComs := &cobra.Command{Use: "comments", Short: "Manage Secure Source Manager issue comments"}
	issueComs.AddCommand(s.smCommentCreateCmd(smIssueComKind()), s.smDeleteCmd(smIssueComKind()), s.smDescribeCmd(smIssueComKind()),
		s.smListCmd(smIssueComKind(), issueComments), s.smCommentUpdateCmd(smIssueComKind()))
	issues := &cobra.Command{Use: "issues", Short: "Manage Secure Source Manager issues"}
	issues.AddCommand(s.smActionCmd(smIssueKind(), "close", "Close", true), issueComs, s.smIssueCreateCmd(),
		s.smDeleteCmd(smIssueKind()), s.smDescribeCmd(smIssueKind()), s.smListCmd(smIssueKind(), titled("issueId")),
		s.smActionCmd(smIssueKind(), "open", "Open", true),
		s.smTitleBodyUpdateCmd(smIssueKind(), "There are no changes to the issue [%s] for update"))

	prComs := &cobra.Command{Use: "comments", Short: "Manage Secure Source Manager pull request comments"}
	prComs.AddCommand(s.smPRCommentsBatchCreateCmd(), s.smCommentCreateCmd(smPRComKind()), s.smDeleteCmd(smPRComKind()),
		s.smDescribeCmd(smPRComKind()), s.smListCmd(smPRComKind(), prComments),
		s.smPRCommentsResolveCmd("resolve", "Resolve"), s.smPRCommentsResolveCmd("unresolve", "Unresolve"),
		s.smCommentUpdateCmd(smPRComKind()))
	prs := &cobra.Command{Use: "pull-requests", Short: "Manage Secure Source Manager pull requests"}
	prs.AddCommand(s.smActionCmd(smPullRequestKind(), "close", "Close", false), prComs, s.smPRCreateCmd(),
		s.smDescribeCmd(smPullRequestKind()), s.smListCmd(smPullRequestKind(), titled("pullRequestId")),
		s.smPRListFileDiffsCmd(), s.smActionCmd(smPullRequestKind(), "merge", "Merge", false),
		s.smActionCmd(smPullRequestKind(), "open", "Open", false),
		s.smTitleBodyUpdateCmd(smPullRequestKind(), "There are no changes to the pull request [%s] for update"))

	s.sourceManagerCmd.AddCommand(branchRules, hooks, issues, prs)
}
