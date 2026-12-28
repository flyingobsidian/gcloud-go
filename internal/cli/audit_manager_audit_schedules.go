package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	auditmanager "google.golang.org/api/auditmanager/v1"
)

// --- gcloud audit-manager audit-schedules (#1911, gcloud-python 586.0.0) ---
// --- gcloud audit-manager operations describe (#1911) ---

// errAuditManagerStopPaging ends Pages iteration once --limit is reached.
var errAuditManagerStopPaging = errors.New("stop paging")

func auditManagerFrequencies() map[string]string {
	return map[string]string{
		"daily": "DAILY", "weekly": "WEEKLY", "monthly": "MONTHLY", "quarterly": "QUARTERLY", "annually": "ANNUALLY",
	}
}

func auditManagerScheduleStates() map[string]string {
	return map[string]string{
		"active": "SCHEDULE_STATE_ACTIVE", "paused": "SCHEDULE_STATE_PAUSED", "deleted": "SCHEDULE_STATE_DELETED",
	}
}

func (g *auditManagerCmds) initAuditManagerAuditSchedules() {
	scope := func(c *cobra.Command, help string) {
		c.Flags().StringVar(&g.flagAMFolder, "folder", "", "Folder Id "+help)
		c.Flags().StringVar(&g.flagAMOrganization, "organization", "", "Organization Id "+help)
		c.Flags().StringVar(&g.flagAMFormat, "format", "", "Output format")
	}
	scope(g.auditManagerSchedulesCreateCmd, "for which to create audit schedule")
	scope(g.auditManagerSchedulesListCmd, "for which to list audit schedules")
	g.auditManagerSchedulesCreateCmd.Flags().StringVar(&g.flagAMLocation, "location", "",
		"The location where the audit schedule should be created.")
	g.auditManagerSchedulesListCmd.Flags().StringVar(&g.flagAMLocation, "location", "",
		"The location where audit schedules should be listed.")
	for _, c := range []*cobra.Command{g.auditManagerSchedulesCreateCmd, g.auditManagerSchedulesListCmd} {
		_ = c.MarkFlagRequired("location")
	}

	f := g.auditManagerSchedulesCreateCmd.Flags()
	f.StringVar(&g.flagAMScheduleID, "audit-schedule-id", "", "ID to use for the audit schedule.")
	f.StringVar(&g.flagAMFramework, "compliance-framework", "",
		"Compliance Framework against which the Report must be generated. Eg: FEDRAMP_MODERATE")
	f.StringVar(&g.flagAMReportFormat, "report-format", "", "The format in which the audit report should be created: odf.")
	f.StringVar(&g.flagAMGcsURI, "gcs-uri", "",
		"Destination Cloud storage bucket where report and evidence must be uploaded.")
	f.StringVar(&g.flagAMStartTime, "start-time", "",
		"Date and time when the first audit run is triggered in RFC 3339 format.")
	f.StringVar(&g.flagAMEndTime, "end-time", "", "Date and time that the schedule stops in RFC 3339 format.")
	f.StringVar(&g.flagAMFrequency, "frequency", "",
		"Frequency of audit runs: daily, weekly, monthly, quarterly, annually.")
	f.StringVar(&g.flagAMTimeZone, "time-zone", "",
		"Time zone for the audit schedule in IANA format (e.g. America/New_York).")
	f.StringVar(&g.flagAMDisplayName, "display-name", "", "Display name for the audit schedule.")
	f.StringVar(&g.flagAMParameterOverrides, "parameter-overrides", "",
		"Overrides for the parameters of parameterized cloud controls, applied when the audit runs.")
	f.StringSliceVar(&g.flagAMReportExportFormats, "report-export-formats", nil,
		"Additional formats in which to export the audit report, in addition to the ODF report: pdf.")
	for _, name := range []string{"audit-schedule-id", "compliance-framework", "report-format", "gcs-uri", "start-time", "frequency"} {
		_ = g.auditManagerSchedulesCreateCmd.MarkFlagRequired(name)
	}

	g.auditManagerSchedulesListCmd.Flags().Int64Var(&g.flagAMLimit, "limit", 0, "Maximum number of resources to list")
	g.auditManagerSchedulesListCmd.Flags().Int64Var(&g.flagAMPageSize, "page-size", 0, "Number of resources to fetch per page")

	g.auditManagerSchedulesUpdateCmd.Flags().StringVar(&g.flagAMState, "state", "",
		"State to update the audit schedule to: active, paused, deleted.")
	_ = g.auditManagerSchedulesUpdateCmd.MarkFlagRequired("state")
	g.auditManagerSchedulesUpdateCmd.Flags().StringVar(&g.flagAMFormat, "format", "", "Output format")
	g.auditManagerSchedulesDescribeCmd.Flags().StringVar(&g.flagAMFormat, "format", "", "Output format")
	// AUDIT_SCHEDULE is a multitype resource argument (596.0.0): a full
	// resource name, or an ID with --location and --project, --folder or
	// --organization.
	for _, c := range []*cobra.Command{g.auditManagerSchedulesUpdateCmd, g.auditManagerSchedulesDescribeCmd} {
		c.Flags().StringVar(&g.flagAMFolder, "folder", "", "The folder id of the audit_schedule resource")
		c.Flags().StringVar(&g.flagAMOrganization, "organization", "", "The organization id of the audit_schedule resource")
		c.Flags().StringVar(&g.flagAMLocation, "location", "", "The location id of the audit_schedule resource")
	}
	// @base.RegionalEndpointsSupported (596.0.0); describe stays global-only.
	for _, c := range []*cobra.Command{g.auditManagerSchedulesCreateCmd, g.auditManagerSchedulesListCmd,
		g.auditManagerSchedulesUpdateCmd, g.auditManagerOperationsDescribeCmd} {
		addEndpointModeFlag(c, &g.flagAMEndpointMode)
	}

	o := g.auditManagerOperationsDescribeCmd.Flags()
	o.StringVar(&g.flagAMFolder, "folder", "", "The folder ID of the operation")
	o.StringVar(&g.flagAMOrganization, "organization", "", "The organization ID of the operation")
	o.StringVar(&g.flagAMLocation, "location", "", "The location of the operation")
	o.StringVar(&g.flagAMFormat, "format", "", "Output format")

	g.auditManagerSchedulesCmd.AddCommand(g.auditManagerSchedulesCreateCmd, g.auditManagerSchedulesDescribeCmd,
		g.auditManagerSchedulesListCmd, g.auditManagerSchedulesUpdateCmd)
	g.auditManagerCmd.AddCommand(g.auditManagerSchedulesCmd)
	g.auditManagerOperationsCmd.AddCommand(g.auditManagerOperationsDescribeCmd)
}

