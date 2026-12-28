package cli

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// fakeComputeGets serves fixed resources keyed by their path from
// "projects/", and records the paths requested.
type fakeComputeGets struct {
	resources map[string]map[string]any

	mu   sync.Mutex
	gets []string
}

func (f *fakeComputeGets) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer fake-token" {
		http.Error(w, "unauthenticated", http.StatusUnauthorized)
		return
	}
	p := r.URL.Path
	if i := strings.Index(p, "projects/"); i >= 0 {
		p = p[i:]
	}
	q := r.URL.Query()
	q.Del("alt")
	q.Del("prettyPrint")
	if len(q) > 0 {
		p += "?" + q.Encode()
	}
	f.mu.Lock()
	f.gets = append(f.gets, p)
	f.mu.Unlock()
	res, ok := f.resources[strings.SplitN(p, "?", 2)[0]]
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
			"code": 404, "message": "The resource '" + p + "' was not found",
		}})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (f *fakeComputeGets) requested() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.gets...)
}

// runComputeDescribe runs args against api with extra environment vars, and
// returns stdout and the error.
func runComputeDescribe(t *testing.T, api http.Handler, env map[string]string, args ...string) (string, error) {
	t.Helper()
	inv, stdout, _ := newFakeAPIFactoryEnv(t, api, env)()
	err := runInvocation(inv, args...)
	return stdout.String(), err
}

// assertJSONResource checks that out is JSON equal to want.
func assertJSONResource(t *testing.T, out string, want map[string]any) {
	t.Helper()
	var got, wantRT map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not a JSON object: %v\n%s", err, out)
	}
	b, _ := json.Marshal(want)
	json.Unmarshal(b, &wantRT)
	if !reflect.DeepEqual(got, wantRT) {
		t.Errorf("output = %v\nwant %v", got, wantRT)
	}
}

