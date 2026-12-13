package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"
)

// --- gcloud app-lifecycle-manager (#2218, GA in gcloud-python 593.0.0) ---
//
// gcloud-python's app-lifecycle-manager group is declarative YAML over the
// saasservicemgmt v1 API (lib/surface/app_lifecycle_manager,
// command_lib/saas_runtime). Each GA subgroup is the same five commands
// (create, delete, describe, list, update) over one collection, so gcloud-go
// describes each subgroup with an almResource table and builds the commands
// from it, calling the v1 REST API through the shared restClient. The API's
// methods are synchronous: no long-running operations.
//
// The `flags` subgroup is ALPHA/BETA only and the deprecated `saas-runtime`
// alias is not ported.

const almV1GlobalEndpoint = "https://saasservicemgmt.googleapis.com/"

// almKind is the type of a declarative argument.
type almKind int

const (
	almString    almKind = iota // a string field
	almInt                      // an integer field
	almEnum                     // a choice mapped to an enum value
	almObjects                  // a repeated message field set with ArgObject syntax
	almLabels                   // a map field of labels
	almRef                      // a resource reference stored as a relative name
	almBool                     // an ArgObject boolean key
	almMessage                  // an ArgObject nested message key
	almStrings                  // a repeated string field (comma-separated values)
	almFlagBool                 // a boolean field set with --FLAG or --no-FLAG
	almTime                     // a timestamp parsed as gcloud's times.ParseDateTime
	almPresence                 // a flag that only selects an operation type (no field)
	almStoreTrue                // a boolean field set to true with --FLAG (false on create without it)
)

// almChoice maps a choice flag value to its enum value.
type almChoice struct{ arg, enum string }

// almSpecField is one key of an ArgObject message.
type almSpecField struct {
	key      string // the key on the command line and in the JSON body
	kind     almKind
	required bool
	enums    []string       // almEnum: the enum's values, when gcloud-python validates them
	sub      []almSpecField // almMessage: the nested message keys
}

// almArg is one declarative argument of a create or update command.
type almArg struct {
	flag  string // flag name, without "--"
	field string // dotted API field path within the resource
	kind  almKind
	help  string

	required   bool
	exactlyOne bool   // required as the only GA member of a mutually exclusive group
	requires   string // a flag that must be set when this one is (a required group member)
	clearable  bool   // update: add the --clear-/--add-/--remove- variants

	collection string // almRef: the referenced collection, e.g. "saas"
	refNoun    string // almRef: the resource name in parse errors, e.g. "saas"
	choices    []almChoice
	spec       []almSpecField // almObjects: the message keys
}

// almGroupClear is an update command's --clear-FLAG for a clearable argument
// group: gcloud-python drops the group's field from the read-modify-update
// body without adding it to the update mask.
type almGroupClear struct {
	flag, field, help string
}

// almResource describes one app-lifecycle-manager subgroup.
type almResource struct {
	use        string // subgroup name, e.g. "rollout-kinds"
	short      string
	collection string // REST collection, e.g. "rolloutKinds"
	idParam    string // create's ID query parameter, e.g. "rolloutKindId"
	noun       string // the resource in messages, e.g. "saas"
	positional string // the positional metavar, e.g. "SAAS"
	argName    string // the positional in parse errors, e.g. "saas"
	plural     string // used in brief help, e.g. "SaaS offerings"

	create       []almArg
	update       []almArg
	updateClears []almGroupClear

	// hook, when set, is gcloud-python's modify_request_hooks: it adjusts the
	// create or update body; parent is projects/P/locations/L of the resource.
	hook func(cmd *cobra.Command, parent string, body map[string]any, update bool)

	// createMutex and updateMutex are mutually exclusive argument groups.
	createMutex, updateMutex []almMutexGroup
}

// almMutexGroup is one member of a mutually exclusive argument group:
// label is how gcloud-python names it in errors.
type almMutexGroup struct {
	label string
	flags []string
}

// almCheckMutex returns gcloud-python's error when flags of more than one
// of groups are set, naming the first.
func almCheckMutex(cmd *cobra.Command, groups []almMutexGroup) error {
	var set []string
	var labels []string
	for _, g := range groups {
		labels = append(labels, g.label)
		if slices.ContainsFunc(g.flags, cmd.Flags().Changed) {
			set = append(set, g.label)
		}
	}
	if len(set) > 1 {
		return fmt.Errorf("argument %s: At most one of %s can be specified.", set[0], strings.Join(labels, " | "))
	}
	return nil
}

// almCmds holds the app-lifecycle-manager group of one invocation.
type almCmds struct {
	inv    *invocation
	almCmd *cobra.Command
}

// newAppLifecycleManagerCmd returns the "app-lifecycle-manager" command group
// for inv.
func newAppLifecycleManagerCmd(inv *invocation) *cobra.Command {
	return newAppLifecycleManagerCmds(inv).almCmd
}

// newAppLifecycleManagerCmds builds the "app-lifecycle-manager" command group
// for inv and returns its state.
func newAppLifecycleManagerCmds(inv *invocation) *almCmds {
	g := &almCmds{inv: inv}
	g.almCmd = &cobra.Command{Use: "app-lifecycle-manager", Short: "Commands for App Lifecycle Manager"}
	for _, r := range almResources() {
		g.almCmd.AddCommand(g.newResourceCmd(r))
	}
	return g
}

// almResources returns the ported subgroups.
func almResources() []almResource {
	return []almResource{almSaasResource(), almTenantsResource(), almUnitKindsResource(), almReleasesResource(),
		almRolloutKindsResource(), almRolloutsResource(), almUnitsResource(),
		almUnitOperationsResource()}
}

// rest returns the v1 REST client for the api_endpoint_overrides/
// saasservicemgmt property, else the global endpoint.
func (g *almCmds) rest() (*restClient, error) {
	override, err := g.inv.env.Property("api_endpoint_overrides", "saasservicemgmt")
	if err != nil {
		return nil, err
	}
	ep := almV1GlobalEndpoint
	if override != "" {
		ep = override
	}
	return g.inv.restClient(strings.TrimRight(ep, "/") + "/v1"), nil
}

var almLocationRE = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+$`)

// errALMUnresolved is resourceName's error for an optional resource
// reference whose location cannot be resolved: gcloud-python leaves such an
// argument unset.
var errALMUnresolved = errors.New("resource reference not resolved")

// almNotSpecified is gcloud-python's error for a resource argument whose
// location cannot be resolved: parse is the argument's name ("unit_kind"),
// noun the resource's ("unitKind") and arg how it is given ("--unit-kind").
func almNotSpecified(parse, noun, arg string) error {
	return fmt.Errorf("Error parsing [%s].\nThe [%s] resource is not properly specified.\n"+
		"Failed to find attribute [location]. The attribute can be set in the following ways:\n"+
		"- provide the argument `%s` on the command line with a fully specified name\n"+
		"- provide the argument `--location` on the command line", parse, noun, arg)
}

// primaryName resolves the positional resource of a command of r.
func (g *almCmds) primaryName(cmd *cobra.Command, r almResource, id string) (string, error) {
	name, err := g.resourceName(cmd, r.collection, id)
	if errors.Is(err, errALMUnresolved) {
		return "", almNotSpecified(r.argName, r.noun, r.argName)
	}
	return name, err
}

// resourceName resolves a resource ID (or full resource name) in collection,
// with the project from --project/core/project and the location from
// --location; it returns errALMUnresolved without a location.
func (g *almCmds) resourceName(cmd *cobra.Command, collection, id string) (string, error) {
	full := regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/` + regexp.QuoteMeta(collection) + `/[^/]+$`)
	if full.MatchString(id) {
		return id, nil
	}
	location, _ := cmd.Flags().GetString("location")
	if location == "" {
		return "", errALMUnresolved
	}
	project, err := g.inv.project()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("projects/%s/locations/%s/%s/%s", project, location, collection, id), nil
}

