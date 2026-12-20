package cli

import (
	"strings"
	"testing"
)

func TestComputeFirewallRulesDescribe(t *testing.T) {
	rule := map[string]any{
		"kind": "compute#firewall", "id": "5", "name": "allow-ssh",
		"network":      "https://www.googleapis.com/compute/v1/projects/p1/global/networks/default",
		"direction":    "INGRESS",
		"priority":     1000,
		"sourceRanges": []any{"35.235.240.0/20"},
		"allowed":      []any{map[string]any{"IPProtocol": "tcp", "ports": []any{"22"}}},
		"targetTags":   []any{"ssh"},
		"logConfig":    map[string]any{"enable": true},
		"selfLink":     "https://www.googleapis.com/compute/v1/projects/p1/global/firewalls/allow-ssh",
	}
	api := &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/global/firewalls/allow-ssh": rule,
	}}

	for _, tc := range []struct{ name, arg string }{
		{"name", "allow-ssh"},
		{"URL", "https://www.googleapis.com/compute/v1/projects/p1/global/firewalls/allow-ssh"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			out, err := runComputeDescribe(t, api, nil, "compute", "firewall-rules", "describe", tc.arg, "--project=p1", "--format=json")
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || got[0] != "projects/p1/global/firewalls/allow-ssh" {
				t.Errorf("requests = %v", got)
			}
			assertJSONResource(t, out, rule)
		})
	}

	t.Run("not found", func(t *testing.T) {
		_, err := runComputeDescribe(t, api, nil, "compute", "firewall-rules", "describe", "nope", "--project=p1")
		if err == nil || !strings.Contains(err.Error(), "describing firewall rule") {
			t.Errorf("err = %v", err)
		}
	})
}
