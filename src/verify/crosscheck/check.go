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

// Evidence pairs a solver response with the exact query sent to the solver.
type Evidence struct {
	Query  verify.Query
	Result verify.Result
}

// Check returns the complete assignment count only on agreement. Both SAT
// and UNSAT can agree: callers must still check Result.Status for a proof.
func Check(ctx context.Context, checked *typecheck.Result, opts verify.Options, evidence Evidence) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s, err := readSource(checked, opts)
	if err != nil {
		return 0, err
	}
	f, err := readQuery(evidence.Query, s.inputs)
	if err != nil {
		return 0, err
	}
	tally, err := newTally(evidence.Result, len(s.inputs))
	if err != nil {
		return 0, err
	}
	if err := s.enumerate(ctx, f, tally); err != nil {
		return 0, err
	}
	if err := tally.check(evidence.Result.Status); err != nil {
		return 0, err
	}
	return s.count, nil
}

type tally struct {
	status  verify.Status
	model   string
	matched bool
}

func newTally(result verify.Result, arity int) (*tally, error) {
	if result.Status != verify.Verified && result.Status != verify.Failed {
		return nil, fmt.Errorf("inconclusive solver status %q", result.Status)
	}
	needModel := result.Status == verify.Failed && arity > 0
	if needModel != (result.Counterexample != "") {
		return nil, fmt.Errorf("missing or unexpected counterexample")
	}
	if strings.IndexFunc(result.Counterexample, invalidModelChar) >= 0 {
		return nil, fmt.Errorf("invalid counterexample character")
	}
	model := strings.Join(strings.Fields(result.Counterexample), " ")
	return &tally{status: verify.Verified, model: model, matched: !needModel}, nil
}

func invalidModelChar(r rune) bool {
	switch r {
	case '\n', '\r', '\t':
		return false
	default:
		return nonPrintable(r)
	}
}

func (t *tally) check(reported verify.Status) error {
	if t.status != reported {
		return fmt.Errorf("solver mismatch: got %s, exhaustive result %s", reported, t.status)
	}
	if !t.matched {
		return fmt.Errorf("counterexample does not match any violating assignment")
	}
	return nil
}

func (s *source) enumerate(ctx context.Context, f *formula, t *tally) error {
	values := make([]int, len(s.inputs))
	for index := range s.count {
		if err := ctx.Err(); err != nil {
			return err
		}
		bad, err := s.compare(f, index, values)
		if err != nil {
			return err
		}
		if !bad {
			continue
		}
		t.status = verify.Failed
		t.matched = t.matched || t.model == s.model(values)
	}
	return ctx.Err()
}

func (s *source) compare(f *formula, index int, values []int) (bool, error) {
	env := object.NewEnvironment()
	for i, in := range s.inputs {
		n := in.low + index%in.size
		index /= in.size
		v, err := in.value(n)
		if err != nil {
			return false, err
		}
		env.DeclareSymbol(in.param.Symbol(), v, false)
		values[i] = n
		f.inputs[i].value = big.NewInt(int64(n))
	}
	bad, err := s.violation(env)
	if err != nil {
		return false, err
	}
	asserted, err := f.violation()
	if err != nil {
		return false, err
	}
	if bad != asserted {
		return false, fmt.Errorf("translation mismatch at %s: source violation=%t, SMT assertion=%t", s.model(values), bad, asserted)
	}
	return bad, nil
}

func (in input) value(n int) (object.Object, error) {
	if in.typ.Kind() == types.Boolean {
		return &object.Boolean{Value: n != 0}, nil
	}
	v, ok := object.NewFixedInteger(in.typ, int64(n))
	if !ok {
		return nil, fmt.Errorf("cannot represent input %d as %s", n, in.typ)
	}
	return v, nil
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
