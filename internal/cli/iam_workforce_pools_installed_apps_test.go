package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// iamWpIAFakeAPI records installed-apps requests and answers with an app or
// a list.
type iamWpIAFakeAPI struct {
	reqs   []string
	bodies []map[string]any
}

func (a *iamWpIAFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	body := map[string]any{}
	_ = json.Unmarshal(b, &body)
	a.reqs = append(a.reqs, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	a.bodies = append(a.bodies, body)
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/installedApps") {
		io.WriteString(w, `{"workforcePoolInstalledApps": [{"name": "locations/global/workforcePools/p/installedApps/a1"}]}`)
		return
	}
	io.WriteString(w, `{"name": "locations/global/workforcePools/p/installedApps/app1", "displayName": "App"}`)
}

func TestIamWpInstalledAppsSubcommands(t *testing.T) {
	g := findSub(iamSubgroup("workforce-pools"), "installed-apps")
	if g == nil {
		t.Fatal("installed-apps missing")
	}
	assertSubcommands(t, g, []string{"create", "delete", "describe", "list", "undelete", "update"})
}

func TestIamWpInstalledAppsCreate(t *testing.T) {
	api := &iamWpIAFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "create", "app1", "--location", "global",
		"--workforce-pool", "p", "--client-id", "cid", "--all-scopes-granted", "--display-name", "App"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/locations/global/workforcePools/p/installedApps?workforcePoolInstalledAppId=app1"; api.reqs[0] != want {
		t.Errorf("request = %s, want %s", api.reqs[0], want)
	}
	want := map[string]any{"appMetadata": map[string]any{"clientId": "cid"}, "allScopesGranted": true, "displayName": "App"}
	if !reflect.DeepEqual(api.bodies[0], want) {
		t.Errorf("body = %v, want %v", api.bodies[0], want)
	}
	if stderr.String() != "Created workforce pool installed app [app1].\n" || !strings.Contains(stdout.String(), "displayName: App") {
		t.Errorf("stderr = %q, stdout = %q", stderr, stdout)
	}
}

func TestIamWpInstalledAppsUpdateAndDelete(t *testing.T) {
	api := &iamWpIAFakeAPI{}
	inv, stdout, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "update", "app1", "--location", "global",
		"--workforce-pool", "p", "--description", "d", "--all-scopes-granted"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/locations/global/workforcePools/p/installedApps/app1?updateMask=description%2CallScopesGranted"; api.reqs[0] != want {
		t.Errorf("request = %s, want %s", api.reqs[0], want)
	}
	if stderr.String() != "Updated workforce pool installed app [app1].\n" || stdout.Len() != 0 {
		t.Errorf("stderr = %q, stdout = %q", stderr, stdout)
	}

	api = &iamWpIAFakeAPI{}
	inv, stdout, stderr = newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "delete",
		"locations/global/workforcePools/p/installedApps/app1"); err != nil {
		t.Fatal(err)
	}
	if want := "DELETE /v1/locations/global/workforcePools/p/installedApps/app1?"; api.reqs[0] != want {
		t.Errorf("request = %s, want %s", api.reqs[0], want)
	}
	if stderr.String() != "Deleted workforce pool installed app [app1].\n" || stdout.Len() != 0 {
		t.Errorf("stderr = %q, stdout = %q", stderr, stdout)
	}
}

func TestIamWpInstalledAppsListAndUndelete(t *testing.T) {
	api := &iamWpIAFakeAPI{}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "list", "--location", "global",
		"--workforce-pool", "p", "--show-deleted"); err != nil {
		t.Fatal(err)
	}
	if want := "GET /v1/locations/global/workforcePools/p/installedApps?showDeleted=true"; api.reqs[0] != want {
		t.Errorf("request = %s, want %s", api.reqs[0], want)
	}
	if !strings.Contains(stdout.String(), "installedApps/a1") {
		t.Errorf("stdout = %q", stdout)
	}
	api = &iamWpIAFakeAPI{}
	inv, _, _ = newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "undelete", "app1", "--location", "global",
		"--workforce-pool", "p"); err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/locations/global/workforcePools/p/installedApps/app1:undelete?"; api.reqs[0] != want {
		t.Errorf("request = %s, want %s", api.reqs[0], want)
	}
}

func TestIamWpInstalledAppsNeedsLocation(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "iam", "workforce-pools", "installed-apps", "describe", "app1", "--workforce-pool", "p")
	if err == nil || !strings.Contains(err.Error(), "Failed to find attribute [location]") {
		t.Errorf("err = %v", err)
	}
}
