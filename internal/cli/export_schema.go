package cli

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"path"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// --- declarative export/import schemas (#2175) ---
//
// gcloud-python's generated `export` and `import` commands
// (command_lib/export/util.py) check resources against the JSON schemas in
// lib/googlecloudsdk/schemas/API/VERSION/MESSAGE.yaml: export drops fields the
// schema disallows (output-only fields) and import rejects YAML that does not
// validate. The schemas gcloud-go needs are copied from the reference SDK
// into schemas/ and checked here with the subset of JSON Schema draft 6 they
// use (type, enum, required, properties, additionalProperties, items, $ref),
// in jsonschema's keyword order.

//go:embed schemas
var exportSchemaFiles embed.FS

// exportSchemaObject is a schema (or any YAML mapping in it) with its keys in
// file order, which is the order jsonschema checks keywords in.
type exportSchemaObject struct {
	keys   []string
	values map[string]any
}

// exportSchemaDecode converts a YAML node into exportSchemaObject (mappings),
// []any (sequences) or plain scalars.
func exportSchemaDecode(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil, nil
		}
		return exportSchemaDecode(n.Content[0])
	case yaml.MappingNode:
		o := &exportSchemaObject{values: map[string]any{}}
		for i := 0; i+1 < len(n.Content); i += 2 {
			v, err := exportSchemaDecode(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			k := n.Content[i].Value
			if _, dup := o.values[k]; !dup {
				o.keys = append(o.keys, k)
			}
			o.values[k] = v
		}
		return o, nil
	case yaml.SequenceNode:
		l := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := exportSchemaDecode(c)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		return l, nil
	case yaml.AliasNode:
		return exportSchemaDecode(n.Alias)
	default:
		var v any
		if err := n.Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	}
}

// exportSchemaEvent is one schema violation, in jsonschema's order.
type exportSchemaEvent struct {
	// disallowed marks an "Additional properties are not allowed" error.
	disallowed bool
	message    string
}

// exportSchemaIntMode converts int64 fields, which the Go API clients encode
// as JSON strings, where the schema says "integer".
type exportSchemaIntMode int

const (
	exportSchemaIntsKeep     exportSchemaIntMode = iota
	exportSchemaIntsToNumber                     // export: "5" -> 5, before the type check
	exportSchemaIntsToString                     // import: 5 -> "5", after the type check
)

// exportSchemaWalker checks a value against a schema directory.
type exportSchemaWalker struct {
	dir    string // e.g. schemas/hypercomputecluster/v1
	cache  map[string]*exportSchemaObject
	filter bool // drop disallowed properties instead of failing on them
	ints   exportSchemaIntMode
	events []exportSchemaEvent
}

func newExportSchemaWalker(api, version string) *exportSchemaWalker {
	return &exportSchemaWalker{dir: path.Join("schemas", api, version), cache: map[string]*exportSchemaObject{}}
}

func (w *exportSchemaWalker) load(name string) (*exportSchemaObject, error) {
	if s, ok := w.cache[name]; ok {
		return s, nil
	}
	data, err := fs.ReadFile(exportSchemaFiles, path.Join(w.dir, name))
	if err != nil {
		return nil, fmt.Errorf("loading schema %s: %w", name, err)
	}
	var n yaml.Node
	if err := yaml.Unmarshal(data, &n); err != nil {
		return nil, fmt.Errorf("parsing schema %s: %w", name, err)
	}
	v, err := exportSchemaDecode(&n)
	if err != nil {
		return nil, fmt.Errorf("parsing schema %s: %w", name, err)
	}
	s, ok := v.(*exportSchemaObject)
	if !ok {
		return nil, fmt.Errorf("schema %s is not a mapping", name)
	}
	w.cache[name] = s
	return s, nil
}

// stopped reports whether a validating walk has found its first error.
func (w *exportSchemaWalker) stopped() bool {
	return !w.filter && len(w.events) > 0
}

