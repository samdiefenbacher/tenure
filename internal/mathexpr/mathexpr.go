// Package mathexpr parses the math.js-style expressions used as math answer keys and checks two of them
// for equivalence by numeric sampling, the same way the browser grades a student's answer (web/src/lib/mathcheck.js).
// The server uses it to prove an answer key matches an independent solve before a question ships.
package mathexpr

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ErrUnsupported means the expression uses syntax this evaluator doesn't know; equivalence is then undecided.
var ErrUnsupported = errors.New("unsupported expression")

type node interface {
	eval(env map[string]float64) float64
}

type num float64
type sym string
type unary struct {
	op byte
	x  node
}
type binary struct {
	op   byte
	l, r node
}
type call struct {
	fn   string
	args []node
}

func (n num) eval(map[string]float64) float64 { return float64(n) }
func (s sym) eval(env map[string]float64) float64 {
	if v, ok := consts[string(s)]; ok {
		return v
	}
	return env[string(s)]
}
func (u unary) eval(env map[string]float64) float64 {
	v := u.x.eval(env)
	switch u.op {
	case '-':
		return -v
	case '!':
		return gammaFact(v)
	}
	return v
}
func (b binary) eval(env map[string]float64) float64 {
	l, r := b.l.eval(env), b.r.eval(env)
	switch b.op {
	case '+':
		return l + r
	case '-':
		return l - r
	case '*':
		return l * r
	case '/':
		return l / r
	case '^':
		return math.Pow(l, r)
	}
	return math.NaN()
}
func (c call) eval(env map[string]float64) float64 {
	a := make([]float64, len(c.args))
	for i, x := range c.args {
		a[i] = x.eval(env)
	}
	return funcs[c.fn].f(a)
}

var consts = map[string]float64{"pi": math.Pi, "e": math.E, "tau": 2 * math.Pi, "phi": math.Phi, "Infinity": math.Inf(1)}

type fn struct {
	arity []int // accepted argument counts
	f     func([]float64) float64
}

func one(f func(float64) float64) fn {
	return fn{[]int{1}, func(a []float64) float64 { return f(a[0]) }}
}

var funcs = map[string]fn{
	"sqrt": one(math.Sqrt), "cbrt": one(math.Cbrt), "abs": one(math.Abs), "exp": one(math.Exp),
	"ln": one(math.Log), "log10": one(math.Log10), "log2": one(math.Log2),
	"log": {[]int{1, 2}, func(a []float64) float64 {
		if len(a) == 2 {
			return math.Log(a[0]) / math.Log(a[1])
		}
		return math.Log(a[0])
	}},
	"sin": one(math.Sin), "cos": one(math.Cos), "tan": one(math.Tan),
	"sec":  one(func(x float64) float64 { return 1 / math.Cos(x) }),
	"csc":  one(func(x float64) float64 { return 1 / math.Sin(x) }),
	"cot":  one(func(x float64) float64 { return 1 / math.Tan(x) }),
	"asin": one(math.Asin), "acos": one(math.Acos), "atan": one(math.Atan),
	"sinh": one(math.Sinh), "cosh": one(math.Cosh), "tanh": one(math.Tanh),
	"floor": one(math.Floor), "ceil": one(math.Ceil), "round": one(math.Round),
	"sign": one(func(x float64) float64 {
		if x > 0 {
			return 1
		} else if x < 0 {
			return -1
		}
		return 0
	}),
	"factorial": one(gammaFact),
	"nthRoot": {[]int{2}, func(a []float64) float64 {
		if a[0] < 0 && math.Mod(a[1], 2) == 1 {
			return -math.Pow(-a[0], 1/a[1])
		}
		return math.Pow(a[0], 1/a[1])
	}},
	"combinations": {[]int{2}, func(a []float64) float64 { return gammaFact(a[0]) / (gammaFact(a[1]) * gammaFact(a[0]-a[1])) }},
	"permutations": {[]int{1, 2}, func(a []float64) float64 {
		if len(a) == 1 {
			return gammaFact(a[0])
		}
		return gammaFact(a[0]) / gammaFact(a[0]-a[1])
	}},
	"mod": {[]int{2}, func(a []float64) float64 { return a[0] - a[1]*math.Floor(a[0]/a[1]) }},
	"gcd": {[]int{2}, func(a []float64) float64 {
		x, y := math.Abs(math.Round(a[0])), math.Abs(math.Round(a[1]))
		for y != 0 {
			x, y = y, math.Mod(x, y)
		}
		return x
	}},
	"max": {[]int{2, 3, 4}, func(a []float64) float64 {
		m := a[0]
		for _, v := range a[1:] {
			m = math.Max(m, v)
		}
		return m
	}},
	"min": {[]int{2, 3, 4}, func(a []float64) float64 {
		m := a[0]
		for _, v := range a[1:] {
			m = math.Min(m, v)
		}
		return m
	}},
}

