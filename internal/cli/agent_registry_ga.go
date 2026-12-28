package cli

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// --- gcloud agent-registry GA groups (#2135) ---
//
// gcloud-python 591.0.0–594.0.0 promoted `agent-registry skills`,
// `skills revisions`, `publishers`, `findings` and `skill-encryption-spec`
// to GA, backed by the agentregistry v1 API. The vendored
// google.golang.org/api agentregistry/v1 client only carries the skills IAM
// methods, so these commands call the v1 REST API directly.

// arGACmds holds the flag values of the GA agent-registry groups for one
// invocation.
type arGACmds struct {
	inv *invocation

	location     string
	endpointMode string
	async        bool
	requestID    string

	displayName          string
	description          string
	skillType            string
	targetState          string
	scanningPolicy       string
	defaultRevision      string
	publisher            string
	gcsSourceURI         string
	gcsSourceGeneration  int64
	payload              string
	initialRevisionName  string
	clearDefaultRevision bool
	clearInitialRevision bool

	skill          string
	query          string
	searchType     string
	kmsKey         string
	destination    string
	allowOverwrite bool

	member        string
	role          string
	condition     string
	conditionFile string
	allConditions bool

	limit    int
	pageSize int64
	sortBy   []string
	uri      bool
}

const arV1GlobalEndpoint = "https://agentregistry.googleapis.com/"

// rest returns the v1 REST client for the api_endpoint_overrides/agentregistry
// property, else the endpoint --endpoint-mode selects. gcloud-python's API
// map lists no agentregistry regional endpoints, so regional-preferred
// always uses the global endpoint.
func (g *arGACmds) rest() (*restClient, error) {
	override, err := g.inv.env.Property("api_endpoint_overrides", "agentregistry")
	if err != nil {
		return nil, err
	}
	if override != "" {
		return g.inv.restClient(strings.TrimRight(override, "/") + "/v1"), nil
	}
	mode, err := g.inv.endpointMode(g.endpointMode)
	if err != nil {
		return nil, err
	}
	ep, err := regionalEndpoint(mode, "agentregistry", g.location, nil)
	if err != nil {
		return nil, err
	}
	if ep == "" {
		ep = arV1GlobalEndpoint
	}
	return g.inv.restClient(strings.TrimRight(ep, "/") + "/v1"), nil
}

func (g *arGACmds) parent() (string, error) {
	project, err := g.inv.project()
	if err != nil {
		return "", err
	}
	if g.location == "" {
		return "", fmt.Errorf("--location is required")
	}
	return arLocationParent(project, g.location), nil
}

// child returns parent/collection/id, or id if it is already a full name.
func (g *arGACmds) child(collection, id string) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	parent, err := g.parent()
	if err != nil {
		return "", err
	}
	return arChild(parent, collection, id), nil
}

func (g *arGACmds) skillName(id string) (string, error) { return g.child("skills", id) }

func (g *arGACmds) revisionName(id string) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	if g.skill == "" {
		return "", fmt.Errorf("--skill is required")
	}
	skill, err := g.skillName(g.skill)
	if err != nil {
		return "", err
	}
	return skill + "/revisions/" + id, nil
}

// arChoice maps a choice flag value to its enum, or returns gcloud's
// invalid-choice error.
func arChoice(flag, value string, choices map[string]string, order []string) (string, error) {
	if v, ok := choices[value]; ok {
		return v, nil
	}
	return "", fmt.Errorf("argument --%s: Invalid choice: '%s'.\n\nValid choices are [%s].", flag, value, strings.Join(order, ", "))
}

func arTypeChoice(v string) (string, error) {
	return arChoice("type", v, map[string]string{"simple": "SIMPLE"}, []string{"simple"})
}

func arTargetStateChoice(v string) (string, error) {
	choices := map[string]string{}
	var order []string
	for _, s := range []string{"draft", "active", "disabled", "deprecated", "decommissioned"} {
		enum := "TARGET_STATE_" + strings.ToUpper(s)
		choices["target-state-"+s] = enum
		choices[s] = enum
		choices[strings.ToUpper(s)] = enum
	}
	for _, p := range []string{"target-state-", "", "UPPER"} {
		for _, s := range []string{"draft", "active", "disabled", "deprecated", "decommissioned"} {
			if p == "UPPER" {
				order = append(order, strings.ToUpper(s))
			} else {
				order = append(order, p+s)
			}
		}
	}
	return arChoice("target-state", v, choices, order)
}

func arScanningPolicyChoice(v string) (string, error) {
	return arChoice("scanning-policy", v, map[string]string{
		"enabled-blocking": "ENABLED_BLOCKING", "enabled-nonblocking": "ENABLED_NONBLOCKING", "disabled": "DISABLED",
	}, []string{"enabled-blocking", "enabled-nonblocking", "disabled"})
}

func arSearchTypeChoice(v string) (string, error) {
	return arChoice("search-type", v, map[string]string{"keyword": "KEYWORD", "semantic": "SEMANTIC"},
		[]string{"keyword", "semantic"})
}

