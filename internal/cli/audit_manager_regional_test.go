package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAuditManagerEndpoint(t *testing.T) {
	for _, tc := range []struct {
		mode, location, want, wantErr string
	}{
		{"", "us-central1", "", ""},
		{"global", "us-central1", "", ""},
		{"regional-preferred", "us-central1", "https://auditmanager.us-central1.rep.googleapis.com/", ""},
		{"regional-preferred", "europe-west2", "", ""},
		{"regional", "europe-west2", "https://auditmanager.europe-west2.rep.googleapis.com/", ""},
		{"regional-preferred", "global", "", ""},
		{"regional", "global", "", "Invalid value for [--location]: A regional location must be provided when regional endpoint mode (regional/endpoint_mode=regional) is enabled. Specify --location=<REGION> or use --endpoint-mode=global|regional-preferred."},
		{"regional", "", "", "A regional location must be provided"},
		{"bogus", "us-central1", "", "argument --endpoint-mode: Invalid choice"},
	} {
		g := newAuditManagerCmds(legacyTestInvocation())
		g.flagAMEndpointMode = tc.mode
		got, err := g.auditManagerEndpoint(tc.location)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("mode %q location %q: err = %v, want %q", tc.mode, tc.location, err, tc.wantErr)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("mode %q location %q: got %q, %v; want %q", tc.mode, tc.location, got, err, tc.want)
		}
	}
}

func TestAuditManagerReportExportFormats(t *testing.T) {
	if got, err := auditManagerReportExportFormats([]string{"PDF"}); err != nil || len(got) != 1 || got[0] != "REPORT_EXPORT_FORMAT_PDF" {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := auditManagerReportExportFormats([]string{"docx"}); err == nil || err.Error() != "argument --report-export-formats: docx must be one of [pdf]" {
		t.Errorf("err = %v", err)
	}
}

func TestAuditManagerScheduleResourceName(t *testing.T) {
	g := newAuditManagerCmds(legacyTestInvocation())
	cmd := g.auditManagerSchedulesDescribeCmd
	full := "folders/1/locations/us-central1/auditSchedules/s"
	if got, err := g.auditManagerResourceName(cmd, full, "audit_schedule", "auditSchedules"); err != nil || got != full {
		t.Errorf("full name: got %q, %v", got, err)
	}
	if _, err := g.auditManagerResourceName(cmd, "s", "audit_schedule", "auditSchedules"); err == nil ||
		!strings.Contains(err.Error(), "Error parsing [audit_schedule]") {
		t.Errorf("no location: err = %v", err)
	}
	g.flagAMLocation, g.flagAMOrganization = "us-central1", "9"
	if got, err := g.auditManagerResourceName(cmd, "s", "audit_schedule", "auditSchedules"); err != nil ||
		got != "organizations/9/locations/us-central1/auditSchedules/s" {
		t.Errorf("organization: got %q, %v", got, err)
	}
	for _, f := range []string{"folder", "organization", "location"} {
		if cmd.Flags().Lookup(f) == nil {
			t.Errorf("describe: missing --%s", f)
		}
	}
	for _, c := range []string{"create", "list", "update"} {
		sub, _, _ := g.auditManagerSchedulesCmd.Find([]string{c})
		if sub.Flags().Lookup("endpoint-mode") == nil {
			t.Errorf("%s: missing --endpoint-mode", c)
		}
	}
	if cmd.Flags().Lookup("endpoint-mode") != nil {
		t.Error("describe should not have --endpoint-mode")
	}
}

// auditManagerFakeAPI records requests and answers with an AuditSchedule.
type auditManagerFakeAPI struct {
	reqs, bodies []string
}

func (a *auditManagerFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	a.reqs = append(a.reqs, r.Method+" "+r.URL.Path)
	a.bodies = append(a.bodies, string(b))
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"name": "projects/p/locations/us-central1/auditSchedules/s", "state": "SCHEDULE_STATE_PAUSED"}`)
}

func TestAuditManagerSchedulesUpdateShortName(t *testing.T) {
	api := &auditManagerFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "audit-manager", "audit-schedules", "update", "s", "--location", "us-central1",
		"--project", "p", "--state", "paused"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/projects/p/locations/us-central1/auditSchedules/s"; len(api.reqs) != 1 || api.reqs[0] != want {
		t.Errorf("requests = %v, want %s", api.reqs, want)
	}
}

func TestAuditManagerSchedulesDescribeRejectsRegionalMode(t *testing.T) {
	inv, _, _ := newTestInvocation(t, map[string]string{"CLOUDSDK_REGIONAL_ENDPOINT_MODE": "regional"}, "")
	err := runInvocation(inv, "audit-manager", "audit-schedules", "describe", "projects/p/locations/us-central1/auditSchedules/s")
	if err == nil || !strings.Contains(err.Error(), "does not support regional endpoints") {
		t.Errorf("err = %v", err)
	}
}
