package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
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
	for _, group := range []string{"saas", "tenants", "unit-kinds", "releases", "rollout-kinds", "rollouts", "units", "unit-operations"} {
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

func TestALMUnitKindsCreate(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
	if err := runInvocation(inv, "app-lifecycle-manager", "unit-kinds", "create", "u", "--location=l", "--project=p",
		"--saas=s", "--default-release=r",
		"--dependencies=unitKind=d,alias=net", "--dependencies=unitKind=projects/q/locations/m/unitKinds/e",
		"--input-variable-mappings=variable=vpc,from={dependency=net,outputVariable=vpc}",
		"--output-variable-mappings=variable=o,to={dependency=net,inputVariable=i,ignoreForLookup=yes}",
		"--app-params-group=g", "--scope-type=type-global",
		"--application-template-component=c", "--application-template-component-revision=cr",
		"--composite-ref-application-template=at", "--composite-ref-revision=r"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 1 || got[0].path != "/v1/projects/p/locations/l/unitKinds" || got[0].query != "unitKindId=u" {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"saas":           "projects/p/locations/l/saas/s",
		"defaultRelease": "projects/p/locations/l/releases/r",
		"dependencies": []any{
			map[string]any{"unitKind": "projects/p/locations/l/unitKinds/d", "alias": "net"},
			map[string]any{"unitKind": "projects/q/locations/m/unitKinds/e"},
		},
		"inputVariableMappings": []any{map[string]any{"variable": "vpc",
			"from": map[string]any{"dependency": "net", "outputVariable": "vpc"}}},
		"outputVariableMappings": []any{map[string]any{"variable": "o",
			"to": map[string]any{"dependency": "net", "inputVariable": "i", "ignoreForLookup": true}}},
		"appParams": map[string]any{"group": "g", "scope": map[string]any{"type": "TYPE_GLOBAL"}},
		"applicationTemplateComponent": map[string]any{"component": "c", "revision": "cr",
			"compositeRef": map[string]any{"applicationTemplate": "at", "revision": "r"}},
	}
	if !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("body = %v\nwant %v", got[0].body, want)
	}
	if stderr.String() != "Created unitKind [u].\n" {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestALMUnitKindsCreateErrors(t *testing.T) {
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--scope-type=bogus"}, "argument --scope-type: Invalid choice: 'bogus'.\n\nValid choices are [type-global, type-regional]."},
		{[]string{"--composite-ref-revision=r"}, "argument --composite-ref-revision: --composite-ref-application-template must be specified."},
		{[]string{"--input-variable-mappings=variable=v,from={dependency=net}"},
			"argument --input-variable-mappings: Key [outputVariable] required in dict arg but not provided"},
		{[]string{"--input-variable-mappings=from={dependency=n,outputVariable=o}"},
			"argument --input-variable-mappings: Key [variable] required in dict arg but not provided"},
		{[]string{"--output-variable-mappings=variable=o,to={dependency=n,inputVariable=i,ignoreForLookup=maybe}"},
			"argument --output-variable-mappings: Invalid flag value [maybe], expected one of [true, yes, false, no]"},
	} {
		args := append([]string{"app-lifecycle-manager", "unit-kinds", "create", "u", "--project=p", "--location=l", "--saas=s"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
	err := runInvocation(inv, "app-lifecycle-manager", "unit-kinds", "create", "u", "--project=p", "--saas=s")
	if want := "Error parsing [unit_kind].\nThe [unitKind] resource is not properly specified."; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want %q", err, want)
	}
	if len(reqs()) != 0 {
		t.Errorf("made requests: %+v", reqs())
	}
}

func TestALMUnitKindsUpdate(t *testing.T) {
	const current = `{"name":"projects/p/locations/l/unitKinds/u","defaultRelease":"projects/p/locations/l/releases/r",` +
		`"dependencies":[{"unitKind":"projects/p/locations/l/unitKinds/d","alias":"a"}],` +
		`"appParams":{"group":"g","scope":{"type":"TYPE_REGIONAL"}},` +
		`"applicationTemplateComponent":{"component":"c","compositeRef":{"applicationTemplate":"at","revision":"r"}}}`
	for _, tc := range []struct {
		args     []string
		wantMask string
		check    func(body map[string]any) bool
	}{
		// Clearing a group drops it without adding it to the mask.
		{[]string{"--clear-default-release", "--clear-app-params", "--clear-application-template-component"}, "defaultRelease",
			func(b map[string]any) bool {
				_, rel := b["defaultRelease"]
				_, app := b["appParams"]
				_, atc := b["applicationTemplateComponent"]
				return !rel && !app && !atc
			}},
		{[]string{"--scope-type=type-global", "--composite-ref-revision=r9", "--saas=s2"},
			"appParams.scope.type%2CapplicationTemplateComponent.compositeRef.revision%2Csaas",
			func(b map[string]any) bool {
				return reflect.DeepEqual(b["appParams"], map[string]any{"group": "g", "scope": map[string]any{"type": "TYPE_GLOBAL"}}) &&
					b["saas"] == "projects/p/locations/l/saas/s2"
			}},
		// Dependencies given by ID are expanded after --add/--remove compare them.
		{[]string{"--add-dependencies=unitKind=d,alias=a", "--remove-dependencies=unitKind=d,alias=a"}, "dependencies",
			func(b map[string]any) bool {
				d := map[string]any{"unitKind": "projects/p/locations/l/unitKinds/d", "alias": "a"}
				return reflect.DeepEqual(b["dependencies"], []any{d, d})
			}},
	} {
		inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, current) })
		args := append([]string{"app-lifecycle-manager", "unit-kinds", "update", "u", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) != 2 || got[1].method != http.MethodPatch {
			t.Fatalf("%v: requests = %+v", tc.args, got)
		}
		if got[1].query != "updateMask="+tc.wantMask {
			t.Errorf("%v: query = %q, want updateMask=%s", tc.args, got[1].query, tc.wantMask)
		}
		if !tc.check(got[1].body) {
			t.Errorf("%v: body = %v", tc.args, got[1].body)
		}
	}
}

// An optional resource reference that cannot be resolved is left unset, as
// gcloud-python does; an update still lists it in the mask.
func TestALMUnresolvedOptionalReference(t *testing.T) {
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
	if err := runInvocation(inv, "app-lifecycle-manager", "unit-kinds", "create", "projects/q/locations/m/unitKinds/u",
		"--saas=projects/q/locations/m/saas/s", "--default-release=r"); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "app-lifecycle-manager", "unit-kinds", "update", "projects/q/locations/m/unitKinds/u",
		"--default-release=r"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 3 {
		t.Fatalf("requests = %+v", got)
	}
	if _, ok := got[0].body["defaultRelease"]; ok {
		t.Errorf("create body = %v", got[0].body)
	}
	if _, ok := got[2].body["defaultRelease"]; ok || got[2].query != "updateMask=defaultRelease" {
		t.Errorf("update = %s %v", got[2].query, got[2].body)
	}
	err := runInvocation(inv, "app-lifecycle-manager", "unit-kinds", "update", "u", "--location=l", "--project=p",
		"--clear-default-release", "--default-release=x")
	if want := "argument --clear-default-release: At most one of --clear-default-release | --default-release can be specified."; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
}

func TestALMReleasesCreate(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
	if err := runInvocation(inv, "app-lifecycle-manager", "releases", "create", "r", "--location=l", "--project=p",
		"--unit-kind=u", "--blueprint-package=pkg",
		"--upgradeable-from-releases=ignored", "--upgradeable-from-releases=a,projects/q/locations/m/releases/b",
		"--input-variable-defaults=variable=v,value=x,type=string", "--input-variable-defaults=variable=w,type=type-unspecified"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 1 || got[0].path != "/v1/projects/p/locations/l/releases" || got[0].query != "releaseId=r" {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"unitKind":  "projects/p/locations/l/unitKinds/u",
		"blueprint": map[string]any{"package": "pkg"},
		"releaseRequirements": map[string]any{"upgradeableFromReleases": []any{
			"projects/p/locations/l/releases/a", "projects/q/locations/m/releases/b"}},
		"inputVariableDefaults": []any{
			map[string]any{"variable": "v", "value": "x", "type": "STRING"},
			map[string]any{"variable": "w", "type": "TYPE_UNSPECIFIED"},
		},
	}
	if !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("body = %v\nwant %v", got[0].body, want)
	}
	if stderr.String() != "Created release [r].\n" {
		t.Errorf("stderr = %q", stderr.String())
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "argument --blueprint-package --unit-kind: Must be specified."},
		{[]string{"--unit-kind=u", "--blueprint-package=p", "--input-variable-defaults=variable=v,type=bogus"},
			"argument --input-variable-defaults: Invalid choice: bogus. Valid choices are: [bool, int, list, string, struct, type-unspecified]."},
	} {
		args := append([]string{"app-lifecycle-manager", "releases", "create", "r", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestALMReleasesUpdate(t *testing.T) {
	const current = `{"name":"projects/p/locations/l/releases/r",` +
		`"releaseRequirements":{"upgradeableFromReleases":["projects/p/locations/l/releases/r0"]},` +
		`"inputVariableDefaults":[{"variable":"v","type":"STRING","value":"x"}]}`
	for _, tc := range []struct {
		args     []string
		wantMask string
		check    func(body map[string]any) bool
	}{
		// --add skips items already present, but not duplicates among the
		// added ones; IDs are expanded after the comparison.
		{[]string{"--add-upgradeable-from-releases=projects/p/locations/l/releases/r0,b,b,r0"},
			"releaseRequirements.upgradeableFromReleases",
			func(b map[string]any) bool {
				return reflect.DeepEqual(almGetPath(b, "releaseRequirements.upgradeableFromReleases"), []any{
					"projects/p/locations/l/releases/r0", "projects/p/locations/l/releases/b",
					"projects/p/locations/l/releases/b", "projects/p/locations/l/releases/r0"})
			}},
		{[]string{"--remove-upgradeable-from-releases=projects/p/locations/l/releases/r0",
			"--remove-input-variable-defaults=variable=v,type=string,value=x"},
			"inputVariableDefaults%2CreleaseRequirements.upgradeableFromReleases",
			func(b map[string]any) bool {
				_, ok := b["inputVariableDefaults"]
				return !ok && reflect.DeepEqual(b["releaseRequirements"], map[string]any{})
			}},
	} {
		inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, current) })
		args := append([]string{"app-lifecycle-manager", "releases", "update", "r", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) != 2 || got[1].query != "updateMask="+tc.wantMask || !tc.check(got[1].body) {
			t.Errorf("%v: requests = %+v", tc.args, got)
		}
	}
}

func TestALMRolloutKinds(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"name":"projects/p/locations/l/rolloutKinds/k","errorBudget":{"allowedCount":3}}`)
	})
	if err := runInvocation(inv, "app-lifecycle-manager", "rollout-kinds", "create", "k", "--location=l", "--project=p",
		"--unit-kind=u", "--rollout-orchestration-strategy=Google.Cloud.Simple.AllAtOnce", "--unit-filter=f",
		"--update-unit-kind-strategy=on-start", "--error-budget-allowed-count=2", "--error-budget-allowed-percentage=10"); err != nil {
		t.Fatal(err)
	}
	// --clear-error-budget drops the budget before the member flags apply.
	if err := runInvocation(inv, "app-lifecycle-manager", "rollout-kinds", "update", "k", "--location=l", "--project=p",
		"--clear-error-budget", "--error-budget-allowed-percentage=5"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 3 {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"unitKind":                     "projects/p/locations/l/unitKinds/u",
		"rolloutOrchestrationStrategy": "Google.Cloud.Simple.AllAtOnce",
		"unitFilter":                   "f",
		"updateUnitKindStrategy":       "UPDATE_UNIT_KIND_STRATEGY_ON_START",
		"errorBudget":                  map[string]any{"allowedCount": float64(2), "allowedPercentage": float64(10)},
	}
	if got[0].query != "rolloutKindId=k" || !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("create = %s %v", got[0].query, got[0].body)
	}
	if got[2].query != "updateMask=errorBudget.allowedPercentage" ||
		!reflect.DeepEqual(got[2].body["errorBudget"], map[string]any{"allowedPercentage": float64(5)}) {
		t.Errorf("update = %s %v", got[2].query, got[2].body)
	}
	if !strings.HasPrefix(stderr.String(), "Created rolloutKindId [k].\nUpdated rolloutKindId [k].\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
	err := runInvocation(inv, "app-lifecycle-manager", "rollout-kinds", "create", "k", "--project=p", "--unit-kind=u")
	if want := "Error parsing [rollout_kind].\nThe [rolloutKindId] resource is not properly specified."; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
	err = runInvocation(inv, "app-lifecycle-manager", "rollout-kinds", "create", "k", "--location=l", "--project=p", "--unit-kind=u",
		"--error-budget-allowed-count=x")
	if want := "argument --error-budget-allowed-count: invalid int value: 'x'"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
}

func TestALMBriefHelp(t *testing.T) {
	root := newAppLifecycleManagerCmd(legacyTestInvocation())
	for path, want := range map[string]string{
		"unit-kinds create": "Create a unit kind.",
		"saas delete":       "Delete a SaaS offering.",
		"releases list":     "List releases.",
	} {
		c, _, err := root.Find(strings.Fields(path))
		if err != nil || c.Short != want {
			t.Errorf("%s: Short = %q, %v; want %q", path, c.Short, err, want)
		}
	}
}

func TestALMRollouts(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"name":"projects/p/locations/l/rollouts/o","control":{"action":"ROLLOUT_ACTION_RUN","runParams":{"retryFailedOperations":true}}}`)
	})
	if err := runInvocation(inv, "app-lifecycle-manager", "rollouts", "create", "o", "--location=l", "--project=p",
		"--release=r", "--rollout-kind=k", "--control-action=pause", "--no-retry-failed-operations"); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "app-lifecycle-manager", "rollouts", "update", "o", "--location=l", "--project=p",
		"--clear-control", "--control-action=cancel"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 3 {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"release":     "projects/p/locations/l/releases/r",
		"rolloutKind": "projects/p/locations/l/rolloutKinds/k",
		"control":     map[string]any{"action": "ROLLOUT_ACTION_PAUSE", "runParams": map[string]any{"retryFailedOperations": false}},
	}
	if got[0].query != "rolloutId=o" || !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("create = %s %v", got[0].query, got[0].body)
	}
	if got[2].query != "updateMask=control.action" ||
		!reflect.DeepEqual(got[2].body["control"], map[string]any{"action": "ROLLOUT_ACTION_CANCEL"}) {
		t.Errorf("update = %s %v", got[2].query, got[2].body)
	}
	if !strings.HasPrefix(stderr.String(), "Created rolloutId [o].\nUpdated rolloutId [o].\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "Exactly one of --release must be specified."},
		{[]string{"--release=r", "--retry-failed-operations"},
			"argument --[no-]retry-failed-operations: --control-action must be specified."},
	} {
		args := append([]string{"app-lifecycle-manager", "rollouts", "create", "o", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestALMUnits(t *testing.T) {
	inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"name":"projects/p/locations/l/units/x","tenant":"projects/p/locations/l/tenants/t","application":"a"}`)
	})
	if err := runInvocation(inv, "app-lifecycle-manager", "units", "create", "x", "--location=l", "--project=p",
		"--unit-kind=k", "--tenant=t", "--maintenance-pinned-until-time=2026-12-31T10:00:00.123456+01:00",
		"--management-mode=system", "--application=app"); err != nil {
		t.Fatal(err)
	}
	if err := runInvocation(inv, "app-lifecycle-manager", "units", "update", "x", "--location=l", "--project=p",
		"--clear-tenant", "--clear-application"); err != nil {
		t.Fatal(err)
	}
	got := reqs()
	if len(got) != 3 {
		t.Fatalf("requests = %+v", got)
	}
	want := map[string]any{
		"unitKind":       "projects/p/locations/l/unitKinds/k",
		"tenant":         "projects/p/locations/l/tenants/t",
		"maintenance":    map[string]any{"pinnedUntilTime": "2026-12-31T10:00:00.123+01:00"},
		"managementMode": "MANAGEMENT_MODE_SYSTEM",
		"application":    "app",
	}
	if got[0].query != "unitId=x" || !reflect.DeepEqual(got[0].body, want) {
		t.Errorf("create = %s %v", got[0].query, got[0].body)
	}
	if got[2].query != "updateMask=application%2Ctenant" || !reflect.DeepEqual(got[2].body, map[string]any{"name": "projects/p/locations/l/units/x"}) {
		t.Errorf("update = %s %v", got[2].query, got[2].body)
	}
	if !strings.HasPrefix(stderr.String(), "Created unit [x].\nUpdated unit [x].\n") {
		t.Errorf("stderr = %q", stderr.String())
	}
	err := runInvocation(inv, "app-lifecycle-manager", "units", "update", "x", "--location=l", "--project=p",
		"--tenant=t2", "--clear-tenant")
	if want := "argument --clear-tenant: At most one of --clear-tenant | --tenant can be specified."; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
}

func TestALMParseDateTime(t *testing.T) {
	now := time.Date(2026, 12, 12, 15, 36, 5, 630_000_000, time.UTC)
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	for _, tc := range []struct {
		in   string
		loc  *time.Location
		want string
	}{
		{"2026-12-31", time.UTC, "2026-12-31T00:00:00.000Z"},
		{"20261231", time.UTC, "2026-12-31T00:00:00.000Z"},
		{"2026-12-31T10:00:00.123456Z", ny, "2026-12-31T10:00:00.123Z"},
		{"2026-12-31T10:00:00+01:00", time.UTC, "2026-12-31T10:00:00.000+01:00"},
		{"2026-07-01 10:00", ny, "2026-07-01T10:00:00.000-04:00"},
		{"P1D", time.UTC, "2026-12-13T15:36:05.630Z"},
		{"-PT1H", time.UTC, "2026-12-12T14:36:05.630Z"},
	} {
		got, err := almParseDateTime(tc.in, now, tc.loc)
		if err != nil || got != tc.want {
			t.Errorf("almParseDateTime(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
	if _, err := almParseDateTime("bogus", now, time.UTC); err == nil || err.Error() != "Unknown string format: bogus" {
		t.Errorf("bogus: err = %v", err)
	}
}

func TestALMUnitOperationsCreate(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want map[string]any
	}{
		{[]string{"--provision", "--provision-release=r", "--provision-input-variables=variable=v,value=x,type=string",
			"--parent-unit-operation=po", "--rollout=ro", "--cancel", "--schedule-start-time=2099-01-01T10:00:00Z"},
			map[string]any{"unit": "projects/p/locations/l/units/u", "cancel": true,
				"provision": map[string]any{"release": "projects/p/locations/l/releases/r",
					"inputVariables": []any{map[string]any{"variable": "v", "value": "x", "type": "STRING"}}},
				"parentUnitOperation": "projects/p/locations/l/unitOperations/po",
				"rollout":             "projects/p/locations/l/rollouts/ro",
				"schedule":            map[string]any{"startTime": "2099-01-01T10:00:00.000Z"}}},
		// --upgrade alone sends an empty operation; cancel defaults to false.
		{[]string{"--upgrade"}, map[string]any{"unit": "projects/p/locations/l/units/u", "cancel": false, "upgrade": map[string]any{}}},
		{[]string{"--deprovision"}, map[string]any{"unit": "projects/p/locations/l/units/u", "cancel": false, "deprovision": map[string]any{}}},
	} {
		inv, _, stderr, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{}`) })
		args := append([]string{"app-lifecycle-manager", "unit-operations", "create", "o", "--location=l", "--project=p", "--unit=u"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) != 1 || got[0].query != "unitOperationId=o" || !reflect.DeepEqual(got[0].body, tc.want) {
			t.Errorf("%v: requests = %+v", tc.args, got)
		}
		if stderr.String() != "Created unitOperation [o].\n" {
			t.Errorf("stderr = %q", stderr.String())
		}
	}
	inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	err := runInvocation(inv, "app-lifecycle-manager", "unit-operations", "create", "o", "--location=l", "--project=p",
		"--unit=u", "--upgrade", "--provision-release=r")
	if want := "argument --provision --provision-input-variables --provision-release: At most one of --deprovision | " +
		"--provision --provision-input-variables --provision-release | --upgrade --upgrade-input-variables --upgrade-release can be specified."; err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
	if len(reqs()) != 0 {
		t.Errorf("made requests: %+v", reqs())
	}
}

