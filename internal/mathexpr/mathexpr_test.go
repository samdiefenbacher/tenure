package mathexpr

import (
	"errors"
	"testing"
)

func TestEquivalent(t *testing.T) {
	cases := []struct {
		a, b string
		want Verdict
	}{
		{"2x+2", "2(x+1)", Equal},
		{"x*2 + 2", "2*(x+1)", Equal},
		{"2^n", "2^n", Equal},
		{"2^n", "n^2", Different},
		{"sqrt(2)/2", "1/sqrt(2)", Equal},
		{"pi/4", "atan(1)", Equal},
		{"-7.5", "-15/2", Equal},
		{"e^(2*x)", "exp(2x)", Equal},
		{"x = 3", "3", Equal},
		{"-x^2", "-(x^2)", Equal},
		{"2^-1", "0.5", Equal},
		{"xy", "x*y", Equal},
		{"5!", "120", Equal},
		{"combinations(5,2)", "10", Equal},
		{"ln(x)", "log(x)", Equal},
		{"log(8, 2)", "3", Equal},
		{"3(x+1)(x-1)", "3x^2-3", Equal},
		{"1.5e3", "1500", Equal},
		{"2e", "2*e", Equal},
		{"π", "pi", Equal},
		{"{2,4,5,8}", "{2,4,8}", Unknown},
		{"choose(5,2)", "10", Unknown},
		{"8", "7", Different},
	}
	for _, c := range cases {
		if got := Equivalent(c.a, c.b); got != c.want {
			t.Errorf("Equivalent(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse("foo(2)"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("unknown function should be unsupported, got %v", err)
	}
	if _, err := Parse("(x+1"); err == nil {
		t.Error("unbalanced parens should fail")
	}
}
