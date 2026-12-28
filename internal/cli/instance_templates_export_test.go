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

	compute "google.golang.org/api/compute/v1"
)

// itTemplate is a compute v1 instance template with output-only fields
// (id, kind, selfLink, creationTimestamp) and an int64 string field.
const itTemplate = `{
  "kind": "compute#instanceTemplate",
  "id": "123",
  "creationTimestamp": "2026-01-01T00:00:00.000-07:00",
  "selfLink": "https://www.googleapis.com/compute/v1/projects/p/global/instanceTemplates/t1",
  "name": "t1",
  "description": "d",
  "properties": {
    "machineType": "e2-small",
    "disks": [{"boot": true, "autoDelete": true, "type": "PERSISTENT", "kind": "compute#attachedDisk",
      "initializeParams": {"diskSizeGb": "10", "sourceImage": "projects/debian-cloud/global/images/family/debian-12"}}],
    "networkInterfaces": [{"network": "global/networks/default", "kind": "compute#networkInterface"}]
  }
}`

const itExportYAML = `description: d
name: t1
properties:
  disks:
  - autoDelete: true
    boot: true
    initializeParams:
      diskSizeGb: 10
      sourceImage: projects/debian-cloud/global/images/family/debian-12
    type: PERSISTENT
  machineType: e2-small
  networkInterfaces:
  - network: global/networks/default
`

type itFakeAPI struct {
	requests []string
	bodies   []string
}

func (f *itFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	p := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/compute/v1"), "/")
	f.requests = append(f.requests, r.Method+" "+p)
	f.bodies = append(f.bodies, string(body))
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/instanceTemplates/t1"):
		fmt.Fprint(w, itTemplate)
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/instanceTemplates/new"):
		fmt.Fprint(w, `{"name":"new","description":"created"}`)
	case r.Method == http.MethodPost:
		fmt.Fprint(w, `{"name":"op1","status":"DONE"}`)
	case r.Method == http.MethodGet && strings.Contains(p, "/operations/op1"):
		fmt.Fprint(w, `{"name":"op1","status":"DONE"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":404,"message":"not found"}}`)
	}
}

func TestComputeInstanceTemplatesExportImportCommands(t *testing.T) {
	inv := legacyTestInvocation()
	root := newRootCmd(inv)
	for _, sub := range []string{"export", "import"} {
		c, _, err := root.Find([]string{"compute", "instance-templates", sub})
		if err != nil || c.Name() != sub {
			t.Errorf("compute instance-templates %s missing", sub)
		}
	}
}

func TestComputeInstanceTemplatesExport(t *testing.T) {
	api := &itFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "compute", "instance-templates", "export", "t1", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "GET projects/p/global/instanceTemplates/t1"; len(api.requests) != 1 || api.requests[0] != want {
		t.Errorf("requests = %v, want [%s]", api.requests, want)
	}
	if stdout.String() != itExportYAML {
		t.Errorf("stdout =\n%s\nwant\n%s", stdout, itExportYAML)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestComputeInstanceTemplatesExportRegionalDestination(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "t.yaml")
	api := &itFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "compute", "instance-templates", "export", "t1", "--project", "p", "--region", "us-central1", "--destination", dest); err != nil {
		t.Fatal(err)
	}
	if want := "GET projects/p/regions/us-central1/instanceTemplates/t1"; len(api.requests) != 1 || api.requests[0] != want {
		t.Errorf("requests = %v, want [%s]", api.requests, want)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != itExportYAML {
		t.Errorf("file =\n%s\nwant\n%s", got, itExportYAML)
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("stdout = %q, stderr = %q, want nothing", stdout, stderr)
	}
}

func TestComputeInstanceTemplatesExportGlobalAndRegion(t *testing.T) {
	inv, _, _ := newFakeAPIInvocation(t, &itFakeAPI{})
	err := runInvocation(inv, "compute", "instance-templates", "export", "t1", "--project", "p", "--global", "--region", "r")
	if want := "argument --global: At most one of --global | --region can be specified."; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestComputeInstanceTemplatesImport(t *testing.T) {
	api := &itFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	// The YAML's name is replaced by the NAME argument.
	inv.stdin = strings.NewReader(itExportYAML)
	if err := runInvocation(inv, "compute", "instance-templates", "import", "new", "--project", "p"); err != nil {
		t.Fatal(err)
	}
	wantReqs := []string{
		"POST projects/p/global/instanceTemplates",
		"GET projects/p/global/operations/op1",
		"GET projects/p/global/instanceTemplates/new",
	}
	if strings.Join(api.requests, "\n") != strings.Join(wantReqs, "\n") {
		t.Errorf("requests =\n%s\nwant\n%s", strings.Join(api.requests, "\n"), strings.Join(wantReqs, "\n"))
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(api.bodies[0]), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["name"] != "new" {
		t.Errorf("sent name = %v, want new", sent["name"])
	}
	if !strings.Contains(api.bodies[0], `"diskSizeGb":"10"`) {
		t.Errorf("body = %s, want diskSizeGb as an int64 string", api.bodies[0])
	}
	if want := "---\ndescription: created\nname: new\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestComputeInstanceTemplatesImportRegional(t *testing.T) {
	api := &itFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	inv.stdin = strings.NewReader("properties:\n  machineType: e2-small\n")
	if err := runInvocation(inv, "compute", "instance-templates", "import", "new", "--project", "p", "--region", "r1", "--format", "value(name)"); err != nil {
		t.Fatal(err)
	}
	if want := "POST projects/p/regions/r1/instanceTemplates"; len(api.requests) == 0 || api.requests[0] != want {
		t.Errorf("requests = %v, want %s first", api.requests, want)
	}
}

func TestComputeInstanceTemplatesImportInvalid(t *testing.T) {
	for _, c := range []struct{ yaml, want string }{
		{"selfLink: x\nname: t\n", "Additional properties are not allowed ('selfLink' was unexpected)"},
		{"properties:\n  canIpForward: maybe\n", "'maybe' is not of type 'boolean'"},
	} {
		api := &itFakeAPI{}
		inv, _, _ := newFakeAPIInvocation(t, api)
		inv.stdin = strings.NewReader(c.yaml)
		err := runInvocation(inv, "compute", "instance-templates", "import", "t", "--project", "p")
		if err == nil || err.Error() != c.want {
			t.Errorf("import %q: err = %v, want %q", c.yaml, err, c.want)
		}
		if len(api.requests) != 0 {
			t.Errorf("import %q: requests = %v, want none", c.yaml, api.requests)
		}
	}
}

func TestComputeOperationErrorHelpLinks(t *testing.T) {
	var op compute.Operation
	if err := json.Unmarshal([]byte(`{"status":"DONE","error":{"errors":[{"message":"Quota exceeded","errorDetails":[
		{"help":{"links":[{"description":"Troubleshooting","url":"https://cloud.google.com/a"},{"url":"https://cloud.google.com/b"},{"description":"no url"}]}}]}]}}`), &op); err != nil {
		t.Fatal(err)
	}
	want := "operation failed: Quota exceeded\n\tTroubleshooting: https://cloud.google.com/a\n\thttps://cloud.google.com/b"
	if err := computeOperationError(&op); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if err := computeOperationError(&compute.Operation{Status: "DONE"}); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
