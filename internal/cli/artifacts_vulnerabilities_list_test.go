package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// artVulnFake is a fake Artifact Registry + Container Analysis v1 API.
type artVulnFake struct {
	repos       map[string]string // repository name -> format
	tags        map[string]string // tag name -> version name
	versions    map[string]bool
	discoveries []any
	vulns       []any

	mu   sync.Mutex
	reqs []string // "ESCAPED_PATH" or "ESCAPED_PATH filter=FILTER"
}

func (f *artVulnFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.EscapedPath()
	rec := path
	if flt := r.URL.Query().Get("filter"); flt != "" {
		rec += " filter=" + flt
		if ps := r.URL.Query().Get("pageSize"); ps != "1000" {
			rec += " pageSize=" + ps
		}
	}
	f.mu.Lock()
	f.reqs = append(f.reqs, rec)
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/v1/")
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case strings.HasSuffix(name, "/occurrences"):
		occs := f.vulns
		if strings.Contains(r.URL.Query().Get("filter"), "DISCOVERY") {
			occs = f.discoveries
		}
		reply(map[string]any{"occurrences": occs})
	case f.repos[name] != "":
		reply(map[string]any{"name": name, "format": f.repos[name]})
	case f.tags[name] != "":
		reply(map[string]any{"name": name, "version": f.tags[name]})
	case f.versions[name]:
		reply(map[string]any{"name": name})
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND"}}`)
	}
}

func (f *artVulnFake) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.reqs...)
}

// newArtVulnInvocation returns an invocation whose artifactregistry and
// containeranalysis calls go to fake.
func newArtVulnInvocation(t *testing.T, fake *artVulnFake) (*invocation, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	inv, stdout, stderr := newFakeAPIInvocation(t, http.NotFoundHandler())
	inv.restUserProject = func() string { return "p" }
	for _, svc := range []string{"artifactregistry", "containeranalysis"} {
		if err := inv.env.SetProperty("api_endpoint_overrides", svc, srv.URL+"/"); err != nil {
			t.Fatal(err)
		}
	}
	return inv, stdout, stderr
}

const artVulnRepo = "projects/p/locations/us-east1/repositories/r"

func artVulnOcc(name, cve, severity string, cvss any, vex string, issues ...map[string]any) map[string]any {
	v := map[string]any{"shortDescription": cve, "effectiveSeverity": severity}
	if cvss != nil {
		v["cvssScore"] = cvss
	}
	if vex != "" {
		v["vexAssessment"] = map[string]any{"state": "NOT_AFFECTED", "noteName": vex}
	}
	if issues != nil {
		l := []any{}
		for _, i := range issues {
			l = append(l, i)
		}
		v["packageIssue"] = l
	}
	return map[string]any{"name": name, "kind": "VULNERABILITY", "vulnerability": v}
}

// newArtVulnFake returns a fake with Docker repository r holding img:v1
// (sha256:aaa) and four vulnerabilities, one with two package issues.
func newArtVulnFake() *artVulnFake {
	return &artVulnFake{
		repos: map[string]string{
			artVulnRepo: "DOCKER",
			"projects/p/locations/us-east1/repositories/m": "MAVEN",
			"projects/p/locations/us/repositories/gcr.io":  "DOCKER",
		},
		tags: map[string]string{
			artVulnRepo + "/packages/img/tags/v1":                                  artVulnRepo + "/packages/img/versions/sha256:aaa",
			artVulnRepo + "/packages/img/tags/bad":                                 "versions/sha256:aaa",
			"projects/p/locations/us/repositories/gcr.io/packages/img/tags/latest": "projects/p/locations/us/repositories/gcr.io/packages/img/versions/sha256:ccc",
		},
		versions: map[string]bool{artVulnRepo + "/packages/a%2Fb/versions/sha256:aaa": true},
		discoveries: []any{
			map[string]any{"name": "d1", "discovery": map[string]any{"lastScanTime": "2026-12-01T10:20:30.123456789Z"}},
			map[string]any{"name": "d2", "discovery": map[string]any{"lastScanTime": "2026-12-05T11:22:33.987654321Z"}},
			map[string]any{"name": "d3", "discovery": map[string]any{}},
		},
		vulns: []any{
			artVulnOcc("v1", "CVE-2024-1", "HIGH", 7.5, "projects/p/notes/image-abc",
				map[string]any{"affectedPackage": "openssl", "packageType": "OS", "fixAvailable": true},
				map[string]any{"affectedPackage": "libssl", "packageType": "OS", "fixAvailable": false}),
			artVulnOcc("v2", "CVE-2024-2", "CRITICAL", 9.8, "projects/p/notes/digest-abc",
				map[string]any{"affectedPackage": "zlib", "packageType": "OS", "fixAvailable": false}),
			artVulnOcc("v3", "CVE-2024-3", "LOW", 2.1, "", map[string]any{"affectedPackage": "bash", "packageType": "OS"}),
			artVulnOcc("v4", "CVE-2024-4", "HIGH", 7.5, "", map[string]any{"affectedPackage": "curl", "packageType": "OS", "fixAvailable": true}),
		},
	}
}

