package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"golang.org/x/text/width"
	"google.golang.org/api/googleapi"

	"github.com/flyingobsidian/gcloud-go/internal/gfilter"
)

// gcloud artifacts vulnerabilities list ARTIFACT_URI, as gcloud-python
// 594.0.1's surface/artifacts/vulnerabilities/list.py (#2227): the URI's tag
// is resolved to a digest through Artifact Registry, then the image's
// DISCOVERY and VULNERABILITY occurrences are read from Container Analysis.

// artVulnListArgs requires exactly one ARTIFACT_URI, with gcloud-python's
// argparse messages.
func artVulnListArgs(cmd *cobra.Command, args []string) error {
	switch {
	case len(args) == 0:
		return errors.New("argument ARTIFACT_URI: Must be specified.")
	case len(args) > 1:
		return fmt.Errorf("unrecognized arguments: %s", strings.Join(args[1:], " "))
	}
	return nil
}

// artVulnReroutedLocations and artVulnDirectLocations are the Container
// Analysis locations from gcloud-python 594.0.1's
// command_lib/artifacts/endpoint_util.py: rerouted locations use the global
// endpoint, direct ones their regional endpoint.
func artVulnReroutedLocations() []string {
	return []string{
		"eu", "europe-north2", "europe-west12", "northamerica-south1", "us", "us-west8",
		"asia", "asia-southeast3", "europe-west15", "global",
	}
}

func artVulnDirectLocations() []string {
	return []string{
		"africa-south1", "asia-east1", "asia-east2", "asia-northeast1", "asia-northeast2",
		"asia-northeast3", "asia-south1", "asia-south2", "asia-southeast1", "asia-southeast2",
		"australia-southeast1", "australia-southeast2", "europe-central2", "europe-north1",
		"europe-southwest1", "europe-west1", "europe-west10", "europe-west2", "europe-west3",
		"europe-west4", "europe-west6", "europe-west8", "europe-west9", "me-central1",
		"me-central2", "me-west1", "northamerica-northeast1", "northamerica-northeast2",
		"southamerica-east1", "southamerica-west1", "us-central1", "us-central2", "us-east1",
		"us-east4", "us-east5", "us-east7", "us-south1", "us-west1", "us-west2", "us-west3",
		"us-west4",
	}
}

// Regexes from gcloud-python 594.0.1's command_lib/artifacts/docker_util.py.
var (
	artVulnDockerURIRE      = regexp.MustCompile(`https://(.*(docker\.pkg\.dev|gcr\.io).*)`)
	artVulnGCRRepoRE        = regexp.MustCompile(`^((us\.|eu\.|asia\.)?gcr.io)/([^/.]+)/(.*)`)
	artVulnGCRDomainRepoRE  = regexp.MustCompile(`^((us\.|eu\.|asia\.)?gcr.io)/([^/]+\.[^/]+/[^/]+)/(.*)`)
	artVulnDockerRepoRE     = regexp.MustCompile(`^(.*)[.-]docker.(pkg.dev)/([^/]+\.[^/]+/[^/]+|[^/]+)/([^/]+)`)
	artVulnDockerDigestRE   = regexp.MustCompile(`^.*[.-]docker.(pkg.dev)/(?:[^/]+\.[^/]+/[^/]+|[^/]+)/[^/]+/(.*)@(sha256:.*)`)
	artVulnDockerTagRE      = regexp.MustCompile(`^.*[.-]docker.(pkg.dev)/(?:[^/]+\.[^/]+/[^/]+|[^/]+)/[^/]+/(.*):(.*)`)
	artVulnDockerImgRE      = regexp.MustCompile(`^.*[.-]docker.(pkg.dev)/(?:[^/]+\.[^/]+/[^/]+|[^/]+)/[^/]+/(.*)`)
	errArtVulnImageNotFound = errors.New(`Image not found.

A valid container image can be referenced by tag or digest, has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE:tag
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE@sha256:digest
`)
	errArtVulnInvalidDockerImage = errors.New(`Invalid Docker image.

A valid container image can be referenced by tag or digest, has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE:tag
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE@sha256:digest
`)
	errArtVulnInvalidImage = errors.New(`Invalid Docker image.

A valid container image has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE

A valid container image that can be referenced by tag or digest, has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE:tag
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE@sha256:digest
`)
)

