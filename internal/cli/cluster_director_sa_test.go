package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// cdSAFakeAPI serves hypercomputecluster v1 and the Resource Manager v1 calls
// of the service account check. policy is the project IAM policy JSON, or ""
// to answer getIamPolicy with 403. existing is the cluster GET response.
type cdSAFakeAPI struct {
	policy   string
	existing string
	requests []string
	bodies   []string
}

func (f *cdSAFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	f.bodies = append(f.bodies, string(body))
	w.Header().Set("Content-Type", "application/json")
	p := r.URL.Path
	switch {
	case p == "/v1/projects/p" && r.Method == http.MethodGet:
		fmt.Fprint(w, `{"projectId":"p","projectNumber":"123"}`)
	case p == "/v1/projects/p:getIamPolicy":
		if f.policy == "" {
			http.Error(w, `{"error":{"code":403,"message":"denied"}}`, http.StatusForbidden)
			return
		}
		fmt.Fprint(w, f.policy)
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/clusters/c1"):
		fmt.Fprint(w, f.existing)
	case r.Method == http.MethodPost || r.Method == http.MethodPatch:
		fmt.Fprintf(w, `{"name":"projects/p/locations/us-central1/operations/op1","done":true,"response":%s}`, body)
	default:
		http.Error(w, r.Method+" "+p, http.StatusNotFound)
	}
}

const cdSAConfig = `{"orchestrator":{"slurm":{"loginNodes":{"count":"1","machineType":"n2-standard-4"},` +
	`"nodeSets":[{"id":"ns1","serviceAccount":{"email":"Custom@p.iam.gserviceaccount.com"}}]}}}`

const cdSAPolicy = `{"bindings":[` +
	`{"role":"roles/editor","members":["serviceAccount:123-compute@developer.gserviceaccount.com"]},` +
	`{"role":"roles/compute.instanceAdmin.v1","members":["serviceAccount:custom@p.iam.gserviceaccount.com"]},` +
	`{"role":"roles/owner","members":["serviceAccount:custom@p.iam.gserviceaccount.com"],"condition":{"expression":"true"}},` +
	`{"role":"roles/logging.logWriter","members":["serviceAccount:custom@p.iam.gserviceaccount.com"]}]}`

func TestClusterDirectorCreateSendsServiceAccountAndWarns(t *testing.T) {
	api := &cdSAFakeAPI{policy: cdSAPolicy}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "create", "c1", "--location", "us-central1", "--project", "p",
		"--config", cdSAConfig, "--format", "value(orchestrator.slurm.nodeSets[0].serviceAccount.email)"); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(api.bodies[len(api.bodies)-1]), &sent); err != nil {
		t.Fatal(err)
	}
	sa := sent["orchestrator"].(map[string]any)["slurm"].(map[string]any)["nodeSets"].([]any)[0].(map[string]any)["serviceAccount"]
	if got, _ := json.Marshal(sa); string(got) != `{"email":"Custom@p.iam.gserviceaccount.com","scopes":["https://www.googleapis.com/auth/cloud-platform"]}` {
		t.Errorf("sent serviceAccount = %s", got)
	}
	if got := stdout.String(); got != "Custom@p.iam.gserviceaccount.com\n" {
		t.Errorf("stdout = %q", got)
	}
	want := "WARNING: Service account [123-compute@developer.gserviceaccount.com] (used by the login nodes of this cluster) " +
		"has over-privileged roles on project [p]: roles/editor. Anyone with access to the cluster's VMs can act with these " +
		"permissions. Consider using a dedicated service account with only the roles roles/logging.logWriter, " +
		"roles/monitoring.metricWriter, roles/storage.objectUser.\n" +
		"WARNING: Service account [custom@p.iam.gserviceaccount.com] (used by the node set \"ns1\" of this cluster) " +
		"has over-privileged roles on project [p]: roles/compute.instanceAdmin.v1. Anyone with access to the cluster's VMs " +
		"can act with these permissions. Consider using a dedicated service account with only the roles " +
		"roles/logging.logWriter, roles/monitoring.metricWriter, roles/storage.objectUser.\n"
	if !strings.HasPrefix(stderr.String(), want) {
		t.Errorf("stderr = %q, want prefix %q", stderr.String(), want)
	}
}