func TestResolveComputeRef(t *testing.T) {
	global := computeScopeGlobal
	templates := computeResourceArg{collection: "instanceTemplates",
		scopes: []computeScopeKind{computeScopeGlobal, computeScopeRegion}, defaultScope: &global}
	subnets := computeResourceArg{collection: "subnetworks", scopes: []computeScopeKind{computeScopeRegion}}
	firewalls := computeResourceArg{collection: "firewalls", scopes: []computeScopeKind{computeScopeGlobal}}

	cases := []struct {
		name    string
		arg     computeResourceArg
		res     string
		flags   computeScopeFlags
		env     map[string]string
		want    computeRef
		wantErr string
	}{
		{name: "zone flag", arg: diskResourceArg(), res: "d", flags: computeScopeFlags{zone: "z1"},
			want: computeRef{"p", computeScopeZone, "z1", "d"}},
		{name: "region flag", arg: diskResourceArg(), res: "d", flags: computeScopeFlags{region: "r1"},
			want: computeRef{"p", computeScopeRegion, "r1", "d"}},
		{name: "region flag beats zone property", arg: diskResourceArg(), res: "d", flags: computeScopeFlags{region: "r1"},
			env:  map[string]string{"CLOUDSDK_COMPUTE_ZONE": "z9"},
			want: computeRef{"p", computeScopeRegion, "r1", "d"}},
		{name: "zone property first", arg: diskResourceArg(), res: "d",
			env:  map[string]string{"CLOUDSDK_COMPUTE_ZONE": "z9", "CLOUDSDK_COMPUTE_REGION": "r9"},
			want: computeRef{"p", computeScopeZone, "z9", "d"}},
		{name: "region property", arg: diskResourceArg(), res: "d",
			env:  map[string]string{"CLOUDSDK_COMPUTE_REGION": "r9"},
			want: computeRef{"p", computeScopeRegion, "r9", "d"}},
		{name: "zone URL flag", arg: diskResourceArg(), res: "d", flags: computeScopeFlags{zone: "https://www.googleapis.com/compute/v1/projects/p/zones/z2"},
			want: computeRef{"p", computeScopeZone, "z2", "d"}},
		{name: "underspecified multi-scope", arg: diskResourceArg(), res: "d",
			wantErr: "Underspecified resource [d]. Specify one of the [--region, --zone] flags."},
		{name: "both flags", arg: diskResourceArg(), res: "d", flags: computeScopeFlags{zone: "z", region: "r"},
			wantErr: "At most one of --region | --zone can be specified."},
		{name: "full URL", arg: diskResourceArg(), res: "https://compute.googleapis.com/compute/v1/projects/p2/regions/r2/disks/d2",
			flags: computeScopeFlags{zone: "ignored"},
			want:  computeRef{"p2", computeScopeRegion, "r2", "d2"}},
		{name: "relative URL", arg: diskResourceArg(), res: "projects/p2/zones/z2/disks/d2",
			want: computeRef{"p2", computeScopeZone, "z2", "d2"}},
		{name: "URL of another collection", arg: diskResourceArg(), res: "projects/p2/zones/z2/instances/i",
			wantErr: "expected a name or disks URL"},
		{name: "URL of unsupported scope", arg: diskResourceArg(), res: "projects/p2/global/disks/d",
			wantErr: "expected a name or disks URL"},
		{name: "default scope", arg: templates, res: "t",
			env:  map[string]string{"CLOUDSDK_COMPUTE_REGION": "r9"},
			want: computeRef{"p", computeScopeGlobal, "", "t"}},
		{name: "default scope overridden", arg: templates, res: "t", flags: computeScopeFlags{region: "r1"},
			want: computeRef{"p", computeScopeRegion, "r1", "t"}},
		{name: "single scope property", arg: subnets, res: "s",
			env:  map[string]string{"CLOUDSDK_COMPUTE_REGION": "r9"},
			want: computeRef{"p", computeScopeRegion, "r9", "s"}},
		{name: "single scope ignores zone", arg: subnets, res: "s", flags: computeScopeFlags{zone: "z", region: "r1"},
			want: computeRef{"p", computeScopeRegion, "r1", "s"}},
		{name: "single scope underspecified", arg: subnets, res: "s",
			wantErr: "Underspecified resource [s]. Specify the [--region] flag."},
		{name: "global", arg: firewalls, res: "f",
			want: computeRef{"p", computeScopeGlobal, "", "f"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"CLOUDSDK_CORE_PROJECT": "p"}
			for k, v := range tc.env {
				env[k] = v
			}
			inv, _, _ := newTestInvocation(t, env, "")
			s := &computeCmds{inv: inv}
			got, err := s.resolveComputeRef(tc.res, tc.arg, tc.flags)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("ref = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestComputeDisksDescribe(t *testing.T) {
	zonal := map[string]any{
		"kind": "compute#disk", "id": "123", "name": "d1", "sizeGb": "10", "status": "READY",
		"zone":     "https://www.googleapis.com/compute/v1/projects/p1/zones/z1",
		"selfLink": "https://www.googleapis.com/compute/v1/projects/p1/zones/z1/disks/d1",
		"labels":   map[string]any{"env": "test"},
		"type":     "https://www.googleapis.com/compute/v1/projects/p1/zones/z1/diskTypes/pd-balanced",
	}
	regional := map[string]any{
		"kind": "compute#disk", "name": "d2", "sizeGb": "200",
		"region":       "https://www.googleapis.com/compute/v1/projects/p1/regions/r1",
		"replicaZones": []any{"z1", "z2"},
	}
	api := &fakeComputeGets{resources: map[string]map[string]any{
		"projects/p1/zones/z1/disks/d1":   zonal,
		"projects/p1/regions/r1/disks/d2": regional,
	}}

	cases := []struct {
		name string
		env  map[string]string
		args []string
		get  string
		want map[string]any
	}{
		{"zone flag", nil, []string{"d1", "--zone=z1"}, "projects/p1/zones/z1/disks/d1", zonal},
		{"region flag", nil, []string{"d2", "--region=r1"}, "projects/p1/regions/r1/disks/d2", regional},
		{"zone property", map[string]string{"CLOUDSDK_COMPUTE_ZONE": "z1"}, []string{"d1"}, "projects/p1/zones/z1/disks/d1", zonal},
		{"region property", map[string]string{"CLOUDSDK_COMPUTE_REGION": "r1"}, []string{"d2"}, "projects/p1/regions/r1/disks/d2", regional},
		{"URL", nil, []string{"https://www.googleapis.com/compute/v1/projects/p1/regions/r1/disks/d2"}, "projects/p1/regions/r1/disks/d2", regional},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(api.requested())
			args := append([]string{"compute", "disks", "describe", "--project=p1", "--format=json"}, tc.args...)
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

	t.Run("default format is YAML", func(t *testing.T) {
		out, err := runComputeDescribe(t, api, nil, "compute", "disks", "describe", "d1", "--project=p1", "--zone=z1")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "name: d1\n") || !strings.Contains(out, `sizeGb: "10"`+"\n") {
			t.Errorf("output = %q", out)
		}
	})

	for _, tc := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"underspecified", []string{"d1"}, "Underspecified resource [d1]. Specify one of the [--region, --zone] flags."},
		{"both flags", []string{"d1", "--zone=z1", "--region=r1"}, "none of the others can be"},
		{"not found", []string{"nope", "--zone=z1"}, "describing disk"},
		{"no name", nil, "accepts 1 arg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"compute", "disks", "describe", "--project=p1"}, tc.args...)
			_, err := runComputeDescribe(t, api, nil, args...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