func TestALMUnitOperationsUpdate(t *testing.T) {
	const current = `{"name":"projects/p/locations/l/unitOperations/o","unit":"projects/p/locations/l/units/u",` +
		`"provision":{"release":"projects/p/locations/l/releases/r","inputVariables":[{"variable":"v","value":"x"}]}}`
	for _, tc := range []struct {
		args     []string
		wantMask string
		want     map[string]any
	}{
		// Operation types without a flag set are dropped from the body.
		{[]string{"--update-labels=n=1"}, "labels",
			map[string]any{"name": "projects/p/locations/l/unitOperations/o", "unit": "projects/p/locations/l/units/u",
				"labels": map[string]any{"n": "1"}}},
		{[]string{"--add-provision-input-variables=variable=w"}, "provision.inputVariables",
			map[string]any{"name": "projects/p/locations/l/unitOperations/o", "unit": "projects/p/locations/l/units/u",
				"provision": map[string]any{"release": "projects/p/locations/l/releases/r",
					"inputVariables": []any{map[string]any{"variable": "v", "value": "x"}, map[string]any{"variable": "w"}}}}},
		// HandleEmptyUpgrade ignores --add-upgrade-input-variables.
		{[]string{"--upgrade", "--add-upgrade-input-variables=variable=w"}, "upgrade.inputVariables",
			map[string]any{"name": "projects/p/locations/l/unitOperations/o", "unit": "projects/p/locations/l/units/u",
				"upgrade": map[string]any{}}},
		{[]string{"--cancel"}, "cancel",
			map[string]any{"name": "projects/p/locations/l/unitOperations/o", "unit": "projects/p/locations/l/units/u", "cancel": true}},
	} {
		inv, _, _, reqs := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, current) })
		args := append([]string{"app-lifecycle-manager", "unit-operations", "update", "o", "--location=l", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		got := reqs()
		if len(got) != 2 || got[1].query != "updateMask="+tc.wantMask || !reflect.DeepEqual(got[1].body, tc.want) {
			t.Errorf("%v: requests = %+v", tc.args, got)
		}
	}
	inv, _, _, _ := newALMInvocation(t, func(w http.ResponseWriter, r *http.Request) {})
	err := runInvocation(inv, "app-lifecycle-manager", "unit-operations", "update", "o", "--location=l", "--project=p",
		"--upgrade", "--deprovision")
	if want := "argument --deprovision: At most one of --deprovision | --provision --clear-provision-release | "; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
}