func TestClusterDirectorCreateWarnsDefaultServiceAccountWhenPolicyForbidden(t *testing.T) {
	api := &cdSAFakeAPI{}
	inv, _, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "create", "c1", "--location", "us-central1", "--project", "p",
		"--config", cdSAConfig, "--async"); err != nil {
		t.Fatal(err)
	}
	want := "WARNING: Could not check the IAM policy of project [p]. The login nodes of this cluster will use the Compute " +
		"Engine default service account [123-compute@developer.gserviceaccount.com], which may have the roles/editor role " +
		"on project [p]. Anyone with access to the cluster's VMs can act with that service account's permissions. Consider " +
		"using a dedicated service account with only the roles roles/logging.logWriter, roles/monitoring.metricWriter, " +
		"roles/storage.objectUser (set serviceAccount.email).\n"
	if !strings.HasPrefix(stderr.String(), want) {
		t.Errorf("stderr = %q, want prefix %q", stderr.String(), want)
	}
	if strings.Contains(stderr.String(), "custom@") {
		t.Errorf("stderr warns about a non-default service account without a policy: %q", stderr.String())
	}
}

func TestClusterDirectorCreateWithoutSlurmSkipsCheck(t *testing.T) {
	api := &cdSAFakeAPI{policy: cdSAPolicy}
	inv, _, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "create", "c1", "--location", "us-central1", "--project", "p",
		"--config", `{"description":"d"}`, "--async"); err != nil {
		t.Fatal(err)
	}
	if len(api.requests) != 1 || !strings.HasPrefix(api.requests[0], "POST ") {
		t.Errorf("requests = %v, want only the create", api.requests)
	}
	if strings.Contains(stderr.String(), "WARNING") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestClusterDirectorUpdateWarnsOnlyForChangedServiceAccounts(t *testing.T) {
	api := &cdSAFakeAPI{
		policy: cdSAPolicy,
		existing: `{"name":"projects/p/locations/us-central1/clusters/c1","orchestrator":{"slurm":{"loginNodes":{"count":"1"},` +
			`"nodeSets":[{"id":"ns1"}]}}}`,
	}
	inv, _, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "update", "c1", "--location", "us-central1", "--project", "p",
		"--config", cdSAConfig, "--update-mask", "orchestrator.slurm", "--async"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stderr.String(), "login nodes") {
		t.Errorf("stderr warns about the unchanged login nodes: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), `WARNING: Service account [custom@p.iam.gserviceaccount.com] (used by the node set "ns1"`) {
		t.Errorf("stderr = %q, want the node set warning", stderr.String())
	}
	if last := api.requests[len(api.requests)-1]; last != "PATCH /v1/projects/p/locations/us-central1/clusters/c1" {
		t.Errorf("last request = %q", last)
	}
}

func TestClusterDirectorConfigRejectsUnknownServiceAccountField(t *testing.T) {
	api := &cdSAFakeAPI{}
	inv, _, _ := newFakeAPIInvocation(t, api)
	err := runInvocation(inv, "cluster-director", "clusters", "create", "c1", "--location", "us-central1", "--project", "p",
		"--config", `{"orchestrator":{"slurm":{"loginNodes":{"serviceAccount":{"mail":"x"}}}}}`)
	if err == nil || err.Error() != `invalid --config: json: unknown field "mail"` {
		t.Errorf("err = %v", err)
	}
	if len(api.requests) != 0 {
		t.Errorf("requests = %v, want none", api.requests)
	}
}

func TestClusterDirectorDescribeShowsServiceAccount(t *testing.T) {
	api := &cdSAFakeAPI{existing: `{"name":"projects/p/locations/us-central1/clusters/c1","orchestrator":{"slurm":` +
		`{"loginNodes":{"serviceAccount":{"email":"sa@p.iam.gserviceaccount.com"}}}}}`}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "cluster-director", "clusters", "describe", "c1", "--location", "us-central1", "--project", "p",
		"--format", "value(orchestrator.slurm.loginNodes.serviceAccount.email)"); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); got != "sa@p.iam.gserviceaccount.com\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestCDIsOverScopedRole(t *testing.T) {
	for role, want := range map[string]bool{
		"roles/editor":                   true,
		"roles/iam.serviceAccountUser":   true,
		"roles/compute.instanceAdmin":    true,
		"roles/compute.instanceAdmin.v1": true,
		"roles/bigquery.dataEditor":      true,
		"roles/storage.admin":            true,
		"roles/logging.logWriter":        false,
		"roles/storage.objectUser":       false,
		"projects/p/roles/customAdmin":   false,
	} {
		if got := cdIsOverScopedRole(role); got != want {
			t.Errorf("cdIsOverScopedRole(%q) = %v, want %v", role, got, want)
		}
	}
}