func gammaFact(x float64) float64 { return math.Gamma(x + 1) }

// normalize mirrors mathcheck.js: unicode operators, LaTeX dollar signs, and "x = rhs" keeps the right side.
func normalize(s string) string {
	s = strings.TrimSpace(s)
	r := strings.NewReplacer("⋅", "*", "·", "*", "×", "*", "∙", "*", "÷", "/", "−", "-", "π", "pi", "√", "sqrt", "$", "", `\left`, "", `\right`, "")
	s = r.Replace(s)
	if strings.Contains(s, "=") && !strings.Contains(s, "==") {
		s = s[strings.LastIndex(s, "=")+1:]
	}
	return strings.TrimSpace(s)
}

// ---------- parser ----------

type parser struct {
	toks []string
	i    int
}

func tokenize(s string) ([]string, error) {
	var out []string
	rs := []rune(s)
	for i := 0; i < len(rs); {
		c := rs[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case unicode.IsDigit(c) || c == '.':
			j := i
			for j < len(rs) && (unicode.IsDigit(rs[j]) || rs[j] == '.') {
				j++
			}
			// scientific notation: 1e5, 2.5e-3 (but not "2e" meaning 2*e)
			if j+1 < len(rs) && rs[j] == 'e' && (unicode.IsDigit(rs[j+1]) || ((rs[j+1] == '-' || rs[j+1] == '+') && j+2 < len(rs) && unicode.IsDigit(rs[j+2]))) {
				j += 2
				for j < len(rs) && unicode.IsDigit(rs[j]) {
					j++
				}
			}
			out = append(out, string(rs[i:j]))
			i = j
		case unicode.IsLetter(c) || c == '_':
			j := i
			for j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || rs[j] == '_') {
				j++
			}
			out = append(out, string(rs[i:j]))
			i = j
		case strings.ContainsRune("+-*/^(),!", c):
			out = append(out, string(c))
			i++
		default:
			return nil, fmt.Errorf("%w: character %q", ErrUnsupported, c)
		}
	}
	return out, nil
}

func (p *parser) peek() string {
	if p.i < len(p.toks) {
		return p.toks[p.i]
	}
	return ""
}
func (p *parser) next() string { t := p.peek(); p.i++; return t }

func isNum(t string) bool   { return t != "" && (unicode.IsDigit(rune(t[0])) || t[0] == '.') }
func isIdent(t string) bool { return t != "" && (unicode.IsLetter(rune(t[0])) || t[0] == '_') }

// expr := term (('+'|'-') term)*
func (p *parser) expr() (node, error) {
	l, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.peek() == "+" || p.peek() == "-" {
		op := p.next()[0]
		r, err := p.term()
		if err != nil {
			return nil, err
		}
		l = binary{op, l, r}
	}
	return l, nil
}

// term := unary (('*'|'/'| implicit) unary)*
func (p *parser) term() (node, error) {
	l, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t == "*" || t == "/" {
			p.next()
			r, err := p.unary()
			if err != nil {
				return nil, err
			}
			l = binary{t[0], l, r}
			continue
		}
		if isNum(t) || isIdent(t) || t == "(" { // implicit multiplication: 2x, 3(x+1), (a)(b)
			r, err := p.power()
			if err != nil {
				return nil, err
			}
			l = binary{'*', l, r}
			continue
		}
		return l, nil
	}
}

func (p *parser) unary() (node, error) {
	if p.peek() == "-" || p.peek() == "+" {
		op := p.next()[0]
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		if op == '-' {
			return unary{'-', x}, nil
		}
		return x, nil
	}
	return p.power()
}

// power := postfix ('^' unary)?   (right-associative; -x^2 = -(x^2) is handled by unary above)
func (p *parser) power() (node, error) {
	b, err := p.postfix()
	if err != nil {
		return nil, err
	}
	if p.peek() == "^" {
		p.next()
		e, err := p.unary()
		if err != nil {
			return nil, err
		}
		return binary{'^', b, e}, nil
	}
	return b, nil
}