// --- command construction ---

func (g *almCmds) newResourceCmd(r almResource) *cobra.Command {
	group := &cobra.Command{Use: r.use, Short: r.short}
	create := &cobra.Command{
		Use: "create " + r.positional, Short: "Create " + r.article() + ".", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return g.runCreate(cmd, r, args[0]) },
	}
	del := &cobra.Command{
		Use: "delete " + r.positional, Short: "Delete " + r.article() + ".", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return g.runDelete(cmd, r, args[0]) },
	}
	describe := &cobra.Command{
		Use: "describe " + r.positional, Short: "Describe " + r.article() + ".", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return g.runDescribe(cmd, r, args[0]) },
	}
	list := &cobra.Command{
		Use: "list", Short: "List " + r.plural + ".", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return g.runList(cmd, r) },
	}
	update := &cobra.Command{
		Use: "update " + r.positional, Short: "Update " + r.article() + ".", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return g.runUpdate(cmd, r, args[0]) },
	}
	for _, c := range []*cobra.Command{create, del, describe, update} {
		c.Flags().String("location", "", "Location of the "+r.label()+" (unless "+r.positional+" is a full resource name)")
	}
	list.Flags().String("location", "", `Location of the `+r.plural+` to list; "-" (the default) lists all locations`)
	list.Flags().Int("limit", 0, "Maximum number of resources to list")
	list.Flags().Int64("page-size", 0, "Number of resources to fetch per page")
	list.Flags().StringSlice("sort-by", nil, "Comma-separated list of resource field keys to sort by (prefix with ~ to reverse)")
	list.Flags().Bool("uri", false, "Print a list of resource URIs instead of the default output")
	for _, a := range r.create {
		addALMArgFlags(create, a, false)
	}
	for _, a := range r.update {
		addALMArgFlags(update, a, true)
	}
	for _, c := range r.updateClears {
		update.Flags().Bool("clear-"+c.flag, false, c.help)
	}
	group.AddCommand(create, del, describe, list, update)
	return group
}

// article is the resource in brief help with its indefinite article, e.g.
// "a unit kind".
func (r almResource) article() string {
	switch r.label()[0] {
	case 'a', 'e', 'i', 'o':
		return "an " + r.label()
	}
	return "a " + r.label()
}

// label is the resource in brief help, e.g. "SaaS offering".
func (r almResource) label() string {
	return strings.TrimSuffix(r.plural, "s")
}

func addALMArgFlags(c *cobra.Command, a almArg, update bool) {
	f := c.Flags()
	switch a.kind {
	case almObjects, almStrings:
		f.StringArray(a.flag, nil, a.help)
		if update && a.clearable {
			f.StringArray("add-"+a.flag, nil, "Add items to --"+a.flag)
			f.StringArray("remove-"+a.flag, nil, "Remove items from --"+a.flag)
			f.Bool("clear-"+a.flag, false, "Clear --"+a.flag)
		}
	case almLabels:
		f.StringArray(a.flag, nil, a.help)
		if update && a.clearable {
			f.StringArray("update-"+a.flag, nil, "List of label KEY=VALUE pairs to update; labels not listed are kept")
			f.StringSlice("remove-"+a.flag, nil, "List of label keys to remove")
			f.Bool("clear-"+a.flag, false, "Remove all labels")
		}
	case almPresence, almStoreTrue:
		f.Bool(a.flag, false, a.help)
	case almFlagBool:
		f.Bool(a.flag, false, a.help)
		f.Bool("no-"+a.flag, false, "Negate --"+a.flag)
		c.MarkFlagsMutuallyExclusive(a.flag, "no-"+a.flag)
	default:
		f.String(a.flag, "", a.help)
		if update && a.clearable {
			f.Bool("clear-"+a.flag, false, "Clear --"+a.flag)
		}
	}
}

// --- argument parsing ---

// almArgValue converts the value of a scalar argument. With dry set it only
// validates it: resource references are not resolved.
func (g *almCmds) almArgValue(cmd *cobra.Command, a almArg, dry bool) (any, error) {
	switch a.kind {
	case almFlagBool:
		no, _ := cmd.Flags().GetBool("no-" + a.flag)
		return !no, nil
	case almStoreTrue:
		on, _ := cmd.Flags().GetBool(a.flag)
		return on, nil
	}
	v, _ := cmd.Flags().GetString(a.flag)
	switch a.kind {
	case almInt:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("argument --%s: invalid int value: '%s'", a.flag, v)
		}
		return n, nil
	case almEnum:
		var order []string
		for _, c := range a.choices {
			if c.arg == v {
				return c.enum, nil
			}
			order = append(order, c.arg)
		}
		sort.Strings(order)
		return nil, fmt.Errorf("argument --%s: Invalid choice: '%s'.\n\nValid choices are [%s].", a.flag, v, strings.Join(order, ", "))
	case almTime:
		return almParseDateTime(v, time.Now(), time.Local)
	case almRef:
		if dry {
			return v, nil
		}
		name, err := g.resourceName(cmd, a.collection, v)
		if errors.Is(err, errALMUnresolved) && a.required {
			return nil, almNotSpecified(strings.ReplaceAll(a.flag, "-", "_"), a.refNoun, "--"+a.flag)
		}
		return name, err
	}
	return v, nil
}

// almDateTimeLayouts are the date/time forms almParseDateTime accepts,
// without and with a zone.
func almDateTimeLayouts() []string {
	return []string{
		"2006-01-02T15:04:05.999999999Z07:00", "2006-01-02T15:04:05.999999999Z0700",
		"2006-01-02 15:04:05.999999999Z07:00", "2006-01-02T15:04Z07:00",
		"2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999",
		"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02", "20060102",
	}
}

// almParseDateTime parses a timestamp as gcloud-python's
// times.ParseDateTime does (an RFC 3339 / ISO 8601 date and time, a time
// without a zone being in loc, or an ISO 8601 duration after now, before now
// with a leading "-") and formats it as times.FormatDateTime does:
// millisecond precision and a "Z" or ±HH:MM offset.
func almParseDateTime(s string, now time.Time, loc *time.Location) (string, error) {
	var t time.Time
	parsed := false
	if d, neg := strings.CutPrefix(s, "-"); strings.HasPrefix(strings.ToUpper(d), "P") {
		dur, err := parseGcloudDuration(d)
		if err != nil {
			return "", fmt.Errorf("Unknown string format: %s", s)
		}
		if neg {
			dur = -dur
		}
		t, parsed = now.In(loc).Add(dur), true
	}
	for _, layout := range almDateTimeLayouts() {
		if parsed {
			break
		}
		if v, err := time.ParseInLocation(layout, s, loc); err == nil {
			t, parsed = v, true
		}
	}
	if !parsed {
		return "", fmt.Errorf("Unknown string format: %s", s)
	}
	out := t.Format("2006-01-02T15:04:05.000")
	if _, off := t.Zone(); off == 0 {
		return out + "Z", nil
	}
	return out + t.Format("-07:00"), nil
}

