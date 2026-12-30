package verify

import (
	"context"
	"fmt"

	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// Refinement attaches a unary Boolean predicate to an immutable integer
// parameter or, with Parameter empty, the integer result. It is an obligation
// at each reached boundary, never an assumption about external input.
type Refinement struct {
	Function  string
	Parameter string
	Predicate string
}

type boundaryRule struct {
	index     int // -1 denotes the result
	predicate function
	used      bool
}

// AssessRefinements proves a closed entry point with additional obligations.
// Ordinary call and path safety already carries the guard for each occurrence.
func AssessRefinements(ctx context.Context, checked *typecheck.Result, opts Options, specs ...Refinement) Assessment {
	if ctx.Err() != nil {
		return interrupted(ctx)
	}
	if len(specs) == 0 {
		return Assess(ctx, checked, opts)
	}
	q, err := refinedQuery(checked, opts, specs)
	if err != nil {
		return Assessment{Status: Unsupported, Detail: err.Error()}
	}
	// Only the entry's explicit requires narrows its external input domain.
	domainEncoder, err := newEncoder(checked, opts, nil)
	if err != nil {
		return Assessment{Status: Unsupported, Detail: err.Error()}
	}
	domain, _, err := domainEncoder.inputDomain(opts)
	if err != nil {
		return Assessment{Status: Unsupported, Detail: err.Error()}
	}
	return assessObligations(ctx, q, domain)
}

func refinedQuery(checked *typecheck.Result, opts Options, specs []Refinement) (Query, error) {
	e, err := newEncoder(checked, opts, nil)
	if err != nil {
		return Query{}, err
	}
	rules, err := e.resolveBoundaries(specs)
	if err != nil {
		return Query{}, err
	}
	q, err := e.build(opts)
	if err != nil {
		return Query{}, err
	}
	for i, rule := range rules {
		if !rule.used {
			return Query{}, fmt.Errorf("refined function %s is not in the selected proof", specs[i].Function)
		}
	}
	return q, nil
}

func (e *encoder) resolveBoundaries(specs []Refinement) ([]*boundaryRule, error) {
	e.refinements = make(map[*ast.FunctionLiteral][]*boundaryRule)
	var rules []*boundaryRule
	for _, spec := range specs {
		rule, err := e.boundary(spec)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func (e *encoder) boundary(spec Refinement) (*boundaryRule, error) {
	fn, err := e.lookup(spec.Function)
	if err != nil {
		return nil, err
	}
	if err = e.signature(fn); err != nil {
		return nil, err
	}
	index, typ := integerBoundary(fn, spec.Parameter)
	if typ.Kind() != types.Integer {
		return nil, fmt.Errorf("%s: expected an immutable integer boundary (%q)", spec.Function, spec.Parameter)
	}
	pred, err := e.lookup(spec.Predicate)
	if err != nil {
		return nil, err
	}
	if !unaryTest(pred, typ) {
		return nil, fmt.Errorf("%s must be a unary predicate for %s", spec.Predicate, typ)
	}
	rule := &boundaryRule{index: index, predicate: pred}
	e.refinements[fn.node] = append(e.refinements[fn.node], rule)
	return rule, nil
}

func integerBoundary(fn function, name string) (int, *types.Type) {
	if name == "" {
		return -1, fn.typ.Arguments()[0]
	}
	for i, p := range fn.node.Parameters {
		if p.Value == name {
			return i, fn.typ.Parameters()[i].Type
		}
	}
	return -1, nil
}

func unaryTest(pred function, typ *types.Type) bool {
	if pred.typ.Kind() != types.Function {
		return false
	}
	params := pred.typ.Parameters()
	if len(params) != 1 || !types.Equal(params[0].Type, typ) {
		return false
	}
	return types.Equal(pred.typ.Arguments()[0], types.Bool)
}

func (e *encoder) checkBoundaries(fn function, args []term, result term) (term, error) {
	for _, rule := range e.refinements[fn.node] {
		value := result
		if rule.index >= 0 {
			value = args[rule.index]
		}
		// The current term, not the binding's original initializer, carries the
		// latest assignment. Never cache a predicate by identifier.
		check, err := e.predicate(rule.predicate, []term{value})
		if err != nil {
			return term{}, err
		}
		rule.used = true
		result.safe = e.define("Bool", all(result.safe, check.safe, check.value))
	}
	return result, nil
}
