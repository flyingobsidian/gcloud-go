package cli

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// --- audit-manager --parameter-overrides (#2143, gcloud-python 593.0.0) ---
//
// gcloud-python parses the flag with an ArgObject
// (command_lib/audit_manager/parameter_overrides.py): a non-empty map from
// cloud control resource name to {parameters: [Parameter, ...]}, where a
// Parameter is {name, parameterValue} and a ParamValue sets one of
// stringValue, boolValue, numberValue, stringListValue {values} or, up to
// three levels deep, oneofValue (another Parameter).

// auditManagerMaxOneofDepth mirrors _MAX_ONEOF_DEPTH.
const auditManagerMaxOneofDepth = 3

// auditManagerOverridesFileRe mirrors arg_parsers._CheckIfJSONFileFormat:
// values that look like a .yaml/.json path are read as files.
var auditManagerOverridesFileRe = regexp.MustCompile(`^\S*\.(yaml|json)$`)

// parseAuditManagerParameterOverrides parses --parameter-overrides from
// inline JSON/YAML or a .json/.yaml file into the API's parameterOverrides
// map. ArgObject's KEY=VALUE shorthand is not supported.
func parseAuditManagerParameterOverrides(v string) (map[string]any, error) {
	const flag = "--parameter-overrides"
	data := []byte(v)
	if auditManagerOverridesFileRe.MatchString(v) {
		b, err := os.ReadFile(v)
		if err != nil {
			return nil, fmt.Errorf("argument %s: Unable to read file [%s]: %v", flag, v, err)
		}
		data = b
	}
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("argument %s: Expected a JSON or YAML object, or a path to a .json or .yaml file: %v", flag, err)
	}
	m, ok := convertYAMLKeys(raw).(map[string]any)
	if !ok {
		if raw == nil {
			return nil, fmt.Errorf("argument %s: Must be a non-empty map of cloud control resource names to parameter overrides.", flag)
		}
		return nil, fmt.Errorf("argument %s: Expected a JSON or YAML object, or a path to a .json or .yaml file: received: %v", flag, raw)
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("argument %s: Must be a non-empty map of cloud control resource names to parameter overrides.", flag)
	}
	out := make(map[string]any, len(m))
	for control, val := range m {
		ov, err := auditManagerObject(val, map[string]auditManagerField{
			"parameters": {repeated: true, convert: func(v any) (any, error) { return auditManagerParameter(v, 0) }},
		})
		if err != nil {
			return nil, fmt.Errorf("argument %s: %v", flag, err)
		}
		out[control] = ov
	}
	return out, nil
}

// auditManagerField is one key of an ArgObject spec.
type auditManagerField struct {
	repeated bool
	convert  func(any) (any, error)
}

// auditManagerObject validates the keys of message v against spec and
// converts their values; a repeated key accepts a single value or a list.
func auditManagerObject(v any, spec map[string]auditManagerField) (map[string]any, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a message, received: %v", v)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(map[string]any, len(m))
	for _, k := range keys {
		val := m[k]
		f, ok := spec[k]
		if !ok {
			valid := make([]string, 0, len(spec))
			for key := range spec {
				valid = append(valid, key)
			}
			sort.Strings(valid)
			return nil, fmt.Errorf("valid keys are [%s]; received: %s", strings.Join(valid, ", "), k)
		}
		if !f.repeated {
			conv, err := f.convert(val)
			if err != nil {
				return nil, err
			}
			out[k] = conv
			continue
		}
		items, isList := val.([]any)
		if !isList {
			items = []any{val}
		}
		list := make([]any, 0, len(items))
		for _, it := range items {
			conv, err := f.convert(it)
			if err != nil {
				return nil, err
			}
			list = append(list, conv)
		}
		out[k] = list
	}
	return out, nil
}

func auditManagerParameter(v any, depth int) (any, error) {
	return auditManagerObject(v, map[string]auditManagerField{
		"name":           {convert: auditManagerString},
		"parameterValue": {convert: func(v any) (any, error) { return auditManagerParamValue(v, depth) }},
	})
}

func auditManagerParamValue(v any, depth int) (any, error) {
	spec := map[string]auditManagerField{
		"stringValue": {convert: auditManagerString},
		"boolValue":   {convert: auditManagerBool},
		"numberValue": {convert: auditManagerNumber},
		"stringListValue": {convert: func(v any) (any, error) {
			return auditManagerObject(v, map[string]auditManagerField{
				"values": {repeated: true, convert: auditManagerString},
			})
		}},
	}
	if depth < auditManagerMaxOneofDepth {
		spec["oneofValue"] = auditManagerField{convert: func(v any) (any, error) { return auditManagerParameter(v, depth+1) }}
	}
	return auditManagerObject(v, spec)
}

// auditManagerString converts a scalar to its string form, as ArgObject's
// value_type=str does after stringifying values.
func auditManagerString(v any) (any, error) {
	switch t := v.(type) {
	case string:
		return t, nil
	case bool, int, int64, float64:
		return auditManagerScalarString(t), nil
	}
	return nil, fmt.Errorf("expected a string, received: %v", v)
}

func auditManagerScalarString(v any) string {
	switch t := v.(type) {
	case bool:
		if t {
			return "True"
		}
		return "False"
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func auditManagerBool(v any) (any, error) {
	switch t := v.(type) {
	case bool:
		return t, nil
	case string:
		switch strings.ToLower(t) {
		case "true", "yes", "1":
			return true, nil
		case "false", "no", "0":
			return false, nil
		}
	}
	return nil, fmt.Errorf("Invalid flag value [%v], expected one of [true, yes, false, no]", v)
}

func auditManagerNumber(v any) (any, error) {
	switch t := v.(type) {
	case int:
		return float64(t), nil
	case int64:
		return float64(t), nil
	case float64:
		return t, nil
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f, nil
		}
	}
	return nil, fmt.Errorf("invalid float value: '%v'", v)
}