// artVulnRest returns the v1 REST client for service ("artifactregistry" or
// "containeranalysis"): the api_endpoint_overrides property if set, else
// defaultEndpoint.
func (s *artifactsCmds) artVulnRest(service, defaultEndpoint string) (*restClient, error) {
	override, err := s.inv.env.Property("api_endpoint_overrides", service)
	if err != nil {
		return nil, err
	}
	if override != "" {
		return s.inv.restClient(strings.TrimRight(override, "/") + "/v1"), nil
	}
	return s.inv.restClient(defaultEndpoint + "/v1"), nil
}

// artVulnAPIError converts a REST error into a *googleapi.Error so it is
// reported as gcloud-python reports HttpErrors ("NOT_FOUND: message").
func artVulnAPIError(err error) error {
	var re *restError
	if !errors.As(err, &re) {
		return err
	}
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	msg := re.Body
	if json.Unmarshal([]byte(re.Body), &body) == nil && body.Error.Message != "" {
		msg = body.Error.Message
	}
	return &googleapi.Error{Code: re.StatusCode, Message: msg}
}

func artVulnIsNotFound(err error) bool {
	var re *restError
	return errors.As(err, &re) && re.StatusCode == http.StatusNotFound
}

// artVulnImage is a parsed Docker image: docker_util's DockerImage.
type artVulnImage struct {
	project, location, repo, pkg string
}

func (i artVulnImage) repoName() string {
	return fmt.Sprintf("projects/%s/locations/%s/repositories/%s", i.project, i.location, i.repo)
}

// packagePath is the package's escaped REST path: gcloud-python stores "/"
// in package IDs as "%2F", which goes on the wire as "%252F".
func (i artVulnImage) packagePath() string {
	return i.repoName() + "/packages/" + url.PathEscape(strings.ReplaceAll(i.pkg, "/", "%2F"))
}

func (i artVulnImage) repoDockerString() string {
	return fmt.Sprintf("%s-docker.pkg.dev/%s/%s", i.location, strings.ReplaceAll(i.project, ":", "/"), i.repo)
}

func (i artVulnImage) dockerString() string {
	return i.repoDockerString() + "/" + strings.ReplaceAll(i.pkg, "%2F", "/")
}

// artVulnParseImage is docker_util._ParseDockerImage with strict=False: it
// returns the image and its digest or (when digest is "") tag, which
// defaults to "latest".
func artVulnParseImage(s string) (img artVulnImage, digest, tag string, err error) {
	m := artVulnDockerRepoRE.FindStringSubmatch(strings.TrimPrefix(s, "https://"))
	if m == nil {
		return img, "", "", errArtVulnInvalidDockerImage
	}
	img = artVulnImage{project: strings.ReplaceAll(m[3], "/", ":"), location: m[1], repo: m[4]}
	if m := artVulnDockerDigestRE.FindStringSubmatch(s); m != nil {
		img.pkg = m[2]
		return img, m[3], "", nil
	}
	if m := artVulnDockerTagRE.FindStringSubmatch(s); m != nil {
		img.pkg = m[2]
		return img, "", m[3], nil
	}
	if m := artVulnDockerImgRE.FindStringSubmatch(s); m != nil {
		img.pkg = strings.Trim(m[2], "/")
		return img, "", "latest", nil
	}
	return img, "", "", errArtVulnInvalidImage
}

// artVulnConvertGCR is docker_util.ConvertGCRImageString: a GCR image string
// in its gcr.io repository form in Artifact Registry.
func artVulnConvertGCR(s string) (string, bool) {
	m := artVulnGCRRepoRE.FindStringSubmatch(s)
	if m == nil {
		m = artVulnGCRDomainRepoRE.FindStringSubmatch(s)
	}
	if m == nil {
		return s, false
	}
	location := map[string]string{"us.gcr.io": "us", "gcr.io": "us", "eu.gcr.io": "europe", "asia.gcr.io": "asia"}[m[1]]
	return fmt.Sprintf("%s-docker.pkg.dev/%s/%s/%s", location, m[3], m[1], m[4]), true
}

