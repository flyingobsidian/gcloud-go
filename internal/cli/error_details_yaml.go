package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// --- gcloud-python's default (yaml) resource printer, as ruamel emits it ---
//
// emitRuamelYAML renders a JSON-like value (maps, slices, strings, bools,
// json.Number, float64, nil) the way gcloud-python's YamlPrinter does when
// HttpException formats error details: block style, indent 2, sequences at
// their parent key's indent, sorted keys, strings containing a newline as
// literal blocks ("|-"), and plain, single- and double-quoted scalars folded
// at 80 columns (ruamel's best_width). It ports the scalar analysis and
// writers of ruamel.yaml's Emitter (analyze_scalar, choose_scalar_style,
// write_plain, write_single_quoted, write_double_quoted, write_literal).

// ruamelBestWidth is ruamel's default best_width.
const ruamelBestWidth = 80

type ruamelEmitter struct {
	// implicit matches plain scalars that would resolve to a non-string.
	implicit *regexp.Regexp
	b        strings.Builder
	col      int // current column in runes, as ruamel counts len(data)
	// openEnded is set right after a "|+" literal block, which, at the
	// end of the document, ruamel follows with a "..." line.
	openEnded bool
}

// emitRuamelYAML returns v as gcloud-python's yaml printer prints a single
// resource, including the trailing newline.
func emitRuamelYAML(v any) string {
	v = pyProjectNulls(v)
	e := &ruamelEmitter{implicit: pyYAMLImplicit()}
	switch {
	case isRuamelMap(v):
		m := ruamelMap(v)
		if len(m) == 0 {
			e.write("{}")
			break
		}
		e.mapping(m, 0, false)
	case isRuamelList(v):
		l := ruamelList(v)
		if len(l) == 0 {
			e.write("[]")
			break
		}
		e.sequence(l, 0, false)
	default:
		e.scalar(v, 0, false)
	}
	e.endLine()
	if e.openEnded {
		e.write("...\n")
	}
	return e.b.String()
}

// pyProjectNulls applies what gcloud's resource projector does to nulls
// before printing: a list drops its trailing nulls, and becomes null if
// every item is null. Objects keep their null values.
func pyProjectNulls(v any) any {
	switch t := v.(type) {
	case []any:
		if len(t) == 0 {
			return t
		}
		out := make([]any, len(t))
		last := -1
		for i, item := range t {
			out[i] = pyProjectNulls(item)
			if out[i] != nil {
				last = i
			}
		}
		if last < 0 {
			return nil
		}
		return out[:last+1]
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, item := range t {
			out[k] = pyProjectNulls(item)
		}
		return out
	}
	return v
}

func (e *ruamelEmitter) write(s string) {
	e.openEnded = false
	e.b.WriteString(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		e.col = utf8.RuneCountInString(s[i+1:])
		return
	}
	e.col += utf8.RuneCountInString(s)
}

// endLine starts a new line unless the current one is empty.
func (e *ruamelEmitter) endLine() {
	if e.col > 0 {
		e.write("\n")
	}
}

// writeIndent is ruamel's write_indent for a continuation line: a line break
// then indent spaces.
func (e *ruamelEmitter) writeIndent(indent int) {
	e.write("\n" + strings.Repeat(" ", indent))
}

func isRuamelMap(v any) bool  { _, ok := v.(map[string]any); return ok }
func isRuamelList(v any) bool { _, ok := v.([]any); return ok }
func ruamelMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}
func ruamelList(v any) []any {
	l, _ := v.([]any)
	return l
}

// mapping writes m's entries with keys at column indent; inline means the
// first key continues the current line (after "- ").
func (e *ruamelEmitter) mapping(m map[string]any, indent int, inline bool) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		if !(inline && i == 0) {
			e.endLine()
			e.write(strings.Repeat(" ", indent))
		}
		if !ruamelSimpleKey(k) {
			// "? KEY" then ": VALUE" on the next line.
			e.write("? ")
			e.str(k, e.stringStyle(k, false, false), indent+2, true)
			e.endLine()
			e.write(strings.Repeat(" ", indent) + ":")
			e.child(m[k], indent, true)
			continue
		}
		e.key(k)
		e.write(":")
		e.child(m[k], indent, false)
	}
}

