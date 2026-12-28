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
	f := &formula{names: map[string]*term{"true": {sort: "Bool", value: one}, "false": {sort: "Bool", value: zero}}}
	text, err := f.header(q, inputs)
	if err != nil {
		return nil, err
	}
	for i := 1; f.goal == nil; i++ {
		line, rest, found := strings.Cut(text, "\n")
		if !found || strings.IndexFunc(line, nonPrintable) >= 0 {
			return nil, fmt.Errorf("invalid or incomplete SMT-LIB")
		}
		if err := f.command(line, "v"+strconv.Itoa(i)); err != nil {
			return nil, err
		}
		text = rest
	}
	if text != "" {
		return nil, fmt.Errorf("trailing commands after assertion")
	}
	return f, nil
}

func nonPrintable(r rune) bool { return r < ' ' || r > '~' }

func (f *formula) header(q verify.Query, inputs []input) (string, error) {
	if len(q.Inputs) != len(inputs) {
		return "", fmt.Errorf("input count mismatch")
	}
	var prefix strings.Builder
	prefix.WriteString("(set-logic QF_NIA)\n(set-option :produce-models true)\n")
	for i, in := range inputs {
		p := "p" + strconv.Itoa(i)
		if q.Inputs[i] != (verify.Input{Name: in.param.Value, Symbol: p}) {
			return "", fmt.Errorf("input map mismatch for %s", p)
		}
		t := in.declare(&prefix, p)
		f.inputs = append(f.inputs, t)
		f.names[p] = t
	}
	text, ok := strings.CutPrefix(q.SMTLIB, prefix.String())
	if !ok {
		return "", fmt.Errorf("unexpected header, declarations or domain guards")
	}
	return text, nil
}

func (in input) declare(prefix *strings.Builder, p string) *term {
	if in.typ.Kind() == types.Boolean {
		fmt.Fprintf(prefix, "(declare-const %s Bool)\n", p)
		return &term{sort: "Bool"}
	}
	fmt.Fprintf(prefix, "(declare-const %s Int)\n(assert (and (<= %s %s) (<= %s %d)))\n", p, numeral(in.low), p, p, in.low+in.size-1)
	return &term{sort: "Int"}
}

func (f *formula) command(line, name string) error {
	text, ok := strings.CutSuffix(line, ")")
	if !ok {
		return fmt.Errorf("unterminated SMT command")
	}
	if body, asserted := strings.CutPrefix(text, "(assert "); asserted {
		var err error
		f.goal, err = f.expression(body, "Bool")
		return err
	}
	def, ok := strings.CutPrefix(text, "(define-fun "+name+" () ")
	if !ok {
		return fmt.Errorf("expected definition %s or final assertion", name)
	}
	sort, body, _ := strings.Cut(def, " ")
	t, err := f.expression(body, sort)
	if err != nil {
		return err
	}
	f.names[name] = t
	return nil
}

func (f *formula) expression(body, sort string) (*term, error) {
	f.tokens = strings.Fields(parens.Replace(body))
	t, err := f.parse(0)
	if err != nil {
		return nil, err
	}
	if len(f.tokens) != 0 || t.sort != sort {
		return nil, fmt.Errorf("trailing tokens or sort mismatch in %s", body)
	}
	return t, nil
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
		return integerAtom(head)
	}
	return f.application(depth)
}

func integerAtom(head string) (*term, error) {
	if len(head) > 40 || head[0] == '-' {
		return nil, fmt.Errorf("unsupported SMT atom %q", head)
	}
	n, ok := new(big.Int).SetString(head, 10)
	if !ok || n.String() != head {
		return nil, fmt.Errorf("unsupported SMT atom %q", head)
	}
	return &term{sort: "Int", value: n}, nil
}

func (f *formula) application(depth int) (*term, error) {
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
	t.sort = "Bool"
	switch t.op {
	case "ite":
		return t.checkBranches()
	case "and", "or":
		return len(t.args) >= 2 && t.allOfSort("Bool")
	case "not":
		return len(t.args) == 1 && t.allOfSort("Bool")
	case "-":
		return t.checkMinus()
	default:
		return t.checkBinary()
	}
}

func (t *term) checkMinus() bool {
	t.sort = "Int"
	validArity := len(t.args) == 1 || len(t.args) == 2
	return validArity && t.allOfSort("Int")
}

func (t *term) checkBranches() bool {
	a := t.args
	if len(a) != 3 || a[0].sort != "Bool" {
		return false
	}
	t.sort = a[1].sort
	return t.sort == a[2].sort
}

func (t *term) allOfSort(sort string) bool {
	for _, arg := range t.args {
		if arg.sort != sort {
			return false
		}
	}
	return true
}

func (t *term) checkBinary() bool {
	if len(t.args) != 2 {
		return false
	}
	switch t.op {
	case "xor", "=>":
		return t.allOfSort("Bool")
	case "=", "distinct":
		return t.args[0].sort == t.args[1].sort
	case "+", "*", "div":
		t.sort = "Int"
	case "<", "<=", ">", ">=":
	default:
		return false
	}
	return t.allOfSort("Int")
}

var zero, one = big.NewInt(0), big.NewInt(1)

func truth(b bool) *big.Int {
	if b {
		return one
	}
	return zero
}

func (t *term) eval() *big.Int {
	switch t.op {
	case "and", "or":
		return t.logical()
	case "=>":
		return t.implication()
	case "ite":
		return t.branch()
	}
	x := t.args[0].value
	if x == nil {
		return nil
	}
	if t.op == "not" {
		return truth(x.Sign() == 0)
	}
	if len(t.args) == 1 {
		return new(big.Int).Neg(x)
	}
	return t.binary(x, t.args[1].value)
}

// A false guard or a true obligation settles the implication even when
// the other operand depends on an unspecified division by zero.
func (t *term) implication() *big.Int {
	guard, obligation := t.args[0].value, t.args[1].value
	if guard != nil && guard.Sign() == 0 {
		return one
	}
	if obligation != nil && obligation.Sign() != 0 {
		return one
	}
	if guard == nil || obligation == nil {
		return nil
	}
	return zero
}

func (t *term) logical() *big.Int {
	any := t.op == "or"
	result := truth(!any)
	for _, arg := range t.args {
		if arg.value == nil {
			result = nil
			continue
		}
		if (arg.value.Sign() != 0) == any {
			return truth(any)
		}
	}
	return result
}

func (t *term) branch() *big.Int {
	x := t.args[0].value
	if x == nil {
		return nil
	}
	if x.Sign() != 0 {
		return t.args[1].value
	}
	return t.args[2].value
}

func (t *term) binary(x, y *big.Int) *big.Int {
	if y == nil {
		return nil
	}
	switch t.op {
	case "+":
		return new(big.Int).Add(x, y)
	case "-":
		return new(big.Int).Sub(x, y)
	case "*":
		return new(big.Int).Mul(x, y)
	case "div":
		// SMT div is Euclidean, not Monkey truncation.
		if y.Sign() == 0 {
			return nil
		}
		return new(big.Int).Div(x, y)
	default:
		return compare(t.op, x.Cmp(y))
	}
}

func compare(op string, cmp int) *big.Int {
	switch op {
	case "=":
		return truth(cmp == 0)
	case "distinct", "xor":
		return truth(cmp != 0)
	case "<":
		return truth(cmp < 0)
	case "<=":
		return truth(cmp <= 0)
	case ">":
		return truth(cmp > 0)
	case ">=":
		return truth(cmp >= 0)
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
