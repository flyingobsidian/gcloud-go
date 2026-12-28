package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/spf13/cobra"
	sqladmin "google.golang.org/api/sqladmin/v1"
)

// --- gcloud sql blue-green-deployments (GA in gcloud-python 594.0.0, #2168) ---

// sqlBGDCmds holds one invocation's blue-green-deployments flag values.
type sqlBGDCmds struct {
	s *sqlCmds

	region, sourceInstance, description, targetVersion string
	filter, sortBy                                     string
	limit, pageSize                                    int64
	showConfigDiff, deleteOldSource, async             bool
	format                                             string
}

func (s *sqlCmds) registerSQLBlueGreen() {
	b := &sqlBGDCmds{s: s}
	grp := &cobra.Command{
		Use:   "blue-green-deployments",
		Short: "Provide commands for managing Cloud SQL blue-green deployments",
	}
	region := func(c *cobra.Command) {
		c.Flags().StringVar(&b.region, "region", "",
			"Regional location (e.g. asia-east1, us-east1). See the full list of regions at https://cloud.google.com/sql/docs/instance-locations.")
		c.Flags().StringVar(&b.format, "format", "", "Output format")
	}
	async := func(c *cobra.Command) {
		c.Flags().BoolVar(&b.async, "async", false, "Return immediately, without waiting for the operation in progress to complete.")
	}

	create := &cobra.Command{
		Use: "create DEPLOYMENT", Short: "Creates a Cloud SQL blue-green deployment",
		Args: cobra.ExactArgs(1), RunE: b.runCreate,
	}
	region(create)
	async(create)
	create.Flags().StringVar(&b.sourceInstance, "source-instance", "",
		"Cloud SQL instance to be used as source for the blue-green deployment.")
	_ = create.MarkFlagRequired("source-instance")
	create.Flags().StringVar(&b.description, "description", "", "User-provided description for the blue-green deployment.")
	create.Flags().StringVar(&b.targetVersion, "target-database-version", "",
		"Database version for the target instance, for major version upgrade.")

	del := &cobra.Command{
		Use: "delete DEPLOYMENT", Short: "Deletes a Cloud SQL blue-green deployment",
		Args: cobra.ExactArgs(1), RunE: b.runDelete,
	}
	region(del)
	async(del)
	del.Flags().BoolVar(&b.deleteOldSource, "delete-old-source", false,
		"Delete the old source instance. This flag is only applicable when deleting a deployment after a switchover has been successfully completed.")

	describe := &cobra.Command{
		Use: "describe DEPLOYMENT", Short: "Describes a Cloud SQL blue-green deployment",
		Args: cobra.ExactArgs(1), RunE: b.runDescribe,
	}
	region(describe)
	describe.Flags().BoolVar(&b.showConfigDiff, "show-config-diff", false,
		"Show the configuration difference between source and target instances.")

	list := &cobra.Command{
		Use: "list", Short: "Lists Cloud SQL blue-green deployments",
		Args: cobra.NoArgs, RunE: b.runList,
	}
	region(list)
	list.Flags().StringVar(&b.filter, "filter", "", "Filter expression, sent to the API")
	list.Flags().StringVar(&b.sortBy, "sort-by", "", "Sort order, sent to the API as orderBy")
	list.Flags().Int64Var(&b.limit, "limit", 0, "Maximum number of deployments to list")
	list.Flags().Int64Var(&b.pageSize, "page-size", 0, "Maximum number of deployments per page")

	switchover := &cobra.Command{
		Use: "switchover DEPLOYMENT", Short: "Switches over a Cloud SQL blue-green deployment",
		Args: cobra.ExactArgs(1), RunE: b.runSwitchover,
	}
	region(switchover)
	async(switchover)

	grp.AddCommand(create, del, describe, list, switchover)
	s.sqlCmd.AddCommand(grp)
}

// projectRegion returns the project and --region (or compute/region), with
// gcloud-python's error when neither is set.
func (b *sqlBGDCmds) projectRegion() (string, string, error) {
	project, region, err := b.s.inv.region()
	if err != nil {
		return "", "", err
	}
	if b.region != "" {
		region = b.region
	}
	if region == "" {
		return "", "", errors.New("Missing required argument [--region]: Region not chosen. Specify command-line flag --region or region property.")
	}
	return project, region, nil
}

