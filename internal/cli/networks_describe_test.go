package cli

import (
	"strings"
	"testing"
)

func TestComputeNetworksDescribe(t *testing.T) {
	custom := map[string]any{
		"kind": "compute#network", "id": "7", "name": "n1",
		"selfLink":      "https://www.googleapis.com/compute/v1/projects/p1/global/networks/n1",
		"routingConfig": map[string]any{"routingMode": "REGIONAL"},
		"subnetworks":   []any{"https://www.googleapis.com/compute/v1/projects/p1/regions/r1/subnetworks/s1"},
		"mtu":           1460,
	}
	auto := map[string]any{"name": "n2", "autoCreateSubnetworks": true}
	legacy := map[string]any{"name": "n3", "IPv4Range": "10.0.0.0/8", "gatewayIPv4": "10.0.0.1"}
	api := &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/global/networks/n1": custom,
		"projects/p1/global/networks/n2": auto,
		"projects/p1/global/networks/n3": legacy,
	}}
	with := func(res map[string]any, extra map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range res {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}

	cases := []struct {
		name string
		arg  string
		get  string
		want map[string]any
	}{
		{"custom", "n1", "projects/p1/global/networks/n1",
			with(custom, map[string]any{"x_gcloud_subnet_mode": "CUSTOM", "x_gcloud_bgp_routing_mode": "REGIONAL"})},
		{"auto without routing mode", "n2", "projects/p1/global/networks/n2",
			with(auto, map[string]any{"x_gcloud_subnet_mode": "AUTO"})},
		{"legacy", "n3", "projects/p1/global/networks/n3",
			with(legacy, map[string]any{"x_gcloud_subnet_mode": "LEGACY"})},
		{"URL", "https://www.googleapis.com/compute/v1/projects/p1/global/networks/n2", "projects/p1/global/networks/n2",
			with(auto, map[string]any{"x_gcloud_subnet_mode": "AUTO"})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			out, err := runComputeDescribe(t, api, nil, "compute", "networks", "describe", tc.arg, "--project=p1", "--format=json")
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || got[0] != tc.get {
				t.Errorf("requests = %v, want [%s]", got, tc.get)
			}
			assertJSONResource(t, out, tc.want)
		})
	}

	t.Run("not found", func(t *testing.T) {
		_, err := runComputeDescribe(t, api, nil, "compute", "networks", "describe", "nope", "--project=p1")
		if err == nil || !strings.Contains(err.Error(), "describing network") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestComputeSubnetsDescribe(t *testing.T) {
	subnet := map[string]any{
		"kind": "compute#subnetwork", "id": "9", "name": "s1",
		"region":                "https://www.googleapis.com/compute/v1/projects/p1/regions/r1",
		"network":               "https://www.googleapis.com/compute/v1/projects/p1/global/networks/n1",
		"ipCidrRange":           "10.1.0.0/20",
		"privateIpGoogleAccess": true,
		"secondaryIpRanges":     []any{map[string]any{"rangeName": "pods", "ipCidrRange": "10.4.0.0/14"}},
		"stackType":             "IPV4_ONLY",
	}
	api := &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/regions/r1/subnetworks/s1": subnet,
	}}

	cases := []struct {
		name string
		env  map[string]string
		args []string
		get  string
	}{
		{"region flag", nil, []string{"s1", "--region=r1"}, "projects/p1/regions/r1/subnetworks/s1"},
		{"region property", map[string]string{"CLOUDSDK_COMPUTE_REGION": "r1"}, []string{"s1"}, "projects/p1/regions/r1/subnetworks/s1"},
		{"URL", nil, []string{"projects/p1/regions/r1/subnetworks/s1"}, "projects/p1/regions/r1/subnetworks/s1"},
		{"view", nil, []string{"s1", "--region=r1", "--view=with-utilization"},
			"projects/p1/regions/r1/subnetworks/s1?views=WITH_UTILIZATION"},
		{"view enum name", nil, []string{"s1", "--region=r1", "--view=WITH_UTILIZATION"},
			"projects/p1/regions/r1/subnetworks/s1?views=WITH_UTILIZATION"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			args := append([]string{"compute", "networks", "subnets", "describe", "--project=p1", "--format=json"}, tc.args...)
			out, err := runComputeDescribe(t, api, tc.env, args...)
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || got[0] != tc.get {
				t.Errorf("requests = %v, want [%s]", got, tc.get)
			}
			assertJSONResource(t, out, subnet)
		})
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"underspecified", []string{"s1"}, "Underspecified resource [s1]. Specify the [--region] flag."},
		{"bad view", []string{"s1", "--region=r1", "--view=full"}, "argument --view: Invalid choice: 'full'."},
		{"not found", []string{"nope", "--region=r1"}, "describing subnetwork"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"compute", "networks", "subnets", "describe", "--project=p1"}, tc.args...)
			_, err := runComputeDescribe(t, api, nil, args...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