// resolveDigest is docker_util.DockerUrlToVersion's validation: the
// repository must be a Docker repository, and the version (or the version
// the tag points to) must exist. It returns the digest.
func (s *artifactsCmds) artVulnResolveDigest(ctx context.Context, ar *restClient, img artVulnImage, digest, tag string) (string, error) {
	var repo map[string]any
	if err := ar.do(ctx, http.MethodGet, "/"+img.repoName(), nil, nil, &repo); err != nil {
		return "", artVulnAPIError(err)
	}
	if f, _ := repo["format"].(string); f != "DOCKER" {
		if f == "" {
			f = "None"
		}
		return "", fmt.Errorf("Invalid repository type %s. The `artifacts docker` command group can only be used on Docker repositories.", f)
	}
	if digest != "" {
		if err := ar.do(ctx, http.MethodGet, "/"+img.packagePath()+"/versions/"+digest, nil, nil, nil); err != nil {
			if artVulnIsNotFound(err) {
				return "", errArtVulnImageNotFound
			}
			return "", artVulnAPIError(err)
		}
		return digest, nil
	}
	var t struct {
		Version string `json:"version"`
	}
	if err := ar.do(ctx, http.MethodGet, "/"+img.packagePath()+"/tags/"+tag, nil, nil, &t); err != nil {
		if artVulnIsNotFound(err) {
			return "", errArtVulnImageNotFound
		}
		return "", artVulnAPIError(err)
	}
	parts := strings.Split(t.Version, "/")
	if t.Version == "" || len(parts) != 10 {
		return "", fmt.Errorf("Internal error. Corrupted tag: %s/packages/%s/tags/%s",
			img.repoName(), strings.ReplaceAll(img.pkg, "/", "%2F"), tag)
	}
	return parts[9], nil
}

// artVulnReplaceTags is list.py's replaceTags: it returns the artifact URI
// with its tag resolved to a digest (GCR URIs keep their gcr.io form) and
// the image's project.
func (s *artifactsCmds) artVulnReplaceTags(ctx context.Context, original string) (string, string, error) {
	updated := original
	if !strings.HasPrefix(updated, "https://") {
		updated = "https://" + updated
	}
	loc := artVulnDockerURIRE.FindStringSubmatchIndex(updated)
	if loc == nil {
		return "", "", fmt.Errorf("Received invalid URI %s", original)
	}
	resource := updated[loc[2]:loc[3]]
	clean := strings.TrimPrefix(resource, "https://")
	converted, isGCR := artVulnConvertGCR(clean)
	if isGCR {
		resource = converted
	}
	img, digest, tag, err := artVulnParseImage(resource)
	if err != nil {
		return "", "", err
	}
	ar, err := s.artVulnRest("artifactregistry", "https://artifactregistry.googleapis.com")
	if err != nil {
		return "", "", err
	}
	if digest, err = s.artVulnResolveDigest(ctx, ar, img, digest, tag); err != nil {
		return "", "", err
	}
	docker := img.dockerString() + "@" + digest
	if isGCR {
		docker = strings.ReplaceAll(docker, img.repoDockerString(), img.repo+"/"+strings.ReplaceAll(img.project, ":", "/"))
	}
	return updated[:loc[0]] + "https://" + docker + updated[loc[1]:], img.project, nil
}

// artVulnFilter is filter_util.ContainerAnalysisFilter's single-chunk
// GetChunkifiedFilters for one resource URL.
func artVulnFilter(custom string, kinds []string, resource string) string {
	hasField := func(field, value string) string {
		if value == "" {
			return ""
		}
		return fmt.Sprintf("%s = %q", field, value)
	}
	join := func(op string, filters ...string) string {
		var parts []string
		for _, f := range filters {
			if f != "" {
				parts = append(parts, "("+f+")")
			}
		}
		return strings.Join(parts, " "+op+" ")
	}
	var kindFilters []string
	for _, k := range kinds {
		kindFilters = append(kindFilters, hasField("kind", k))
	}
	base := join("AND", custom, join("OR", kindFilters...))
	return join("AND", base, join("OR", hasField("resourceUrl", resource)))
}