// walk checks inst against schema and returns inst with any int conversion
// or filtering applied.
func (w *exportSchemaWalker) walk(inst any, schema *exportSchemaObject) (any, error) {
	if w.stopped() {
		return inst, nil
	}
	if ref, ok := schema.values["$ref"].(string); ok {
		// Draft 6 ignores a $ref's sibling keywords.
		resolved, err := w.load(ref)
		if err != nil {
			return inst, err
		}
		return w.walk(inst, resolved)
	}
	for _, k := range schema.keys {
		if w.stopped() {
			return inst, nil
		}
		v := schema.values[k]
		var err error
		switch k {
		case "type":
			inst = w.checkType(inst, v)
		case "enum":
			if enums, ok := v.([]any); ok && !exportSchemaContains(enums, inst) {
				w.events = append(w.events, exportSchemaEvent{message: fmt.Sprintf("%s is not one of %s", pyRepr(inst), pyRepr(enums))})
			}
		case "required":
			if m, ok := inst.(map[string]any); ok {
				reqs, _ := v.([]any)
				for _, r := range reqs {
					if name, ok := r.(string); ok {
						if _, has := m[name]; !has {
							w.events = append(w.events, exportSchemaEvent{message: fmt.Sprintf("%s is a required property", pyRepr(name))})
						}
					}
				}
			}
		case "additionalProperties":
			err = w.checkAdditional(inst, v, schema)
		case "properties":
			err = w.checkProperties(inst, v)
		case "items":
			if l, ok := inst.([]any); ok {
				if sub, ok := v.(*exportSchemaObject); ok {
					for i := range l {
						if l[i], err = w.walk(l[i], sub); err != nil {
							break
						}
					}
				}
			}
		}
		if err != nil {
			return inst, err
		}
	}
	return inst, nil
}

func (w *exportSchemaWalker) checkType(inst, v any) any {
	var types []string
	switch t := v.(type) {
	case string:
		types = []string{t}
	case []any:
		for _, x := range t {
			if s, ok := x.(string); ok {
				types = append(types, s)
			}
		}
	}
	wantsInt := false
	for _, t := range types {
		wantsInt = wantsInt || t == "integer"
	}
	if s, ok := inst.(string); ok && wantsInt && w.ints == exportSchemaIntsToNumber {
		if _, err := strconv.ParseInt(s, 10, 64); err == nil {
			inst = json.Number(s)
		}
	}
	for _, t := range types {
		if exportSchemaIsType(inst, t) {
			if t == "integer" && w.ints == exportSchemaIntsToString {
				if n, ok := exportSchemaInt(inst); ok {
					return strconv.FormatInt(n, 10)
				}
			}
			return inst
		}
	}
	quoted := make([]string, len(types))
	for i, t := range types {
		quoted[i] = pyRepr(t)
	}
	w.events = append(w.events, exportSchemaEvent{message: fmt.Sprintf("%s is not of type %s", pyRepr(inst), strings.Join(quoted, ", "))})
	return inst
}

func (w *exportSchemaWalker) checkAdditional(inst, ap any, schema *exportSchemaObject) error {
	m, ok := inst.(map[string]any)
	if !ok {
		return nil
	}
	props, _ := schema.values["properties"].(*exportSchemaObject)
	var extras []string
	for k := range m {
		declared := false
		if props != nil {
			_, declared = props.values[k]
		}
		if !declared {
			extras = append(extras, k)
		}
	}
	// jsonschema collects the extras in a set; sort them for a stable message.
	sort.Strings(extras)
	switch t := ap.(type) {
	case *exportSchemaObject:
		for _, k := range extras {
			v, err := w.walk(m[k], t)
			if err != nil {
				return err
			}
			m[k] = v
		}
	case bool:
		if t || len(extras) == 0 {
			return nil
		}
		quoted := make([]string, len(extras))
		for i, e := range extras {
			quoted[i] = pyRepr(e)
		}
		verb := "were"
		if len(extras) == 1 {
			verb = "was"
		}
		w.events = append(w.events, exportSchemaEvent{
			disallowed: true,
			message:    fmt.Sprintf("Additional properties are not allowed (%s %s unexpected)", strings.Join(quoted, ", "), verb),
		})
		if w.filter {
			for _, k := range extras {
				delete(m, k)
			}
		}
	}
	return nil
}

func (w *exportSchemaWalker) checkProperties(inst, v any) error {
	m, ok := inst.(map[string]any)
	if !ok {
		return nil
	}
	props, ok := v.(*exportSchemaObject)
	if !ok {
		return nil
	}
	for _, k := range props.keys {
		val, has := m[k]
		if !has {
			continue
		}
		sub, ok := props.values[k].(*exportSchemaObject)
		if !ok {
			continue
		}
		got, err := w.walk(val, sub)
		if err != nil {
			return err
		}
		m[k] = got
		if w.stopped() {
			return nil
		}
	}
	return nil
}

