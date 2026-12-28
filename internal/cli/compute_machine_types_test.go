package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func machineTypesFake() (api *fakeComputeGets, e2, n1, old map[string]any) {
	const base = "https://www.googleapis.com/compute/v1/projects/p1/zones/"
	e2 = map[string]any{
		"kind": "compute#machineType", "id": "1", "name": "e2-small", "zone": "z1",
		"guestCpus": 2, "memoryMb": 2048, "maximumPersistentDisks": 128,
		"maximumPersistentDisksSizeGb": "263168", "isSharedCpu": true,
		"description": "2 vCPUs, 2 GB RAM", "selfLink": base + "z1/machineTypes/e2-small",
	}
	n1 = map[string]any{
		"kind": "compute#machineType", "name": "n1-standard-1", "zone": "z2",
		"guestCpus": 1, "memoryMb": 3840, "selfLink": base + "z2/machineTypes/n1-standard-1",
		"deprecated": map[string]any{"state": "DEPRECATED", "replacement": base + "z2/machineTypes/n2-standard-2"},
	}
	old = map[string]any{
		"kind": "compute#machineType", "name": "f1-micro", "zone": "z1",
		"guestCpus": 1, "memoryMb": 614, "selfLink": base + "z1/machineTypes/f1-micro",
		"deprecated": map[string]any{"state": "OBSOLETE"},
	}
	api = &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/aggregated/machineTypes": {"items": map[string]any{
			"zones/z1": map[string]any{"machineTypes": []any{e2, old}},
			"zones/z2": map[string]any{"machineTypes": []any{n1}},
			"zones/z3": map[string]any{"warning": map[string]any{"code": "NO_RESULTS_ON_PAGE"}},
		}},
		"projects/p1/zones/z1/machineTypes":          {"items": []any{e2, old}},
		"projects/p1/zones/z1/machineTypes/e2-small": e2,
	}}
	return api, e2, n1, old
}

func TestComputeMachineTypesList(t *testing.T) {
	api, e2, n1, old := machineTypesFake()

	t.Run("default table hides obsolete", func(t *testing.T) {
		out, err := runComputeDescribe(t, api, nil, "compute", "machine-types", "list", "--project=p1")
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("output = %q", out)
		}
		for i, want := range [][]string{
			{"NAME", "ZONE", "CPUS", "MEMORY_GB", "DEPRECATED"},
			{"e2-small", "z1", "2", "2.00"},
			{"n1-standard-1", "z2", "1", "3.75", "DEPRECATED"},
		} {
			if got := strings.Fields(lines[i]); !reflect.DeepEqual(got, want) {
				t.Errorf("line %d = %q, want %q", i, got, want)
			}
		}
	})

	for _, tc := range []struct {
		name string
		args []string
		get  string
		want []map[string]any
	}{
		{"json", []string{"--format=json"}, "projects/p1/aggregated/machineTypes", []map[string]any{e2, n1}},
		{"empty filter shows obsolete", []string{"--format=json", "--filter="}, "projects/p1/aggregated/machineTypes", []map[string]any{e2, old, n1}},
		{"own filter replaces default", []string{"--format=json", "--filter=guestCpus=1"}, "projects/p1/aggregated/machineTypes", []map[string]any{old, n1}},
		{"zones", []string{"--format=json", "--zones=z1"}, "projects/p1/zones/z1/machineTypes", []map[string]any{e2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			args := append([]string{"compute", "machine-types", "list", "--project=p1"}, tc.args...)
			out, err := runComputeDescribe(t, api, nil, args...)
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || !strings.HasPrefix(got[0], tc.get) {
				t.Errorf("requests = %v, want [%s]", got, tc.get)
			}
			var got, want []map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("output is not a JSON list: %v\n%s", err, out)
			}
			b, _ := json.Marshal(tc.want)
			json.Unmarshal(b, &want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("output = %v\nwant %v", got, want)
			}
		})
	}

	t.Run("uri", func(t *testing.T) {
		out, err := runComputeDescribe(t, api, nil, "compute", "machine-types", "list", "--project=p1", "--uri")
		if err != nil {
			t.Fatal(err)
		}
		want := e2["selfLink"].(string) + "\n" + n1["selfLink"].(string) + "\n"
		if out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("no regions flag", func(t *testing.T) {
		_, err := runComputeDescribe(t, api, nil, "compute", "machine-types", "list", "--project=p1", "--regions=r1")
		if err == nil || !strings.Contains(err.Error(), "unknown flag: --regions") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestComputeSize(t *testing.T) {
	for _, tc := range []struct {
		mib  float64
		want string
	}{{0, "0"}, {614, "0.60"}, {3840, "3.75"}, {1024, "1.00"}, {6656, "6.50"}} {
		if got := computeSize(tc.mib, 1<<20, 1<<30, 2); got != tc.want {
			t.Errorf("computeSize(%v) = %q, want %q", tc.mib, got, tc.want)
		}
	}
}

func TestComputeMachineTypesDescribe(t *testing.T) {
	api, e2, _, _ := machineTypesFake()
	for _, tc := range []struct {
		name string
		env  map[string]string
		args []string
	}{
		{"zone flag", nil, []string{"e2-small", "--zone=z1"}},
		{"zone property", map[string]string{"CLOUDSDK_COMPUTE_ZONE": "z1"}, []string{"e2-small"}},
		{"URL", nil, []string{"https://www.googleapis.com/compute/v1/projects/p1/zones/z1/machineTypes/e2-small"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			args := append([]string{"compute", "machine-types", "describe", "--project=p1", "--format=json"}, tc.args...)
			out, err := runComputeDescribe(t, api, tc.env, args...)
			if err != nil {
				t.Fatal(err)
			}
			if got := api.requested()[before:]; len(got) != 1 || got[0] != "projects/p1/zones/z1/machineTypes/e2-small" {
				t.Errorf("requests = %v", got)
			}
			assertJSONResource(t, out, e2)
		})
	}

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"underspecified", []string{"e2-small"}, "Underspecified resource [e2-small]. Specify the [--zone] flag."},
		{"not found", []string{"nope", "--zone=z1"}, "describing machine type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"compute", "machine-types", "describe", "--project=p1"}, tc.args...)
			_, err := runComputeDescribe(t, api, nil, args...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