// almLoadStructured parses a JSON value, or a .json/.yaml file, as gcloud's
// ArgObject/ArgDict do. It returns ok=false for shorthand syntax.
func almLoadStructured(v string) (any, bool, error) {
	t := strings.TrimSpace(v)
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		var out any
		if err := json.Unmarshal([]byte(t), &out); err != nil {
			return nil, false, err
		}
		return out, true, nil
	}
	lower := strings.ToLower(t)
	if strings.HasSuffix(lower, ".json") || strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		if _, err := os.Stat(t); err == nil {
			var out any
			if err := loadYAMLOrJSONInto(t, &out); err != nil {
				return nil, false, err
			}
			return out, true, nil
		}
	}
	return nil, false, nil
}

// almParseShorthand parses ArgObject shorthand KEY=VALUE[,KEY=VALUE...],
// where a VALUE may be a nested {KEY=VALUE,...} message or a [A,B] list.
// A repeated KEY keeps its last value.
func almParseShorthand(s string) (map[string]any, error) {
	p := &almShorthand{s: s}
	m, err := p.dict('\x00')
	if err != nil {
		return nil, err
	}
	if p.i < len(p.s) {
		return nil, fmt.Errorf("unexpected %q", p.s[p.i:])
	}
	return m, nil
}

type almShorthand struct {
	s string
	i int
}

func (p *almShorthand) dict(end byte) (map[string]any, error) {
	m := map[string]any{}
	for p.i < len(p.s) && p.s[p.i] != end {
		start := p.i
		for p.i < len(p.s) && p.s[p.i] != '=' && p.s[p.i] != ',' && p.s[p.i] != end {
			p.i++
		}
		key := p.s[start:p.i]
		if p.i >= len(p.s) || p.s[p.i] != '=' {
			return nil, fmt.Errorf("expected KEY=VALUE, received: %s", key)
		}
		p.i++
		v, err := p.value(end)
		if err != nil {
			return nil, err
		}
		m[key] = v
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
		}
	}
	return m, nil
}

func (p *almShorthand) value(end byte) (any, error) {
	if p.i < len(p.s) && p.s[p.i] == '{' {
		p.i++
		m, err := p.dict('}')
		if err != nil {
			return nil, err
		}
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("missing closing }")
		}
		p.i++
		return m, nil
	}
	if p.i < len(p.s) && p.s[p.i] == '[' {
		p.i++
		var list []any
		for p.i < len(p.s) && p.s[p.i] != ']' {
			v, err := p.value(']')
			if err != nil {
				return nil, err
			}
			list = append(list, v)
			if p.i < len(p.s) && p.s[p.i] == ',' {
				p.i++
			}
		}
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("missing closing ]")
		}
		p.i++
		return list, nil
	}
	start := p.i
	for p.i < len(p.s) && p.s[p.i] != ',' && p.s[p.i] != end {
		p.i++
	}
	return p.s[start:p.i], nil
}

// almObjectsValue parses every occurrence of an ArgObject flag into the
// messages it lists.
func almObjectsValue(flag string, values []string, spec []almSpecField) ([]any, error) {
	var out []any
	for _, v := range values {
		parsed, ok, err := almLoadStructured(v)
		if err != nil {
			return nil, fmt.Errorf("argument --%s: %v", flag, err)
		}
		var items []any
		switch {
		case !ok:
			m, err := almParseShorthand(v)
			if err != nil {
				return nil, fmt.Errorf("argument --%s: %v", flag, err)
			}
			items = []any{m}
		case reflect.TypeOf(parsed) == reflect.TypeOf([]any{}):
			items = parsed.([]any)
		default:
			items = []any{parsed}
		}
		for _, it := range items {
			m, ok := it.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("argument --%s: expected a message, received: %v", flag, it)
			}
			conv, err := almConvertMessage(flag, m, spec)
			if err != nil {
				return nil, err
			}
			out = append(out, conv)
		}
	}
	return out, nil
}

// almListValue parses the repeated values of flag (a.flag or one of its
// --add-/--remove- variants): ArgObject messages, or for almStrings the
// comma-separated values of the flag's last occurrence.
func almListValue(cmd *cobra.Command, a almArg, flag string) ([]any, error) {
	vals, _ := cmd.Flags().GetStringArray(flag)
	if a.kind == almObjects {
		return almObjectsValue(flag, vals, a.spec)
	}
	var out []any
	if len(vals) > 0 && vals[len(vals)-1] != "" {
		for _, v := range strings.Split(vals[len(vals)-1], ",") {
			out = append(out, v)
		}
	}
	return out, nil
}

// almConvertMessage validates the keys of an ArgObject message and converts
// its values to their field types. Like gcloud-python, it reports errors in
// nested messages before missing required keys.
func almConvertMessage(flag string, m map[string]any, spec []almSpecField) (map[string]any, error) {
	out := map[string]any{}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		i := slices.IndexFunc(spec, func(f almSpecField) bool { return f.key == k })
		if i < 0 {
			var valid []string
			for _, f := range spec {
				valid = append(valid, f.key)
			}
			sort.Strings(valid)
			return nil, fmt.Errorf("argument --%s: valid keys are [%s]; received: %s", flag, strings.Join(valid, ", "), k)
		}
		v, err := almConvertValue(flag, m[k], spec[i])
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	for _, f := range spec {
		if _, ok := out[f.key]; f.required && !ok {
			return nil, fmt.Errorf("argument --%s: Key [%s] required in dict arg but not provided", flag, f.key)
		}
	}
	return out, nil
}

// almConvertValue converts one ArgObject value to the type of its key.
func almConvertValue(flag string, v any, f almSpecField) (any, error) {
	s, isString := v.(string)
	switch f.kind {
	case almEnum:
		if !isString {
			break
		}
		enum := strings.ToUpper(strings.ReplaceAll(s, "-", "_"))
		if f.enums != nil && !slices.Contains(f.enums, enum) {
			var choices []string
			for _, e := range f.enums {
				choices = append(choices, strings.ToLower(strings.ReplaceAll(e, "_", "-")))
			}
			sort.Strings(choices)
			return nil, fmt.Errorf("argument --%s: Invalid choice: %s. Valid choices are: [%s].", flag, s, strings.Join(choices, ", "))
		}
		return enum, nil
	case almInt:
		if isString {
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("argument --%s: invalid int value: '%s'", flag, s)
			}
			return n, nil
		}
	case almBool:
		if isString {
			switch strings.ToLower(s) {
			case "true", "yes":
				return true, nil
			case "false", "no":
				return false, nil
			}
			return nil, fmt.Errorf("argument --%s: Invalid flag value [%s], expected one of [true, yes, false, no]", flag, s)
		}
	case almMessage:
		sub, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("argument --%s: expected a message for [%s], received: %v", flag, f.key, v)
		}
		return almConvertMessage(flag, sub, f.sub)
	}
	return v, nil
}

