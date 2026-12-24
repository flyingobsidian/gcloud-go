package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cdExportCluster is a hypercomputecluster v1 cluster with output-only
// fields (createTime, updateTime, reconciling, the slurm login node
// instances, the storage resource's bucket) and int64 fields, which the API
// encodes as strings.
const cdExportCluster = `{
  "name": "projects/p/locations/us-central1/clusters/c1",
  "description": "d",
  "createTime": "2026-01-01T00:00:00Z",
  "updateTime": "2026-01-02T00:00:00Z",
  "reconciling": true,
  "labels": {"env": "prod"},
  "computeResources": {"cpu": {"config": {"newOnDemandInstances": {"zone": "us-central1-a", "machineType": "n2-standard-2"}}}},
  "storageResources": {"home": {"bucket": {"bucket": "b"}, "config": {"existingBucket": {"bucket": "b"}}}},
  "orchestrator": {"slurm": {
    "nodeSets": [{"id": "ns", "computeId": "cpu", "staticNodeCount": "2", "computeInstance": {"bootDisk": {"type": "pd-ssd", "sizeGb": "100"}}}],
    "partitions": [{"id": "p1", "nodeSetIds": ["ns"]}],
    "defaultPartition": "p1",
    "loginNodes": {"count": "1", "zone": "us-central1-a", "machineType": "n2-standard-2", "instances": [{"instance": "i"}]}
  }}
}`

// cdExportYAML is cdExportCluster as gcloud-python's export writes it. Since
// 596.0.0 the output-only fields inside map entries (the storage resource's
// bucket) are dropped too.
const cdExportYAML = `computeResources:
  cpu:
    config:
      newOnDemandInstances:
        machineType: n2-standard-2
        zone: us-central1-a
description: d
labels:
  env: prod
name: projects/p/locations/us-central1/clusters/c1
orchestrator:
  slurm:
    defaultPartition: p1
    loginNodes:
      count: 1
      machineType: n2-standard-2
      zone: us-central1-a
    nodeSets:
    - computeId: cpu
      computeInstance:
        bootDisk:
          sizeGb: 100
          type: pd-ssd
      id: ns
      staticNodeCount: 2
    partitions:
    - id: p1
      nodeSetIds:
      - ns
storageResources:
  home:
    config:
      existingBucket:
        bucket: b
`

// cdImportFakeAPI serves cluster c1 (cdExportCluster), c2 (minimal), and
// 404 for any other cluster.
type cdImportFakeAPI struct {
	requests []string
	bodies   []string
}

func (f *cdImportFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	f.bodies = append(f.bodies, string(body))
	w.Header().Set("Content-Type", "application/json")
	p := r.URL.Path
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/clusters/c1"):
		fmt.Fprint(w, cdExportCluster)
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/clusters/c2"):
		fmt.Fprint(w, `{"name":"projects/p/locations/us-central1/clusters/c2","description":"same"}`)
	case r.Method == http.MethodPatch, r.Method == http.MethodPost:
		fmt.Fprint(w, `{"name":"projects/p/locations/us-central1/operations/op1","done":true}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":404,"message":"not found","status":"NOT_FOUND"}}`)
	}
}

func TestClusterDirectorClustersExportStdout(t *testing.T) {
	inv, stdout, stderr := newFakeAPIInvocation(t, &cdImportFakeAPI{})
	if err := runInvocation(inv, "cluster-director", "clusters", "export", "c1", "--location", "us-central1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != cdExportYAML {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, cdExportYAML)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", stderr)
	}
}

