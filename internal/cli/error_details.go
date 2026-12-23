package cli

import (
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// --- Error details, as gcloud-python renders them (#2299) ---
//
// gcloud-python appends a failed request's google.rpc.Status details to the
// error message: HttpException.__str__ formats '{message?}' +
// _DetailsFormat(), and calliope's _LogKnownError appends
// FormatStatusDetails(error_status) for a waiter.OperationError
// (googlecloudsdk/api_lib/util/exceptions.py, api_lib/util/waiter.py,
// calliope/exceptions.py). With core/parse_error_details true (the default)
// the details render as the LocalizedMessage messages, then the Help links,
// then the remaining details as YAML; with it false, all details render as
// YAML.

const (
	errorInfoSuffix        = "google.rpc.ErrorInfo"
	localizedMessageSuffix = "google.rpc.LocalizedMessage"
	helpSuffix             = "google.rpc.Help"
)

// operationError is a long-running operation that finished with an error:
// gcloud-python's waiter.OperationError. Its message is the operation's
// error.message, and status is the error (a google.rpc.Status) whose details
// formatCLIError renders after the message.
type operationError struct {
	message string
	status  map[string]any
}

func (e *operationError) Error() string {
	if e.message == "" {
		return "Operation failed."
	}
	return e.message
}

// newOperationError returns the error for an operation whose error field is
// status, any JSON-encodable google.rpc.Status (such as a generated client's
// *Status).
func newOperationError(status any) *operationError {
	e := &operationError{}
	data, err := json.Marshal(status)
	if err != nil {
		return e
	}
	e.status, _ = apitoolsNumbers(decodePyJSON(string(data))).(map[string]any)
	e.message, _ = e.status["message"].(string)
	return e
}

// apitoolsNumbers converts the integers in v that don't fit in an int64 to
// floats, as apitools does when it decodes a JSON value into a message (its
// JsonValue holds an int64 integer_value or a double_value).
func apitoolsNumbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if pyJSONIsInt(string(t)) {
			if _, err := strconv.ParseInt(string(t), 10, 64); err != nil {
				if f, err := t.Float64(); err == nil {
					return f
				}
			}
		}
	case []any:
		for i, item := range t {
			t[i] = apitoolsNumbers(item)
		}
	case map[string]any:
		for k, item := range t {
			t[k] = apitoolsNumbers(item)
		}
	}
	return v
}

// decodePyJSON decodes s as Python's json.loads does, keeping numbers as
// json.Number. It returns nil if s is not exactly one JSON value.
func decodePyJSON(s string) any {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil
	}
	return v
}

// formatStatusDetails is gcloud-python's FormatStatusDetails: status's
// details without the message, or "" if there are none.
func formatStatusDetails(status map[string]any, parse bool) string {
	if status == nil {
		return ""
	}
	return strings.TrimLeft(pyExpand(errorDetails(status, parse)), "\n")
}

// httpErrorDetails is the _DetailsFormat() part of gcloud-python's
// HttpException message for an HTTP error response body: "" or the details,
// each part preceded by a newline. It is not yet expanded (see pyExpand).
func httpErrorDetails(body string, parse bool) string {
	content, ok := decodePyJSON(body).(map[string]any)
	if !ok {
		return ""
	}
	status, ok := content["error"].(map[string]any)
	if !ok {
		return ""
	}
	return errorDetails(status, parse)
}

// errorDetails formats _DetailsFormat() for the error (google.rpc.Status)
// status.
func errorDetails(status map[string]any, parse bool) string {
	details, ok := status["details"]
	if !ok {
		details = []any{}
	}
	if !parse {
		return pyFormatField(details, nil)
	}
	return parsedErrorDetails(details)
}

// parsedErrorDetails is _DetailsFormat() with core/parse_error_details:
// '{type_details.LocalizedMessage:value(message.list(separator="\n"))?\n{?}}'
// '{type_details.Help:value(links.flatten(show="values",separator="\n"))?\n{?}}'
// '{unparsed_details?\n{?}}'. Like HttpErrorPayload, it renders nothing
// further once the details stop being indexable: type_details needs every
// detail to be an object, and unparsed_details also needs every "@type" to
// be a string.
func parsedErrorDetails(details any) string {
	list, ok := details.([]any)
	if !ok {
		return ""
	}
	items := make([]map[string]any, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return ""
		}
		// _ExtractViolations and _ExtractFieldViolations call .get on
		// each violation.
		for _, k := range []string{"violations", "fieldViolations"} {
			vs, _ := m[k].([]any)
			for _, v := range vs {
				if _, ok := v.(map[string]any); !ok {
					return ""
				}
			}
		}
		items = append(items, m)
	}

	typeDetails := map[string][]any{}
	for _, m := range items {
		t := m["@type"]
		if !pyTruthy(t) {
			continue
		}
		s, ok := t.(string)
		if !ok {
			return ""
		}
		suffix := s[strings.LastIndexByte(s, '.')+1:]
		typeDetails[suffix] = append(typeDetails[suffix], m)
	}

	var b strings.Builder
	if l := typeDetails["LocalizedMessage"]; len(l) > 0 {
		b.WriteString(pyFormatField(l, func(v any) string {
			return pyStr(pyTransformList(pyGetListKey(pyProjectNulls(v).([]any), "message"), "\n"))
		}))
	}
	if l := typeDetails["Help"]; len(l) > 0 {
		b.WriteString(pyFormatField(l, func(v any) string {
			return pyStr(pyTransformFlattenValues(pyGetListKey(pyProjectNulls(v).([]any), "links"), "\n"))
		}))
	}
	if unparsed, ok := unparsedErrorDetails(items); ok {
		b.WriteString(pyFormatField(unparsed, nil))
	}
	return b.String()
}

