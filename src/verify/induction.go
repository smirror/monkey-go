package verify

import (
	"fmt"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// Induction names ordinary checked Monkey functions. Decreases returns an
// integer. A Bool Invariant selects a single while loop; omit it for direct
// self-recursion. Both take the target parameters, then (for a loop) the
// mutable locals declared before the loop in source order.
type Induction struct {
	Invariant, Decreases string
}

// BuildInduction searches for a failed total-correctness obligation, not a
// bounded execution. A SAT witness can include an arbitrary loop head or a
// result allowed by a recursive contract, not necessarily a reachable trace.
func BuildInduction(checked *typecheck.Result, opts Options, spec Induction) (Query, error) {
	e, err := newEncoder(checked, opts, nil)
	if err != nil {
		return Query{}, err
	}
	if opts.MaxLoopIterations != 0 || opts.MaxRecursionDepth != 0 {
		return Query{}, fmt.Errorf("induction cannot be combined with unfolding bounds")
	}
	target, err := e.lookup(opts.Function)
	if err != nil {
		return Query{}, err
	}
	args, inputs, err := e.declareInputs(target)
	if err != nil {
		return Query{}, err
	}
	if err := validateInductionTarget(target, args); err != nil {
		return Query{}, err
	}
	measure, err := e.inductionMeasure(spec.Decreases)
	if err != nil {
		return Query{}, err
	}
	p := inductionProof{encoder: e, target: target, opts: opts, measure: measure, inputs: inputs}
	return p.buildInduction(args, spec.Invariant)
}

func validateInductionTarget(target function, args []term) error {
	if !inductionScalar(target.typ.Arguments()[0]) {
		return unsupported(target.node, "induction requires an integer or Bool result")
	}
	for _, arg := range args {
		if !inductionScalar(arg.typ) {
			return unsupported(target.node, "induction requires integer or Bool parameters")
		}
	}
	return nil
}

func (e *encoder) inductionMeasure(name string) (function, error) {
	measure, err := e.lookup(name)
	if err != nil {
		return function{}, fmt.Errorf("induction requires a decreases function: %w", err)
	}
	if measure.typ.Kind() != types.Function || measure.typ.Arguments()[0].Kind() != types.Integer {
		return function{}, unsupported(measure.node, "decreases must return an integer")
	}
	return measure, nil
}

func (p *inductionProof) buildInduction(args []term, invariant string) (Query, error) {
	pre, err := p.precondition(p.target, p.opts, args)
	if err != nil {
		return Query{}, err
	}
	var obligation string
	if invariant == "" {
		obligation, err = p.recursion(args)
	} else {
		obligation, err = p.loop(args, invariant)
	}
	if err != nil {
		return Query{}, err
	}
	return p.query(app("not", all(pre.safe, app("=>", pre.value, obligation))), p.inputs), nil
}

type inductionProof struct {
	*encoder
	target, measure function
	opts            Options
	inputs          []Input
	// Only set while translating the recursive target body.
	rank       term
	hypotheses []string
}

func inductionScalar(t *types.Type) bool {
	return t.Kind() == types.Integer || t.Kind() == types.Boolean
}

// Fresh symbols are universally quantified in the property (existential in
// the counterexample query). Restrict them only to inhabited source widths.
func (p *inductionProof) fresh(name string, t *types.Type) term {
	symbol := fmt.Sprintf("p%d", len(p.inputs))
	p.inputs = append(p.inputs, Input{name, symbol})
	fmt.Fprintf(&p.out, "(declare-const %s %s)\n", symbol, p.sort(t))
	if t.Kind() == types.Integer {
		fmt.Fprintf(&p.out, "(assert %s)\n", inRange(symbol, t))
	}
	return term{symbol, "true", t}
}

func natural(rank term) string {
	return all(rank.safe, app(">=", rank.value, "0"))
}

func decreases(before, after term) string {
	return all(natural(after), app("<", after.value, before.value))
}

func (p *inductionProof) recursion(args []term) (string, error) {
	rank, err := p.apply(p.measure, args)
	if err != nil {
		return "", err
	}
	p.rank = rank
	p.induction = p
	body, err := p.apply(p.target, args)
	p.induction = nil
	if err != nil {
		return "", err
	}
	if len(p.hypotheses) == 0 {
		return "", unsupported(p.target.node, "induction requires a direct self-call or a loop invariant")
	}
	post, err := p.postcondition(p.target, p.opts, args, body)
	if err != nil {
		return "", err
	}
	return all(natural(rank), app("=>", all(p.hypotheses...), all(body.safe, post.safe, post.value))), nil
}

// A call through another active function is not a direct induction step.
func (e *encoder) inductiveCall(fn function, args []term) (term, error) {
	p := e.induction
	if p == nil || p.target.node != fn.node {
		return term{}, unsupported(fn.node, "recursive calls require an explicit recursion bound")
	}
	if len(e.active) != 1 {
		return term{}, unsupported(fn.node, "induction requires direct self-recursion")
	}
	return p.recursiveCall(args)
}

// The ordinary expression encoder guards call safety by the execution path.
// The hypothesis, even for a syntactically present but unexecuted call, is
// available ONLY for a safe, in-domain, strictly smaller argument. By strong
// induction each such call has an actual result satisfying its contract.
// Never assume contracts for a nondecreasing edge or while encoding specs.
func (p *inductionProof) recursiveCall(args []term) (term, error) {
	p.induction = nil
	defer func() { p.induction = p }()
	params := p.target.typ.Parameters()
	if len(args) != len(params) {
		return term{}, fmt.Errorf("recursive argument count mismatch")
	}
	var checks []string
	for i, arg := range args {
		if !types.Equal(arg.typ, params[i].Type) {
			return term{}, fmt.Errorf("recursive argument type mismatch")
		}
		checks = append(checks, arg.safe)
		if arg.typ.Kind() == types.Integer {
			checks = append(checks, inRange(arg.value, arg.typ))
		}
	}
	pre, err := p.precondition(p.target, p.opts, args)
	if err != nil {
		return term{}, err
	}
	rank, err := p.apply(p.measure, args)
	if err != nil {
		return term{}, err
	}
	safe := p.define("Bool", all(all(checks...), pre.safe, pre.value, decreases(p.rank, rank)))
	result := p.fresh(fmt.Sprintf("call.%d", len(p.hypotheses)), p.target.typ.Arguments()[0])
	post, err := p.postcondition(p.target, p.opts, args, result)
	if err != nil {
		return term{}, err
	}
	p.hypotheses = append(p.hypotheses, app("=>", safe, all(post.safe, post.value)))
	result.safe = safe
	return result, nil
}
