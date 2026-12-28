package cli

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"google.golang.org/api/googleapi"
)

// --- Python and apitools text representations of decoded JSON (#2301) ---
//
// Some gcloud-python operation errors embed the operation's error (a
// google.rpc.Status) in the message as pprint.pformat of its dict, or as the
// apitools message repr. These helpers reproduce that text.

// pyPformat is Python's pprint.pformat(v) (width 80, indent 1, sorted dict
// keys) for a decoded JSON value.
func pyPformat(v any) string {
	var b strings.Builder
	pyPformatValue(&b, v, 0, 0, 0)
	return b.String()
}

const pyPformatWidth = 80

// pyPformatValue is PrettyPrinter._format.
func pyPformatValue(b *strings.Builder, v any, indent, allowance, level int) {
	rep := pyValueRepr(v)
	if utf8.RuneCountInString(rep) > pyPformatWidth-indent-allowance {
		switch t := v.(type) {
		case map[string]any:
			pyPformatDict(b, t, indent, allowance, level+1)
			return
		case []any:
			pyPformatList(b, t, indent, allowance, level+1)
			return
		case string:
			pyPformatStr(b, t, rep, indent, allowance, level+1)
			return
		}
	}
	b.WriteString(rep)
}

// pyPformatDict is PrettyPrinter._pprint_dict with _format_dict_items.
func pyPformatDict(b *strings.Builder, m map[string]any, indent, allowance, level int) {
	b.WriteByte('{')
	indent++
	allowance++
	keys := sortedPyKeys(m)
	for i, k := range keys {
		last := i == len(keys)-1
		rep := pyValueRepr(k)
		b.WriteString(rep)
		b.WriteString(": ")
		a := 1
		if last {
			a = allowance
		}
		pyPformatValue(b, m[k], indent+utf8.RuneCountInString(rep)+2, a, level)
		if !last {
			b.WriteString(",\n" + strings.Repeat(" ", indent))
		}
	}
	b.WriteByte('}')
}

// pyPformatList is PrettyPrinter._pprint_list with _format_items.
func pyPformatList(b *strings.Builder, l []any, indent, allowance, level int) {
	b.WriteByte('[')
	indent++
	allowance++
	for i, item := range l {
		last := i == len(l)-1
		if i > 0 {
			b.WriteString(",\n" + strings.Repeat(" ", indent))
		}
		a := 1
		if last {
			a = allowance
		}
		pyPformatValue(b, item, indent, a, level)
	}
	b.WriteByte(']')
}

// pyPformatStr is PrettyPrinter._pprint_str: s split into adjacent string
// literals at line ends and, where a line is too long, after whitespace.
func pyPformatStr(b *strings.Builder, s, rep string, indent, allowance, level int) {
	if s == "" {
		b.WriteString(rep)
		return
	}
	if level == 1 {
		indent++
		allowance++
	}
	width := func(s string) int { return utf8.RuneCountInString(pyValueRepr(s)) }
	var chunks []string
	lines := pySplitLines(s)
	maxWidth1, maxWidth := pyPformatWidth-indent, pyPformatWidth-indent
	for i, line := range lines {
		lastLine := i == len(lines)-1
		if lastLine {
			maxWidth1 -= allowance
		}
		if width(line) <= maxWidth1 {
			chunks = append(chunks, pyValueRepr(line))
			continue
		}
		parts := pySpaceParts(line)
		maxWidth2 := maxWidth
		current := ""
		for j, part := range parts {
			candidate := current + part
			if j == len(parts)-1 && lastLine {
				maxWidth2 -= allowance
			}
			if width(candidate) > maxWidth2 {
				if current != "" {
					chunks = append(chunks, pyValueRepr(current))
				}
				current = part
			} else {
				current = candidate
			}
		}
		if current != "" {
			chunks = append(chunks, pyValueRepr(current))
		}
	}
	if len(chunks) == 1 {
		b.WriteString(rep)
		return
	}
	if level == 1 {
		b.WriteByte('(')
	}
	for i, c := range chunks {
		if i > 0 {
			b.WriteString("\n" + strings.Repeat(" ", indent))
		}
		b.WriteString(c)
	}
	if level == 1 {
		b.WriteByte(')')
	}
}

// pySplitLines is Python's str.splitlines(True).
func pySplitLines(s string) []string {
	var lines []string
	rs := []rune(s)
	start := 0
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '\r':
			if i+1 < len(rs) && rs[i+1] == '\n' {
				i++
			}
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		default:
			continue
		}
		lines = append(lines, string(rs[start:i+1]))
		start = i + 1
	}
	if start < len(rs) {
		lines = append(lines, string(rs[start:]))
	}
	return lines
}

// pySpaceParts is re.findall(r'\S*\s*', s) without its final empty match:
// s as alternating runs of non-whitespace followed by whitespace.
func pySpaceParts(s string) []string {
	var parts []string
	rs := []rune(s)
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && !pyIsSpace(rs[j]) {
			j++
		}
		for j < len(rs) && pyIsSpace(rs[j]) {
			j++
		}
		parts = append(parts, string(rs[i:j]))
		i = j
	}
	return parts
}