// artVulnFloatPaths are the occurrence fields apitools decodes as floats,
// which gcloud-python prints with a fractional part ("10.0").
func artVulnFloatPaths() [][]string {
	return [][]string{
		{"vulnerability", "cvssScore"},
		{"vulnerability", "cvssV2", "baseScore"},
		{"vulnerability", "cvssV2", "exploitabilityScore"},
		{"vulnerability", "cvssV2", "impactScore"},
		{"vulnerability", "cvssv3", "baseScore"},
		{"vulnerability", "cvssv3", "exploitabilityScore"},
		{"vulnerability", "cvssv3", "impactScore"},
		{"vulnerability", "cvssV4", "baseScore"},
		{"vulnerability", "cvssV4", "exploitabilityScore"},
		{"vulnerability", "cvssV4", "impactScore"},
		{"vulnerability", "risk", "epss", "percentile"},
		{"vulnerability", "risk", "epss", "score"},
	}
}

// pyFloatRepr is Python's repr() of a float.
func pyFloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if f != 0 && (exp < -4 || exp >= 16) {
		sign := "+"
		if exp < 0 {
			sign, exp = "-", -exp
		}
		return fmt.Sprintf("%se%s%02d", mant, sign, exp)
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// artVulnPyFloats rewrites occ's float fields as json.Numbers in Python
// float form, so JSON and YAML output print them as gcloud-python does.
func artVulnPyFloats(occ map[string]any) {
	for _, path := range artVulnFloatPaths() {
		m := occ
		for _, k := range path[:len(path)-1] {
			if m, _ = m[k].(map[string]any); m == nil {
				break
			}
		}
		if m == nil {
			continue
		}
		last := path[len(path)-1]
		if f, ok := m[last].(float64); ok {
			m[last] = json.Number(pyFloatRepr(f))
		}
	}
}

// artVulnLatestScan is vulnerabilities.GetLatestScan's choice among the
// DISCOVERY occurrences, reduced to list.py's table title.
func artVulnTitle(discoveries []map[string]any) string {
	var latest map[string]any
	for _, occ := range discoveries {
		if latest == nil {
			latest = occ
			continue
		}
		d, _ := occ["discovery"].(map[string]any)
		if d == nil {
			continue
		}
		t, _ := d["lastScanTime"].(string)
		if t == "" {
			continue
		}
		ld, _ := latest["discovery"].(map[string]any)
		if ld == nil {
			continue
		}
		if lt, _ := ld["lastScanTime"].(string); lt == "" || lt < t {
			latest = occ
		}
	}
	d, _ := latest["discovery"].(map[string]any)
	t, ok := d["lastScanTime"].(string)
	if !ok {
		return "Scan status unknown"
	}
	r := []rune(t)
	return "Latest scan was at " + string(r[:max(len(r)-11, 0)])
}

// artVulnFlatten is the display flatten of occurrence.vulnerability.packageIssue
// for one entry: one record per package issue, or a single null (nil)
// record when there are none.
func artVulnFlatten(entry map[string]any) []map[string]any {
	occ, _ := entry["occurrence"].(map[string]any)
	vuln, _ := occ["vulnerability"].(map[string]any)
	issues, _ := vuln["packageIssue"].([]any)
	if len(issues) == 0 {
		return []map[string]any{nil}
	}
	var out []map[string]any
	for _, issue := range issues {
		v := cloneMap(vuln)
		v["packageIssue"] = issue
		o := cloneMap(occ)
		o["vulnerability"] = v
		out = append(out, map[string]any{"occurrence": o, "vex_scope": entry["vex_scope"]})
	}
	return out
}

func (s *artifactsCmds) runArtifactsVulnerabilitiesList(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	for _, f := range []struct {
		name string
		v    int
	}{{"limit", s.flagArtVulnLimit}, {"page-size", s.flagArtVulnPageSize}} {
		if cmd.Flags().Changed(f.name) && f.v < 1 {
			return fmt.Errorf("argument --%s: Value must be greater than or equal to 1; received: %d", f.name, f.v)
		}
	}
	resource, project, err := s.artVulnReplaceTags(ctx, args[0])
	if err != nil {
		return err
	}
	if s.inv.flags.project != "" {
		project = s.inv.flags.project
	}
	location := s.flagArtVulnListLocation
	caEndpoint := "https://containeranalysis.googleapis.com"
	parent := "projects/" + project
	if cmd.Flags().Changed("location") {
		rerouted := slices.Contains(artVulnReroutedLocations(), location)
		if !rerouted && !slices.Contains(artVulnDirectLocations(), location) {
			return errors.New("")
		}
		if !rerouted {
			caEndpoint = fmt.Sprintf("https://containeranalysis.%s.rep.googleapis.com", location)
		}
		parent += "/locations/" + location
	}
	ca, err := s.artVulnRest("containeranalysis", caEndpoint)
	if err != nil {
		return err
	}
	list := func(custom string, kind string) ([]map[string]any, error) {
		q := url.Values{"filter": {artVulnFilter(custom, []string{kind}, resource)}}
		occs, err := ca.paginate(ctx, "/"+parent+"/occurrences", q, "occurrences", 1000)
		return occs, artVulnAPIError(err)
	}
	discoveries, err := list(`noteId = "PACKAGE_VULNERABILITY"`, "DISCOVERY")
	if err != nil {
		return err
	}
	vulns, err := list(s.flagArtVulnOccurrenceFilter, "VULNERABILITY")
	if err != nil {
		return err
	}

	// list.py returns {} when there are no vulnerabilities, which the
	// flatten turns into a single null record.
	var records []map[string]any
	if len(vulns) == 0 {
		records = []map[string]any{nil}
	}
	for _, occ := range vulns {
		artVulnPyFloats(occ)
		scope := ""
		vuln, _ := occ["vulnerability"].(map[string]any)
		vex, _ := vuln["vexAssessment"].(map[string]any)
		if note, _ := vex["noteName"].(string); note != "" {
			tokens := strings.Split(note, "/")
			scope = "DIGEST"
			if strings.HasPrefix(tokens[len(tokens)-1], "image-") {
				scope = "IMAGE"
			}
		}
		entry := map[string]any{"occurrence": occ, "vex_scope": scope}
		if len(s.inv.flags.flatten) > 0 {
			flat, err := flattenRecords(entry, s.inv.flags.flatten)
			if err != nil {
				return err
			}
			records = append(records, flat...)
			continue
		}
		records = append(records, artVulnFlatten(entry)...)
	}
	return s.artVulnEmit(records, artVulnTitle(discoveries))
}

// artVulnEmit prints records through gcloud-python's display taps (--filter,
// --sort-by, --limit, --uri, --page-size) and the --format or default
// boxed table.
func (s *artifactsCmds) artVulnEmit(records []map[string]any, title string) error {
	inv := s.inv
	if expr := inv.flags.filter; expr != "" {
		f, err := gfilter.Compile(expr)
		if err != nil {
			return fmt.Errorf("invalid --filter expression: %w", err)
		}
		kept := []map[string]any{}
		for _, r := range records {
			var v any = r
			if r == nil {
				v = map[string]any{}
			}
			if f.Match(v) {
				kept = append(kept, r)
			}
		}
		records = kept
	}
	sortRecordsBy(records, s.flagArtVulnSortBy)
	if s.flagArtVulnLimit > 0 && len(records) > s.flagArtVulnLimit {
		records = records[:s.flagArtVulnLimit]
	}
	format := inv.flags.format
	if s.flagArtVulnURI {
		// Vulnerability entries have no URI, so gcloud-python prints none.
		if format == "" {
			fmt.Fprintln(inv.stderr, "Listed 0 items.")
		}
		return nil
	}
	switch format {
	case "":
		if len(records) == 0 {
			fmt.Fprintln(inv.stderr, "Listed 0 items.")
			return nil
		}
		return artVulnPrintTables(inv.stdout, records, title, s.flagArtVulnPageSize)
	case "yaml":
		for _, r := range records {
			if r == nil {
				if _, err := fmt.Fprint(inv.stdout, "---\n  null\n"); err != nil {
					return err
				}
				continue
			}
			if err := emitPyYAMLDocuments(inv.stdout, []map[string]any{r}); err != nil {
				return err
			}
		}
		return nil
	}
	return emitFormattedTo(inv.stdout, records, format)
}

// artVulnColumn is a column of list.py's DEFAULT_LIST_FORMAT.
type artVulnColumn struct {
	label string
	path  []string
}

// artVulnColumns are list.py's DEFAULT_LIST_FORMAT columns; its optional
// Container Analysis metadata columns never have data for occurrences.
func artVulnColumns() []artVulnColumn {
	return []artVulnColumn{
		{"CVE", []string{"occurrence", "vulnerability", "shortDescription"}},
		{"EFFECTIVE_SEVERITY", []string{"occurrence", "vulnerability", "effectiveSeverity"}},
		{"CVSS", []string{"occurrence", "vulnerability", "cvssScore"}},
		{"FIX_AVAILABLE", []string{"occurrence", "vulnerability", "packageIssue", "fixAvailable"}},
		{"VEX_STATUS", []string{"occurrence", "vulnerability", "vexAssessment", "state"}},
		{"PACKAGE", []string{"occurrence", "vulnerability", "packageIssue", "affectedPackage"}},
		{"PACKAGE_TYPE", []string{"occurrence", "vulnerability", "packageIssue", "packageType"}},
		{"VEX_SCOPE", []string{"vex_scope"}},
	}
}

const (
	artVulnColCVSS    = 2
	artVulnColPackage = 5
)

// artVulnPrintTables prints records as list.py's boxed table, one table per
// --page-size page (sorted and sized per page; title on the first only).
func artVulnPrintTables(w io.Writer, records []map[string]any, title string, pageSize int) error {
	if pageSize <= 0 {
		pageSize = len(records)
	}
	for start := 0; start < len(records); start += pageSize {
		if start > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
			title = ""
		}
		page := records[start:min(start+pageSize, len(records))]
		if err := artVulnPrintTable(w, page, title); err != nil {
			return err
		}
	}
	return nil
}