// unparsedErrorDetails is HttpErrorPayload.unparsed_details: the details
// other than LocalizedMessage and Help. ok is false where gcloud-python fails
// to compute it (a "@type" that is not a string, or an ErrorInfo domain it
// cannot index).
func unparsedErrorDetails(items []map[string]any) ([]any, bool) {
	for _, m := range items {
		t, ok := m["@type"].(string)
		if !ok {
			return nil, false
		}
		if strings.HasSuffix(t, errorInfoSuffix) {
			switch m["domain"].(type) {
			case map[string]any, []any:
				if pyTruthy(m["domain"]) {
					return nil, false
				}
			}
		}
	}
	unparsed := []any{}
	for _, m := range items {
		t := m["@type"].(string)
		suffix := t[strings.LastIndexByte(t, '/')+1:]
		if suffix != localizedMessageSuffix && suffix != helpSuffix {
			unparsed = append(unparsed, m)
		}
	}
	return unparsed, true
}

// pyFormatField is FormattableErrorPayload.get_field for '{NAME:PRINTER?\n{?}}'
// with value v: "" for an empty value, else a newline and v printed by
// printer (or, when printer is nil, as a string or number, else as YAML),
// stripped.
func pyFormatField(v any, printer func(any) string) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		if t == "" {
			return ""
		}
	case []any:
		if len(t) == 0 {
			return ""
		}
	case map[string]any:
		if len(t) == 0 {
			return ""
		}
	}
	var s string
	switch {
	case printer != nil:
		s = pyStrip(printer(v))
	case isPyScalar(v):
		s = pyStr(v)
	default:
		s = pyStrip(emitRuamelYAML(v))
	}
	return "\n" + s
}

func isPyScalar(v any) bool {
	switch v.(type) {
	case string, bool, json.Number, float64:
		return true
	}
	return false
}