// ruamelSimpleKey is ruamel's check_simple_key for a string key: shorter
// than 128 characters, not empty and without line breaks. Other keys are
// written as "? KEY" complex keys.
func ruamelSimpleKey(k string) bool {
	a := analyzeRuamelScalar(k)
	return utf8.RuneCountInString(k) < 128 && !a.empty && !a.multiline
}

// sequence writes l's items as "- " entries with the dash at column indent.
func (e *ruamelEmitter) sequence(l []any, indent int, inline bool) {
	for i, item := range l {
		if !(inline && i == 0) {
			e.endLine()
			e.write(strings.Repeat(" ", indent))
		}
		e.write("-")
		e.child(item, indent, true)
	}
}

// child writes v after "key:" (afterDash false) or "-" (afterDash true),
// where indent is the column of that key or dash.
func (e *ruamelEmitter) child(v any, indent int, afterDash bool) {
	switch {
	case isRuamelMap(v):
		m := ruamelMap(v)
		if len(m) == 0 {
			e.write(" {}")
			return
		}
		if afterDash {
			e.write(" ")
			e.mapping(m, indent+2, true)
			return
		}
		e.mapping(m, indent+2, false)
	case isRuamelList(v):
		l := ruamelList(v)
		if len(l) == 0 {
			e.write(" []")
			return
		}
		if afterDash {
			e.write(" ")
			e.sequence(l, indent+2, true)
			return
		}
		e.sequence(l, indent, false)
	default:
		e.write(" ")
		e.scalar(v, indent+2, true)
	}
}

// key writes a simple mapping key: never folded, never a literal block.
func (e *ruamelEmitter) key(k string) {
	e.str(k, e.stringStyle(k, false, true), 0, false)
}

// str writes s in style (see stringStyle) starting at the current
// column; indent is the column of its continuation lines.
func (e *ruamelEmitter) str(s string, style rune, indent int, split bool) {
	switch style {
	case '|':
		e.literal(s, indent)
	case '"':
		e.doubleQuoted(s, indent, split)
	case '\'':
		e.singleQuoted(s, indent, split)
	default:
		e.plain(s, indent, split)
	}
}

// scalar writes a non-key scalar starting at the current column; indent is
// the column of its continuation lines.
func (e *ruamelEmitter) scalar(v any, indent int, split bool) {
	switch t := v.(type) {
	case nil:
		e.write("null")
	case bool:
		e.write(strconv.FormatBool(t))
	case json.Number:
		if pyJSONIsInt(string(t)) {
			e.write(string(t))
			return
		}
		f, err := t.Float64()
		if err != nil {
			e.write(string(t))
			return
		}
		e.write(pyTransformFloat(f))
	case float64:
		e.write(pyTransformFloat(t))
	case string:
		e.str(t, e.stringStyle(t, true, false), indent, split)
	default:
		e.write(fmt.Sprint(t))
	}
}

// ruamelWhitespace is the set ruamel's analyze_scalar treats as whitespace
// around indicators.
func ruamelWhitespace(r rune) bool {
	return strings.ContainsRune("\x00 \t\r\n\u0085\u2028\u2029", r)
}

func ruamelLineBreak(r rune) bool {
	return r == '\n' || r == '\u0085' || r == '\u2028' || r == '\u2029'
}

// ruamelPrintable reports whether ruamel writes r unescaped with
// allow_unicode (and unicode_supplementary) set.
func ruamelPrintable(r rune) bool {
	if r == '\n' || (r >= 0x20 && r <= 0x7e) {
		return true
	}
	if r == 0xfeff {
		return false
	}
	return r == 0x85 || (r >= 0xa0 && r <= 0xd7ff) || (r >= 0xe000 && r <= 0xfffd) ||
		(r >= 0x10000 && r <= 0x10ffff)
}

type ruamelAnalysis struct {
	empty, multiline                 bool
	allowBlockPlain, allowSingleQuot bool
}