// pyTableCell is a table cell's raw value with its _Numify sort number and
// _Stringify text.
type pyTableCell struct {
	num  float64
	text string
}

func newPyTableCell(v any) pyTableCell {
	c := pyTableCell{num: math.Inf(1)}
	switch t := v.(type) {
	case nil:
	case string:
		c.text = t
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil && !math.IsNaN(f) {
			c.num = f
		}
	case bool:
		c.text = "False"
		c.num = 0
		if t {
			c.text, c.num = "True", 1
		}
	case json.Number:
		f, _ := t.Float64()
		c.num, c.text = f, pyTransformFloat(f)
	case float64:
		c.num, c.text = t, pyTransformFloat(t)
	default:
		b, _ := json.Marshal(t)
		c.text = string(b)
	}
	return c
}

// pyTransformFloat is resource_transform.TransformFloat with its default
// precision of 6.
func pyTransformFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	s := pyFormatPrecision6(f)
	if i := strings.Index(s, "e+"); i >= 0 {
		if exp, _ := strconv.Atoi(s[i+2:]); exp < 9 {
			return strconv.FormatFloat(f, 'f', 1, 64)
		}
	}
	return s
}

// pyFormatPrecision6 is Python's '{:.6}'.format(f): like '%.6g', but in
// exponent form from an exponent of 5 (not 6), and with at least one digit
// after the point in fixed form.
func pyFormatPrecision6(f float64) string {
	e := strconv.FormatFloat(f, 'e', 5, 64)
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if exp < -4 || exp >= 5 {
		if strings.Contains(mant, ".") {
			mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
		}
		return mant + "e" + expStr
	}
	s := strconv.FormatFloat(f, 'g', 6, 64)
	if !strings.ContainsAny(s, ".e") {
		s += ".0"
	}
	return s
}

