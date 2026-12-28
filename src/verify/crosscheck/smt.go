package crosscheck

import (
	"fmt"
	"math/big"
	"monkey-go/src/types"
	"monkey-go/src/verify"
	"strconv"
	"strings"
)

// Read only the emitted scalar dialect. In particular, validating integer
// guards syntactically excludes extra satisfying assignments outside the
// enumerated domain. Checking the assertion on legal inputs alone cannot.
func readQuery(q verify.Query, inputs []input) (*formula, error) {
	if len(q.Inputs) != len(inputs) {
		return nil, fmt.Errorf("input count mismatch")
	}
	var prefix strings.Builder
	prefix.WriteString("(set-logic QF_NIA)\n(set-option :produce-models true)\n")
	f := &formula{names: map[string]*term{"true": {sort: "Bool", value: one}, "false": {sort: "Bool", value: zero}}}
	for i, in := range inputs {
		p := "p" + strconv.Itoa(i)
		if q.Inputs[i] != (verify.Input{Name: in.param.Value, Symbol: p}) {
			return nil, fmt.Errorf("input map mismatch for %s", p)
		}
		t := &term{sort: "Bool"}
		if in.typ.Kind() == types.Integer {
			t.sort = "Int"
			fmt.Fprintf(&prefix, "(declare-const %s Int)\n(assert (and (<= %s %s) (<= %s %d)))\n", p, numeral(in.low), p, p, in.low+in.size-1)
		} else {
			fmt.Fprintf(&prefix, "(declare-const %s Bool)\n", p)
		}
		f.inputs = append(f.inputs, t)
		f.names[p] = t
	}
	text, ok := strings.CutPrefix(q.SMTLIB, prefix.String())
	if !ok {
		return nil, fmt.Errorf("unexpected header, declarations or domain guards")
	}
	for i := 1; ; i++ {
		line, rest, found := strings.Cut(text, "\n")
		if !found || strings.IndexFunc(line, func(r rune) bool { return r < ' ' || r > '~' }) >= 0 {
			return nil, fmt.Errorf("invalid or incomplete SMT-LIB")
		}
		text = rest
		name := "v" + strconv.Itoa(i)
		def := "(define-fun " + name + " () "
		body, asserted := strings.CutPrefix(line, "(assert ")
		sort := "Bool"
		if !asserted {
			if !strings.HasPrefix(line, def) {
				return nil, fmt.Errorf("expected definition %s or final assertion", name)
			}
			sort, body, _ = strings.Cut(line[len(def):], " ")
		}
		if !strings.HasSuffix(body, ")") {
			return nil, fmt.Errorf("unterminated SMT command")
		}
		f.tokens = strings.Fields(parens.Replace(body[:len(body)-1]))
		t, err := f.parse(0)
		if err != nil {
			return nil, err
		}
		if len(f.tokens) != 0 || t.sort != sort {
			return nil, fmt.Errorf("trailing tokens or sort mismatch in %s", line)
		}
		if asserted {
			if text != "" {
				return nil, fmt.Errorf("trailing commands after assertion")
			}
			f.goal = t
			return f, nil
		}
		f.names[name] = t
	}
}

func numeral(n int) string {
	if n < 0 {
		return fmt.Sprintf("(- %d)", -n)
	}
	return strconv.Itoa(n)
}

var parens = strings.NewReplacer("(", " ( ", ")", " ) ")

type formula struct {
	names       map[string]*term
	tokens      []string
	inputs, ops []*term
	goal        *term
}

