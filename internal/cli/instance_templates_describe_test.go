package cli

import (
	"strings"
	"testing"
)

func TestComputeInstanceTemplatesDescribe(t *testing.T) {
	global := map[string]any{
		"kind": "compute#instanceTemplate", "id": "42", "name": "t1",
		"selfLink": "https://www.googleapis.com/compute/v1/projects/p1/global/instanceTemplates/t1",
		"properties": map[string]any{
			"machineType": "e2-small",
			"scheduling":  map[string]any{"preemptible": true},
			"disks":       []any{map[string]any{"boot": true, "autoDelete": true, "type": "PERSISTENT"}},
		},
	}
	regional := map[string]any{
		"kind": "compute#instanceTemplate", "name": "t2",
		"region":     "https://www.googleapis.com/compute/v1/projects/p1/regions/r1",
		"properties": map[string]any{"machineType": "n2-standard-4"},
	}
	api := &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/global/instanceTemplates/t1":     global,
		"projects/p1/regions/r1/instanceTemplates/t2": regional,
	}}

	cases := []struct {
		name string
		env  map[string]string
		args []string
		get  string
		want map[string]any
	}{
		{"global by default", nil, []string{"t1"}, "projects/p1/global/instanceTemplates/t1", global},
		{"region property ignored", map[string]string{"CLOUDSDK_COMPUTE_REGION": "r1"}, []string{"t1"},
			"projects/p1/global/instanceTemplates/t1", global},
		{"region flag", nil, []string{"t2", "--region=r1"}, "projects/p1/regions/r1/instanceTemplates/t2", regional},
		{"regional URL", nil, []string{"projects/p1/regions/r1/instanceTemplates/t2"},
			"projects/p1/regions/r1/instanceTemplates/t2", regional},
		{"global URL", nil, []string{"https://compute.googleapis.com/compute/v1/projects/p1/global/instanceTemplates/t1"},
			"projects/p1/global/instanceTemplates/t1", global},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			args := append([]string{"compute", "instance-templates", "describe", "--project=p1", "--format=json"}, tc.args...)
			out, err := runComputeDescribe(t, api, tc.env, args...)
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || got[0] != tc.get {
				t.Errorf("requests = %v, want [%s]", got, tc.get)
			}
			assertJSONResource(t, out, tc.want)
		})
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"not found", []string{"nope"}, "describing instance template"},
		{"zonal URL", []string{"projects/p1/zones/z1/instanceTemplates/t"}, "expected a name or instanceTemplates URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"compute", "instance-templates", "describe", "--project=p1"}, tc.args...)
			_, err := runComputeDescribe(t, api, nil, args...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