// Output of /usr/bin/gcloud 595.0.0 against the same fake data.
const artVulnWantTable = `┌────────────────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                   Latest scan was at 2026-12-05T11:22:33                                   │
├────────────┬────────────────────┬──────┬───────────────┬──────────────┬─────────┬──────────────┬───────────┤
│    CVE     │ EFFECTIVE_SEVERITY │ CVSS │ FIX_AVAILABLE │  VEX_STATUS  │ PACKAGE │ PACKAGE_TYPE │ VEX_SCOPE │
├────────────┼────────────────────┼──────┼───────────────┼──────────────┼─────────┼──────────────┼───────────┤
│ CVE-2024-2 │ CRITICAL           │ 9.8  │ False         │ NOT_AFFECTED │ zlib    │ OS           │ DIGEST    │
│ CVE-2024-4 │ HIGH               │ 7.5  │ True          │              │ curl    │ OS           │           │
│ CVE-2024-1 │ HIGH               │ 7.5  │ False         │ NOT_AFFECTED │ libssl  │ OS           │ IMAGE     │
│ CVE-2024-1 │ HIGH               │ 7.5  │ True          │ NOT_AFFECTED │ openssl │ OS           │ IMAGE     │
│ CVE-2024-3 │ LOW                │ 2.1  │               │              │ bash    │ OS           │           │
└────────────┴────────────────────┴──────┴───────────────┴──────────────┴─────────┴──────────────┴───────────┘
`

func TestArtifactsVulnerabilitiesListTable(t *testing.T) {
	fake := newArtVulnFake()
	inv, stdout, stderr := newArtVulnInvocation(t, fake)
	if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1"); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); got != artVulnWantTable {
		t.Errorf("stdout =\n%s\nwant\n%s", got, artVulnWantTable)
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q", stderr.String())
	}
	const res = `resourceUrl = "https://us-east1-docker.pkg.dev/p/r/img@sha256:aaa"`
	want := []string{
		"/v1/" + artVulnRepo,
		"/v1/" + artVulnRepo + "/packages/img/tags/v1",
		`/v1/projects/p/occurrences filter=((noteId = "PACKAGE_VULNERABILITY") AND ((kind = "DISCOVERY"))) AND ((` + res + `))`,
		`/v1/projects/p/occurrences filter=(((kind = "VULNERABILITY"))) AND ((` + res + `))`,
	}
	if got := fake.requests(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestArtifactsVulnerabilitiesListPageSize(t *testing.T) {
	inv, stdout, _ := newArtVulnInvocation(t, newArtVulnFake())
	if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1",
		"--page-size=3", "--sort-by=~occurrence.name"); err != nil {
		t.Fatal(err)
	}
	out := stdout.String()
	tables := strings.Split(out, "\n\n")
	if len(tables) != 2 {
		t.Fatalf("got %d tables:\n%s", len(tables), out)
	}
	if !strings.Contains(tables[0], "Latest scan was at") || strings.Contains(tables[1], "Latest scan was at") {
		t.Errorf("title should be on the first page only:\n%s", out)
	}
	// Page 1 is v4, v3, v2 sorted by CVSS; page 2 is v1's two issues.
	for i, cve := range []string{"CVE-2024-2", "CVE-2024-4", "CVE-2024-3"} {
		if !strings.Contains(strings.Split(tables[0], "\n")[5+i], cve) {
			t.Errorf("page 1 row %d should be %s:\n%s", i, cve, tables[0])
		}
	}
	if !strings.HasPrefix(tables[1], "┌────────────┬") || strings.Count(tables[1], "CVE-2024-1") != 2 {
		t.Errorf("page 2 =\n%s", tables[1])
	}
}

