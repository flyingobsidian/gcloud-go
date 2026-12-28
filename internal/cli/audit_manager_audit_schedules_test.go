package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/oauth2"
	auditmanager "google.golang.org/api/auditmanager/v1"
)

func TestAuditManagerSubcommands(t *testing.T) {
	grp := newAuditManagerCmds(legacyTestInvocation())
	assertSubcommands(t, grp.auditManagerSchedulesCmd, []string{"create", "describe", "list", "update"})
	for _, c := range grp.auditManagerOperationsCmd.Commands() {
		if c.Name() == "describe" && c.RunE == nil {
			t.Error("operations describe has no RunE")
		}
	}
}

func TestAuditManagerBuildSchedule(t *testing.T) {
	grp := newAuditManagerCmds(legacyTestInvocation())
	defer func() {
		grp.flagAMReportFormat, grp.flagAMFrequency, grp.flagAMGcsURI, grp.flagAMFramework = "", "", "", ""
		grp.flagAMStartTime, grp.flagAMTimeZone = "", ""
	}()
	grp.flagAMReportFormat, grp.flagAMFrequency = "ODF", "Weekly"
	grp.flagAMGcsURI, grp.flagAMFramework, grp.flagAMStartTime, grp.flagAMTimeZone = "gs://b", "fedramp_moderate", "2026-03-01T00:00:00Z", "Europe/London"
	got, err := grp.auditManagerBuildSchedule()
	if err != nil {
		t.Fatal(err)
	}
	if got.ReportFormat != "AUDIT_REPORT_FORMAT_ODF" || got.ScheduleConfig.Frequency != "WEEKLY" ||
		got.ScheduleConfig.TimeZone != "Europe/London" || got.GcsUri != "gs://b" {
		t.Errorf("schedule = %+v %+v", got, got.ScheduleConfig)
	}
	grp.flagAMFrequency = "hourly"
	if _, err := grp.auditManagerBuildSchedule(); err == nil ||
		!strings.Contains(err.Error(), "Valid choices are [annually, daily, monthly, quarterly, weekly]") {
		t.Errorf("bad frequency: %v", err)
	}
}

func TestEmitAuditSchedules(t *testing.T) {
	var out, errOut bytes.Buffer
	all := []*auditmanager.AuditSchedule{{
		Name: "projects/p/locations/us/auditSchedules/s1", ComplianceFramework: "fedramp", State: "SCHEDULE_STATE_ACTIVE",
	}}
	if err := emitAuditSchedules(&out, &errOut, all, ""); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")
	if !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[0], "COMPLIANCE_FRAMEWORK") ||
		!strings.HasPrefix(lines[1], "s1") {
		t.Errorf("table = %q", out.String())
	}
	out.Reset()
	if err := emitAuditSchedules(&out, &errOut, nil, ""); err != nil || errOut.String() != "Listed 0 items.\n" {
		t.Errorf("empty: %v %q", err, errOut.String())
	}
}

func TestAuditManagerSchedulesDescribeRegistered(t *testing.T) {
	grp := newAuditManagerCmds(legacyTestInvocation())
	assertSubcommands(t, grp.auditManagerSchedulesCmd, []string{"create", "describe", "list", "update"})
	if grp.auditManagerSchedulesCreateCmd.Flags().Lookup("parameter-overrides") == nil {
		t.Error("audit-schedules create has no --parameter-overrides")
	}
}

func TestAuditManagerCreateWithOverrides(t *testing.T) {
	grp := newAuditManagerCmds(legacyTestInvocation())
	var gotReq string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReq = r.Method + " " + r.URL.Path + "?" + r.URL.RawQuery
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "projects/p/locations/l/auditSchedules/s", "parameterOverrides": gotBody["parameterOverrides"]})
	}))
	defer server.Close()
	defer SetRestTokenSourceForTest(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}))()
	defer SetRestUserProjectForTest("qp")()

	var stdout bytes.Buffer
	grp.inv.stdout = &stdout
	grp.flagAMScheduleID, grp.flagAMFormat = "s", "json"
	overrides, err := parseAuditManagerParameterOverrides(`{"organizations/1/locations/global/cloudControls/c": {"parameters": [{"name": "n", "parameterValue": {"numberValue": 3}}]}}`)
	if err != nil {
		t.Fatal(err)
	}
	sched := &auditmanager.AuditSchedule{GcsUri: "gs://b", ReportFormat: "AUDIT_REPORT_FORMAT_ODF"}
	if err := grp.auditManagerCreateREST(context.Background(), newRESTClient(server.URL+"/v1"), "projects/p/locations/l", sched, map[string]any{"parameterOverrides": overrides}); err != nil {
		t.Fatal(err)
	}
	if gotReq != "POST /v1/projects/p/locations/l/auditSchedules?auditScheduleId=s" {
		t.Errorf("request = %q", gotReq)
	}
	if gotBody["gcsUri"] != "gs://b" || gotBody["parameterOverrides"] == nil {
		t.Errorf("body = %v", gotBody)
	}
	if out := stdout.String(); !strings.Contains(out, `"numberValue": 3`) {
		t.Errorf("output = %s", out)
	}
}

func TestParseAuditManagerParameterOverrides(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "overrides.yaml")
	yamlBody := "organizations/1/locations/global/cloudControls/c:\n  parameters:\n    name: n\n    parameterValue:\n      stringListValue:\n        values: [a, b]\n"
	if err := os.WriteFile(file, []byte(yamlBody), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := parseAuditManagerParameterOverrides(file)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(got)
	if want := `{"organizations/1/locations/global/cloudControls/c":{"parameters":[{"name":"n","parameterValue":{"stringListValue":{"values":["a","b"]}}}]}}`; string(b) != want {
		t.Errorf("file overrides = %s, want %s", b, want)
	}

	got, err = parseAuditManagerParameterOverrides(`{"c": {"parameters": [{"name": "x", "parameterValue": {"boolValue": "yes", "oneofValue": {"name": "y", "parameterValue": {"numberValue": "1.5"}}}}]}}`)
	if err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(got)
	if want := `{"c":{"parameters":[{"name":"x","parameterValue":{"boolValue":true,"oneofValue":{"name":"y","parameterValue":{"numberValue":1.5}}}}]}}`; string(b) != want {
		t.Errorf("inline overrides = %s, want %s", b, want)
	}

	deep := `{"c": {"parameters": {"name": "a", "parameterValue": {"oneofValue": {"name": "b", "parameterValue": {"oneofValue": {"name": "c", "parameterValue": {"oneofValue": {"name": "d", "parameterValue": {"oneofValue": {}}}}}}}}}}}`
	for _, tc := range []struct{ in, want string }{
		{`{}`, "Must be a non-empty map"},
		{`[1, 2]`, "Expected a JSON or YAML object"},
		{`{"c": {"params": []}}`, "valid keys are [parameters]; received: params"},
		{`{"c": {"parameters": [{"name": "x", "parameterValue": {"intValue": 1}}]}}`, "received: intValue"},
		{`{"c": {"parameters": [{"parameterValue": {"numberValue": "abc"}}]}}`, "invalid float value: 'abc'"},
		{deep, "received: oneofValue"},
		{filepath.Join(dir, "missing.json"), "Unable to read file"},
	} {
		if _, err := parseAuditManagerParameterOverrides(tc.in); err == nil || !strings.Contains(err.Error(), tc.want) ||
			!strings.HasPrefix(err.Error(), "argument --parameter-overrides: ") {
			t.Errorf("%s: err = %v, want %q", tc.in, err, tc.want)
		}
	}
}