func artVulnLookup(r map[string]any, path []string) any {
	var v any = r
	for _, k := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}

// artVulnSortRows is table_printer's column sort for list.py's sort
// attributes: CVSS descending, then PACKAGE ascending, each comparing
// (_Numify, _Stringify, row index).
func artVulnSortRows(rows [][]pyTableCell) [][]pyTableCell {
	sortBy := func(rows [][]pyTableCell, col int) [][]pyTableCell {
		idx := make([]int, len(rows))
		for i := range idx {
			idx[i] = i
		}
		slices.SortStableFunc(idx, func(a, b int) int {
			x, y := rows[a][col], rows[b][col]
			switch {
			case x.num < y.num:
				return -1
			case x.num > y.num:
				return 1
			}
			return strings.Compare(x.text, y.text)
		})
		out := make([][]pyTableCell, len(rows))
		for i, j := range idx {
			out[i] = rows[j]
		}
		return out
	}
	rows = sortBy(rows, artVulnColPackage)
	slices.Reverse(rows)
	rows = sortBy(rows, artVulnColCVSS)
	slices.Reverse(rows)
	return rows
}

// pyCenter is Python's str.center by display width.
func pyCenter(s string, width int) string {
	dw := pyDisplayWidth(s)
	marg := width - dw
	if marg <= 0 {
		return s
	}
	w := width - (dw - len([]rune(s)))
	left := marg/2 + (marg & w & 1)
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", marg-left)
}