func TestArtifactsVulnerabilitiesListGCRAndFlags(t *testing.T) {
	fake := newArtVulnFake()
	inv, stdout, _ := newArtVulnInvocation(t, fake)
	if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "https://gcr.io/p/img",
		"--location=us-east1", "--project=other", "--occurrence-filter=severity=HIGH",
		"--format=value(occurrence.name,vex_scope)", "--filter=occurrence.vulnerability.effectiveSeverity:HIGH",
		"--sort-by=~occurrence.name", "--limit=2"); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "v4\t\nv1\tIMAGE\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	const res = `resourceUrl = "https://gcr.io/p/img@sha256:ccc"`
	want := []string{
		"/v1/projects/p/locations/us/repositories/gcr.io",
		"/v1/projects/p/locations/us/repositories/gcr.io/packages/img/tags/latest",
		`/v1/projects/other/locations/us-east1/occurrences filter=((noteId = "PACKAGE_VULNERABILITY") AND ((kind = "DISCOVERY"))) AND ((` + res + `))`,
		`/v1/projects/other/locations/us-east1/occurrences filter=((severity=HIGH) AND ((kind = "VULNERABILITY"))) AND ((` + res + `))`,
	}
	if got := fake.requests(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestArtifactsVulnerabilitiesListEmpty(t *testing.T) {
	for _, tc := range []struct {
		format, want string
	}{
		{"", `┌───────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                        Scan status unknown                                        │
├─────┬────────────────────┬──────┬───────────────┬────────────┬─────────┬──────────────┬───────────┤
│ CVE │ EFFECTIVE_SEVERITY │ CVSS │ FIX_AVAILABLE │ VEX_STATUS │ PACKAGE │ PACKAGE_TYPE │ VEX_SCOPE │
├─────┼────────────────────┼──────┼───────────────┼────────────┼─────────┼──────────────┼───────────┤
│     │                    │      │               │            │         │              │           │
└─────┴────────────────────┴──────┴───────────────┴────────────┴─────────┴──────────────┴───────────┘
`},
		{"json", "[\n  null\n]\n"},
		{"yaml", "---\n  null\n"},
	} {
		fake := newArtVulnFake()
		fake.discoveries, fake.vulns = nil, nil
		inv, stdout, _ := newArtVulnInvocation(t, fake)
		args := []string{"artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/a/b@sha256:aaa"}
		if tc.format != "" {
			args = append(args, "--format="+tc.format)
		}
		if err := runInvocation(inv, args...); err != nil {
			t.Fatal(err)
		}
		if got := stdout.String(); got != tc.want {
			t.Errorf("--format=%s: stdout =\n%s\nwant\n%s", tc.format, got, tc.want)
		}
		// "/" in a package ID is sent as %252F, as gcloud-python does.
		if got := fake.requests()[1]; got != "/v1/"+artVulnRepo+"/packages/a%252Fb/versions/sha256:aaa" {
			t.Errorf("version request = %s", got)
		}
	}
}

func TestArtifactsVulnerabilitiesListNullRecordsAndFloats(t *testing.T) {
	fake := newArtVulnFake()
	fake.vulns = []any{
		artVulnOcc("n1", "A", "", nil, "", map[string]any{"affectedPackage": "z"}),
		artVulnOcc("n2", "B", "", 0, "", map[string]any{"affectedPackage": "y"}),
		artVulnOcc("n3", "C", "", 5, ""),
		artVulnOcc("n4", "Ünïcode", "", 10, "", map[string]any{"affectedPackage": "a", "packageType": "GO"}),
	}
	fake.discoveries = nil
	inv, stdout, _ := newArtVulnInvocation(t, fake)
	if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1"); err != nil {
		t.Fatal(err)
	}
	// A missing CVSS sorts as +inf; a record without package issues is null.
	want := `┌───────────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                          Scan status unknown                                          │
├─────────┬────────────────────┬──────┬───────────────┬────────────┬─────────┬──────────────┬───────────┤
│   CVE   │ EFFECTIVE_SEVERITY │ CVSS │ FIX_AVAILABLE │ VEX_STATUS │ PACKAGE │ PACKAGE_TYPE │ VEX_SCOPE │
├─────────┼────────────────────┼──────┼───────────────┼────────────┼─────────┼──────────────┼───────────┤
│         │                    │      │               │            │         │              │           │
│ A       │                    │      │               │            │ z       │              │           │
│ Ünïcode │                    │ 10.0 │               │            │ a       │ GO           │           │
│ B       │                    │ 0.0  │               │            │ y       │              │           │
└─────────┴────────────────────┴──────┴───────────────┴────────────┴─────────┴──────────────┴───────────┘
`
	if got := stdout.String(); got != want {
		t.Errorf("stdout =\n%s\nwant\n%s", got, want)
	}

	inv, stdout, _ = newArtVulnInvocation(t, fake)
	if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1",
		"--format=json", "--limit=3"); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); !strings.Contains(got, `"cvssScore": 0.0,`) || !strings.Contains(got, "  null\n") ||
		!strings.Contains(got, `"vex_scope": ""`) {
		t.Errorf("stdout =\n%s", got)
	}
}