// almIsValidLabelValue is gcloud-python's labels_util.IsValidLabelValue.
func almIsValidLabelValue(v string) bool {
	if len([]rune(v)) > 63 {
		return false
	}
	for _, c := range v {
		if c != '_' && c != '-' && !unicode.IsDigit(c) && !almIsLower(c) {
			return false
		}
	}
	return true
}

// almIsLower is gcloud-python's labels_util._IsLower: a lowercase letter, or
// a letter with no case.
func almIsLower(c rune) bool {
	return unicode.IsLower(c) || (unicode.IsLetter(c) && !unicode.IsUpper(c) && !unicode.IsTitle(c))
}

// almIsValidLabelKey is gcloud-python's labels_util.IsValidLabelKey.
func almIsValidLabelKey(k string) bool {
	r := []rune(k)
	return len(r) > 0 && almIsLower(r[0]) && almIsValidLabelValue(k)
}

const (
	almLabelKeyError = "Only hyphens (-), underscores (_), lowercase characters, and numbers are allowed. " +
		"Keys must start with a lowercase character. International characters are allowed. " +
		"Key length must not exceed 63 characters."
	almLabelValueError = "Only hyphens (-), underscores (_), lowercase characters, and numbers are allowed. " +
		"International characters are allowed."
)

// almLabelsValue parses the last occurrence of a labels flag (KEY=VALUE
// pairs, a JSON object or a file), validating keys and values.
func almLabelsValue(flag string, values []string) (map[string]any, error) {
	out := map[string]any{}
	if len(values) == 0 {
		return out, nil
	}
	v := values[len(values)-1]
	parsed, ok, err := almLoadStructured(v)
	if err != nil {
		return nil, fmt.Errorf("argument --%s: %v", flag, err)
	}
	if ok {
		m, isMap := parsed.(map[string]any)
		if !isMap {
			return nil, fmt.Errorf("argument --%s: expected a dictionary of labels", flag)
		}
		for k, val := range m {
			out[k] = fmt.Sprint(val)
		}
	} else if v != "" {
		for _, kv := range strings.Split(v, ",") {
			k, val, _ := strings.Cut(kv, "=")
			out[k] = val
		}
	}
	keys := make([]string, 0, len(out))
	for k := range out {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !almIsValidLabelKey(k) {
			return nil, fmt.Errorf("argument --%s: Bad value [%s]: %s", flag, k, almLabelKeyError)
		}
		if val := out[k].(string); !almIsValidLabelValue(val) {
			return nil, fmt.Errorf("argument --%s: Bad value [%s]: %s", flag, val, almLabelValueError)
		}
	}
	return out, nil
}

// --- request bodies ---

func almSetPath(body map[string]any, field string, v any) {
	parts := strings.Split(field, ".")
	m := body
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[p] = next
		}
		m = next
	}
	m[parts[len(parts)-1]] = v
}

func almGetPath(body map[string]any, field string) any {
	parts := strings.Split(field, ".")
	m := body
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			return nil
		}
		m = next
	}
	return m[parts[len(parts)-1]]
}

func almDeletePath(body map[string]any, field string) {
	parts := strings.Split(field, ".")
	m := body
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			return
		}
		m = next
	}
	delete(m, parts[len(parts)-1])
}

// almCheckRequired enforces required arguments and required members of
// argument groups.
func almCheckRequired(cmd *cobra.Command, args []almArg) error {
	var missing []string
	for _, a := range args {
		if a.required && !almChanged(cmd, a) {
			missing = append(missing, "--"+a.flag)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("argument %s: Must be specified.", strings.Join(missing, " "))
	}
	for _, a := range args {
		if a.exactlyOne && !almChanged(cmd, a) {
			return fmt.Errorf("Exactly one of --%s must be specified.", a.flag)
		}
	}
	for _, a := range args {
		if a.requires != "" && almChanged(cmd, a) && !cmd.Flags().Changed(a.requires) {
			return fmt.Errorf("argument %s: --%s must be specified.", almDisplayFlag(a), a.requires)
		}
	}
	return nil
}

// almChanged reports whether a's flag (or for almFlagBool, its --no- form)
// was set.
func almChanged(cmd *cobra.Command, a almArg) bool {
	return cmd.Flags().Changed(a.flag) || (a.kind == almFlagBool && cmd.Flags().Changed("no-"+a.flag))
}

// almDisplayFlag is a's flag as gcloud-python names it in errors.
func almDisplayFlag(a almArg) string {
	if a.kind == almFlagBool {
		return "--[no-]" + a.flag
	}
	return "--" + a.flag
}

// createBody builds a create request body from the flags set; see
// almArgValue for dry.
func (g *almCmds) createBody(cmd *cobra.Command, r almResource, dry bool) (map[string]any, error) {
	if err := almCheckMutex(cmd, r.createMutex); err != nil {
		return nil, err
	}
	if err := almCheckRequired(cmd, r.create); err != nil {
		return nil, err
	}
	body := map[string]any{}
	for _, a := range r.create {
		if a.kind == almPresence || (!almChanged(cmd, a) && a.kind != almStoreTrue) {
			continue
		}
		switch a.kind {
		case almObjects, almStrings:
			items, err := almListValue(cmd, a, a.flag)
			if err != nil {
				return nil, err
			}
			almSetPath(body, a.field, items)
		case almLabels:
			vals, _ := cmd.Flags().GetStringArray(a.flag)
			labels, err := almLabelsValue(a.flag, vals)
			if err != nil {
				return nil, err
			}
			almSetPath(body, a.field, labels)
		default:
			v, err := g.almArgValue(cmd, a, dry)
			if errors.Is(err, errALMUnresolved) {
				continue
			}
			if err != nil {
				return nil, err
			}
			almSetPath(body, a.field, v)
		}
	}
	return body, nil
}

// applyUpdate applies the flags set to the current resource, as
// gcloud-python's read_modify_update does, and returns the update mask paths.
func (g *almCmds) applyUpdate(cmd *cobra.Command, r almResource, res map[string]any, dry bool) ([]string, error) {
	fl := cmd.Flags()
	if err := almCheckMutex(cmd, r.updateMutex); err != nil {
		return nil, err
	}
	for _, a := range r.update {
		if !a.clearable {
			continue
		}
		var others []string
		switch a.kind {
		case almObjects, almStrings:
			others = []string{"add-" + a.flag, "clear-" + a.flag, "remove-" + a.flag}
		case almLabels:
			others = []string{"update-" + a.flag, "clear-" + a.flag, "remove-" + a.flag}
		default:
			if fl.Changed(a.flag) && fl.Changed("clear-"+a.flag) {
				return nil, fmt.Errorf("argument --clear-%s: At most one of --clear-%s | --%s can be specified.",
					a.flag, a.flag, a.flag)
			}
			continue
		}
		if fl.Changed(a.flag) && slices.ContainsFunc(others, fl.Changed) {
			return nil, fmt.Errorf("argument --%s: At most one of --%s | --%s --%s | --%s can be specified.",
				a.flag, a.flag, others[0], others[1], others[2])
		}
	}
	if err := almCheckRequired(cmd, r.update); err != nil {
		return nil, err
	}
	// A cleared group is dropped before the flags of its members are applied.
	for _, c := range r.updateClears {
		if on, _ := fl.GetBool("clear-" + c.flag); on {
			almDeletePath(res, c.field)
		}
	}
	var mask []string
	for _, a := range r.update {
		changed := false
		switch a.kind {
		case almObjects, almStrings:
			current, _ := almGetPath(res, a.field).([]any)
			if fl.Changed(a.flag) {
				items, err := almListValue(cmd, a, a.flag)
				if err != nil {
					return nil, err
				}
				current, changed = items, true
			}
			if a.clearable {
				if on, _ := fl.GetBool("clear-" + a.flag); on {
					current, changed = nil, true
				}
				if fl.Changed("remove-" + a.flag) {
					rm, err := almListValue(cmd, a, "remove-"+a.flag)
					if err != nil {
						return nil, err
					}
					current = slices.DeleteFunc(current, func(it any) bool {
						return slices.ContainsFunc(rm, func(x any) bool { return reflect.DeepEqual(almJSONNormal(x), almJSONNormal(it)) })
					})
					changed = true
				}
				if fl.Changed("add-" + a.flag) {
					add, err := almListValue(cmd, a, "add-"+a.flag)
					if err != nil {
						return nil, err
					}
					// Like gcloud-python, skip items already present but not
					// duplicates among the added ones.
					existing := slices.Clone(current)
					for _, it := range add {
						if !slices.ContainsFunc(existing, func(x any) bool { return reflect.DeepEqual(almJSONNormal(x), almJSONNormal(it)) }) {
							current = append(current, it)
						}
					}
					changed = true
				}
			}
			if changed {
				if len(current) == 0 {
					almDeletePath(res, a.field)
				} else {
					almSetPath(res, a.field, current)
				}
			}
		case almLabels:
			current := map[string]string{}
			if m, ok := almGetPath(res, a.field).(map[string]any); ok {
				for k, v := range m {
					current[k] = fmt.Sprint(v)
				}
			}
			var next map[string]string
			if fl.Changed(a.flag) {
				vals, _ := fl.GetStringArray(a.flag)
				labels, err := almLabelsValue(a.flag, vals)
				if err != nil {
					return nil, err
				}
				next, changed = map[string]string{}, true
				for k, v := range labels {
					next[k] = v.(string)
				}
			} else if a.clearable {
				clear, _ := fl.GetBool("clear-" + a.flag)
				remove, _ := fl.GetStringSlice("remove-" + a.flag)
				vals, _ := fl.GetStringArray("update-" + a.flag)
				upd, err := almLabelsValue("update-"+a.flag, vals)
				if err != nil {
					return nil, err
				}
				update := map[string]string{}
				for k, v := range upd {
					update[k] = v.(string)
				}
				if clear || fl.Changed("remove-"+a.flag) || fl.Changed("update-"+a.flag) {
					next, _ = applyLabelsDiff(current, clear, remove, update)
					changed = true
				}
			}
			if changed {
				m := map[string]any{}
				for k, v := range next {
					m[k] = v
				}
				almSetPath(res, a.field, m)
			}
		case almPresence:
		default:
			if almChanged(cmd, a) {
				v, err := g.almArgValue(cmd, a, dry)
				switch {
				case errors.Is(err, errALMUnresolved):
					// Left unset, but still in the update mask.
				case err != nil:
					return nil, err
				default:
					almSetPath(res, a.field, v)
				}
				changed = true
			}
			if a.clearable {
				if on, _ := fl.GetBool("clear-" + a.flag); on {
					almDeletePath(res, a.field)
					changed = true
				}
			}
		}
		if changed && !slices.Contains(mask, a.field) {
			mask = append(mask, a.field)
		}
	}
	sort.Strings(mask)
	return mask, nil
}

// almJSONNormal round-trips v through JSON so values parsed from flags
// compare equal to values decoded from API responses.
func almJSONNormal(v any) any {
	data, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		return v
	}
	return out
}