// sqlWaitOpProgress waits for a Cloud SQL operation, printing gcloud's
// "<progress>...done." line to w.
func sqlWaitOpProgress(ctx context.Context, w io.Writer, svc *sqladmin.Service, project string, op *sqladmin.Operation, progress string) error {
	fmt.Fprintf(w, "%s...", progress)
	if _, err := sqlWaitOp(ctx, svc, project, op); err != nil {
		fmt.Fprintln(w, "failed.")
		return err
	}
	fmt.Fprintln(w, "done.")
	return nil
}

func (b *sqlBGDCmds) runCreate(cmd *cobra.Command, args []string) error {
	project, region, err := b.projectRegion()
	if err != nil {
		return err
	}
	parent := fmt.Sprintf("projects/%s/locations/%s", project, region)
	msg := fmt.Sprintf("Blue green deployment %s will be created in project %s and region %s.", args[0], project, region)
	if err := b.s.inv.promptContinue(msg, ""); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := b.s.sqlService(ctx)
	if err != nil {
		return err
	}
	body := &sqladmin.BlueGreenDeployment{SourceInstance: b.sourceInstance, Description: b.description}
	if b.targetVersion != "" {
		body.RequestedConfig = &sqladmin.RequestedConfig{DatabaseVersion: b.targetVersion}
	}
	op, err := svc.BlueGreenDeployments.Create(parent, body).BlueGreenDeploymentId(args[0]).Context(ctx).Do()
	if err != nil {
		return err
	}
	if b.async {
		return emitFormattedTo(b.s.inv.stdout, op, b.format)
	}
	if err := sqlWaitOpProgress(ctx, b.s.inv.stderr, svc, project, op, "Creating blue-green deployment"); err != nil {
		return err
	}
	got, err := svc.BlueGreenDeployments.Get(parent + "/blueGreenDeployments/" + args[0]).Context(ctx).Do()
	if err != nil {
		return err
	}
	return emitFormattedTo(b.s.inv.stdout, got, b.format)
}

func (b *sqlBGDCmds) runDelete(cmd *cobra.Command, args []string) error {
	project, region, err := b.projectRegion()
	if err != nil {
		return err
	}
	name := fmt.Sprintf("projects/%s/locations/%s/blueGreenDeployments/%s", project, region, args[0])
	// gcloud-python returns without deleting (and without an error) when the
	// prompt is declined.
	if err := b.s.inv.promptContinue(fmt.Sprintf("Deployment [%s] will be deleted.", args[0]), ""); err != nil {
		return nil
	}
	ctx := cmd.Context()
	svc, err := b.s.sqlService(ctx)
	if err != nil {
		return err
	}
	call := svc.BlueGreenDeployments.Delete(name)
	if b.deleteOldSource {
		call = call.DeleteOldSource(true)
	}
	op, err := call.Context(ctx).Do()
	if err != nil {
		return err
	}
	if b.async {
		return emitFormattedTo(b.s.inv.stdout, op, b.format)
	}
	if err := sqlWaitOpProgress(ctx, b.s.inv.stderr, svc, project, op, "Deleting blue-green deployment"); err != nil {
		return err
	}
	fmt.Fprintf(b.s.inv.stderr, "Deleted blue-green deployment [%s].\n", name)
	return nil
}

func (b *sqlBGDCmds) runDescribe(cmd *cobra.Command, args []string) error {
	project, region, err := b.projectRegion()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := b.s.sqlService(ctx)
	if err != nil {
		return err
	}
	view := "BASIC"
	if b.showConfigDiff {
		view = "DETAILED"
	}
	name := fmt.Sprintf("projects/%s/locations/%s/blueGreenDeployments/%s", project, region, args[0])
	got, err := svc.BlueGreenDeployments.Get(name).View(view).Context(ctx).Do()
	if err != nil {
		return err
	}
	return emitFormattedTo(b.s.inv.stdout, got, b.format)
}