func TestClusterDirectorClustersExportDestination(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "c.yaml")
	inv, stdout, stderr := newFakeAPIInvocation(t, &cdImportFakeAPI{})
	if err := runInvocation(inv, "cluster-director", "clusters", "export", "c1", "--location", "us-central1", "--project", "p", "--destination", dest); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != cdExportYAML {
		t.Errorf("file =\n%s\nwant\n%s", got, cdExportYAML)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if want := "Exported [projects/p/locations/us-central1/clusters/c1] to '" + dest + "'.\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestClusterDirectorClustersImportUpdate(t *testing.T) {
	src := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(src, []byte(cdExportYAML), 0600); err != nil {
		t.Fatal(err)
	}
	api := &cdImportFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "import", "c1", "--location", "us-central1", "--project", "p", "--source", src, "--format", "value(description)"); err != nil {
		t.Fatal(err)
	}
	wantReqs := []string{
		"GET /v1/projects/p/locations/us-central1/clusters/c1?alt=json&prettyPrint=false",
		"PATCH /v1/projects/p/locations/us-central1/clusters/c1?alt=json&prettyPrint=false&updateMask=%2A",
		"GET /v1/projects/p/locations/us-central1/clusters/c1?alt=json&prettyPrint=false",
	}
	if strings.Join(api.requests, "\n") != strings.Join(wantReqs, "\n") {
		t.Errorf("requests =\n%s\nwant\n%s", strings.Join(api.requests, "\n"), strings.Join(wantReqs, "\n"))
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(api.bodies[1]), &sent); err != nil {
		t.Fatal(err)
	}
	if _, ok := sent["createTime"]; ok {
		t.Errorf("body has createTime: %s", api.bodies[1])
	}
	// int64 fields go out as JSON strings, as the API encodes them.
	if !strings.Contains(api.bodies[1], `"staticNodeCount":"2"`) || !strings.Contains(api.bodies[1], `"sizeGb":"100"`) {
		t.Errorf("body = %s, want int64 fields", api.bodies[1])
	}
	if stdout.String() != "d\n" {
		t.Errorf("stdout = %q, want the cluster", stdout)
	}
	if want := "Request issued for: [c1]\nWaiting for operation [projects/p/locations/us-central1/operations/op1] to complete...done.\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestClusterDirectorClustersImportCreateAsyncStdin(t *testing.T) {
	api := &cdImportFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	inv.stdin = strings.NewReader("description: new\nlabels:\n  a: b\n")
	if err := runInvocation(inv, "cluster-director", "clusters", "import", "c3", "--location", "us-central1", "--project", "p", "--async", "--format", "value(name)"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/projects/p/locations/us-central1/clusters?alt=json&clusterId=c3&prettyPrint=false"; len(api.requests) != 2 || api.requests[1] != want {
		t.Errorf("requests = %v, want GET then %s", api.requests, want)
	}
	if want := `{"description":"new","labels":{"a":"b"}}`; api.bodies[1] != want+"\n" && api.bodies[1] != want {
		t.Errorf("body = %s, want %s", api.bodies[1], want)
	}
	if stdout.String() != "projects/p/locations/us-central1/operations/op1\n" {
		t.Errorf("stdout = %q, want the operation", stdout)
	}
	if want := "Request issued for: [c3]\nCheck operation [projects/p/locations/us-central1/operations/op1] for status.\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestClusterDirectorClustersImportNoChanges(t *testing.T) {
	api := &cdImportFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	inv.stdin = strings.NewReader("name: projects/p/locations/us-central1/clusters/c2\ndescription: same\n")
	if err := runInvocation(inv, "cluster-director", "clusters", "import", "c2", "--location", "us-central1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if len(api.requests) != 1 {
		t.Errorf("requests = %v, want only the GET", api.requests)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if want := "Request not sent for [projects/p/locations/us-central1/clusters/c2]: No changes detected.\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestClusterDirectorClustersImportInvalid(t *testing.T) {
	cases := []struct {
		yaml, want string
	}{
		{"name: x\ncreateTime: t\nfoo: 1\n", "Additional properties are not allowed ('createTime', 'foo' were unexpected)"},
		{"description: 5\n", "5 is not of type 'string'"},
		{"orchestrator:\n  slurm:\n    nodeSets:\n    - id: a\n", "'loginNodes' is a required property"},
		{"orchestrator:\n  slurm:\n    loginNodes: {count: 1, machineType: m, zone: z}\n    nodeSets:\n    - id: a\n", "'computeId' is a required property"},
		{"orchestrator:\n  slurm:\n    loginNodes: {count: 1, machineType: m, zone: z}\n    nodeSets:\n    - id: a\n      computeId: c\n      staticNodeCount: many\n", "'many' is not of type 'integer'"},
		{"", "None is not of type 'object'"},
		// 596.0.0 checks the fields inside map entries.
		{"storageResources:\n  home:\n    bucket: {bucket: b}\n", "'config' is a required property"},
		{"storageResources:\n  home:\n    bucket: {bucket: b}\n    config: {existingBucket: {bucket: b}}\n", "Additional properties are not allowed ('bucket' was unexpected)"},
		{"storageResources:\n  home:\n    config:\n      newBucket:\n        bucket: b\n        autoclass: {enabled: true, terminalStorageClass: NEARLINE}\n", "Additional properties are not allowed ('terminalStorageClass' was unexpected)"},
	}
	for _, c := range cases {
		api := &cdImportFakeAPI{}
		inv, _, _ := newFakeAPIInvocation(t, api)
		inv.stdin = strings.NewReader(c.yaml)
		err := runInvocation(inv, "cluster-director", "clusters", "import", "c1", "--location", "us-central1", "--project", "p")
		if err == nil || err.Error() != c.want {
			t.Errorf("import %q: err = %v, want %q", c.yaml, err, c.want)
		}
		if len(api.requests) != 0 {
			t.Errorf("import %q: requests = %v, want none", c.yaml, api.requests)
		}
	}
}

func TestExportResourceWarnings(t *testing.T) {
	// A missing required field is logged, not removed, as in Python's
	// _FilterYAML; later disallowed fields repeat the "may need" line.
	cluster := map[string]any{
		"orchestrator": map[string]any{"slurm": map[string]any{"nodeSets": []any{map[string]any{"id": "a"}}}},
		"zzz":          1,
	}
	got, warnings, err := exportResource(cluster, "hypercomputecluster", "v1", "Cluster")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["zzz"]; ok {
		t.Errorf("exported %v, want zzz dropped", got)
	}
	want := []string{
		"'loginNodes' is a required property",
		"The import command may need to be updated to handle the export data.",
		"'computeId' is a required property",
		"The import command may need to be updated to handle the export data.",
	}
	if strings.Join(warnings, "\n") != strings.Join(want, "\n") {
		t.Errorf("warnings = %q, want %q", warnings, want)
	}
}
