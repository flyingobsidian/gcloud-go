package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// newALMInvocation returns an invocation whose saasservicemgmt calls go to
// handler (via api_endpoint_overrides/saasservicemgmt) and a func returning
// the requests made so far.
func newALMInvocation(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) (*invocation, *bytes.Buffer, *bytes.Buffer, func() []arGARequest) {
	t.Helper()
	inv, stdout, stderr, reqs := newARGAInvocation(t, handler)
	base, err := inv.env.Property("api_endpoint_overrides", "agentregistry")
	if err != nil {
		t.Fatal(err)
	}
	if err := inv.env.SetProperty("api_endpoint_overrides", "saasservicemgmt", base); err != nil {
		t.Fatal(err)
	}
	return inv, stdout, stderr, reqs
}

func almSubcommands(t *testing.T, group string) []string {
	t.Helper()
	c, _, err := newAppLifecycleManagerCmd(legacyTestInvocation()).Find([]string{group})
	if err != nil || c.Name() != group {
		t.Fatalf("app-lifecycle-manager %s missing: %v", group, err)
	}
	var got []string
	for _, s := range c.Commands() {
		got = append(got, s.Name())
	}
	return got
}

func TestALMGroups(t *testing.T) {
	for _, group := range []string{"saas", "tenants"} {
		if got := strings.Join(almSubcommands(t, group), ","); got != "create,delete,describe,list,update" {
			t.Errorf("app-lifecycle-manager %s subcommands = %s", group, got)
		}
	}
}