func (b *sqlBGDCmds) runList(cmd *cobra.Command, args []string) error {
	project, region, err := b.projectRegion()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := b.s.sqlService(ctx)
	if err != nil {
		return err
	}
	call := svc.BlueGreenDeployments.List(fmt.Sprintf("projects/%s/locations/%s", project, region))
	if b.filter != "" {
		call = call.Filter(b.filter)
	}
	if b.sortBy != "" {
		call = call.OrderBy(b.sortBy)
	}
	if b.pageSize > 0 {
		call = call.PageSize(b.pageSize)
	}
	var all []*sqladmin.BlueGreenDeployment
	errLimit := errors.New("limit reached")
	err = call.Pages(ctx, func(resp *sqladmin.ListBlueGreenDeploymentsResponse) error {
		for _, d := range resp.BlueGreenDeployments {
			if b.limit > 0 && int64(len(all)) >= b.limit {
				return errLimit
			}
			all = append(all, d)
		}
		return nil
	})
	if err != nil && !errors.Is(err, errLimit) {
		return err
	}
	if all == nil {
		all = []*sqladmin.BlueGreenDeployment{}
	}
	if b.format != "" {
		return emitFormattedTo(b.s.inv.stdout, all, b.format)
	}
	return emitSQLBGDTable(b.s.inv.stdout, b.s.inv.stderr, all, time.Local)
}

// emitSQLBGDTable prints gcloud-python's blue-green-deployments list table:
// NAME, PROJECT_ID, SOURCE_INSTANCE, TARGET_INSTANCE, CREATE_TIME
// (createTime.iso() in loc).
func emitSQLBGDTable(w, errW io.Writer, deps []*sqladmin.BlueGreenDeployment, loc *time.Location) error {
	if len(deps) == 0 {
		fmt.Fprintln(errW, "Listed 0 items.")
		return nil
	}
	rows := make([]map[string]any, 0, len(deps))
	for _, d := range deps {
		project := ""
		if parts := strings.Split(d.Name, "/"); len(parts) > 1 {
			project = parts[1]
		}
		rows = append(rows, map[string]any{
			"name":           path.Base(d.Name),
			"projectId":      project,
			"sourceInstance": sqlBasename(d.SourceInstance),
			"targetInstance": sqlBasename(d.SwitchoverTargetInstance),
			"createTime":     pyISOTime(d.CreateTime, loc),
		})
	}
	return emitFormattedTo(w, rows, "table(name,projectId,sourceInstance,targetInstance,createTime)")
}

// sqlBasename is gcloud's basename() transform: "" stays "".
func sqlBasename(s string) string {
	if s == "" {
		return ""
	}
	return path.Base(s)
}

// pyISOTime is gcloud's iso() transform for an RFC 3339 timestamp: the time
// in loc as %Y-%m-%dT%H:%M:%S.%3f%Oz. Unparseable values are returned as-is.
func pyISOTime(ts string, loc *time.Location) string {
	if ts == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return ts
	}
	return t.In(loc).Format("2006-01-02T15:04:05.000-07:00")
}

func (b *sqlBGDCmds) runSwitchover(cmd *cobra.Command, args []string) error {
	project, region, err := b.projectRegion()
	if err != nil {
		return err
	}
	name := fmt.Sprintf("projects/%s/locations/%s/blueGreenDeployments/%s", project, region, args[0])
	msg := fmt.Sprintf("Blue green deployment %s in project %s and region %s will be switched over.", args[0], project, region)
	if err := b.s.inv.promptContinue(msg, ""); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := b.s.sqlService(ctx)
	if err != nil {
		return err
	}
	op, err := svc.BlueGreenDeployments.Switchover(name, &sqladmin.SwitchoverBlueGreenDeploymentRequest{}).Context(ctx).Do()
	if err != nil {
		return err
	}
	if b.async {
		return emitFormattedTo(b.s.inv.stdout, op, b.format)
	}
	if err := sqlWaitOpProgress(ctx, b.s.inv.stderr, svc, project, op, "Switching over blue-green deployment"); err != nil {
		return err
	}
	got, err := svc.BlueGreenDeployments.Get(name).Context(ctx).Do()
	if err != nil {
		return err
	}
	return emitFormattedTo(b.s.inv.stdout, got, b.format)
}
