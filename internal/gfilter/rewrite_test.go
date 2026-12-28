package gfilter

import "testing"

// onePlatformTerm is resource_expr_rewrite.Backend.RewriteTerm: every key is
// supported but the regular expression operators are not.
func onePlatformTerm(key, op, operand string) string {
	if op == "~" || op == "!~" {
		return ""
	}
	return key + op + Quote(operand, false)
}

func TestRewrite(t *testing.T) {
	cases := []struct {
		expr, frontend, backend string
	}{
		{"", "", ""},
		{"a:b", "", "a:b"},
		{"NOT a:b", "", "NOT a:b"},
		{"-a:b", "", "NOT a:b"},
		{"-a:b c:d", "", "NOT a:b AND c:d"},
		{"a:b OR c:d", "", "a:b OR c:d"},
		{"a:b AND (c:d OR e:f)", "", "a:b AND (c:d OR e:f)"},
		{"NOT (a:b OR c:d)", "", "NOT (a:b OR c:d)"},
		{"(a:b OR c:d) e:f", "", "(a:b OR c:d) AND e:f"},
		{"a~b", "a~b", ""},
		{"a~b c:d", "a~b c:d", "c:d"},
		{"c:d a~b", "c:d a~b", "c:d"},
		{"a~b OR c:d", "a~b OR c:d", ""},
		{"c:d OR a~b", "c:d OR a~b", ""},
		{"NOT a~b", "NOT a~b", ""},
		{"x:1 (a~b OR c:d)", "x:1 (a~b OR c:d)", "x:1"},
		{`a:"hello world"`, "", `a:"hello world"`},
	}
	for _, c := range cases {
		fe, be, err := Rewrite(c.expr, onePlatformTerm)
		if err != nil {
			t.Errorf("Rewrite(%q): %v", c.expr, err)
			continue
		}
		if fe != c.frontend || be != c.backend {
			t.Errorf("Rewrite(%q) = (%q, %q), want (%q, %q)", c.expr, fe, be, c.frontend, c.backend)
		}
	}
}

func TestRewriteInvalid(t *testing.T) {
	if _, _, err := Rewrite("a:", onePlatformTerm); err == nil {
		t.Error("Rewrite(\"a:\") succeeded, want error")
	}
}

func TestQuote(t *testing.T) {
	cases := []struct {
		in     string
		always bool
		want   string
	}{
		{"abc", false, "abc"},
		{"abc", true, `"abc"`},
		{"a b", false, `"a b"`},
		{"a:b", false, `"a:b"`},
		{"it's", false, `"it's"`},
		{`say "hi"`, false, `"say \"hi\""`},
		{`a\b`, false, `"a\\\b"`},
		{"123", true, "123"},
		{"007", false, "7"},
		{"-5", false, "-5"},
		{"1_000", false, "1000"},
		{"_1", false, "_1"},
		{"1.5", true, "1.5"},
		{"1e3", false, "1000.0"},
		{"1e16", false, "1e+16"},
		{"1.5e-5", false, "1.5e-05"},
		{"0.0001", false, "0.0001"},
		{"inf", false, "inf"},
		{"0x10", false, "0x10"},
	}
	for _, c := range cases {
		if got := Quote(c.in, c.always); got != c.want {
			t.Errorf("Quote(%q, %v) = %q, want %q", c.in, c.always, got, c.want)
		}
	}
}
