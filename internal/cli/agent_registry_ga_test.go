package cli

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// arGARequest is one request the fake agentregistry v1 API received.
type arGARequest struct {
	method, path, query string
	body                map[string]any
}

// newARGAInvocation returns an invocation whose agentregistry calls go to
// handler (via api_endpoint_overrides/agentregistry) and a func returning
// the requests made so far.
func newARGAInvocation(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) (*invocation, *bytes.Buffer, *bytes.Buffer, func() []arGARequest) {
	t.Helper()
	var mu sync.Mutex
	var reqs []arGARequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := arGARequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		if data, _ := io.ReadAll(r.Body); len(data) > 0 {
			_ = json.Unmarshal(data, &req.body)
		}
		mu.Lock()
		reqs = append(reqs, req)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	inv, stdout, stderr := newFakeAPIInvocation(t, http.NotFoundHandler())
	inv.restUserProject = func() string { return "p" }
	if err := inv.env.SetProperty("api_endpoint_overrides", "agentregistry", srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	return inv, stdout, stderr, func() []arGARequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]arGARequest(nil), reqs...)
	}
}

func TestAgentRegistryGAGroups(t *testing.T) {
	want := map[string][]string{
		"findings":              {"describe", "list"},
		"publishers":            {"describe", "list"},
		"skill-encryption-spec": {"describe", "update"},
		"skills": {"add-iam-policy-binding", "create", "delete", "describe", "get-iam-policy", "list",
			"remove-iam-policy-binding", "revisions", "search", "set-iam-policy", "update"},
	}
	for group, subs := range want {
		g := arSubgroup(group)
		if g == nil {
			t.Fatalf("agent-registry %s missing", group)
		}
		var got []string
		for _, c := range g.Commands() {
			got = append(got, c.Name())
		}
		if strings.Join(got, ",") != strings.Join(subs, ",") {
			t.Errorf("agent-registry %s subcommands = %v, want %v", group, got, subs)
		}
	}
	rev, _, err := arSubgroup("skills").Find([]string{"revisions"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range rev.Commands() {
		got = append(got, c.Name())
	}
	if strings.Join(got, ",") != "create,delete,describe,download,list" {
		t.Errorf("skills revisions subcommands = %v", got)
	}
}

func TestAgentRegistryGASkillsCreatePayload(t *testing.T) {
	inv, _, stderr, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"name":"projects/p/locations/us/operations/op1","done":true,"response":{"name":"projects/p/locations/us/skills/private-s"}}`)
	})
	zipPath := filepath.Join(t.TempDir(), "s.zip")
	if err := os.WriteFile(zipPath, []byte("PK-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "agent-registry", "skills", "create", "s", "--location=us", "--project=p",
		"--payload="+zipPath, "--scanning-policy=enabled-blocking"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 1 {
		t.Fatalf("requests = %+v", got)
	}
	r := got[0]
	if r.method != http.MethodPost || r.path != "/v1/projects/p/locations/us/skills" || r.query != "skillId=s" {
		t.Errorf("request = %s %s?%s", r.method, r.path, r.query)
	}
	initial, _ := r.body["initialRevision"].(map[string]any)
	src, _ := initial["archiveUploadSource"].(map[string]any)
	if src["archiveContent"] != "UEstZGF0YQ==" {
		t.Errorf("initialRevision = %v, want the base64 payload as archiveUploadSource", initial)
	}
	for k, v := range map[string]any{"displayName": "s", "type": "SIMPLE", "targetState": "TARGET_STATE_DRAFT"} {
		if r.body[k] != v {
			t.Errorf("body[%s] = %v, want %v", k, r.body[k], v)
		}
	}
	if sc, _ := r.body["scanningConfig"].(map[string]any); sc["policy"] != "ENABLED_BLOCKING" {
		t.Errorf("scanningConfig = %v", r.body["scanningConfig"])
	}
	if want := "Create request issued for: [private-s]\nCreated skill [private-s].\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestAgentRegistryGASkillsCreateSourceMutex(t *testing.T) {
	inv, _, _, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	err := runInvocation(inv, "agent-registry", "skills", "create", "s", "--location=us", "--project=p",
		"--payload=x.zip", "--gcs-source-uri=gs://b/o")
	if err == nil || !strings.Contains(err.Error(), "At most one of --gcs-source-uri | --payload") {
		t.Errorf("err = %v", err)
	}
	if len(reqs()) != 0 {
		t.Error("made a request")
	}
}

func TestAgentRegistryGASkillsUpdateMask(t *testing.T) {
	inv, _, stderr, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `{"name":"projects/p/locations/us/skills/s","displayName":"old","defaultRevision":"x"}`)
			return
		}
		fmt.Fprint(w, `{"name":"op","done":true,"response":{}}`)
	})
	if err := runInvocation(inv, "agent-registry", "skills", "update", "s", "--location=us", "--project=p",
		"--display-name=new", "--scanning-policy=disabled", "--clear-default-revision", "--async"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 2 || got[1].method != http.MethodPatch {
		t.Fatalf("requests = %+v", got)
	}
	if got[1].query != "updateMask=defaultRevision%2CdisplayName%2CscanningConfig" {
		t.Errorf("query = %q", got[1].query)
	}
	if _, ok := got[1].body["defaultRevision"]; ok || got[1].body["displayName"] != "new" {
		t.Errorf("body = %v", got[1].body)
	}
	if strings.Contains(stderr.String(), "Updated skill") {
		t.Errorf("--async printed completion: %q", stderr.String())
	}
}

func TestAgentRegistryGAInvalidChoice(t *testing.T) {
	inv, _, _, _ := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	err := runInvocation(inv, "agent-registry", "skills", "create", "s", "--location=us", "--project=p", "--scanning-state=x")
	if err == nil || !strings.Contains(err.Error(), "unknown flag: --scanning-state") {
		t.Errorf("--scanning-state (removed in 592.0.0): err = %v", err)
	}
	err = runInvocation(inv, "agent-registry", "skills", "create", "s", "--location=us", "--project=p", "--target-state=bogus")
	if err == nil || !strings.Contains(err.Error(), "argument --target-state: Invalid choice: 'bogus'") {
		t.Errorf("err = %v", err)
	}
}

func TestAgentRegistryGAListAndDescribe(t *testing.T) {
	inv, stdout, _, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/findings"):
			fmt.Fprint(w, `{"findings":[{"name":"projects/p/locations/us/findings/b"},{"name":"projects/p/locations/us/findings/a"}]}`)
		default:
			fmt.Fprint(w, `{"name":"projects/p/locations/us/skillEncryptionSpec","cryptoKeyName":"k"}`)
		}
	})
	if err := runInvocation(inv, "agent-registry", "findings", "list", "--location=us", "--project=p",
		"--sort-by=name", "--uri"); err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSuffix(fmt.Sprint(arMust(inv.env.Property("api_endpoint_overrides", "agentregistry"))), "/")
	want := base + "/v1/projects/p/locations/us/findings/a\n" + base + "/v1/projects/p/locations/us/findings/b\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	stdout.Reset()
	if err := runInvocation(inv, "agent-registry", "skill-encryption-spec", "describe", "--location=us", "--project=p", "--format=json"); err != nil {
		t.Fatal(err)
	}
	if got := reqs(); got[len(got)-1].path != "/v1/projects/p/locations/us/skillEncryptionSpec" {
		t.Errorf("path = %q", got[len(got)-1].path)
	}
	if !strings.Contains(stdout.String(), `"cryptoKeyName": "k"`) {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func arMust[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestAgentRegistryGAIamBindings(t *testing.T) {
	var setBody map[string]any
	inv, _, _, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ":getIamPolicy") {
			fmt.Fprint(w, `{"etag":"e","bindings":[{"role":"roles/viewer","members":["user:a@x.com"]}]}`)
			return
		}
		fmt.Fprint(w, `{}`)
	})
	if err := runInvocation(inv, "agent-registry", "skills", "add-iam-policy-binding", "s", "--location=us", "--project=p",
		"--member=user:b@x.com", "--role=roles/viewer"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 2 || got[0].query != "options.requestedPolicyVersion=3" || got[1].path != "/v1/projects/p/locations/us/skills/s:setIamPolicy" {
		t.Fatalf("requests = %+v", got)
	}
	setBody = got[1].body
	pol, _ := setBody["policy"].(map[string]any)
	b, _ := json.Marshal(pol["bindings"])
	if string(b) != `[{"members":["user:a@x.com","user:b@x.com"],"role":"roles/viewer"}]` {
		t.Errorf("bindings = %s", b)
	}
	err := runInvocation(inv, "agent-registry", "skills", "remove-iam-policy-binding", "s", "--location=us", "--project=p",
		"--member=user:c@x.com", "--role=roles/viewer")
	if err == nil || !strings.Contains(err.Error(), "Policy binding with the specified principal, role, and condition not found!") {
		t.Errorf("err = %v", err)
	}
}

func TestAgentRegistryGARevisionsDownloadExtracts(t *testing.T) {
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for name, data := range map[string]string{"SKILL.md": "hello", "../evil.txt": "x", "dir/a.txt": "a"} {
		f, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, data)
	}
	zw.Close()
	inv, _, stderr, reqs := newARGAInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(zbuf.Bytes())
	})
	dir := t.TempDir()
	if err := runInvocation(inv, "agent-registry", "skills", "revisions", "download", "v1", "--skill=s",
		"--location=us", "--project=p", "--destination="+dir); err != nil {
		t.Fatal(err)
	}
	if got := reqs(); got[0].path != "/download/v1/projects/p/locations/us/skills/s/revisions/v1" || got[0].query != "alt=media" {
		t.Errorf("request = %+v", got[0])
	}
	extract := filepath.Join(dir, "v1")
	for name, want := range map[string]string{"SKILL.md": "hello", "evil.txt": "x", "dir/a.txt": "a"} {
		data, err := os.ReadFile(filepath.Join(extract, name))
		if err != nil || string(data) != want {
			t.Errorf("%s = %q, %v; want %q", name, data, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "v1.zip")); !os.IsNotExist(err) {
		t.Errorf("zip not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); !os.IsNotExist(err) {
		t.Error("entry escaped the extraction directory")
	}
	if want := "Successfully downloaded and extracted revision payload to " + extract + "\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}