// skillDisplayName is gcloud-python's SkillDisplayNameHook: the skill ID
// prefixed with the publisher ID, or "private-" without --publisher.
func (g *arGACmds) skillDisplayName(id string) string {
	prefix := "private"
	if g.publisher != "" {
		prefix = path.Base(g.publisher)
	}
	return prefix + "-" + path.Base(id)
}

// finishOp prints gcloud's yaml-command LRO messages and, unless --async,
// waits for op and returns its response.
func (g *arGACmds) finishOp(ctx context.Context, c *restClient, op map[string]any, issued string) (any, bool, error) {
	opName, _ := op["name"].(string)
	if issued != "" {
		fmt.Fprintln(g.inv.stderr, issued)
	}
	if g.async {
		fmt.Fprintf(g.inv.stderr, "Check operation [%s] for status.\n", opName)
		return op, false, nil
	}
	if done, _ := op["done"].(bool); !done {
		fmt.Fprintf(g.inv.stderr, "Waiting for operation [%s] to complete...", opName)
		got, err := c.waitOperation(ctx, opName, 30*time.Minute)
		if err != nil {
			fmt.Fprintln(g.inv.stderr, "failed.")
			return nil, false, err
		}
		op = got
		if op["error"] != nil {
			fmt.Fprintln(g.inv.stderr, "failed.")
		} else {
			fmt.Fprintln(g.inv.stderr, "done.")
		}
	}
	if e, ok := op["error"].(map[string]any); ok {
		msg, _ := e["message"].(string)
		return nil, false, errors.New(msg)
	}
	return op["response"], true, nil
}

// emitList prints list results; see emitRESTList.
func (g *arGACmds) emitList(c *restClient, items []map[string]any) error {
	return g.inv.emitRESTList(c, items, g.sortBy, g.limit, g.uri)
}

// emitRESTList prints list results as gcloud-python does: --sort-by and
// --limit are applied after --filter, --uri prints resource URIs, and the
// default output is one YAML document per resource ("Listed 0 items." when
// empty).
func (inv *invocation) emitRESTList(c *restClient, items []map[string]any, sortBy []string, limit int, uri bool) error {
	records, err := filterRecords(items, inv.flags.filter)
	if err != nil {
		return err
	}
	sortRecordsBy(records, sortBy)
	if limit > 0 && len(records) > limit {
		records = records[:limit]
	}
	if uri {
		for _, r := range records {
			fmt.Fprintf(inv.stdout, "%s/%s\n", c.endpoint, r["name"])
		}
		return nil
	}
	format := inv.flags.format
	if len(records) == 0 && format == "" {
		fmt.Fprintln(inv.stderr, "Listed 0 items.")
		return nil
	}
	if format == "" || format == "yaml" {
		return emitPyYAMLDocuments(inv.stdout, records)
	}
	return emitFormattedTo(inv.stdout, records, format)
}

// filterRecords applies a client-side --filter expression.
func filterRecords(items []map[string]any, expr string) ([]map[string]any, error) {
	records := []map[string]any{}
	if expr == "" {
		return append(records, items...), nil
	}
	match, err := storageBucketsFilter(expr)
	if err != nil {
		return nil, err
	}
	for _, r := range items {
		if match(r) {
			records = append(records, r)
		}
	}
	return records, nil
}

func (g *arGACmds) list(cmd *cobra.Command, collection, sliceField string, extra url.Values, parentOf func() (string, error)) error {
	parent, err := parentOf()
	if err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	items, err := c.paginate(cmd.Context(), "/"+parent+"/"+collection, extra, sliceField, g.pageSize)
	if err != nil {
		return fmt.Errorf("listing %s: %w", collection, err)
	}
	return g.emitList(c, items)
}

func (g *arGACmds) describe(cmd *cobra.Command, name string) error {
	c, err := g.rest()
	if err != nil {
		return err
	}
	var got map[string]any
	if err := c.do(cmd.Context(), http.MethodGet, "/"+name, nil, nil, &got); err != nil {
		return err
	}
	return emitFormattedTo(g.inv.stdout, got, g.inv.flags.format)
}

// --- publishers, findings ---

func (g *arGACmds) runPublishersDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.child("publishers", args[0])
	if err != nil {
		return err
	}
	return g.describe(cmd, name)
}

func (g *arGACmds) runPublishersList(cmd *cobra.Command, _ []string) error {
	return g.list(cmd, "publishers", "publishers", nil, g.parent)
}

func (g *arGACmds) runFindingsDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.child("findings", args[0])
	if err != nil {
		return err
	}
	return g.describe(cmd, name)
}

func (g *arGACmds) runFindingsList(cmd *cobra.Command, _ []string) error {
	return g.list(cmd, "findings", "findings", nil, g.parent)
}

// --- skill-encryption-spec ---

func (g *arGACmds) runSpecDescribe(cmd *cobra.Command, _ []string) error {
	parent, err := g.parent()
	if err != nil {
		return err
	}
	return g.describe(cmd, parent+"/skillEncryptionSpec")
}