func TestALMSaasCreate(t *testing.T) {
	inv, stdout, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"name":"projects/p/locations/l/saas/s"}`)
	})
	if err := runInvocation(inv, "app-lifecycle-manager", "saas", "create", "s", "--location=l", "--project=p",
		"--locations=name=a", `--locations=[{"name":"b"},{"name":"c"}]`, "--labels=env=prod,k",
		"--application-template=t", "--application-template-revision=r"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 1 || got[0].method != http.MethodPost || got[0].path != "/v1/projects/p/locations/l/saas" || got[0].query != "saasId=s" {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"locations":           []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}, map[string]any{"name": "c"}},
		"labels":              map[string]any{"env": "prod", "k": ""},
		"applicationTemplate": map[string]any{"applicationTemplate": "t", "revision": "r"},
	}
	if !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("body = %v, want %v", got[0].body, want)
	}
	if stderr.String() != "Created saas [s].\n" || stdout.String() != "" {
		t.Errorf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
}

func TestALMSaasCreateErrors(t *testing.T) {
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--location=l"}, "argument --locations: Must be specified."},
		{[]string{"--location=l", "--locations=name=a", "--application-template-revision=r"},
			"argument --application-template-revision: --application-template must be specified."},
		{[]string{"--location=l", "--locations=bogus=a"}, "argument --locations: valid keys are [name]; received: bogus"},
		{[]string{"--location=l", "--locations=name=a", "--labels=A=b"}, "argument --labels: Bad value [A]: Only hyphens"},
		{[]string{"--locations=name=a"}, "Error parsing [saas].\nThe [saas] resource is not properly specified.\nFailed to find attribute [location]."},
	} {
		args := append([]string{"app-lifecycle-manager", "saas", "create", "s", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
	if len(reqs()) != 0 {
		t.Errorf("made requests: %+v", reqs())
	}
}

func TestALMSaasUpdate(t *testing.T) {
	const current = `{"name":"projects/p/locations/l/saas/s","labels":{"old":"x","keep":"y"},` +
		`"locations":[{"name":"us-east1"}],"applicationTemplate":{"applicationTemplate":"t","revision":"r"}}`
	for _, tc := range []struct {
		args     []string
		wantMask string
		check    func(body map[string]any) bool
	}{
		{[]string{"--update-labels=n=1", "--remove-labels=old", "--add-locations=name=eu"}, "labels%2Clocations",
			func(b map[string]any) bool {
				return reflect.DeepEqual(b["labels"], map[string]any{"keep": "y", "n": "1"}) &&
					reflect.DeepEqual(b["locations"], []any{map[string]any{"name": "us-east1"}, map[string]any{"name": "eu"}})
			}},
		{[]string{"--clear-labels", "--clear-locations", "--clear-application-template"}, "labels%2Clocations",
			func(b map[string]any) bool {
				_, hasLoc := b["locations"]
				_, hasTmpl := b["applicationTemplate"]
				return reflect.DeepEqual(b["labels"], map[string]any{}) && !hasLoc && !hasTmpl
			}},
		{[]string{"--remove-locations=name=us-east1", "--add-locations=name=b", "--application-template-revision=r2"},
			"applicationTemplate.revision%2Clocations",
			func(b map[string]any) bool {
				return reflect.DeepEqual(b["locations"], []any{map[string]any{"name": "b"}}) &&
					reflect.DeepEqual(b["applicationTemplate"], map[string]any{"applicationTemplate": "t", "revision": "r2"})
			}},
		{nil, "", func(b map[string]any) bool { return b["name"] == "projects/p/locations/l/saas/s" }},
	} {
		inv, stdout, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, current)
		})
		args := append([]string{"app-lifecycle-manager", "saas", "update", "s", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) != 2 || got[0].method != http.MethodGet || got[1].method != http.MethodPatch {
			t.Fatalf("%v: requests = %+v", tc.args, got)
		}
		if got[1].query != "updateMask="+tc.wantMask {
			t.Errorf("%v: query = %q, want updateMask=%s", tc.args, got[1].query, tc.wantMask)
		}
		if !tc.check(got[1].body) {
			t.Errorf("%v: body = %v", tc.args, got[1].body)
		}
		if stderr.String() != "Updated saas [s].\n" || !strings.HasPrefix(stdout.String(), "applicationTemplate:\n  applicationTemplate: t\n") {
			t.Errorf("%v: stdout = %q, stderr = %q", tc.args, stdout.String(), stderr.String())
		}
	}
}

func TestALMSaasUpdateMutex(t *testing.T) {
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
	for flag, args := range map[string][]string{
		"labels":    {"--labels=a=b", "--update-labels=c=d"},
		"locations": {"--locations=name=a", "--add-locations=name=b"},
	} {
		all := append([]string{"app-lifecycle-manager", "saas", "update", "s", "--location=l", "--project=p"}, args...)
		err := runInvocation(inv, all...)
		if err == nil || !strings.Contains(err.Error(), "argument --"+flag+": At most one of --"+flag+" |") {
			t.Errorf("%v: err = %v", args, err)
		}
	}
	if len(reqs()) != 0 {
		t.Errorf("made requests: %+v", reqs())
	}
}

func TestALMSaasListDescribeDelete(t *testing.T) {
	inv, stdout, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			fmt.Fprint(w, `{}`)
		case http.MethodGet:
			if strings.HasSuffix(r.URL.Path, "/saas") {
				fmt.Fprint(w, `{"saas":[]}`)
				return
			}
			fmt.Fprint(w, `{"name":"projects/q/locations/m/saas/s","locations":[{"name":"a"}]}`)
		}
	})
	if err := runInvocation(inv, "app-lifecycle-manager", "saas", "list", "--project=p", "--limit=1", "--page-size=5"); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "app-lifecycle-manager", "saas", "describe", "projects/q/locations/m/saas/s"); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "app-lifecycle-manager", "saas", "delete", "s", "--location=l", "--project=p", "--quiet"); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range reqs() {
		got = append(got, r.method+" "+r.path+"?"+r.query)
	}
	want := []string{
		"GET /v1/projects/p/locations/-/saas?pageSize=1",
		"GET /v1/projects/q/locations/m/saas/s?",
		"DELETE /v1/projects/p/locations/l/saas/s?",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %q, want %q", got, want)
	}
	if want := "locations:\n- name: a\nname: projects/q/locations/m/saas/s\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "Listed 0 items.\nDeleted saas [s].\n" {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestALMParseShorthand(t *testing.T) {
	got, err := almParseShorthand("variable=v,from={dependency=d,outputVariable=o},to={dependency=e,ignoreForLookup=true},list=[a,b],variable=w")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"variable": "w",
		"from":     map[string]any{"dependency": "d", "outputVariable": "o"},
		"to":       map[string]any{"dependency": "e", "ignoreForLookup": "true"},
		"list":     []any{"a", "b"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for _, bad := range []string{"novalue", "a={b=c", "a=[b"} {
		if _, err := almParseShorthand(bad); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestALMLabelValidation(t *testing.T) {
	for k, want := range map[string]bool{"env": true, "é-1_x": true, "A": false, "1a": false, "": false, strings.Repeat("a", 64): false} {
		if got := almIsValidLabelKey(k); got != want {
			t.Errorf("almIsValidLabelKey(%q) = %v", k, got)
		}
	}
	for v, want := range map[string]bool{"": true, "prod-1": true, "Prod": false, "a b": false} {
		if got := almIsValidLabelValue(v); got != want {
			t.Errorf("almIsValidLabelValue(%q) = %v", v, got)
		}
	}
}

func TestALMTenantsCreate(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
	for _, saas := range []string{"s", "projects/q/locations/m/saas/s"} {
		if err := runInvocation(inv, "app-lifecycle-manager", "tenants", "create", "t", "--location=l", "--project=p",
			"--saas="+saas, "--consumer-resource=cr"); err != nil {
			t.Fatal(err)
		}
	}
	got := reqs()
	if len(got) != 2 || got[0].path != "/v1/projects/p/locations/l/tenants" || got[0].query != "tenantId=t" {
		t.Fatalf("requests = %+v", got)
	}
	for i, want := range []string{"projects/p/locations/l/saas/s", "projects/q/locations/m/saas/s"} {
		if got[i].body["saas"] != want || got[i].body["consumerResource"] != "cr" {
			t.Errorf("body %d = %v, want saas %s", i, got[i].body, want)
		}
	}
	if stderr.String() != "Created tenant [t].\nCreated tenant [t].\n" {
		t.Errorf("stderr = %q", stderr.String())
	}
}

// Flag errors come before resource parse errors, and the positional resource
// is parsed before the resources it references, as in gcloud-python.
func TestALMErrorOrder(t *testing.T) {
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"tenants", "create", "t"}, "argument --saas: Must be specified."},
		{[]string{"tenants", "create", "t", "--saas=s"}, "Error parsing [tenant]."},
		{[]string{"tenants", "create", "projects/q/locations/m/tenants/t", "--saas=s"},
			"Error parsing [saas].\nThe [saas] resource is not properly specified.\nFailed to find attribute [location]. " +
				"The attribute can be set in the following ways:\n- provide the argument `--saas` on the command line"},
		{[]string{"tenants", "update", "t", "--update-labels=B=1"}, "argument --update-labels: Bad value [B]"},
		{[]string{"saas", "create", "s"}, "argument --locations: Must be specified."},
	} {
		args := append([]string{"app-lifecycle-manager"}, tc.args...)
		if err := runInvocation(inv, append(args, "--project=p")...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
	if len(reqs()) != 0 {
		t.Errorf("made requests: %+v", reqs())
	}
}
