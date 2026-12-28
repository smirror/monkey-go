// Package crosscheck independently checks a bounded Monkey counterexample
// query and its solver result. It does not invoke the encoder or a solver.
package crosscheck

import (
	"context"
	"fmt"
	"math/big"
	"monkey-go/src/object"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"monkey-go/src/verify"
	"strconv"
	"strings"
)

// Check returns the complete assignment count only on agreement. Both SAT
// and UNSAT can agree: callers must still check result.Status for a proof.
func Check(ctx context.Context, checked *typecheck.Result, opts verify.Options, q verify.Query, result verify.Result) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if result.Status != verify.Verified && result.Status != verify.Failed {
		return 0, fmt.Errorf("inconclusive solver status %q", result.Status)
	}
	s, err := readSource(checked, opts)
	if err != nil {
		return 0, err
	}
	f, err := readQuery(q, s.inputs)
	if err != nil {
		return 0, err
	}
	needModel := result.Status == verify.Failed && len(s.inputs) > 0
	if needModel != (result.Counterexample != "") {
		return 0, fmt.Errorf("missing or unexpected counterexample")
	}
	for _, r := range result.Counterexample {
		if (r < ' ' || r > '~') && r != '\n' && r != '\r' && r != '\t' {
			return 0, fmt.Errorf("invalid counterexample character")
		}
	}
	model := strings.Join(strings.Fields(result.Counterexample), " ")
	want := verify.Verified
	matched := !needModel
	values := make([]int, len(s.inputs))
	for index := range s.count {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		env := object.NewEnvironment()
		remaining := index
		for i, in := range s.inputs {
			n := in.low + remaining%in.size
			remaining /= in.size
			values[i] = n
			f.inputs[i].value = big.NewInt(int64(n))
			if in.typ.Kind() == types.Boolean {
				env.DeclareSymbol(in.param.Symbol(), &object.Boolean{Value: n != 0}, false)
			} else {
				v, ok := object.NewFixedInteger(in.typ, int64(n))
				if !ok {
					return 0, fmt.Errorf("cannot represent input %d as %s", n, in.typ)
				}
				env.DeclareSymbol(in.param.Symbol(), v, false)
			}
		}
		bad, err := s.violation(env)
		if err != nil {
			return 0, err
		}
		asserted, err := f.violation()
		if err != nil {
			return 0, err
		}
		if bad != asserted {
			return 0, fmt.Errorf("translation mismatch at %s: source violation=%t, SMT assertion=%t", s.model(values), bad, asserted)
		}
		if bad {
			want = verify.Failed
			if !matched && model == s.model(values) {
				matched = true
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if result.Status != want {
		return 0, fmt.Errorf("solver mismatch: got %s, exhaustive result %s", result.Status, want)
	}
	if !matched {
		return 0, fmt.Errorf("counterexample does not match any violating assignment")
	}
	return s.count, nil
}

// Compare complete get-value tuples, not a subset of bindings or a SAT bit.
func (s *source) model(values []int) string {
	pairs := make([]string, len(values))
	for i, n := range values {
		v := numeral(n)
		if s.inputs[i].typ.Kind() == types.Boolean {
			v = strconv.FormatBool(n != 0)
		}
		pairs[i] = fmt.Sprintf("(p%d %s)", i, v)
	}
	return "(" + strings.Join(pairs, " ") + ")"
}