// analyzeRuamelScalar ports the parts of ruamel's Emitter.analyze_scalar
// that block-style output depends on.
func analyzeRuamelScalar(s string) ruamelAnalysis {
	if s == "" {
		return ruamelAnalysis{empty: true, allowBlockPlain: true, allowSingleQuot: true}
	}
	rs := []rune(s)
	n := len(rs)
	var blockIndicators, lineBreaks, special bool
	var leadingSpace, leadingBreak, trailingSpace, trailingBreak, breakSpace, spaceBreak bool
	if strings.HasPrefix(s, "---") || strings.HasPrefix(s, "...") {
		blockIndicators = true
	}
	precededByWS := true
	followedByWS := n == 1 || ruamelWhitespace(rs[1])
	previousSpace, previousBreak := false, false
	for i, ch := range rs {
		if i == 0 {
			if strings.ContainsRune("#,[]{}&*!|>'\"%@`", ch) {
				blockIndicators = true
			}
			if (ch == '?' || ch == ':') && followedByWS {
				blockIndicators = true
			}
			if ch == '-' && followedByWS {
				blockIndicators = true
			}
		} else {
			if ch == ':' && followedByWS {
				blockIndicators = true
			}
			if ch == '#' && precededByWS {
				blockIndicators = true
			}
		}
		if ruamelLineBreak(ch) {
			lineBreaks = true
		}
		if !ruamelPrintable(ch) {
			special = true
		}
		switch {
		case ch == ' ':
			if i == 0 {
				leadingSpace = true
			}
			if i == n-1 {
				trailingSpace = true
			}
			if previousBreak {
				breakSpace = true
			}
			previousSpace, previousBreak = true, false
		case ruamelLineBreak(ch):
			if i == 0 {
				leadingBreak = true
			}
			if i == n-1 {
				trailingBreak = true
			}
			if previousSpace {
				spaceBreak = true
			}
			previousSpace, previousBreak = false, true
		default:
			previousSpace, previousBreak = false, false
		}
		precededByWS = ruamelWhitespace(ch)
		followedByWS = i+2 >= n || ruamelWhitespace(rs[i+2])
	}
	a := ruamelAnalysis{multiline: lineBreaks, allowBlockPlain: true, allowSingleQuot: true}
	if leadingSpace || leadingBreak || trailingSpace || trailingBreak {
		a.allowBlockPlain = false
	}
	if breakSpace {
		a.allowBlockPlain, a.allowSingleQuot = false, false
	}
	if special || spaceBreak {
		a.allowBlockPlain, a.allowSingleQuot = false, false
	}
	if lineBreaks || blockIndicators {
		a.allowBlockPlain = false
	}
	return a
}

// stringStyle is ruamel's choose_scalar_style for a string in block
// context: 0 (plain), '\”, '"' or '|'. gcloud's YamlPrinter makes values
// (literal) containing "\n" literal blocks, but not keys; simpleKey is a
// key written without "? ".
func (e *ruamelEmitter) stringStyle(s string, literal, simpleKey bool) rune {
	if literal && strings.Contains(s, "\n") {
		return '|'
	}
	a := analyzeRuamelScalar(s)
	implicit := !e.implicit.MatchString(s) && s != ""
	if implicit && !(simpleKey && (a.empty || a.multiline)) && a.allowBlockPlain {
		return 0
	}
	if strings.Contains(s, "'") || strings.Contains(s, "\n") {
		return '"'
	}
	if a.allowSingleQuot && !(simpleKey && a.multiline) {
		return '\''
	}
	return '"'
}

// plain is ruamel's write_plain for a scalar without line breaks.
func (e *ruamelEmitter) plain(s string, indent int, split bool) {
	rs := []rune(s)
	spaces := false
	start := 0
	for end := 0; end <= len(rs); end++ {
		var ch rune = -1
		if end < len(rs) {
			ch = rs[end]
		}
		if spaces {
			if ch != ' ' {
				if start+1 == end && e.col > ruamelBestWidth && split {
					e.writeIndent(indent)
				} else {
					e.write(string(rs[start:end]))
				}
				start = end
			}
		} else if ch == -1 || ch == ' ' {
			e.write(string(rs[start:end]))
			start = end
		}
		if ch != -1 {
			spaces = ch == ' '
		}
	}
}