// exportSchemaInt returns inst as an int64 when it is a JSON integer (an
// integral float counts, as in jsonschema's draft 6 checker).
func exportSchemaInt(inst any) (int64, bool) {
	switch t := inst.(type) {
	case int:
		return int64(t), true
	case int64:
		return t, true
	case uint64:
		if t <= math.MaxInt64 {
			return int64(t), true
		}
	case float64:
		if t == math.Trunc(t) && !math.IsInf(t, 0) {
			return int64(t), true
		}
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return n, true
		}
		if f, err := t.Float64(); err == nil && f == math.Trunc(f) {
			return int64(f), true
		}
	}
	return 0, false
}

func exportSchemaIsType(inst any, t string) bool {
	switch t {
	case "object":
		_, ok := inst.(map[string]any)
		return ok
	case "array":
		_, ok := inst.([]any)
		return ok
	case "string":
		_, ok := inst.(string)
		return ok
	case "boolean":
		_, ok := inst.(bool)
		return ok
	case "null":
		return inst == nil
	case "integer":
		_, ok := exportSchemaInt(inst)
		return ok
	case "number":
		switch inst.(type) {
		case int, int64, uint64, float64, json.Number:
			return true
		}
	}
	return false
}

func exportSchemaContains(enums []any, inst any) bool {
	for _, e := range enums {
		if reflect.DeepEqual(e, inst) {
			return true
		}
		if a, ok := exportSchemaInt(e); ok {
			if b, ok := exportSchemaInt(inst); ok && a == b {
				return true
			}
		}
	}
	return false
}

// pyRepr formats a JSON-like value as Python's repr() does, for jsonschema's
// error messages.
func pyRepr(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	case string:
		if strings.Contains(t, "'") && !strings.Contains(t, `"`) {
			return `"` + t + `"`
		}
		r := strings.NewReplacer(`\`, `\\`, "'", `\'`, "\n", `\n`, "\t", `\t`, "\r", `\r`)
		return "'" + r.Replace(t) + "'"
	case json.Number:
		return t.String()
	case float64:
		if t == math.Trunc(t) && math.Abs(t) < 1e16 {
			return strconv.FormatFloat(t, 'f', 1, 64)
		}
		return strconv.FormatFloat(t, 'g', -1, 64)
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			parts[i] = pyRepr(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = pyRepr(k) + ": " + pyRepr(t[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return fmt.Sprint(t)
	}
}

// exportResource is export_util.Export: it returns v (a JSON-encodable API
// message) as a generic value holding only the fields schema allows, plus
// the warnings Python logs for other schema errors.
func exportResource(v any, api, version, message string) (map[string]any, []string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	var generic map[string]any
	if err := dec.Decode(&generic); err != nil {
		return nil, nil, err
	}
	w := newExportSchemaWalker(api, version)
	w.filter = true
	w.ints = exportSchemaIntsToNumber
	schema, err := w.load(message + ".yaml")
	if err != nil {
		return nil, nil, err
	}
	if _, err := w.walk(generic, schema); err != nil {
		return nil, nil, err
	}
	var warnings []string
	hasWarnings := false
	for _, e := range w.events {
		if !e.disallowed {
			warnings = append(warnings, e.message)
			hasWarnings = true
		}
		if hasWarnings {
			warnings = append(warnings, "The import command may need to be updated to handle the export data.")
		}
	}
	return generic, warnings, nil
}

// importResource is export_util.Import: it parses YAML data, validates it
// against the schema and decodes it into dst (a Go API message).
func importResource(data []byte, dst any, api, version, message string) error {
	var parsed any
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("parsing YAML: %w", err)
	}
	parsed = convertYAMLKeys(parsed)
	w := newExportSchemaWalker(api, version)
	w.ints = exportSchemaIntsToString
	schema, err := w.load(message + ".yaml")
	if err != nil {
		return err
	}
	if parsed, err = w.walk(parsed, schema); err != nil {
		return err
	}
	if len(w.events) > 0 {
		return fmt.Errorf("%s", w.events[0].message)
	}
	b, err := json.Marshal(parsed)
	if err != nil {
		return fmt.Errorf("Cannot parse YAML: [%v]", err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("Cannot parse YAML: [%v]", err)
	}
	return nil
}