func (g *arGACmds) runSpecUpdate(cmd *cobra.Command, _ []string) error {
	parent, err := g.parent()
	if err != nil {
		return err
	}
	name := parent + "/skillEncryptionSpec"
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	q := url.Values{"updateMask": {"cryptoKeyName"}}
	var op map[string]any
	if err := c.do(ctx, http.MethodPatch, "/"+name, q, map[string]any{"cryptoKeyName": g.kmsKey}, &op); err != nil {
		return err
	}
	resp, done, err := g.finishOp(ctx, c, op, fmt.Sprintf("Request issued for: [%s]", g.location))
	if err != nil {
		return err
	}
	if done {
		fmt.Fprintf(g.inv.stderr, "Updated skill encryption spec [%s].\n", g.location)
	}
	return emitFormattedTo(g.inv.stdout, resp, g.inv.flags.format)
}

// --- skills ---

// skillBody builds the Skill fields set by flags; it returns the body and
// the update-mask paths of the fields set (sorted, as gcloud-python's
// GetMaskString does, with scanningConfig.policy normalised to
// scanningConfig as SetUpdateMaskInUpdate does).
func (g *arGACmds) skillBody(cmd *cobra.Command, skillID string) (map[string]any, []string, error) {
	body := map[string]any{}
	var mask []string
	set := func(flag, field string, v any) {
		if cmd.Flags().Changed(flag) {
			body[field] = v
			mask = append(mask, field)
		}
	}
	set("display-name", "displayName", g.displayName)
	set("description", "description", g.description)
	if cmd.Flags().Changed("type") {
		v, err := arTypeChoice(g.skillType)
		if err != nil {
			return nil, nil, err
		}
		set("type", "type", v)
	}
	if cmd.Flags().Changed("target-state") {
		v, err := arTargetStateChoice(g.targetState)
		if err != nil {
			return nil, nil, err
		}
		set("target-state", "targetState", v)
	}
	if cmd.Flags().Changed("scanning-policy") {
		v, err := arScanningPolicyChoice(g.scanningPolicy)
		if err != nil {
			return nil, nil, err
		}
		body["scanningConfig"] = map[string]any{"policy": v}
		mask = append(mask, "scanningConfig")
	}
	if cmd.Flags().Changed("default-revision") {
		rev := g.defaultRevision
		if !strings.HasPrefix(rev, "projects/") {
			skill, err := g.skillName(skillID)
			if err != nil {
				return nil, nil, err
			}
			rev = skill + "/revisions/" + rev
		}
		set("default-revision", "defaultRevision", rev)
	}
	if cmd.Flags().Changed("publisher") {
		pub, err := g.child("publishers", g.publisher)
		if err != nil {
			return nil, nil, err
		}
		set("publisher", "publisher", pub)
	}
	initial := map[string]any{}
	if g.gcsSourceURI != "" {
		src := map[string]any{"uri": g.gcsSourceURI}
		if cmd.Flags().Changed("gcs-source-generation") {
			src["generation"] = fmt.Sprint(g.gcsSourceGeneration)
		}
		initial["gcsSource"] = src
	}
	if g.payload != "" {
		data, err := os.ReadFile(g.payload)
		if err != nil {
			return nil, nil, fmt.Errorf("reading --payload: %w", err)
		}
		initial["archiveUploadSource"] = map[string]any{"archiveContent": base64.StdEncoding.EncodeToString(data)}
	}
	if g.initialRevisionName != "" {
		initial["name"] = g.initialRevisionName
	}
	if len(initial) > 0 {
		body["initialRevision"] = initial
		if cmd.Flags().Changed("initial-revision-name") {
			mask = append(mask, "initialRevision.name")
		}
	}
	sort.Strings(mask)
	return body, mask, nil
}