// auditManagerScope resolves the parent scope from exactly one of --project,
// --folder or --organization, plus --location.
func (g *auditManagerCmds) auditManagerScope(cmd *cobra.Command) (string, error) {
	var set []string
	for _, f := range []string{"folder", "organization", "project"} {
		if cmd.Flags().Changed(f) {
			set = append(set, f)
		}
	}
	if len(set) != 1 {
		return "", fmt.Errorf("Exactly one of (--folder | --organization | --project) must be specified.")
	}
	var scope string
	switch set[0] {
	case "folder":
		scope = "folders/" + g.flagAMFolder
	case "organization":
		scope = "organizations/" + g.flagAMOrganization
	default:
		scope = "projects/" + g.inv.flags.project
	}
	return scope + "/locations/" + g.flagAMLocation, nil
}

// auditManagerChoice lower-cases v and checks it against choices.
func auditManagerChoice(flag, v string, choices map[string]string) (string, error) {
	if got, ok := choices[strings.ToLower(v)]; ok {
		return got, nil
	}
	keys := make([]string, 0, len(choices))
	for k := range choices {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return "", fmt.Errorf("argument --%s: Invalid choice: '%s'.\nValid choices are [%s].", flag, v, strings.Join(keys, ", "))
}

// auditManagerBuildSchedule builds the AuditSchedule body for create.
func (g *auditManagerCmds) auditManagerBuildSchedule() (*auditmanager.AuditSchedule, error) {
	format, err := auditManagerChoice("report-format", g.flagAMReportFormat, map[string]string{"odf": "AUDIT_REPORT_FORMAT_ODF"})
	if err != nil {
		return nil, err
	}
	freq, err := auditManagerChoice("frequency", g.flagAMFrequency, auditManagerFrequencies())
	if err != nil {
		return nil, err
	}
	return &auditmanager.AuditSchedule{
		GcsUri:              g.flagAMGcsURI,
		ComplianceFramework: g.flagAMFramework,
		ReportFormat:        format,
		DisplayName:         g.flagAMDisplayName,
		ScheduleConfig: &auditmanager.ScheduleConfig{
			StartTime: g.flagAMStartTime,
			EndTime:   g.flagAMEndTime,
			Frequency: freq,
			TimeZone:  g.flagAMTimeZone,
		},
	}, nil
}

func (g *auditManagerCmds) runAuditManagerSchedulesCreate(cmd *cobra.Command, args []string) error {
	parent, err := g.auditManagerScope(cmd)
	if err != nil {
		return err
	}
	body, err := g.auditManagerBuildSchedule()
	if err != nil {
		return err
	}
	exportFormats, err := auditManagerReportExportFormats(g.flagAMReportExportFormats)
	if err != nil {
		return err
	}
	endpoint, err := g.auditManagerEndpoint(g.flagAMLocation)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if cmd.Flags().Changed("parameter-overrides") || len(exportFormats) > 0 {
		extra := map[string]any{}
		if cmd.Flags().Changed("parameter-overrides") {
			overrides, err := parseAuditManagerParameterOverrides(g.flagAMParameterOverrides)
			if err != nil {
				return err
			}
			extra["parameterOverrides"] = overrides
		}
		if len(exportFormats) > 0 {
			extra["reportExportFormats"] = exportFormats
		}
		return g.auditManagerCreateREST(ctx, auditManagerRest(endpoint), parent, body, extra)
	}
	svc, err := g.inv.clients().AuditManagerAt(ctx, endpoint)
	if err != nil {
		return err
	}
	// The create/list/patch paths are v1/{+parent}/auditSchedules and
	// v1/{+name} for every parent type, so the projects service serves
	// folder and organization scopes too.
	got, err := svc.Projects.Locations.AuditSchedules.Create(parent, body).
		AuditScheduleId(g.flagAMScheduleID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("creating audit schedule: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, got, g.flagAMFormat)
}

// auditManagerRest is the Audit Manager v1 REST client for endpoint (the
// global endpoint when ""), used where the vendored client lacks a field.
func auditManagerRest(endpoint string) *restClient {
	if endpoint == "" {
		endpoint = "https://auditmanager.googleapis.com/"
	}
	return newRESTClient(strings.TrimSuffix(endpoint, "/") + "/v1")
}

// auditManagerCreateREST creates the schedule over REST so the request can
// carry the fields in extra, which the vendored google.golang.org/api
// auditmanager/v1 client does not model: parameterOverrides (593.0.0) and
// reportExportFormats (595.0.0).
func (g *auditManagerCmds) auditManagerCreateREST(ctx context.Context, rc *restClient, parent string,
	schedule *auditmanager.AuditSchedule, extra map[string]any) error {
	rows, err := jsonRows(schedule)
	if err != nil {
		return err
	}
	body := rows[0]
	for k, v := range extra {
		body[k] = v
	}
	var got map[string]any
	err = g.inv.rest(rc).do(ctx, http.MethodPost, "/"+parent+"/auditSchedules",
		url.Values{"auditScheduleId": {g.flagAMScheduleID}}, body, &got)
	if err != nil {
		return fmt.Errorf("creating audit schedule: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, got, g.flagAMFormat)
}

// runAuditManagerSchedulesDescribe gets the schedule named by AUDIT_SCHEDULE
// (gcloud-python 591.0.0; a resource argument since 596.0.0). Python's
// describe is not annotated for regional endpoints, so it always uses the
// global endpoint and rejects regional/endpoint_mode=regional.
func (g *auditManagerCmds) runAuditManagerSchedulesDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.auditManagerResourceName(cmd, args[0], "audit_schedule", "auditSchedules")
	if err != nil {
		return err
	}
	if err := g.inv.checkGlobalOnlyEndpointMode(); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.inv.clients().AuditManager(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.AuditSchedules.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing audit schedule: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, got, g.flagAMFormat)
}

func (g *auditManagerCmds) runAuditManagerSchedulesList(cmd *cobra.Command, args []string) error {
	parent, err := g.auditManagerScope(cmd)
	if err != nil {
		return err
	}
	endpoint, err := g.auditManagerEndpoint(g.flagAMLocation)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.inv.clients().AuditManagerAt(ctx, endpoint)
	if err != nil {
		return err
	}
	var all []*auditmanager.AuditSchedule
	call := svc.Projects.Locations.AuditSchedules.List(parent).Context(ctx)
	if g.flagAMPageSize > 0 {
		call = call.PageSize(g.flagAMPageSize)
	}
	err = call.Pages(ctx, func(resp *auditmanager.ListAuditSchedulesResponse) error {
		all = append(all, resp.AuditSchedules...)
		if g.flagAMLimit > 0 && int64(len(all)) >= g.flagAMLimit {
			return errAuditManagerStopPaging
		}
		return nil
	})
	if err != nil && err != errAuditManagerStopPaging {
		return fmt.Errorf("listing audit schedules: %w", err)
	}
	if g.flagAMLimit > 0 && int64(len(all)) > g.flagAMLimit {
		all = all[:g.flagAMLimit]
	}
	return emitAuditSchedules(g.inv.stdout, g.inv.stderr, all, g.flagAMFormat)
}

// emitAuditSchedules prints schedules with gcloud-python's list columns
// unless --format is given.
func emitAuditSchedules(w, errW io.Writer, all []*auditmanager.AuditSchedule, format string) error {
	if format != "" {
		if all == nil {
			all = []*auditmanager.AuditSchedule{}
		}
		return emitFormattedTo(w, all, format)
	}
	if len(all) == 0 {
		_, err := fmt.Fprintln(errW, "Listed 0 items.")
		return err
	}
	rows, err := jsonRows(all)
	if err != nil {
		return err
	}
	for _, r := range rows {
		name, _ := r["name"].(string)
		r["id"] = name[strings.LastIndex(name, "/")+1:]
	}
	return emitFormattedTo(w, rows, "table(id,complianceFramework,displayName,state,gcsUri,reportFormat,"+
		"scheduleConfig,createTime,updateTime,nextRunTime,lastTriggerTime,errorMessage)")
}

func (g *auditManagerCmds) runAuditManagerSchedulesUpdate(cmd *cobra.Command, args []string) error {
	state, err := auditManagerChoice("state", g.flagAMState, auditManagerScheduleStates())
	if err != nil {
		return err
	}
	name, err := g.auditManagerResourceName(cmd, args[0], "audit_schedule", "auditSchedules")
	if err != nil {
		return err
	}
	endpoint, err := g.auditManagerEndpoint(auditManagerNameLocation(name))
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.inv.clients().AuditManagerAt(ctx, endpoint)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.AuditSchedules.Patch(name, &auditmanager.AuditSchedule{Name: name, State: state}).
		UpdateMask("state").Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("updating audit schedule: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, got, g.flagAMFormat)
}

// auditManagerResourceName resolves the multitype resource argument arg
// (kind "operation" or "audit_schedule") to
// {projects|folders|organizations}/X/locations/L/COLLECTION/ID.
func (g *auditManagerCmds) auditManagerResourceName(cmd *cobra.Command, arg, kind, collection string) (string, error) {
	for _, p := range []string{"projects/", "folders/", "organizations/"} {
		if strings.HasPrefix(arg, p) {
			return arg, nil
		}
	}
	if g.flagAMLocation == "" {
		return "", fmt.Errorf("Error parsing [%s]. The [%s] resource is not properly specified. Failed to find attribute [location].", kind, kind)
	}
	if cmd.Flags().Changed("folder") && cmd.Flags().Changed("organization") {
		return "", fmt.Errorf("At most one of --folder | --organization can be specified.")
	}
	var scope string
	switch {
	case g.flagAMFolder != "":
		scope = "folders/" + g.flagAMFolder
	case g.flagAMOrganization != "":
		scope = "organizations/" + g.flagAMOrganization
	default:
		project, err := g.inv.project()
		if err != nil {
			return "", err
		}
		scope = "projects/" + project
	}
	return fmt.Sprintf("%s/locations/%s/%s/%s", scope, g.flagAMLocation, collection, arg), nil
}

// auditManagerNameLocation returns the location segment of a
// SCOPE/X/locations/L/... resource name.
func auditManagerNameLocation(name string) string {
	if parts := strings.Split(name, "/"); len(parts) >= 4 && parts[2] == "locations" {
		return parts[3]
	}
	return ""
}

// auditManagerRegionalEndpointRegions returns the locations gcloud-python
// 596.0.2's API map lists regional endpoints for, for auditmanager.
func auditManagerRegionalEndpointRegions() []string {
	return []string{"asia-south1", "europe-west1", "me-central2", "us-central1"}
}

// auditManagerEndpoint is util.GetClientInstance's endpoint choice for
// location (596.0.0): "global" counts as no location; in regional mode
// without an api_endpoint_overrides/auditmanager override a regional
// location is required; otherwise --endpoint-mode (or
// regional/endpoint_mode) picks the endpoint (see regionalEndpoint).
func (g *auditManagerCmds) auditManagerEndpoint(location string) (string, error) {
	if location == "global" {
		location = ""
	}
	mode, err := g.inv.endpointMode(g.flagAMEndpointMode)
	if err != nil {
		return "", err
	}
	if location == "" {
		override, _ := g.inv.env.Property("api_endpoint_overrides", "auditmanager")
		if mode == endpointModeRegional && override == "" {
			return "", errors.New("Invalid value for [--location]: A regional location must be provided when" +
				" regional endpoint mode (regional/endpoint_mode=regional) is enabled. Specify" +
				" --location=<REGION> or use --endpoint-mode=global|regional-preferred.")
		}
		// Global endpoint; regionalEndpoint still rejects an invalid mode.
		_, err := regionalEndpoint(mode, "auditmanager", "", nil)
		return "", err
	}
	return regionalEndpoint(mode, "auditmanager", location, auditManagerRegionalEndpointRegions())
}

// auditManagerReportExportFormats checks --report-export-formats (lower-cased,
// as arg_parsers.ArgList(element_type=str.lower) does) and maps it to the
// AuditSchedule's reportExportFormats enum values.
func auditManagerReportExportFormats(formats []string) ([]string, error) {
	var out []string
	for _, f := range formats {
		if strings.ToLower(f) != "pdf" {
			return nil, fmt.Errorf("argument --report-export-formats: %s must be one of [pdf]", strings.ToLower(f))
		}
		out = append(out, "REPORT_EXPORT_FORMAT_PDF")
	}
	return out, nil
}

func (g *auditManagerCmds) runAuditManagerOperationsDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.auditManagerResourceName(cmd, args[0], "operation", "operationDetails")
	if err != nil {
		return err
	}
	endpoint, err := g.auditManagerEndpoint(auditManagerNameLocation(name))
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.inv.clients().AuditManagerAt(ctx, endpoint)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.OperationDetails.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing operation: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, got, g.flagAMFormat)
}