// singleQuoted is ruamel's write_single_quoted for a scalar without line
// breaks.
func (e *ruamelEmitter) singleQuoted(s string, indent int, split bool) {
	e.write("'")
	rs := []rune(s)
	spaces := false
	start := 0
	for end := 0; end <= len(rs); end++ {
		var ch rune = -1
		if end < len(rs) {
			ch = rs[end]
		}
		if spaces {
			if ch != ' ' {
				if start+1 == end && e.col > ruamelBestWidth && split && start != 0 && end != len(rs) {
					e.writeIndent(indent)
				} else {
					e.write(string(rs[start:end]))
				}
				start = end
			}
		} else if ch == -1 || ch == ' ' || ch == '\'' {
			if start < end {
				e.write(string(rs[start:end]))
				start = end
			}
		}
		if ch == '\'' {
			e.write("''")
			start = end + 1
		}
		if ch != -1 {
			spaces = ch == ' '
		}
	}
	e.write("'")
}

// ruamelEscape returns ruamel's double-quoted escape letter for r, if any.
func ruamelEscape(r rune) (string, bool) {
	const runes = "\x00\x07\x08\x09\x0a\x0b\x0c\x0d\x1b\"\\\u0085\u00a0\u2028\u2029"
	const letters = "0abtnvfre\"\\N_LP"
	if i := strings.IndexRune(runes, r); i >= 0 {
		return string([]rune(letters)[len([]rune(runes[:i]))]), true
	}
	return "", false
}

// doubleQuoted is ruamel's write_double_quoted.
func (e *ruamelEmitter) doubleQuoted(s string, indent int, split bool) {
	e.write("\"")
	rs := []rune(s)
	slice := func(a, b int) string {
		if a >= b {
			return ""
		}
		return string(rs[a:b])
	}
	start := 0
	for end := 0; end <= len(rs); end++ {
		var ch rune = -1
		if end < len(rs) {
			ch = rs[end]
		}
		if ch == -1 || strings.ContainsRune("\"\\\u0085\u2028\u2029\ufeff", ch) ||
			!((ch >= 0x20 && ch <= 0x7e) || (ch >= 0xa0 && ch <= 0xd7ff) || (ch >= 0xe000 && ch <= 0xfffd)) {
			if start < end {
				e.write(slice(start, end))
				start = end
			}
			if ch != -1 {
				var data string
				switch r, ok := ruamelEscape(ch); {
				case ok:
					data = "\\" + r
				case ch <= 0xff:
					data = fmt.Sprintf("\\x%02X", ch)
				case ch <= 0xffff:
					data = fmt.Sprintf("\\u%04X", ch)
				default:
					data = fmt.Sprintf("\\U%08X", ch)
				}
				e.write(data)
				start = end + 1
			}
		}
		if end > 0 && end < len(rs)-1 && (ch == ' ' || start >= end) &&
			e.col+(end-start) > ruamelBestWidth && split {
			data := slice(start, end) + "\\"
			if start < end {
				start = end
			}
			e.write(data)
			e.writeIndent(indent)
			if rs[start] == ' ' {
				e.write("\\")
			}
		}
	}
	e.write("\"")
}

// literal is ruamel's write_literal: a "|" block with chomping and, for text
// starting with a space or line break, an indentation indicator.
func (e *ruamelEmitter) literal(s string, indent int) {
	rs := []rune(s)
	hints := ""
	if ruamelLineBreak(rs[0]) || rs[0] == ' ' {
		hints = "2"
	}
	switch {
	case !ruamelLineBreak(rs[len(rs)-1]):
		hints += "-"
	case len(rs) == 1 || ruamelLineBreak(rs[len(rs)-2]):
		hints += "+"
	}
	e.write("|" + hints + "\n")
	pad := strings.Repeat(" ", indent)
	breaks := true
	start := 0
	for end := 0; end <= len(rs); end++ {
		var ch rune = -1
		if end < len(rs) {
			ch = rs[end]
		}
		if breaks {
			if ch == -1 || !ruamelLineBreak(ch) {
				for _, br := range rs[start:end] {
					if br == '\n' {
						e.write("\n")
					} else {
						e.write(string(br))
					}
				}
				if ch != -1 {
					e.write(pad)
				}
				start = end
			}
		} else if ch == -1 || ruamelLineBreak(ch) {
			e.write(string(rs[start:end]))
			if ch == -1 {
				e.write("\n")
			}
			start = end
		}
		if ch != -1 {
			breaks = ruamelLineBreak(ch)
		}
	}
	e.openEnded = strings.HasSuffix(hints, "+")
}
