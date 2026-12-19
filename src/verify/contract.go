package verify

import (
	"context"
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

// Only the selected function contributes assumptions. Ordinary calls still
// expand the full body, including calls across a module boundary.
func (e *encoder) condition(target function, opts Options, post bool) (function, error) {
	name, flag := opts.Requires, "--requires"
	if post {
		name, flag = opts.Ensures, "--ensures"
	}
	block := target.clause(post)
	if block == nil {
		if name == "" {
			return function{}, nil
		}
		return e.lookup(name)
	}
	if name != "" {
		return function{}, unsupported(block, "duplicate "+flag+" and inline clause")
	}
	return target.inlinePredicate(block, post)
}

func (f function) clause(post bool) *ast.BlockStatement {
	c := f.node.Contract
	if c == nil {
		return nil
	}
	if post {
		return c.Ensures
	}
	return c.Requires
}

// Reuse the resolved binding IDs and the external predicate encoder. The
// synthetic signature has no declaration in the program or module exports.
func (f function) inlinePredicate(block *ast.BlockStatement, post bool) (function, error) {
	params := f.node.Parameters
	if post {
		params = append(slices.Clone(params), f.node.Contract.Result)
	}
	signature, err := f.predicateType(post)
	if err != nil {
		return function{}, err
	}
	fn := &ast.FunctionLiteral{SourceLocation: block.SourceLocation, Parameters: params, Body: block}
	return function{f.unit, fn, signature}, nil
}

func (f function) predicateType(post bool) (*types.Type, error) {
	typesIn := f.typ.Parameters()
	if post {
		typesIn = append(typesIn, types.Parameter{Type: f.typ.Arguments()[0]})
	}
	return types.Callable(typesIn, types.Bool)
}

// ContractNotes reports specification weaknesses after a successful proof.
// The probes have independent input domains and share the caller's deadline.
func ContractNotes(ctx context.Context, checked *typecheck.Result, opts Options, modules []typecheck.ModuleSnapshot) []string {
	var notes []string
	for _, post := range []bool{false, true} {
		e, err := newEncoder(checked, opts, modules)
		if err != nil {
			return append(notes, "contract probe unavailable: "+err.Error())
		}
		fn, args, err := e.probeTarget(opts, post)
		if err != nil {
			return append(notes, "contract probe unavailable: "+err.Error())
		}
		if fn.node == nil {
			continue
		}
		status := e.probePredicate(ctx, fn, args, post)
		notes = append(notes, probeNote(post, status))
		if !post && status == Verified {
			break // No possible function result under this precondition.
		}
	}
	return notes
}

func (e *encoder) probeTarget(opts Options, post bool) (function, []term, error) {
	target, err := e.lookup(opts.Function)
	if err != nil {
		return function{}, nil, err
	}
	fn, err := e.condition(target, opts, post)
	if err != nil || fn.node == nil {
		return function{}, nil, err
	}
	// An external predicate may accept a wider union than the target.
	domain, err := target.predicateType(post)
	if err != nil {
		return function{}, nil, err
	}
	args, _, err := e.declareInputs(function{fn.unit, fn.node, domain})
	return fn, args, err
}

func probeNote(post bool, status Status) string {
	if post {
		switch status {
		case Verified:
			return "ensures: unconstrained (safe and true for every argument and result)"
		case Failed:
			return "ensures: checked"
		}
		return "ensures: generality unknown"
	}
	switch status {
	case Verified:
		return "requires: empty domain (vacuous verification)"
	case Failed:
		return "requires: satisfiable"
	}
	return "requires: satisfiability unknown"
}

func (e *encoder) probePredicate(ctx context.Context, fn function, args []term, post bool) Status {
	predicate, err := e.predicate(fn, args)
	if err != nil {
		return Unknown
	}
	goal := all(predicate.safe, predicate.value)
	if post {
		goal = app("not", goal)
	}
	// Only satisfiability matters. Do not ask for a model a second time.
	result, err := Solve(ctx, e.query(goal, nil))
	if err != nil {
		return Unknown
	}
	return result.Status
}

func (e *encoder) query(goal string, inputs []Input) Query {
	fmt.Fprintf(&e.out, "(assert %s)\n", goal)
	header := "(set-logic " + e.logic() + ")\n(set-option :produce-models true)\n"
	return Query{SMTLIB: header + e.out.String(), Inputs: inputs}
}