func TestArtifactsVulnerabilitiesListEmptyAfterFilter(t *testing.T) {
	for _, extra := range []string{"--filter=occurrence.name:zzz", "--uri"} {
		inv, stdout, stderr := newArtVulnInvocation(t, newArtVulnFake())
		if err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1", extra); err != nil {
			t.Fatal(err)
		}
		if stdout.String() != "" || stderr.String() != "Listed 0 items.\n" {
			t.Errorf("%s: stdout = %q, stderr = %q", extra, stdout.String(), stderr.String())
		}
	}
}

func TestArtifactsVulnerabilitiesListErrors(t *testing.T) {
	notFound := `Image not found.

A valid container image can be referenced by tag or digest, has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE:tag
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE@sha256:digest
`
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "argument ARTIFACT_URI: Must be specified."},
		{[]string{"a", "b"}, "unrecognized arguments: b"},
		{[]string{"foo"}, "Received invalid URI foo"},
		{[]string{"example.com/docker.pkg.dev"}, "Invalid Docker image.\n\nA valid container image can be referenced"},
		{[]string{"us-east1-docker.pkg.dev/p/m/img:v1"},
			"Invalid repository type MAVEN. The `artifacts docker` command group can only be used on Docker repositories."},
		{[]string{"us-east1-docker.pkg.dev/p/nope/img"}, "Requested entity was not found."},
		{[]string{"us-east1-docker.pkg.dev/p/r/img:nope"}, notFound},
		{[]string{"us-east1-docker.pkg.dev/p/r/img@sha256:zzz"}, notFound},
		{[]string{"us-east1-docker.pkg.dev/p/r/img:bad"},
			"Internal error. Corrupted tag: " + artVulnRepo + "/packages/img/tags/bad"},
		{[]string{"us-east1-docker.pkg.dev/p/r/img:v1", "--limit=0"},
			"argument --limit: Value must be greater than or equal to 1; received: 0"},
		{[]string{"us-east1-docker.pkg.dev/p/r/img:v1", "--page-size=0"},
			"argument --page-size: Value must be greater than or equal to 1; received: 0"},
	} {
		inv, _, _ := newArtVulnInvocation(t, newArtVulnFake())
		err := runInvocation(inv, append([]string{"artifacts", "vulnerabilities", "list"}, tc.args...)...)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}

	// An unsupported --location fails, with no message, after the tag
	// lookup and before Container Analysis is called.
	fake := newArtVulnFake()
	inv, _, _ := newArtVulnInvocation(t, fake)
	err := runInvocation(inv, "artifacts", "vulnerabilities", "list", "us-east1-docker.pkg.dev/p/r/img:v1", "--location=nowhere")
	if err == nil || err.Error() != "" {
		t.Errorf("err = %v", err)
	}
	if n := len(fake.requests()); n != 2 {
		t.Errorf("made %d requests, want 2", n)
	}
}

func TestArtVulnNotFoundIsAPIError(t *testing.T) {
	err := artVulnAPIError(&restError{StatusCode: 403, Body: `{"error":{"code":403,"message":"Permission denied on resource project p."}}`})
	if got := formatCLIError(nil, err, "", true); got != "ERROR: (gcloud) PERMISSION_DENIED: Permission denied on resource project p." {
		t.Errorf("formatted = %q", got)
	}
}