func (p *parser) postfix() (node, error) {
	x, err := p.atom()
	if err != nil {
		return nil, err
	}
	for p.peek() == "!" {
		p.next()
		x = unary{'!', x}
	}
	return x, nil
}

func (p *parser) atom() (node, error) {
	t := p.next()
	switch {
	case t == "(":
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.next() != ")" {
			return nil, errors.New("missing )")
		}
		return x, nil
	case isNum(t):
		v, err := strconv.ParseFloat(t, 64)
		if err != nil {
			return nil, fmt.Errorf("bad number %q", t)
		}
		return num(v), nil
	case isIdent(t):
		if f, ok := funcs[t]; ok && p.peek() == "(" {
			p.next()
			var args []node
			if p.peek() != ")" {
				for {
					a, err := p.expr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if p.peek() != "," {
						break
					}
					p.next()
				}
			}
			if p.next() != ")" {
				return nil, errors.New("missing ) after arguments")
			}
			okArity := false
			for _, n := range f.arity {
				okArity = okArity || n == len(args)
			}
			if !okArity {
				return nil, fmt.Errorf("%s takes %v arguments", t, f.arity)
			}
			return call{t, args}, nil
		}
		if _, ok := consts[t]; ok {
			return sym(t), nil
		}
		if len(t) == 1 {
			return sym(t), nil
		}
		// "xy" → x*y, like mathcheck.js; anything else (an unknown function or word) is unsupported.
		if p.peek() != "(" && strings.IndexFunc(t, func(r rune) bool { return r < 'a' || r > 'z' }) < 0 && funcs[t].f == nil {
			var n node = sym(t[:1])
			for _, c := range t[1:] {
				n = binary{'*', n, sym(string(c))}
			}
			return n, nil
		}
		return nil, fmt.Errorf("%w: %q", ErrUnsupported, t)
	case t == "":
		return nil, errors.New("unexpected end of expression")
	}
	return nil, fmt.Errorf("unexpected %q", t)
}

// Expr is a parsed expression.
type Expr struct {
	root node
	vars []string
}

// Parse reads one expression. Errors wrapping ErrUnsupported mean "maybe valid math.js, but not here".
func Parse(src string) (*Expr, error) {
	s := normalize(src)
	if s == "" {
		return nil, errors.New("empty expression")
	}
	toks, err := tokenize(s)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	root, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.i != len(toks) {
		return nil, fmt.Errorf("unexpected %q", p.peek())
	}
	e := &Expr{root: root}
	seen := map[string]bool{}
	var walk func(n node)
	walk = func(n node) {
		switch v := n.(type) {
		case sym:
			if _, c := consts[string(v)]; !c && !seen[string(v)] {
				seen[string(v)] = true
				e.vars = append(e.vars, string(v))
			}
		case unary:
			walk(v.x)
		case binary:
			walk(v.l)
			walk(v.r)
		case call:
			for _, a := range v.args {
				walk(a)
			}
		}
	}
	walk(root)
	sort.Strings(e.vars)
	return e, nil
}

// Vars lists the free variables.
func (e *Expr) Vars() []string { return e.vars }

// Eval evaluates at the given variable values.
func (e *Expr) Eval(env map[string]float64) float64 { return e.root.eval(env) }

// Verdict of an equivalence check.
type Verdict int

const (
	Unknown Verdict = iota // couldn't parse or evaluate one side
	Equal
	Different
)

func (v Verdict) String() string { return [...]string{"unknown", "equal", "different"}[v] }

// Equivalent samples both expressions at random points (the same scheme as the browser's grader).
func Equivalent(a, b string) Verdict {
	ea, err := Parse(a)
	if err != nil {
		return Unknown
	}
	eb, err := Parse(b)
	if err != nil {
		return Unknown
	}
	vars := map[string]bool{}
	for _, v := range append(append([]string{}, ea.vars...), eb.vars...) {
		vars[v] = true
	}
	rng := rand.New(rand.NewPCG(1, 2))
	valid := 0
	for i := 0; i < 60 && valid < 16; i++ {
		env := map[string]float64{}
		for v := range vars {
			scale := 1.0
			if i >= 30 {
				scale = 3
			}
			env[v] = (rng.Float64()*4-2)*scale + 0.1
		}
		x, y := ea.Eval(env), eb.Eval(env)
		if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
			continue
		}
		if math.Abs(x-y) > 1e-6*math.Max(1, math.Max(math.Abs(x), math.Abs(y))) {
			return Different
		}
		valid++
		if len(vars) == 0 {
			break
		}
	}
	if valid == 0 {
		return Unknown
	}
	return Equal
}
