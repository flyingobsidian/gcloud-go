package cli

import (
	"slices"
	"testing"

	"github.com/spf13/cobra"
	runv2 "google.golang.org/api/run/v2"
)

func TestRunEndpoint(t *testing.T) {
	for _, tc := range []struct {
		name, flag, property, region, want, wantErr string
	}{
		{name: "unset", region: "europe-west2", want: "https://europe-west2-run.googleapis.com/"},
		{name: "unset no region", want: ""},
		{name: "global", flag: "global", region: "us-central1", want: "https://us-central1-run.googleapis.com/"},
		{name: "regional", flag: "regional", region: "europe-west2", want: "https://run.europe-west2.rep.googleapis.com/"},
		{name: "regional unknown region", flag: "regional", region: "mars-north1", want: "https://run.mars-north1.rep.googleapis.com/"},
		{name: "regional-preferred known", flag: "regional-preferred", region: "us-east7", want: "https://run.us-east7.rep.googleapis.com/"},
		{name: "regional-preferred unknown", flag: "regional-preferred", region: "mars-north1", want: ""},
		{name: "regional no region", flag: "regional", want: ""},
		{name: "property", property: "regional", region: "us-west2", want: "https://run.us-west2.rep.googleapis.com/"},
		{name: "flag overrides property", flag: "global", property: "regional", region: "us-west2", want: "https://us-west2-run.googleapis.com/"},
		{name: "invalid", flag: "foo", region: "us-west2", wantErr: "argument --endpoint-mode: Invalid choice: 'foo'.\n\nValid choices are [global, regional, regional-preferred]."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vars := map[string]string{}
			if tc.property != "" {
				vars["CLOUDSDK_REGIONAL_ENDPOINT_MODE"] = tc.property
			}
			inv, _, _ := newTestInvocation(t, vars, "")
			s := &runCmds{inv: inv, flagRunEndpointMode: tc.flag}
			got, err := s.runEndpoint(tc.region)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("endpoint = %q, want %q", got, tc.want)
			}
		})
	}
}

// The commands gcloud-python 594.0.1 marks RegionalEndpointsSupported have
// --endpoint-mode; logs, domain-mappings, multi-region-services and regions
// don't.
func TestRunEndpointModeFlag(t *testing.T) {
	s := newRunCmds(legacyTestInvocation())
	var walk func(c *cobra.Command, path []string, inGroup bool)
	walk = func(c *cobra.Command, path []string, inGroup bool) {
		if len(path) == 1 && slices.Contains(runEndpointModeGroups(), c.Name()) {
			inGroup = true
		}
		if c.Name() == "logs" {
			inGroup = false
		}
		if c.Runnable() {
			has := c.Flags().Lookup("endpoint-mode") != nil
			if has != inGroup {
				t.Errorf("run %v: --endpoint-mode present = %v, want %v", path, has, inGroup)
			}
		}
		for _, sub := range c.Commands() {
			walk(sub, append(slices.Clone(path), sub.Name()), inGroup)
		}
	}
	for _, c := range s.runCmd.Commands() {
		walk(c, []string{c.Name()}, false)
	}
	for _, path := range [][]string{{"deploy"}, {"services", "list"}, {"jobs", "executions", "list"}, {"worker-pools", "revisions", "list"}} {
		c, _, err := s.runCmd.Find(path)
		if err != nil || c.Flags().Lookup("endpoint-mode") == nil {
			t.Errorf("run %v: missing --endpoint-mode (err %v)", path, err)
		}
	}
}

func TestRunListAllRegionsRequiresRegionWhenRegional(t *testing.T) {
	want := "You must specify a region using the `--region` flag when regional endpoints are enabled."
	for _, group := range []string{"services", "jobs"} {
		inv, _, _ := newTestInvocation(t, map[string]string{"CLOUDSDK_REGIONAL_ENDPOINT_MODE": "regional"}, "")
		err := runInvocation(inv, "run", group, "list", "--project", "p")
		if err == nil || err.Error() != want {
			t.Errorf("run %s list: err = %v, want %q", group, err, want)
		}
		inv, _, _ = newTestInvocation(t, nil, "")
		err = runInvocation(inv, "run", group, "list", "--project", "p", "--endpoint-mode", "regional")
		if err == nil || err.Error() != want {
			t.Errorf("run %s list --endpoint-mode regional: err = %v, want %q", group, err, want)
		}
	}
}

func TestRunWPApplyVpcConnector(t *testing.T) {
	newTmpl := func(nics int) *runv2.GoogleCloudRunV2WorkerPoolRevisionTemplate {
		va := &runv2.GoogleCloudRunV2VpcAccess{Connector: "old", Egress: "ALL_TRAFFIC"}
		for range nics {
			va.NetworkInterfaces = append(va.NetworkInterfaces, &runv2.GoogleCloudRunV2NetworkInterface{Network: "n"})
		}
		return &runv2.GoogleCloudRunV2WorkerPoolRevisionTemplate{VpcAccess: va}
	}
	tmpl := newTmpl(0)
	runWPApplyVpcConnector(tmpl, "", false)
	if tmpl.VpcAccess.Connector != "old" || tmpl.VpcAccess.Egress != "ALL_TRAFFIC" {
		t.Errorf("no flags: got %+v", tmpl.VpcAccess)
	}
	runWPApplyVpcConnector(tmpl, "new", false)
	if tmpl.VpcAccess.Connector != "new" || tmpl.VpcAccess.Egress != "ALL_TRAFFIC" {
		t.Errorf("--vpc-connector: got %+v", tmpl.VpcAccess)
	}
	runWPApplyVpcConnector(tmpl, "", true)
	if tmpl.VpcAccess.Connector != "" || tmpl.VpcAccess.Egress != "" {
		t.Errorf("--clear-vpc-connector: got %+v", tmpl.VpcAccess)
	}
	tmpl = newTmpl(1)
	runWPApplyVpcConnector(tmpl, "", true)
	if tmpl.VpcAccess.Connector != "" || tmpl.VpcAccess.Egress != "ALL_TRAFFIC" {
		t.Errorf("--clear-vpc-connector with Direct VPC: got %+v", tmpl.VpcAccess)
	}
}

func TestRunWPDeployVpcConnectorConflict(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "run", "worker-pools", "deploy", "wp", "--project", "p", "--region", "us-central1",
		"--image", "i", "--vpc-connector", "c", "--clear-vpc-connector")
	want := "Cannot specify both --vpc-connector and --clear-vpc-connector."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