func TestArtVulnConvertGCR(t *testing.T) {
	for in, want := range map[string]string{
		"gcr.io/p/img:t":                 "us-docker.pkg.dev/p/gcr.io/img:t",
		"eu.gcr.io/p/a/b@sha256:x":       "europe-docker.pkg.dev/p/eu.gcr.io/a/b@sha256:x",
		"asia.gcr.io/example.com/proj/i": "asia-docker.pkg.dev/example.com/proj/asia.gcr.io/i",
	} {
		if got, ok := artVulnConvertGCR(in); !ok || got != want {
			t.Errorf("artVulnConvertGCR(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := artVulnConvertGCR("us-docker.pkg.dev/p/r/i"); ok {
		t.Error("AR URI converted as GCR")
	}
}

func TestArtVulnParseImage(t *testing.T) {
	for _, tc := range []struct {
		in                  string
		img                 artVulnImage
		digest, tag, docker string
	}{
		{"us-east1-docker.pkg.dev/p/r/img", artVulnImage{"p", "us-east1", "r", "img"}, "", "latest", "us-east1-docker.pkg.dev/p/r/img"},
		{"https://us-docker.pkg.dev/example.com/proj/r/a/b:v1", artVulnImage{"example.com:proj", "us", "r", "a/b"}, "", "v1",
			"us-docker.pkg.dev/example.com/proj/r/a/b"},
		{"us.docker.pkg.dev/p/r/img@sha256:abc", artVulnImage{"p", "us", "r", "img"}, "sha256:abc", "", "us-docker.pkg.dev/p/r/img"},
	} {
		img, digest, tag, err := artVulnParseImage(tc.in)
		if err != nil || img != tc.img || digest != tc.digest || tag != tc.tag || img.dockerString() != tc.docker {
			t.Errorf("artVulnParseImage(%q) = %+v, %q, %q, %v (%s)", tc.in, img, digest, tag, err, img.dockerString())
		}
	}
}

func TestPyFloatFormatting(t *testing.T) {
	for f, want := range map[float64][2]string{
		10:         {"10.0", "10.0"},
		7.5:        {"7.5", "7.5"},
		0:          {"0.0", "0.0"},
		1234567:    {"1234567.0", "1234567.0"},
		1e9:        {"1000000000.0", "1e+09"},
		1e16:       {"1e+16", "1e+16"},
		0.00001:    {"1e-05", "1e-05"},
		0.12345678: {"0.12345678", "0.123457"},
	} {
		if got := pyFloatRepr(f); got != want[0] {
			t.Errorf("pyFloatRepr(%v) = %q, want %q", f, got, want[0])
		}
		if got := pyTransformFloat(f); got != want[1] {
			t.Errorf("pyTransformFloat(%v) = %q, want %q", f, got, want[1])
		}
	}
}

func TestArtVulnTitle(t *testing.T) {
	occ := func(scan any) map[string]any {
		d := map[string]any{}
		if scan != nil {
			d["lastScanTime"] = scan
		}
		return map[string]any{"discovery": d}
	}
	for _, tc := range []struct {
		occs []map[string]any
		want string
	}{
		{nil, "Scan status unknown"},
		{[]map[string]any{occ(nil)}, "Scan status unknown"},
		{[]map[string]any{occ(nil), occ("2026-01-02T03:04:05.123456789Z")}, "Latest scan was at 2026-01-02T03:04:05"},
		{[]map[string]any{occ("2026-01-02T03:04:05.123456789Z"), occ("2025-01-02T03:04:05.123456789Z")},
			"Latest scan was at 2026-01-02T03:04:05"},
		{[]map[string]any{occ("short")}, "Latest scan was at "},
	} {
		if got := artVulnTitle(tc.occs); got != tc.want {
			t.Errorf("artVulnTitle(%v) = %q, want %q", tc.occs, got, tc.want)
		}
	}
}

func TestPyDisplayWidthAndCenter(t *testing.T) {
	if got := pyDisplayWidth("aé漢\u0301"); got != 4 {
		t.Errorf("pyDisplayWidth = %d, want 4", got)
	}
	// Python: "ab".center(5) == "  ab " and "abc".center(6) == " abc  ".
	if got := pyCenter("ab", 5); got != "  ab " {
		t.Errorf("pyCenter(ab, 5) = %q", got)
	}
	if got := pyCenter("abc", 6); got != " abc  " {
		t.Errorf("pyCenter(abc, 6) = %q", got)
	}
}
