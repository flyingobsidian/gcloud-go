package gfilter

import (
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// TermRewriter rewrites one <key op operand> term into a server-side filter
// expression. It returns "" when the term cannot be evaluated by the server,
// which leaves it to the client-side filter.
type TermRewriter func(key, op, operand string) string

// Rewrite splits a --filter expression into a client-side (frontend) and a
// server-side (backend) part, as gcloud-python's
// core/resource/resource_expr_rewrite.Backend.Rewrite does:
//
//   - ("", backend): the server evaluates the whole expression;
//   - (expr, backend): the server narrows the results with backend and the
//     client applies the original expression to them;
//   - (expr, ""): the client applies the original expression.
//
// NOT, AND and OR are rewritten to OnePlatform syntax; x AND <unsupported>
// rewrites to x, while x OR <unsupported> and NOT <unsupported> cannot be
// rewritten at all. rewriteTerm rewrites the individual terms.
func Rewrite(expr string, rewriteTerm TermRewriter) (frontend, backend string, err error) {
	f, err := Compile(expr)
	if err != nil {
		return "", "", err
	}
	rw := &rewriter{term: rewriteTerm}
	backend, _ = rw.rewrite(f.root)
	if rw.partial && strings.TrimSpace(expr) != "" {
		frontend = expr
	}
	return frontend, backend, nil
}

type rewriter struct {
	term    TermRewriter
	partial bool
}

// rewrite returns the backend expression for n ("" if none) and whether it
// contains an unparenthesized AND or OR.
func (rw *rewriter) rewrite(n node) (string, bool) {
	switch nn := n.(type) {
	case alwaysTrue:
		return "", false
	case *term:
		s := rw.term(nn.key, nn.op, nn.val)
		if s == "" {
			rw.partial = true
		}
		return s, hasTopLevelAndOr(s)
	case notNode:
		x, compound := rw.rewrite(nn.x)
		if x == "" {
			rw.partial = true
			return "", false
		}
		return "NOT " + parenthesize(x, compound), false
	case andNode:
		l, lc := rw.rewrite(nn.l)
		r, rc := rw.rewrite(nn.r)
		switch {
		case l == "":
			rw.partial = true
			return r, rc
		case r == "":
			rw.partial = true
			return l, lc
		}
		return parenthesize(l, lc) + " AND " + parenthesize(r, rc), true
	case orNode:
		l, lc := rw.rewrite(nn.l)
		if l == "" {
			rw.partial = true
			return "", false
		}
		r, rc := rw.rewrite(nn.r)
		if r == "" {
			rw.partial = true
			return "", false
		}
		return parenthesize(l, lc) + " OR " + parenthesize(r, rc), true
	}
	rw.partial = true
	return "", false
}

func parenthesize(s string, compound bool) string {
	if compound {
		return "(" + s + ")"
	}
	return s
}

// hasTopLevelAndOr reports whether s contains an AND or OR token outside
// parentheses and quotes, as resource_expr_rewrite.Backend.Parenthesize
// checks.
func hasTopLevelAndOr(s string) bool {
	depth := 0
	var quote byte
	tok := strings.Builder{}
	flush := func() bool {
		t := tok.String()
		tok.Reset()
		return depth == 0 && (t == "AND" || t == "OR")
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' || c == ')' || c == ' ':
			if flush() {
				return true
			}
			if c == '(' {
				depth++
			} else if c == ')' {
				depth--
			}
		default:
			tok.WriteByte(c)
		}
	}
	return flush()
}

// Quote returns value, or value enclosed in "..." with C-style escapes if it
// contains special characters or always is true. Numeric values are never
// quoted and are normalized as Python's str(int(value)) or str(float(value))
// would. This is resource_expr_rewrite.BackendBase.Quote.
func Quote(value string, always bool) string {
	if n, ok := pyInt(value); ok {
		return n
	}
	if f, ok := pyFloat(value); ok {
		return f
	}
	var b strings.Builder
	enclose := always
	escaped := false
	for _, c := range value {
		switch {
		case escaped:
			escaped = false
		case c == '\\':
			b.WriteRune(c)
			b.WriteRune(c)
			escaped = true
			enclose = true
		case c == '"':
			b.WriteByte('\\')
			enclose = true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' || c == '\'' || c == ':':
			enclose = true
		}
		b.WriteRune(c)
	}
	if enclose {
		return `"` + b.String() + `"`
	}
	return b.String()
}

// pyIntRE matches the decimal literals Python's int() accepts.
var pyIntRE = regexp.MustCompile(`^[+-]?[0-9]+(_[0-9]+)*$`)

// pyInt returns str(int(s)) if Python's int() accepts s.
func pyInt(s string) (string, bool) {
	t := strings.TrimSpace(s)
	if !pyIntRE.MatchString(t) {
		return "", false
	}
	n, ok := new(big.Int).SetString(strings.ReplaceAll(t, "_", ""), 10)
	if !ok {
		return "", false
	}
	return n.String(), true
}

// pyFloat returns str(float(s)) if Python's float() accepts s.
func pyFloat(s string) (string, bool) {
	t := strings.TrimSpace(s)
	if t == "" || strings.ContainsAny(t, "xXpP_") {
		return "", false
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return "", false
	}
	return pyFloatRepr(f), true
}

// pyFloatRepr formats f as Python's repr(float) does.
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
	mant, exp, _ := strings.Cut(e, "e")
	x, _ := strconv.Atoi(exp)
	if x >= -4 && x < 16 {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	sign := "+"
	if x < 0 {
		sign, x = "-", -x
	}
	return mant + "e" + sign + leftPad2(x)
}

func leftPad2(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		s = "0" + s
	}
	return s
}