func artVulnPrintTable(w io.Writer, records []map[string]any, title string) error {
	columns := artVulnColumns()
	rows := make([][]pyTableCell, len(records))
	for i, r := range records {
		rows[i] = make([]pyTableCell, len(columns))
		for j, c := range columns {
			rows[i][j] = newPyTableCell(artVulnLookup(r, c.path))
		}
	}
	rows = artVulnSortRows(rows)

	n := len(columns)
	widths := make([]int, n)
	for j, c := range columns {
		widths[j] = len(c.label)
		for _, row := range rows {
			widths[j] = max(widths[j], pyDisplayWidth(row[j].text))
		}
	}
	var b strings.Builder
	if title != "" {
		width := 0
		for _, cw := range widths {
			width += cw
		}
		if tw := pyDisplayWidth(title); width < tw {
			pad := (tw + n - 1) / n
			width += n * pad
			for j := range widths {
				widths[j] += pad
			}
		}
		width += 3*n - 1
		b.WriteString("┌" + strings.Repeat("─", width) + "┐\n")
		b.WriteString("│" + pyCenter(title, width) + "│\n")
	}
	rule := func(left, mid, right string) {
		for j, cw := range widths {
			if j == 0 {
				b.WriteString(left)
			} else {
				b.WriteString(mid)
			}
			b.WriteString(strings.Repeat("─", cw+2))
		}
		b.WriteString(right + "\n")
	}
	if title != "" {
		rule("├", "┬", "┤")
	} else {
		rule("┌", "┬", "┐")
	}
	heading := []string{"│"}
	for j, c := range columns {
		heading = append(heading, pyCenter(c.label, widths[j]), "│")
	}
	b.WriteString(strings.Join(heading, " ") + "\n")
	rule("├", "┼", "┤")
	for _, row := range rows {
		for j, c := range row {
			b.WriteString("│ " + c.text + strings.Repeat(" ", widths[j]-pyDisplayWidth(c.text)) + " ")
		}
		b.WriteString("│\n")
	}
	rule("└", "┴", "┘")
	_, err := io.WriteString(w, b.String())
	return err
}

// pyDisplayWidth is console_attr.DisplayWidth: combining and formatting
// characters take no columns, East Asian wide and fullwidth ones two.
func pyDisplayWidth(s string) int {
	n := 0
	for _, r := range s {
		switch k := width.LookupRune(r).Kind(); {
		case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		case k == width.EastAsianWide || k == width.EastAsianFullwidth:
			n += 2
		default:
			n++
		}
	}
	return n
}