// Definitions alias terms. Schedule each operation once after its operands,
// rather than recursively expanding a potentially exponential expression.
func (f *formula) parse(depth int) (*term, error) {
	if depth > 64 || len(f.tokens) == 0 {
		return nil, fmt.Errorf("excessive depth or missing SMT term")
	}
	head := f.tokens[0]
	f.tokens = f.tokens[1:]
	if t := f.names[head]; t != nil {
		return t, nil
	}
	if head != "(" {
		if len(head) <= 40 {
			if n, ok := new(big.Int).SetString(head, 10); ok && n.Sign() >= 0 && n.String() == head {
				return &term{sort: "Int", value: n}, nil
			}
		}
		return nil, fmt.Errorf("unsupported SMT atom %q", head)
	}
	if len(f.tokens) == 0 {
		return nil, fmt.Errorf("missing SMT operator")
	}
	t := &term{op: f.tokens[0]}
	f.tokens = f.tokens[1:]
	for len(f.tokens) > 0 && f.tokens[0] != ")" {
		arg, err := f.parse(depth + 1)
		if err != nil {
			return nil, err
		}
		t.args = append(t.args, arg)
	}
	if len(f.tokens) == 0 || !t.typecheck() {
		return nil, fmt.Errorf("unsupported or malformed SMT application %q", t.op)
	}
	f.tokens = f.tokens[1:]
	f.ops = append(f.ops, t)
	return t, nil
}

// Bool uses 0/1. A nil value is unknown, not a default for SMT's
// underspecified division by zero. Sort checking includes dead branches.
type term struct {
	op, sort string
	args     []*term
	value    *big.Int
}

func (t *term) typecheck() bool {
	a := t.args
	t.sort = "Bool"
	switch t.op {
	case "ite":
		if len(a) != 3 || a[0].sort != "Bool" || a[1].sort != a[2].sort {
			return false
		}
		t.sort = a[1].sort
		return true
	case "and", "or":
		for _, x := range a {
			if x.sort != "Bool" {
				return false
			}
		}
		return len(a) >= 2
	case "not":
		return len(a) == 1 && a[0].sort == "Bool"
	case "xor":
		return len(a) == 2 && a[0].sort == "Bool" && a[1].sort == "Bool"
	case "=", "distinct":
		return len(a) == 2 && a[0].sort == a[1].sort
	case "+", "-", "*", "div":
		t.sort = "Int"
		if t.op == "-" && len(a) == 1 {
			return a[0].sort == "Int"
		}
	case "<", "<=", ">", ">=":
	default:
		return false
	}
	return len(a) == 2 && a[0].sort == "Int" && a[1].sort == "Int"
}

var zero, one = big.NewInt(0), big.NewInt(1)

func truth(b bool) *big.Int {
	if b {
		return one
	}
	return zero
}

func (t *term) eval() *big.Int {
	x := t.args[0].value
	switch t.op {
	case "and", "or":
		any := t.op == "or"
		result := truth(!any)
		for _, arg := range t.args {
			if arg.value == nil {
				result = nil
			} else if (arg.value.Sign() != 0) == any {
				return truth(any)
			}
		}
		return result
	case "ite":
		if x == nil {
			return nil
		}
		if x.Sign() != 0 {
			return t.args[1].value
		}
		return t.args[2].value
	}
	if x == nil {
		return nil
	}
	if t.op == "not" {
		return truth(x.Sign() == 0)
	}
	if len(t.args) == 1 {
		return new(big.Int).Neg(x)
	}
	y := t.args[1].value
	if y == nil {
		return nil
	}
	switch t.op {
	case "=":
		return truth(x.Cmp(y) == 0)
	case "distinct", "xor":
		return truth(x.Cmp(y) != 0)
	case "<":
		return truth(x.Cmp(y) < 0)
	case "<=":
		return truth(x.Cmp(y) <= 0)
	case ">":
		return truth(x.Cmp(y) > 0)
	case ">=":
		return truth(x.Cmp(y) >= 0)
	case "+":
		return new(big.Int).Add(x, y)
	case "-":
		return new(big.Int).Sub(x, y)
	case "*":
		return new(big.Int).Mul(x, y)
	case "div":
		// SMT div is Euclidean, not Monkey truncation.
		if y.Sign() != 0 {
			return new(big.Int).Div(x, y)
		}
	}
	return nil
}

func (f *formula) violation() (bool, error) {
	for _, op := range f.ops {
		op.value = op.eval()
		if op.value != nil && op.value.BitLen() > 4096 {
			return false, fmt.Errorf("SMT integer resource limit exceeded")
		}
	}
	if f.goal.value == nil {
		return false, fmt.Errorf("indeterminate SMT assertion (division by zero)")
	}
	return f.goal.value.Sign() != 0, nil
}