func (g *arGACmds) runSkillsCreate(cmd *cobra.Command, args []string) error {
	if g.gcsSourceURI != "" && g.payload != "" {
		return fmt.Errorf("argument --gcs-source-uri: At most one of --gcs-source-uri | --payload can be specified.")
	}
	parent, err := g.parent()
	if err != nil {
		return err
	}
	skillID := path.Base(args[0])
	body, _, err := g.skillBody(cmd, args[0])
	if err != nil {
		return err
	}
	// SetDisplayNameAndDefaultsInCreate fallbacks.
	if _, ok := body["displayName"]; !ok || body["displayName"] == "" {
		body["displayName"] = skillID
	}
	if _, ok := body["type"]; !ok {
		body["type"] = "SIMPLE"
	}
	if _, ok := body["targetState"]; !ok {
		body["targetState"] = "TARGET_STATE_DRAFT"
	}
	q := url.Values{"skillId": {skillID}}
	if g.requestID != "" {
		q.Set("requestId", g.requestID)
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	var op map[string]any
	if err := c.do(ctx, http.MethodPost, "/"+parent+"/skills", q, body, &op); err != nil {
		return err
	}
	display := g.skillDisplayName(skillID)
	resp, done, err := g.finishOp(ctx, c, op, fmt.Sprintf("Create request issued for: [%s]", display))
	if err != nil {
		return err
	}
	if done {
		fmt.Fprintf(g.inv.stderr, "Created skill [%s].\n", display)
	}
	return emitFormattedTo(g.inv.stdout, resp, g.inv.flags.format)
}

func (g *arGACmds) runSkillsUpdate(cmd *cobra.Command, args []string) error {
	name, err := g.skillName(args[0])
	if err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	// read_modify_update: start from the current skill.
	var skill map[string]any
	if err := c.do(ctx, http.MethodGet, "/"+name, nil, nil, &skill); err != nil {
		return err
	}
	changes, mask, err := g.skillBody(cmd, args[0])
	if err != nil {
		return err
	}
	for k, v := range changes {
		skill[k] = v
	}
	if g.clearDefaultRevision {
		delete(skill, "defaultRevision")
		mask = append(mask, "defaultRevision")
	}
	if g.clearInitialRevision {
		delete(skill, "initialRevision")
		mask = append(mask, "initialRevision")
	}
	sort.Strings(mask)
	q := url.Values{"updateMask": {strings.Join(mask, ",")}}
	if g.requestID != "" {
		q.Set("requestId", g.requestID)
	}
	var op map[string]any
	if err := c.do(ctx, http.MethodPatch, "/"+name, q, skill, &op); err != nil {
		return err
	}
	id := path.Base(name)
	resp, done, err := g.finishOp(ctx, c, op, fmt.Sprintf("Request issued for: [%s]", id))
	if err != nil {
		return err
	}
	if done {
		fmt.Fprintf(g.inv.stderr, "Updated skill [%s].\n", id)
	}
	return emitFormattedTo(g.inv.stdout, resp, g.inv.flags.format)
}

func (g *arGACmds) deleteResource(cmd *cobra.Command, name, kind string) error {
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	var q url.Values
	if g.requestID != "" {
		q = url.Values{"requestId": {g.requestID}}
	}
	var op map[string]any
	if err := c.do(ctx, http.MethodDelete, "/"+name, q, nil, &op); err != nil {
		return err
	}
	id := path.Base(name)
	resp, done, err := g.finishOp(ctx, c, op, fmt.Sprintf("Delete request issued for: [%s]", id))
	if err != nil {
		return err
	}
	if !done {
		return emitFormattedTo(g.inv.stdout, resp, g.inv.flags.format)
	}
	fmt.Fprintf(g.inv.stderr, "Deleted %s [%s].\n", kind, id)
	return nil
}

func (g *arGACmds) runSkillsDelete(cmd *cobra.Command, args []string) error {
	name, err := g.skillName(args[0])
	if err != nil {
		return err
	}
	return g.deleteResource(cmd, name, "skill")
}

func (g *arGACmds) runSkillsDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.skillName(args[0])
	if err != nil {
		return err
	}
	return g.describe(cmd, name)
}

func (g *arGACmds) runSkillsList(cmd *cobra.Command, _ []string) error {
	return g.list(cmd, "skills", "skills", nil, g.parent)
}

func (g *arGACmds) runSkillsSearch(cmd *cobra.Command, _ []string) error {
	q := url.Values{}
	if g.query != "" {
		q.Set("searchString", g.query)
	}
	if g.searchType != "" {
		v, err := arSearchTypeChoice(g.searchType)
		if err != nil {
			return err
		}
		q.Set("searchType", v)
	}
	return g.list(cmd, "skills:search", "skills", q, g.parent)
}

// --- skills IAM ---

func (g *arGACmds) getPolicy(ctx context.Context, c *restClient, name string) (map[string]any, error) {
	var pol map[string]any
	q := url.Values{"options.requestedPolicyVersion": {"3"}}
	if err := c.do(ctx, http.MethodGet, "/"+name+":getIamPolicy", q, nil, &pol); err != nil {
		return nil, err
	}
	if pol == nil {
		pol = map[string]any{}
	}
	return pol, nil
}

func (g *arGACmds) setPolicy(ctx context.Context, c *restClient, name string, pol map[string]any, mask string) (map[string]any, error) {
	req := map[string]any{"policy": pol}
	if mask != "" {
		req["updateMask"] = mask
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodPost, "/"+name+":setIamPolicy", nil, req, &out); err != nil {
		return nil, err
	}
	fmt.Fprintf(g.inv.stderr, "Updated IAM policy for skill [%s].\n", path.Base(name))
	return out, nil
}

func (g *arGACmds) runSkillsGetIam(cmd *cobra.Command, args []string) error {
	name, err := g.skillName(args[0])
	if err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	pol, err := g.getPolicy(cmd.Context(), c, name)
	if err != nil {
		return err
	}
	return g.inv.emitWithPipeline(pol)
}