// pyIsSpace is Python's str.isspace() for one character.
func pyIsSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// pyJSONDumps is Python's json.dumps(v, indent=2, sort_keys=True,
// separators=(',', ': '), ensure_ascii=ensureASCII).
func pyJSONDumps(v any, ensureASCII bool) string {
	var b strings.Builder
	writePyJSON(&b, v, 0, ensureASCII)
	return b.String()
}

// --- apitools message repr ---

// pyOrderedObject is a JSON object with its keys in document order, as
// apitools keeps them in a JsonObject or an additionalProperties list.
type pyOrderedObject []pyOrderedMember

type pyOrderedMember struct {
	key   string
	value any
}

// decodeOrderedJSON decodes data keeping each object's key order: objects
// decode as pyOrderedObject, arrays as []any and numbers as json.Number.
func decodeOrderedJSON(data []byte) (any, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	v, err := decodeOrderedValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing data after JSON value")
	}
	return v, nil
}

func decodeOrderedValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		obj := pyOrderedObject{}
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := decodeOrderedValue(dec)
			if err != nil {
				return nil, err
			}
			obj = obj.set(kt.(string), v)
		}
		_, err := dec.Token()
		return obj, err
	case json.Delim('['):
		arr := []any{}
		for dec.More() {
			v, err := decodeOrderedValue(dec)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		_, err := dec.Token()
		return arr, err
	}
	return tok, nil
}

// set is a Python dict assignment: a repeated key keeps its first position
// and takes the last value, as json.loads does.
func (o pyOrderedObject) set(key string, v any) pyOrderedObject {
	for i := range o {
		if o[i].key == key {
			o[i].value = v
			return o
		}
	}
	return append(o, pyOrderedMember{key, v})
}

// apitoolsStatusRepr is repr() of an apitools google.rpc.Status message
// with the given fields; code 0 and an empty message are taken as unset.
func apitoolsStatusRepr(code int64, message string, details []googleapi.RawMessage) string {
	var b strings.Builder
	b.WriteString("<Status")
	if code != 0 {
		b.WriteString("\n code: " + strconv.FormatInt(code, 10))
	}
	b.WriteString("\n details: " + apitoolsDetailsRepr(details))
	if message != "" {
		b.WriteString("\n message: " + pyValueRepr(message))
	}
	b.WriteByte('>')
	return b.String()
}

// apitoolsDetailsRepr is repr() of an apitools Status's details: a list of
// DetailsValueListEntry messages, each an object's members as
// additionalProperties.
func apitoolsDetailsRepr(details []googleapi.RawMessage) string {
	entries := make([]string, len(details))
	for i, d := range details {
		v, err := decodeOrderedJSON(d)
		obj, ok := v.(pyOrderedObject)
		if err != nil || !ok {
			obj = pyOrderedObject{}
		}
		props := make([]string, len(obj))
		for j, m := range obj {
			props[j] = "<AdditionalProperty\n key: " + pyValueRepr(m.key) +
				"\n value: " + apitoolsJSONValueRepr(m.value) + ">"
		}
		entries[i] = "<DetailsValueListEntry\n additionalProperties: [" + strings.Join(props, ", ") + "]>"
	}
	return "[" + strings.Join(entries, ", ") + "]"
}

// apitoolsJSONValueRepr is repr() of the apitools JsonValue for v (see
// extra_types._PythonValueToJsonValue).
func apitoolsJSONValueRepr(v any) string {
	var field string
	switch t := v.(type) {
	case nil:
		field = "is_null: True"
	case bool:
		field = "boolean_value: " + pyStr(t)
	case string:
		field = "string_value: " + pyValueRepr(t)
	case json.Number:
		if n, ok := apitoolsInt(t); ok {
			field = "integer_value: " + strconv.FormatInt(n, 10)
		} else {
			f, _ := t.Float64()
			field = "double_value: " + pyFloatRepr(f)
		}
	case pyOrderedObject:
		props := make([]string, len(t))
		for i, m := range t {
			props[i] = "<Property\n key: " + pyValueRepr(m.key) + "\n value: " + apitoolsJSONValueRepr(m.value) + ">"
		}
		field = "object_value: <JsonObject\n properties: [" + strings.Join(props, ", ") + "]>"
	case []any:
		items := make([]string, len(t))
		for i, item := range t {
			items[i] = apitoolsJSONValueRepr(item)
		}
		field = "array_value: <JsonArray\n entries: [" + strings.Join(items, ", ") + "]>"
	}
	return "<JsonValue\n " + field + ">"
}

// apitoolsInt reports whether apitools keeps the JSON number n as an
// integer_value: Python's json decodes it as an int strictly between
// -2**63 and 2**63.
func apitoolsInt(n json.Number) (int64, bool) {
	if !pyJSONIsInt(string(n)) {
		return 0, false
	}
	i, err := strconv.ParseInt(string(n), 10, 64)
	if err != nil || i == -1<<63 {
		return 0, false
	}
	return i, true
}