// --- commands ---

func (g *almCmds) runCreate(cmd *cobra.Command, r almResource, id string) error {
	// gcloud-python validates the flags before parsing resource arguments,
	// and parses the positional resource before the referenced ones.
	if _, err := g.createBody(cmd, r, true); err != nil {
		return err
	}
	name, err := g.primaryName(cmd, r, id)
	if err != nil {
		return err
	}
	body, err := g.createBody(cmd, r, false)
	if err != nil {
		return err
	}
	if r.hook != nil {
		r.hook(cmd, path.Dir(path.Dir(name)), body, false)
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	parent, rid := path.Dir(path.Dir(name)), path.Base(name)
	var out map[string]any
	if err := c.do(cmd.Context(), http.MethodPost, "/"+parent+"/"+r.collection, url.Values{r.idParam: {rid}}, body, &out); err != nil {
		return err
	}
	fmt.Fprintf(g.inv.stderr, "Created %s [%s].\n", r.noun, rid)
	return g.emitIfFormat(out)
}

// emitIfFormat prints a create or delete response only when --format is
// set: gcloud-python's declarative create and delete print no resource by
// default.
func (g *almCmds) emitIfFormat(v map[string]any) error {
	if g.inv.flags.format == "" {
		return nil
	}
	return g.emit(v)
}

func (g *almCmds) runDelete(cmd *cobra.Command, r almResource, id string) error {
	name, err := g.primaryName(cmd, r, id)
	if err != nil {
		return err
	}
	rid := path.Base(name)
	if err := g.inv.promptContinue(fmt.Sprintf("You are about to delete %s [%s]", r.noun, rid), ""); err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	var out map[string]any
	if err := c.do(cmd.Context(), http.MethodDelete, "/"+name, nil, nil, &out); err != nil {
		return err
	}
	fmt.Fprintf(g.inv.stderr, "Deleted %s [%s].\n", r.noun, rid)
	return g.emitIfFormat(out)
}

func (g *almCmds) runDescribe(cmd *cobra.Command, r almResource, id string) error {
	name, err := g.primaryName(cmd, r, id)
	if err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	var out map[string]any
	if err := c.do(cmd.Context(), http.MethodGet, "/"+name, nil, nil, &out); err != nil {
		return err
	}
	return g.emit(out)
}

// emit prints a resource in the --format output format; the default yaml
// format is gcloud-python's PyYAML layout.
func (g *almCmds) emit(v map[string]any) error {
	format := g.inv.flags.format
	if format != "" && format != "yaml" {
		return emitFormattedTo(g.inv.stdout, v, format)
	}
	e := &pyYAMLEncoder{w: g.inv.stdout, implicit: pyYAMLImplicit()}
	if len(v) == 0 {
		e.printf("{}\n")
		return e.err
	}
	e.mapping(v, 0, false)
	return e.err
}

func (g *almCmds) runList(cmd *cobra.Command, r almResource) error {
	location, _ := cmd.Flags().GetString("location")
	parent := location
	if !almLocationRE.MatchString(location) {
		if location == "" {
			location = "-"
		}
		project, err := g.inv.project()
		if err != nil {
			return err
		}
		parent = fmt.Sprintf("projects/%s/locations/%s", project, location)
	}
	limit, _ := cmd.Flags().GetInt("limit")
	pageSize, _ := cmd.Flags().GetInt64("page-size")
	if pageSize > 0 && limit > 0 && int64(limit) < pageSize {
		pageSize = int64(limit)
	}
	sortBy, _ := cmd.Flags().GetStringSlice("sort-by")
	uri, _ := cmd.Flags().GetBool("uri")
	c, err := g.rest()
	if err != nil {
		return err
	}
	items, err := c.paginate(cmd.Context(), "/"+parent+"/"+r.collection, nil, r.collection, pageSize)
	if err != nil {
		return err
	}
	return g.inv.emitRESTList(c, items, sortBy, limit, uri)
}

func (g *almCmds) runUpdate(cmd *cobra.Command, r almResource, id string) error {
	// Validate the flags before parsing resource arguments and reading the
	// resource, as gcloud-python does.
	if _, err := g.applyUpdate(cmd, r, map[string]any{}, true); err != nil {
		return err
	}
	name, err := g.primaryName(cmd, r, id)
	if err != nil {
		return err
	}
	if _, err := g.applyUpdate(cmd, r, map[string]any{}, false); err != nil {
		return err
	}
	c, err := g.rest()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	res := map[string]any{}
	if err := c.do(ctx, http.MethodGet, "/"+name, nil, nil, &res); err != nil {
		return err
	}
	if res == nil {
		res = map[string]any{}
	}
	mask, err := g.applyUpdate(cmd, r, res, false)
	if err != nil {
		return err
	}
	if r.hook != nil {
		r.hook(cmd, path.Dir(path.Dir(name)), res, true)
	}
	var out map[string]any
	q := url.Values{"updateMask": {strings.Join(mask, ",")}}
	if err := c.do(ctx, http.MethodPatch, "/"+name, q, res, &out); err != nil {
		return err
	}
	fmt.Fprintf(g.inv.stderr, "Updated %s [%s].\n", r.noun, path.Base(name))
	return g.emit(out)
}

// --- saas ---

func almLabelsArg(clearable bool) almArg {
	return almArg{
		flag: "labels", field: "labels", kind: almLabels, clearable: clearable,
		help: "Labels on the resource, which can be used for categorization, similar to Kubernetes resource labels (KEY=VALUE pairs)",
	}
}

func almSaasResource() almResource {
	locations := func(required, clearable bool) almArg {
		return almArg{
			flag: "locations", field: "locations", kind: almObjects, required: required, clearable: clearable,
			spec: []almSpecField{{key: "name"}},
			help: "Locations in which the SaaS offering is available (name=NAME; repeat the flag for multiple locations)",
		}
	}
	const (
		templateHelp = "Full resource name of the Application Design Center composite application template to import"
		revisionHelp = "Revision of the application template to use; if empty, the application template is ignored"
	)
	return almResource{
		use: "saas", short: "Manage App Lifecycle Manager SaaS offerings.",
		collection: "saas", idParam: "saasId", noun: "saas", positional: "SAAS", argName: "saas",
		plural: "SaaS offerings",
		create: []almArg{
			locations(true, false),
			{flag: "application-template", field: "applicationTemplate.applicationTemplate", help: templateHelp},
			{flag: "application-template-revision", field: "applicationTemplate.revision", requires: "application-template", help: revisionHelp},
			almLabelsArg(false),
		},
		update: []almArg{
			{flag: "application-template", field: "applicationTemplate.applicationTemplate", help: templateHelp},
			{flag: "application-template-revision", field: "applicationTemplate.revision", help: revisionHelp},
			almLabelsArg(true),
			locations(false, true),
		},
		updateClears: []almGroupClear{{flag: "application-template", field: "applicationTemplate",
			help: "Clear the composite application template"}},
	}
}

// --- tenants ---

func almTenantsResource() almResource {
	return almResource{
		use: "tenants", short: "Manage App Lifecycle Manager tenants.",
		collection: "tenants", idParam: "tenantId", noun: "tenant", positional: "TENANT", argName: "tenant",
		plural: "tenants",
		create: []almArg{
			{flag: "saas", field: "saas", kind: almRef, required: true, collection: "saas", refNoun: "saas",
				help: "ID or fully qualified identifier of the SaaS offering that defines the product; it cannot be changed after the tenant is created"},
			{flag: "consumer-resource", field: "consumerResource",
				help: "Consumer resource that this tenant represents; it cannot be changed after it is set"},
			almLabelsArg(false),
		},
		update: []almArg{almLabelsArg(true)},
	}
}

// --- unit-kinds ---

// almVariableMappingSpec returns the VariableMapping message of
// --input-variable-mappings and --output-variable-mappings.
func almVariableMappingSpec() []almSpecField {
	return []almSpecField{
		{key: "variable", required: true},
		{key: "from", kind: almMessage, sub: []almSpecField{
			{key: "dependency", required: true},
			{key: "outputVariable", required: true},
		}},
		{key: "to", kind: almMessage, sub: []almSpecField{
			{key: "dependency", required: true},
			{key: "inputVariable", required: true},
			{key: "ignoreForLookup", kind: almBool},
		}},
	}
}

// almAddParentToDependencies is gcloud-python's AddParentToDependencies:
// dependency unit kinds given by ID become relative names in parent.
func almAddParentToDependencies(_ *cobra.Command, parent string, body map[string]any, _ bool) {
	deps, _ := body["dependencies"].([]any)
	for _, d := range deps {
		m, ok := d.(map[string]any)
		if !ok {
			continue
		}
		if uk, ok := m["unitKind"].(string); ok && !strings.HasPrefix(uk, "projects/") {
			m["unitKind"] = parent + "/unitKinds/" + uk
		}
	}
}

func almUnitKindsResource() almResource {
	defaultRelease := func(clearable bool) almArg {
		return almArg{flag: "default-release", field: "defaultRelease", kind: almRef, clearable: clearable,
			collection: "releases", refNoun: "release",
			help: "ID or fully qualified identifier of the release to use by default when creating new units of this unit kind"}
	}
	saas := func(required bool) almArg {
		return almArg{flag: "saas", field: "saas", kind: almRef, required: required, collection: "saas", refNoun: "saas",
			help: "ID or fully qualified identifier of the SaaS offering that defines the product; it cannot be changed after it is set"}
	}
	objects := func(clearable bool) []almArg {
		return []almArg{
			{flag: "dependencies", field: "dependencies", kind: almObjects, clearable: clearable,
				spec: []almSpecField{{key: "unitKind"}, {key: "alias"}},
				help: "Dependencies on other unit kinds (unitKind=UNIT_KIND,alias=ALIAS; repeat the flag for multiple dependencies)"},
			{flag: "input-variable-mappings", field: "inputVariableMappings", kind: almObjects, clearable: clearable,
				spec: almVariableMappingSpec(),
				help: "Mappings of input variables to dependency output variables (variable=VARIABLE,from={dependency=DEPENDENCY,outputVariable=OUTPUT_VARIABLE})"},
			{flag: "output-variable-mappings", field: "outputVariableMappings", kind: almObjects, clearable: clearable,
				spec: almVariableMappingSpec(),
				help: "Mappings of output variables to dependency input variables (variable=VARIABLE,to={dependency=DEPENDENCY,inputVariable=INPUT_VARIABLE[,ignoreForLookup=BOOL]})"},
		}
	}
	groups := func(create bool) []almArg {
		revision := almArg{flag: "composite-ref-revision", field: "applicationTemplateComponent.compositeRef.revision",
			help: "Revision of the composite application template"}
		if create {
			revision.requires = "composite-ref-application-template"
		}
		return []almArg{
			{flag: "app-params-group", field: "appParams.group", help: "Group of the application parameters"},
			{flag: "scope-type", field: "appParams.scope.type", kind: almEnum,
				choices: []almChoice{{"type-regional", "TYPE_REGIONAL"}, {"type-global", "TYPE_GLOBAL"}},
				help:    "Scope type of the application: type-regional or type-global"},
			{flag: "composite-ref-application-template", field: "applicationTemplateComponent.compositeRef.applicationTemplate",
				help: "Full resource name of the composite application template"},
			revision,
			{flag: "application-template-component", field: "applicationTemplateComponent.component",
				help: "Component of the Application Design Center application template that this unit kind imports"},
			{flag: "application-template-component-revision", field: "applicationTemplateComponent.revision",
				help: "Revision of the application template component"},
		}
	}
	create := append([]almArg{defaultRelease(false), saas(true)}, objects(false)...)
	create = append(append(create, groups(true)...), almLabelsArg(false))
	update := append([]almArg{defaultRelease(true), saas(false)}, objects(true)...)
	update = append(append(update, groups(false)...), almLabelsArg(true))
	return almResource{
		use: "unit-kinds", short: "Manage App Lifecycle Manager unit kinds.",
		collection: "unitKinds", idParam: "unitKindId", noun: "unitKind", positional: "UNIT_KIND", argName: "unit_kind",
		plural: "unit kinds",
		create: create,
		update: update,
		updateClears: []almGroupClear{
			{flag: "app-params", field: "appParams", help: "Clear the application parameters"},
			{flag: "application-template-component", field: "applicationTemplateComponent",
				help: "Clear the application template component"},
		},
		hook: almAddParentToDependencies,
	}
}

// --- releases ---

// almInputVariableSpec returns the UnitVariable message of
// --input-variable-defaults and the unit operation input variables.
func almInputVariableSpec() []almSpecField {
	return []almSpecField{
		{key: "variable", required: true},
		{key: "type", kind: almEnum, enums: []string{"TYPE_UNSPECIFIED", "STRING", "INT", "BOOL", "STRUCT", "LIST"}},
		{key: "value"},
	}
}

// almAddParentToUpgradeableFromReleases is gcloud-python's
// AddParentToUpgradeableFromReleases: releases given by ID become relative
// names in parent.
func almAddParentToUpgradeableFromReleases(_ *cobra.Command, parent string, body map[string]any, _ bool) {
	rels, _ := almGetPath(body, "releaseRequirements.upgradeableFromReleases").([]any)
	for i, r := range rels {
		if s, ok := r.(string); ok && !strings.HasPrefix(s, "projects/") {
			rels[i] = parent + "/releases/" + s
		}
	}
}

func almReleasesResource() almResource {
	upgradeable := func(clearable bool) almArg {
		return almArg{flag: "upgradeable-from-releases", field: "releaseRequirements.upgradeableFromReleases",
			kind: almStrings, clearable: clearable,
			help: "Releases from which units can be upgraded to this release (IDs or full release names); if empty, no restriction"}
	}
	defaults := func(clearable bool) almArg {
		return almArg{flag: "input-variable-defaults", field: "inputVariableDefaults", kind: almObjects, clearable: clearable,
			spec: almInputVariableSpec(),
			help: "Default values for the input variables of the blueprint (variable=VARIABLE,value=VALUE,type=TYPE)"}
	}
	return almResource{
		use: "releases", short: "Manage App Lifecycle Manager releases.",
		collection: "releases", idParam: "releaseId", noun: "release", positional: "RELEASE", argName: "release",
		plural: "releases",
		create: []almArg{
			{flag: "unit-kind", field: "unitKind", kind: almRef, required: true, collection: "unitKinds", refNoun: "unitKind",
				help: "ID or fully qualified identifier of the unit kind that this release is for"},
			{flag: "blueprint-package", field: "blueprint.package", required: true,
				help: "URI of the blueprint, an OCI image stored in Artifact Registry or another OCI registry"},
			upgradeable(false),
			defaults(false),
			almLabelsArg(false),
		},
		update: []almArg{upgradeable(true), defaults(true), almLabelsArg(true)},
		hook:   almAddParentToUpgradeableFromReleases,
	}
}

// --- rollout-kinds ---

// almRolloutArgs are the arguments rollout kinds share with rollouts.
func almRolloutArgs() []almArg {
	return []almArg{
		{flag: "rollout-orchestration-strategy", field: "rolloutOrchestrationStrategy",
			help: "Strategy used for executing a rollout, e.g. Google.Cloud.Simple.AllAtOnce or Google.Cloud.Simple.OneLocationAtATime"},
		{flag: "unit-filter", field: "unitFilter",
			help: "CEL (https://github.com/google/cel-spec) formatted filter string against unit, selecting the units to roll out to"},
	}
}

func almRolloutKindsResource() almResource {
	shared := func() []almArg {
		return append(almRolloutArgs(),
			almArg{flag: "update-unit-kind-strategy", field: "updateUnitKindStrategy", kind: almEnum,
				choices: []almChoice{{"on-start", "UPDATE_UNIT_KIND_STRATEGY_ON_START"}, {"never", "UPDATE_UNIT_KIND_STRATEGY_NEVER"}},
				help:    "Whether rollouts update the unit kind of the units: on-start or never"},
			almArg{flag: "error-budget-allowed-count", field: "errorBudget.allowedCount", kind: almInt,
				help: "Maximum number of failed units allowed in a location without pausing the rollout"},
			almArg{flag: "error-budget-allowed-percentage", field: "errorBudget.allowedPercentage", kind: almInt,
				help: "Maximum percentage of failed units allowed in a location without pausing the rollout"},
		)
	}
	create := append([]almArg{{flag: "unit-kind", field: "unitKind", kind: almRef, required: true,
		collection: "unitKinds", refNoun: "unitKind",
		help: "ID or fully qualified identifier of the unit kind that this rollout kind applies to"}}, shared()...)
	return almResource{
		use: "rollout-kinds", short: "Manage App Lifecycle Manager rollout kinds.",
		collection: "rolloutKinds", idParam: "rolloutKindId", noun: "rolloutKindId", positional: "ROLLOUT_KIND",
		argName: "rollout_kind", plural: "rollout kinds",
		create: append(create, almLabelsArg(false)),
		update: append(shared(), almLabelsArg(true)),
		updateClears: []almGroupClear{{flag: "error-budget", field: "errorBudget",
			help: "Clear the error budget"}},
	}
}

// --- rollouts ---

func almRolloutsResource() almResource {
	control := func(create bool) []almArg {
		retry := almArg{flag: "retry-failed-operations", field: "control.runParams.retryFailedOperations", kind: almFlagBool,
			help: "Retry the failed operations when the rollout runs"}
		if create {
			retry.requires = "control-action"
		}
		return []almArg{
			retry,
			{flag: "control-action", field: "control.action", kind: almEnum,
				choices: []almChoice{{"run", "ROLLOUT_ACTION_RUN"}, {"pause", "ROLLOUT_ACTION_PAUSE"}, {"cancel", "ROLLOUT_ACTION_CANCEL"}},
				help:    "Action to perform on the rollout: run, pause or cancel"},
		}
	}
	create := []almArg{
		{flag: "release", field: "release", kind: almRef, exactlyOne: true, collection: "releases", refNoun: "release",
			help: "ID or fully qualified identifier of the release to roll out"},
	}
	create = append(create, almRolloutArgs()...)
	create = append(create, almArg{flag: "rollout-kind", field: "rolloutKind", kind: almRef,
		collection: "rolloutKinds", refNoun: "rolloutKindId",
		help: "ID or fully qualified identifier of the rollout kind that this rollout belongs to"})
	create = append(append(create, control(true)...), almLabelsArg(false))
	update := append(append(almRolloutArgs(), control(false)...), almLabelsArg(true))
	return almResource{
		use: "rollouts", short: "Manage App Lifecycle Manager rollouts.",
		collection: "rollouts", idParam: "rolloutId", noun: "rolloutId", positional: "ROLLOUT", argName: "rollout",
		plural: "rollouts",
		create: create, update: update,
		updateClears: []almGroupClear{{flag: "control", field: "control", help: "Clear the rollout control"}},
	}
}

// --- units ---

func almUnitsResource() almResource {
	refs := func(clearable bool) []almArg {
		return []almArg{
			{flag: "unit-kind", field: "unitKind", kind: almRef, clearable: clearable, collection: "unitKinds", refNoun: "unitKind",
				help: "ID or fully qualified identifier of the unit kind of the unit"},
			{flag: "tenant", field: "tenant", kind: almRef, clearable: clearable, collection: "tenants", refNoun: "tenant",
				help: "ID or fully qualified identifier of the tenant that the unit belongs to"},
			{flag: "maintenance-pinned-until-time", field: "maintenance.pinnedUntilTime", kind: almTime,
				help: "Time until which the release of the unit is pinned (see $ gcloud topic datetimes)"},
		}
	}
	application := func(clearable bool) almArg {
		return almArg{flag: "application", field: "application", clearable: clearable,
			help: "Reference to the Application Design Center application that the unit belongs to"}
	}
	create := append(refs(false), almArg{flag: "management-mode", field: "managementMode", kind: almEnum,
		choices: []almChoice{{"user", "MANAGEMENT_MODE_USER"}, {"system", "MANAGEMENT_MODE_SYSTEM"}},
		help:    "Management mode of the unit: user or system"})
	return almResource{
		use: "units", short: "Manage App Lifecycle Manager units.",
		collection: "units", idParam: "unitId", noun: "unit", positional: "UNIT", argName: "unit",
		plural: "units",
		create: append(create, application(false), almLabelsArg(false)),
		update: append(refs(true), application(true), almLabelsArg(true)),
	}
}

// --- unit-operations ---

// almUnitOperationTypes are the operation types of a unit operation and,
// for gcloud-python's HandleOneOfOperationTypeUpdate, the update flags of
// each.
func almUnitOperationTypes() map[string][]string {
	flags := func(op string) []string {
		return []string{"add-" + op + "-input-variables", "clear-" + op + "-input-variables", "clear-" + op + "-release",
			op, op + "-input-variables", op + "-release", "remove-" + op + "-input-variables"}
	}
	return map[string][]string{"provision": flags("provision"), "upgrade": flags("upgrade"), "deprovision": {"deprovision"}}
}

// almUnitOperationHooks are gcloud-python's HandleEmptyProvision,
// HandleEmptyUpgrade and HandleEmptyDeprovision (--provision, --upgrade or
// --deprovision alone sends an empty operation message) and, on update,
// HandleOneOfOperationTypeUpdate (operation types without a flag set are
// dropped).
func almUnitOperationHooks(cmd *cobra.Command, _ string, body map[string]any, update bool) {
	fl := cmd.Flags()
	for _, op := range []string{"provision", "upgrade"} {
		if fl.Changed(op) && !fl.Changed(op+"-release") && !fl.Changed(op+"-input-variables") {
			body[op] = map[string]any{}
		}
	}
	if fl.Changed("deprovision") {
		body["deprovision"] = map[string]any{}
	}
	if !update {
		return
	}
	for op, flags := range almUnitOperationTypes() {
		if !slices.ContainsFunc(flags, fl.Changed) {
			delete(body, op)
		}
	}
}

func almUnitOperationsResource() almResource {
	operation := func(op string, clearable bool) []almArg {
		return []almArg{
			{flag: op, kind: almPresence, help: strings.ToUpper(op[:1]) + op[1:] + " the unit"},
			{flag: op + "-release", field: op + ".release", kind: almRef, clearable: clearable,
				collection: "releases", refNoun: "release", help: "ID or fully qualified identifier of the release to use for the unit"},
			{flag: op + "-input-variables", field: op + ".inputVariables", kind: almObjects, clearable: clearable,
				spec: almInputVariableSpec(),
				help: "Input variables for the " + op + " operation (variable=VARIABLE,value=VALUE,type=TYPE; at most 100)"},
		}
	}
	common := func(update bool) []almArg {
		args := append(operation("provision", update), operation("upgrade", update)...)
		args = append(args, almArg{flag: "deprovision", kind: almPresence, help: "Deprovision the unit"})
		if !update {
			args = append(args, almArg{flag: "unit", field: "unit", kind: almRef, required: true, collection: "units", refNoun: "unit",
				help: "ID or fully qualified identifier of the unit that the unit operation acts upon"})
		}
		return append(args,
			almArg{flag: "parent-unit-operation", field: "parentUnitOperation", kind: almRef, clearable: update,
				collection: "unitOperations", refNoun: "parentUnitOperation",
				help: "ID or fully qualified identifier of the parent unit operation, for tracing"},
			almArg{flag: "rollout", field: "rollout", kind: almRef, clearable: update, collection: "rollouts", refNoun: "rolloutId",
				help: "ID or fully qualified identifier of the rollout that created this unit operation"},
			almArg{flag: "cancel", field: "cancel", kind: almStoreTrue,
				help: "Attempt to cancel the operation; cancellation might fail if the operation is already running"},
			almArg{flag: "schedule-start-time", field: "schedule.startTime", kind: almTime,
				help: "Start time of the operation; if not set, the start of the next maintenance window (see $ gcloud topic datetimes)"},
			almLabelsArg(update),
		)
	}
	createMutex := []almMutexGroup{
		{"--deprovision", []string{"deprovision"}},
		{"--provision --provision-input-variables --provision-release",
			[]string{"provision", "provision-input-variables", "provision-release"}},
		{"--upgrade --upgrade-input-variables --upgrade-release",
			[]string{"upgrade", "upgrade-input-variables", "upgrade-release"}},
	}
	updateMutex := []almMutexGroup{{"--deprovision", []string{"deprovision"}}}
	for _, op := range []string{"provision", "upgrade"} {
		updateMutex = append(updateMutex, almMutexGroup{
			fmt.Sprintf("--%[1]s --clear-%[1]s-release | --%[1]s-release --%[1]s-input-variables | "+
				"--add-%[1]s-input-variables --clear-%[1]s-input-variables | --remove-%[1]s-input-variables", op),
			almUnitOperationTypes()[op]})
	}
	return almResource{
		use: "unit-operations", short: "Manage App Lifecycle Manager unit operations.",
		collection: "unitOperations", idParam: "unitOperationId", noun: "unitOperation", positional: "UNIT_OPERATION",
		argName: "unit_operation", plural: "unit operations",
		create: common(false), update: common(true),
		createMutex: createMutex, updateMutex: updateMutex,
		hook: almUnitOperationHooks,
	}
}