// pyGetListKey is resource_property.Get(list, [key]) for a list of objects,
// as the value printer projects "key" from a list resource: the "value" of a
// {"key": key, "value": ...} metadata item; else, if the first item has key,
// every item's key (nil where missing); else the truthy values of key, or nil
// if there are none.
func pyGetListKey(list []any, key string) any {
	for _, item := range list {
		m, _ := item.(map[string]any)
		if k, ok := m["key"].(string); ok && k == key {
			if v := m["value"]; v != nil {
				return v
			}
			break
		}
	}
	first, _ := list[0].(map[string]any)
	if _, ok := first[key]; ok {
		out := make([]any, len(list))
		for i, item := range list {
			m, _ := item.(map[string]any)
			out[i] = m[key]
		}
		return out
	}
	var out []any
	for _, item := range list {
		m, _ := item.(map[string]any)
		if v := m[key]; pyTruthy(v) {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// pyTransformList is resource_transform.TransformList(r, separator=sep).
func pyTransformList(r any, sep string) any {
	switch t := r.(type) {
	case map[string]any:
		parts := make([]string, 0, len(t))
		for _, k := range sortedPyKeys(t) {
			parts = append(parts, k+"="+pyStr(t[k]))
		}
		return strings.Join(parts, sep)
	case []any:
		parts := make([]string, len(t))
		for i, v := range t {
			parts[i] = pyStr(v)
		}
		return strings.Join(parts, sep)
	}
	if pyTruthy(r) {
		return r
	}
	return ""
}

// pyTransformFlattenValues is resource_transform.TransformFlatten(r,
// show="values", separator=sep).
func pyTransformFlattenValues(r any, sep string) any {
	if m, ok := r.(map[string]any); ok {
		parts := make([]string, 0, len(m))
		for _, k := range sortedPyKeys(m) {
			parts = append(parts, pyStr(pyTransformFlattenValues(m[k], sep)))
		}
		r = strings.Join(parts, sep)
	}
	if l, ok := r.([]any); ok && len(l) > 0 {
		items := l
		switch l[0].(type) {
		case map[string]any, []any:
			items = make([]any, len(l))
			for i, v := range l {
				items[i] = pyTransformFlattenValues(v, sep)
			}
		}
		parts := make([]string, len(items))
		for i, v := range items {
			parts[i] = pyStr(v)
		}
		return strings.Join(parts, sep)
	}
	if pyTruthy(r) {
		return r
	}
	return ""
}

func sortedPyKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// pyTruthy is Python's bool(v) for a decoded JSON value.
func pyTruthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case json.Number:
		f, err := t.Float64()
		return err != nil || f != 0
	case float64:
		return t != 0
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	}
	return true
}

// pyJSONIsInt reports whether Python's json module decodes the number n as
// an int rather than a float.
func pyJSONIsInt(n string) bool {
	return !strings.ContainsAny(n, ".eE")
}

// pyStr is Python's str(v) for a decoded JSON value. Objects print with
// sorted keys, since Go maps don't keep the JSON key order.
func pyStr(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	case json.Number:
		if pyJSONIsInt(string(t)) {
			if i, ok := new(big.Int).SetString(string(t), 10); ok {
				return i.String()
			}
			return string(t)
		}
		f, err := t.Float64()
		if err != nil {
			return string(t)
		}
		return pyFloatRepr(f)
	case float64:
		return pyFloatRepr(t)
	case []any:
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = pyValueRepr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		parts := make([]string, 0, len(t))
		for _, k := range sortedPyKeys(t) {
			parts = append(parts, pyValueRepr(k)+": "+pyValueRepr(t[k]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return ""
}

// pyValueRepr is Python's repr(v) for a decoded JSON value.
func pyValueRepr(v any) string {
	s, ok := v.(string)
	if !ok {
		return pyStr(v)
	}
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteRune(quote)
	for _, r := range s {
		switch {
		case r == quote || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case unicode.IsPrint(r):
			b.WriteRune(r)
		case r <= 0xff:
			b.WriteString(`\x` + leftPadHex(r, 2))
		case r <= 0xffff:
			b.WriteString(`\u` + leftPadHex(r, 4))
		default:
			b.WriteString(`\U` + leftPadHex(r, 8))
		}
	}
	b.WriteRune(quote)
	return b.String()
}

func leftPadHex(r rune, width int) string {
	h := strconv.FormatInt(int64(r), 16)
	return strings.Repeat("0", width-len(h)) + h
}

// pyStrip is Python's str.strip().
func pyStrip(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
	})
}

// pyExpand is api_lib/util/exceptions._Expand, which HttpException applies
// to its whole formatted message: it turns the "~C~", "~E~", "~L~" and "~R~"
// escapes back into ":", "~", "{" and "}" and drops any other "~X~".
func pyExpand(s string) string {
	rs := []rune(s)
	var b strings.Builder
	n := 0
	for i := 0; i < len(rs); {
		c := rs[i]
		i++
		if c == '~' && i+1 < len(rs) && rs[i+1] == '~' {
			c = rs[i]
			i += 2
			switch {
			case c == 'L':
				if n > 0 {
					b.WriteString("~L")
				} else {
					b.WriteByte('{')
				}
				n++
			case c == 'R':
				n--
				if n > 0 {
					b.WriteString("~R")
				} else {
					b.WriteByte('}')
				}
			case n > 0:
				b.WriteString(string(rs[i-3 : i]))
			case c == 'C':
				b.WriteByte(':')
			case c == 'E':
				b.WriteByte('~')
			}
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// parseErrorDetails reports whether the core/parse_error_details property
// (default true) is set.
func (inv *invocation) parseErrorDetails() bool {
	v, err := inv.env.Property("core", "parse_error_details")
	if err != nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "0", "false", "off", "no", "n":
		return false
	}
	return true
}

// pySerializeError is yaml_command_translator.SerializeError: the error
// Status as json.dumps(..., indent=2, sort_keys=True, separators=(',', ': ')).
func pySerializeError(status map[string]any) string {
	var b strings.Builder
	writePyJSON(&b, status, 0, true)
	return b.String()
}

// writePyJSON writes v as Python's json.dumps does with indent=2,
// sort_keys=True, separators=(',', ': ') and ensure_ascii=ensureASCII.
func writePyJSON(b *strings.Builder, v any, level int, ensureASCII bool) {
	pad := func(n int) string { return "\n" + strings.Repeat("  ", n) }
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(t))
	case string:
		b.WriteString(pyJSONString(t, ensureASCII))
	case json.Number, float64:
		b.WriteString(pyStr(t))
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(pad(level + 1))
			writePyJSON(b, item, level+1, ensureASCII)
		}
		b.WriteString(pad(level) + "]")
	case map[string]any:
		if len(t) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, k := range sortedPyKeys(t) {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(pad(level+1) + pyJSONString(k, ensureASCII) + ": ")
			writePyJSON(b, t[k], level+1, ensureASCII)
		}
		b.WriteString(pad(level) + "}")
	default:
		b.WriteString("null")
	}
}

// pyJSONString is Python json's string encoding, with ensure_ascii when
// ensureASCII is set.
func pyJSONString(s string, ensureASCII bool) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r >= 0x20 && r <= 0x7e, !ensureASCII && r >= 0x20:
			b.WriteRune(r)
		case r > 0xffff:
			r -= 0x10000
			b.WriteString(`\u` + leftPadHex(0xd800+(r>>10), 4) + `\u` + leftPadHex(0xdc00+(r&0x3ff), 4))
		default:
			b.WriteString(`\u` + leftPadHex(r, 4))
		}
	}
	b.WriteByte('"')
	return b.String()
}