func (g *arGACmds) runSkillsSetIam(cmd *cobra.Command, args []string) error {
	name, err := g.skillName(args[0])
	if err != nil {
		return err
	}
	pol := map[string]any{}
	if err := loadYAMLOrJSONInto(args[1], &pol); err != nil {
		return err
	}
	keys := make([]string, 0, len(pol))
	for k := range pol {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	c, err := g.rest()
	if err != nil {
		return err
	}
	out, err := g.setPolicy(cmd.Context(), c, name, pol, strings.Join(keys, ","))
	if err != nil {
		return err
	}
	return emitFormattedTo(g.inv.stdout, out, g.inv.flags.format)
}

// iamCondition parses --condition (KEY=VALUE pairs of expression, title and
// description, or "None") or --condition-from-file. It returns nil for no
// condition and isNone for an explicit None.
func (g *arGACmds) iamCondition() (cond map[string]any, isNone bool, err error) {
	if g.conditionFile != "" {
		c := map[string]any{}
		if err := loadYAMLOrJSONInto(g.conditionFile, &c); err != nil {
			return nil, false, err
		}
		return c, false, nil
	}
	if g.condition == "" {
		return nil, false, nil
	}
	if strings.EqualFold(g.condition, "none") {
		return nil, true, nil
	}
	c := map[string]any{}
	for _, kv := range strings.Split(g.condition, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || (k != "expression" && k != "title" && k != "description") {
			return nil, false, fmt.Errorf("argument --condition: Bad syntax for dict arg: [%s]", kv)
		}
		c[k] = v
	}
	if c["expression"] == nil {
		return nil, false, fmt.Errorf("argument --condition: condition must include expression")
	}
	return c, false, nil
}

func arCondEqual(a, b any) bool {
	am, _ := a.(map[string]any)
	bm, _ := b.(map[string]any)
	if len(am) == 0 || len(bm) == 0 {
		return len(am) == 0 && len(bm) == 0
	}
	for _, k := range []string{"expression", "title", "description"} {
		if fmt.Sprint(am[k]) != fmt.Sprint(bm[k]) {
			return false
		}
	}
	return true
}

func arBindings(pol map[string]any) []map[string]any {
	var out []map[string]any
	if bs, ok := pol["bindings"].([]any); ok {
		for _, b := range bs {
			if m, ok := b.(map[string]any); ok {
				out = append(out, m)
			}
		}
	}
	return out
}

func arMembers(b map[string]any) []string {
	var out []string
	if ms, ok := b["members"].([]any); ok {
		for _, m := range ms {
			out = append(out, fmt.Sprint(m))
		}
	}
	return out
}

func toAnySlice[T any](v []T) []any {
	out := make([]any, len(v))
	for i, e := range v {
		out[i] = e
	}
	return out
}

// arAddBinding is iam_util.AddBindingToIamPolicyWithCondition: add member to
// the binding for role and condition, creating one if needed.
func arAddBinding(pol map[string]any, role, member string, cond map[string]any) {
	bindings := arBindings(pol)
	for _, b := range bindings {
		if b["role"] == role && arCondEqual(b["condition"], cond) {
			members := arMembers(b)
			for _, m := range members {
				if m == member {
					return
				}
			}
			b["members"] = toAnySlice(append(members, member))
			return
		}
	}
	nb := map[string]any{"role": role, "members": []any{member}}
	if cond != nil {
		nb["condition"] = cond
	}
	pol["bindings"] = append(toAnySlice(bindings), nb)
	if cond != nil {
		pol["version"] = 3
	}
}

// arRemoveBinding removes member from role's bindings matching cond (all
// conditions with all), or returns gcloud-python's error when none matched.
func arRemoveBinding(pol map[string]any, role, member string, cond map[string]any, all bool) error {
	var kept []any
	removed := false
	for _, b := range arBindings(pol) {
		if b["role"] != role || (!all && !arCondEqual(b["condition"], cond)) {
			kept = append(kept, b)
			continue
		}
		var members []string
		for _, m := range arMembers(b) {
			if m == member {
				removed = true
				continue
			}
			members = append(members, m)
		}
		if len(members) > 0 {
			b["members"] = toAnySlice(members)
			kept = append(kept, b)
		}
	}
	if !removed {
		return fmt.Errorf("Policy binding with the specified principal, role, and condition not found!")
	}
	pol["bindings"] = kept
	return nil
}

func (g *arGACmds) runSkillsAddIam(cmd *cobra.Command, args []string) error {
	return g.modifyIam(cmd, args[0], func(pol map[string]any, cond map[string]any) error {
		arAddBinding(pol, g.role, g.member, cond)
		return nil
	})
}

func (g *arGACmds) runSkillsRemoveIam(cmd *cobra.Command, args []string) error {
	return g.modifyIam(cmd, args[0], func(pol map[string]any, cond map[string]any) error {
		return arRemoveBinding(pol, g.role, g.member, cond, g.allConditions)
	})
}

func (g *arGACmds) modifyIam(cmd *cobra.Command, id string, change func(pol, cond map[string]any) error) error {
	name, err := g.skillName(id)
	if err != nil {
		return err
	}
	cond, _, err := g.iamCondition()
	if err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	pol, err := g.getPolicy(ctx, c, name)
	if err != nil {
		return err
	}
	if err := change(pol, cond); err != nil {
		return err
	}
	out, err := g.setPolicy(ctx, c, name, pol, "")
	if err != nil {
		return err
	}
	return emitFormattedTo(g.inv.stdout, out, g.inv.flags.format)
}

// --- skills revisions ---

func (g *arGACmds) runRevisionsCreate(cmd *cobra.Command, args []string) error {
	if g.gcsSourceURI != "" && g.payload != "" {
		return fmt.Errorf("argument --gcs-source-uri: At most one of --gcs-source-uri | --payload can be specified.")
	}
	name, err := g.revisionName(args[0])
	if err != nil {
		return err
	}
	skill, id := path.Dir(path.Dir(name)), path.Base(name)
	body := map[string]any{}
	if g.gcsSourceURI != "" {
		src := map[string]any{"uri": g.gcsSourceURI}
		if cmd.Flags().Changed("gcs-source-generation") {
			src["generation"] = fmt.Sprint(g.gcsSourceGeneration)
		}
		body["gcsSource"] = src
	}
	if g.payload != "" {
		data, err := os.ReadFile(g.payload)
		if err != nil {
			return fmt.Errorf("reading --payload: %w", err)
		}
		body["archiveUploadSource"] = map[string]any{"archiveContent": base64.StdEncoding.EncodeToString(data)}
	}
	q := url.Values{"skillRevisionId": {id}}
	if g.requestID != "" {
		q.Set("requestId", g.requestID)
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	var op map[string]any
	if err := c.do(ctx, http.MethodPost, "/"+skill+"/revisions", q, body, &op); err != nil {
		return err
	}
	resp, done, err := g.finishOp(ctx, c, op, fmt.Sprintf("Create request issued for: [%s]", id))
	if err != nil {
		return err
	}
	if done {
		fmt.Fprintf(g.inv.stderr, "Created revision [%s].\n", id)
	}
	return emitFormattedTo(g.inv.stdout, resp, g.inv.flags.format)
}

func (g *arGACmds) runRevisionsDelete(cmd *cobra.Command, args []string) error {
	name, err := g.revisionName(args[0])
	if err != nil {
		return err
	}
	return g.deleteResource(cmd, name, "revision")
}

func (g *arGACmds) runRevisionsDescribe(cmd *cobra.Command, args []string) error {
	name, err := g.revisionName(args[0])
	if err != nil {
		return err
	}
	return g.describe(cmd, name)
}

func (g *arGACmds) runRevisionsList(cmd *cobra.Command, _ []string) error {
	return g.list(cmd, "revisions", "skillRevisions", nil, func() (string, error) {
		if g.skill == "" {
			return "", fmt.Errorf("--skill is required")
		}
		return g.skillName(g.skill)
	})
}

// runRevisionsDownload is gcloud-python's `skills revisions download`: the
// revision's ZIP payload via the media download endpoint, saved to
// --destination (a file, or <revision>.zip in a directory).
func (g *arGACmds) runRevisionsDownload(cmd *cobra.Command, args []string) error {
	name, err := g.revisionName(args[0])
	if err != nil {
		return err
	}
	dest := g.destination
	if strings.HasPrefix(dest, "~/") {
		if home, err := g.inv.env.HomeDir(); err == nil {
			dest = filepath.Join(home, dest[2:])
		}
	}
	if bwd := g.inv.env.Getenv("BUILD_WORKING_DIRECTORY"); bwd != "" && !filepath.IsAbs(dest) {
		dest = filepath.Join(bwd, dest)
	}
	final := dest
	if fi, err := os.Stat(dest); err == nil && fi.IsDir() {
		final = filepath.Join(dest, path.Base(name)+".zip")
	}
	if dir := filepath.Dir(final); dir != "" {
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("Destination directory does not exist: %s", dir)
		}
	}
	if _, err := os.Stat(final); err == nil && !g.allowOverwrite {
		return fmt.Errorf("File already exists: %s. Use --allow-overwrite to replace it.", final)
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	download := g.inv.restClient(strings.Replace(c.endpoint, "/v1", "/download/v1", 1))
	data, err := download.getRaw(cmd.Context(), "/"+name, url.Values{"alt": {"media"}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(final, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", final, err)
	}
	// Like gcloud-python, extract a ZIP payload next to it and remove the
	// archive.
	zr, err := zip.OpenReader(final)
	if err != nil {
		fmt.Fprintf(g.inv.stderr, "Successfully downloaded revision payload to %s\n", final)
		return nil
	}
	extractDir := final + "_extracted"
	if strings.HasSuffix(strings.ToLower(final), ".zip") {
		extractDir = final[:len(final)-4]
	}
	err = arExtractZip(&zr.Reader, extractDir)
	zr.Close()
	if err != nil {
		return err
	}
	if err := os.Remove(final); err != nil {
		return err
	}
	fmt.Fprintf(g.inv.stderr, "Successfully downloaded and extracted revision payload to %s\n", extractDir)
	return nil
}

// arExtractZip extracts zr into dir. Like Python's ZipFile.extractall, it
// drops absolute-path and ".." components so no entry lands outside dir.
func arExtractZip(zr *zip.Reader, dir string) error {
	for _, f := range zr.File {
		var parts []string
		for _, p := range strings.Split(strings.ReplaceAll(f.Name, "\\", "/"), "/") {
			if p != "" && p != "." && p != ".." {
				parts = append(parts, p)
			}
		}
		if len(parts) == 0 {
			continue
		}
		target := filepath.Join(append([]string{dir}, parts...)...)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := arExtractFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func arExtractFile(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// --- command wiring ---

// initAgentRegistryGA adds the GA skills, publishers, findings and
// skill-encryption-spec groups to the agent-registry group.
func (g *agentRegistryCmds) initAgentRegistryGA() {
	ga := &arGACmds{inv: g.inv}
	g.arGA = ga
	cmd := func(use, short string, args cobra.PositionalArgs, run func(*cobra.Command, []string) error) *cobra.Command {
		return &cobra.Command{Use: use, Short: short, Args: args, RunE: run}
	}
	location := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().StringVar(&ga.location, "location", "", "The location id (required)")
		}
	}
	endpoint := func(cs ...*cobra.Command) {
		for _, c := range cs {
			addEndpointModeFlag(c, &ga.endpointMode)
		}
	}
	listFlags := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().IntVar(&ga.limit, "limit", 0, "Maximum number of resources to list")
			c.Flags().Int64Var(&ga.pageSize, "page-size", 0, "Number of resources per page")
			c.Flags().StringSliceVar(&ga.sortBy, "sort-by", nil, "Comma-separated list of resource field keys to sort by")
			c.Flags().BoolVar(&ga.uri, "uri", false, "Print a list of resource URIs instead of the default output")
		}
	}
	lro := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().BoolVar(&ga.async, "async", false, "Return immediately, without waiting for the operation in progress to complete")
		}
	}
	requestID := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().StringVar(&ga.requestID, "request-id", "", "Signed UUID request idempotency token")
		}
	}
	skillFlag := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().StringVar(&ga.skill, "skill", "", "The skill id (required unless the positional is a full resource name)")
		}
	}
	source := func(cs ...*cobra.Command) {
		for _, c := range cs {
			c.Flags().StringVar(&ga.gcsSourceURI, "gcs-source-uri", "", "Cloud Storage object URI (gs://BUCKET/OBJECT)")
			c.Flags().Int64Var(&ga.gcsSourceGeneration, "gcs-source-generation", 0, "Cloud Storage object generation ID")
			c.Flags().StringVar(&ga.payload, "payload", "", "Local path to the ZIP archive payload containing the skill")
		}
	}

	// publishers
	pubDescribe := cmd("describe PUBLISHER", "Describe a publisher", cobra.ExactArgs(1), ga.runPublishersDescribe)
	pubList := cmd("list", "List publishers", cobra.NoArgs, ga.runPublishersList)
	location(pubDescribe, pubList)
	endpoint(pubDescribe, pubList)
	listFlags(pubList)
	publishers := &cobra.Command{Use: "publishers", Short: "Manage Agent Registry publishers"}
	publishers.AddCommand(pubDescribe, pubList)

	// findings
	findDescribe := cmd("describe FINDING", "Describe a finding", cobra.ExactArgs(1), ga.runFindingsDescribe)
	findList := cmd("list", "List findings", cobra.NoArgs, ga.runFindingsList)
	location(findDescribe, findList)
	endpoint(findDescribe, findList)
	listFlags(findList)
	findings := &cobra.Command{Use: "findings", Short: "Manage Agent Registry findings"}
	findings.AddCommand(findDescribe, findList)

	// skill-encryption-spec
	specDescribe := cmd("describe", "Describe the Skill encryption spec of a location", cobra.NoArgs, ga.runSpecDescribe)
	specUpdate := cmd("update", "Update the Skill encryption spec of a location", cobra.NoArgs, ga.runSpecUpdate)
	location(specDescribe, specUpdate)
	endpoint(specDescribe, specUpdate)
	lro(specUpdate)
	specUpdate.Flags().StringVar(&ga.kmsKey, "kms-key", "", "The Cloud KMS key used to encrypt Skills in the location (required)")
	_ = specUpdate.MarkFlagRequired("kms-key")
	spec := &cobra.Command{Use: "skill-encryption-spec", Short: "Manage the Skill encryption spec of a location"}
	spec.AddCommand(specDescribe, specUpdate)

	// skills
	skCreate := cmd("create SKILL", "Create a skill", cobra.ExactArgs(1), ga.runSkillsCreate)
	skDelete := cmd("delete SKILL", "Delete a skill", cobra.ExactArgs(1), ga.runSkillsDelete)
	skDescribe := cmd("describe SKILL", "Describe a skill", cobra.ExactArgs(1), ga.runSkillsDescribe)
	skList := cmd("list", "List skills", cobra.NoArgs, ga.runSkillsList)
	skSearch := cmd("search", "Search skills", cobra.NoArgs, ga.runSkillsSearch)
	skUpdate := cmd("update SKILL", "Update a skill", cobra.ExactArgs(1), ga.runSkillsUpdate)
	skGetIam := cmd("get-iam-policy SKILL", "Get the IAM policy for a skill", cobra.ExactArgs(1), ga.runSkillsGetIam)
	skSetIam := cmd("set-iam-policy SKILL POLICY_FILE", "Set the IAM policy for a skill", cobra.ExactArgs(2), ga.runSkillsSetIam)
	skAddIam := cmd("add-iam-policy-binding SKILL", "Add IAM policy binding for a skill", cobra.ExactArgs(1), ga.runSkillsAddIam)
	skRemoveIam := cmd("remove-iam-policy-binding SKILL", "Remove IAM policy binding from a skill", cobra.ExactArgs(1), ga.runSkillsRemoveIam)
	location(skCreate, skDelete, skDescribe, skList, skSearch, skUpdate, skGetIam, skSetIam, skAddIam, skRemoveIam)
	endpoint(skCreate, skDelete, skDescribe, skList, skSearch, skUpdate)
	listFlags(skList, skSearch, skGetIam)
	lro(skCreate, skDelete, skUpdate)
	requestID(skCreate, skDelete, skUpdate)
	for _, c := range []*cobra.Command{skCreate, skUpdate} {
		c.Flags().StringVar(&ga.displayName, "display-name", "", "Human-readable display name of the skill")
		c.Flags().StringVar(&ga.description, "description", "", "Brief summary describing the capabilities of the skill")
		c.Flags().StringVar(&ga.skillType, "type", "", "Structural deployment type: simple")
		c.Flags().StringVar(&ga.targetState, "target-state", "", "User-managed target state of the skill")
		c.Flags().StringVar(&ga.scanningPolicy, "scanning-policy", "", "Scanning policy: enabled-blocking, enabled-nonblocking or disabled")
		c.Flags().StringVar(&ga.defaultRevision, "default-revision", "", "The revision served by default")
		c.Flags().StringVar(&ga.publisher, "publisher", "", "The publisher associated with this skill")
		c.Flags().StringVar(&ga.initialRevisionName, "initial-revision-name", "", "Resource name of the initial SkillRevision")
	}
	source(skCreate)
	skUpdate.Flags().BoolVar(&ga.clearDefaultRevision, "clear-default-revision", false, "Clear the default revision")
	skUpdate.Flags().BoolVar(&ga.clearInitialRevision, "clear-initial-revision", false, "Clear the initial revision")
	skSearch.Flags().StringVar(&ga.searchType, "search-type", "", "Search type: keyword or semantic")
	skSearch.Flags().StringVar(&ga.query, "query", "", "The search query")
	for _, c := range []*cobra.Command{skAddIam, skRemoveIam} {
		c.Flags().StringVar(&ga.member, "member", "", "The principal to add/remove the binding for (required)")
		c.Flags().StringVar(&ga.role, "role", "", "The role to add/remove the principal from (required)")
		_ = c.MarkFlagRequired("member")
		_ = c.MarkFlagRequired("role")
		c.Flags().StringVar(&ga.condition, "condition", "", "Condition of the binding: expression=EXPR,title=TITLE[,description=DESC] or None")
		c.Flags().StringVar(&ga.conditionFile, "condition-from-file", "", "Path to a JSON or YAML file containing the condition")
		c.MarkFlagsMutuallyExclusive("condition", "condition-from-file")
	}
	skRemoveIam.Flags().BoolVar(&ga.allConditions, "all", false, "Remove all bindings with this role and principal, irrespective of any conditions")
	skRemoveIam.MarkFlagsMutuallyExclusive("condition", "all")
	skRemoveIam.MarkFlagsMutuallyExclusive("condition-from-file", "all")

	// skills revisions
	revCreate := cmd("create REVISION", "Create a skill revision", cobra.ExactArgs(1), ga.runRevisionsCreate)
	revDelete := cmd("delete REVISION", "Delete a skill revision", cobra.ExactArgs(1), ga.runRevisionsDelete)
	revDescribe := cmd("describe REVISION", "Describe a skill revision", cobra.ExactArgs(1), ga.runRevisionsDescribe)
	revList := cmd("list", "List skill revisions", cobra.NoArgs, ga.runRevisionsList)
	revDownload := cmd("download REVISION", "Download the payload of a skill revision", cobra.ExactArgs(1), ga.runRevisionsDownload)
	location(revCreate, revDelete, revDescribe, revList, revDownload)
	skillFlag(revCreate, revDelete, revDescribe, revList, revDownload)
	endpoint(revCreate, revDelete, revDescribe, revList)
	listFlags(revList)
	lro(revCreate, revDelete)
	requestID(revCreate, revDelete)
	source(revCreate)
	revDownload.Flags().StringVar(&ga.destination, "destination", "", "The path (directory or file) where you want to download the payload (required)")
	_ = revDownload.MarkFlagRequired("destination")
	revDownload.Flags().BoolVar(&ga.allowOverwrite, "allow-overwrite", false, "Overwrite the local file if it already exists")
	revisions := &cobra.Command{Use: "revisions", Short: "Manage Agent Registry skill revisions"}
	revisions.AddCommand(revCreate, revDelete, revDescribe, revList, revDownload)

	skills := &cobra.Command{Use: "skills", Short: "Manage Agent Registry skills"}
	skills.AddCommand(skCreate, skDelete, skDescribe, skList, skSearch, skUpdate,
		skGetIam, skSetIam, skAddIam, skRemoveIam, revisions)

	g.agentRegistryCmd.AddCommand(findings, publishers, spec, skills)
}
