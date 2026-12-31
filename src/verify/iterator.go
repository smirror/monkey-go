package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

// A step is a candidate, not necessarily an output. Its safety is owed
// when the consumer is still pulling, even if a filter discards it. The
// item is meaningful only when emitted. end is the additional obligation
// for exhausting the plan (including the source cutoff).
type iteratorStep struct {
	item       term
	emit, safe string
}

type iteratorPlan struct {
	steps []iteratorStep
	end   string
	depth int // active expansions through flatMap callback results
}

// Each stage gets a fresh identity. Only construction safety belongs to
// the term; the immutable trace is replayed independently at each terminal.
func (e *encoder) rememberIterator(n *ast.CallExpression, p iteratorPlan, safe string) (term, error) {
	t := e.nodeType(n)
	if e.iteratorPlans == nil {
		e.iteratorPlans = make(map[string]iteratorPlan)
	}
	v := e.result(t, strconv.Itoa(e.next+1), safe)
	e.iteratorPlans[v.value] = p
	return v, nil
}

// Replaying a symbolic trace is valid for value data, not for freshly
// allocated identities (including identities nested in mapped results).
func iteratorData(t *types.Type) bool {
	t = types.ScalarBase(t)
	switch t.Kind() {
	case types.Array, types.Tuple, types.Option, types.Result, types.Union:
		return !slices.ContainsFunc(t.Arguments(), func(a *types.Type) bool { return !iteratorData(a) })
	case types.String, types.Unit, types.None, types.Never:
		return true
	default:
		return scalar(t)
	}
}

func (e *encoder) iteratorElement(n ast.Node, t *types.Type) error {
	if !iteratorData(t) {
		return unsupported(n, "Iterator traversal requires value elements")
	}
	return e.register(t)
}

func (e *encoder) iteratorTrace(n ast.Node, r term) (iteratorPlan, error) {
	p, ok := e.iteratorPlans[r.value]
	if !ok {
		return iteratorPlan{}, unsupported(n, "expected a locally constructed Iterator or range")
	}
	e.budget -= len(p.steps)
	if e.budget < 0 {
		return iteratorPlan{}, unsupported(n, "Iterator expansion limit exceeded")
	}
	p.steps = slices.Clone(p.steps)
	return p, nil
}

func (e *encoder) iteratorMethod(n *ast.CallExpression, field *ast.FieldExpression, env bindings) (term, error) {
	r, err := e.expression(field.Left, env)
	if err != nil {
		return term{}, err
	}
	if field.Name.Literal == "iter" {
		return e.iteratorSource(n, r)
	}
	p, err := e.iteratorTrace(n, r)
	if err != nil {
		return term{}, err
	}
	call := iteratorCall{n, field.Name.Literal, env, r.safe}
	switch call.name {
	case "take", "zip":
		return e.iteratorArgument(call, p)
	case "map", "filter", "flatMap", "enumerate":
		return e.iteratorStage(call, p)
	default:
		return e.iteratorTerminal(call, p)
	}
}

type iteratorCall struct {
	n    *ast.CallExpression
	name string
	env  bindings
	safe string
}

// Bind by checked declaration ID. The callback has an isolated, pure
// expression block; mutable cells cannot be snapshotted at construction.
func (e *encoder) iteratorClosure(c iteratorCall) (function, bindings, error) {
	literal, ok := c.n.Arguments[len(c.n.Arguments)-1].(*ast.FunctionLiteral)
	if !ok {
		return function{}, nil, unsupported(c.n, "Iterator callback requires a function literal")
	}
	fn := function{e.proofUnit, literal, e.nodeType(literal)}
	if err := e.signature(fn); err != nil {
		return function{}, nil, unsupported(literal, err.Error())
	}
	env := make(bindings)
	for id, capture := range e.analysis.Frames[e.analysis.Functions[literal]].Captures {
		if capture.ByCell {
			return function{}, nil, unsupported(literal, "Iterator callback captures a cell")
		}
		if v, ok := c.env[id]; ok {
			env[id] = v
		}
	}
	return fn, env, nil
}

func (e *encoder) iteratorCallback(c iteratorCall, args ...term) (term, error) {
	fn, env, err := e.iteratorClosure(c)
	if err != nil {
		return term{}, err
	}
	safe := "true"
	for i, param := range fn.node.Parameters {
		arg, err := e.widen(param, args[i], fn.typ.Parameters()[i].Type)
		if err != nil {
			return term{}, err
		}
		env[e.analysis.Declarations[param]] = term{arg.value, "true", arg.typ}
		safe = all(safe, arg.safe)
	}
	// A callback owns its return boundary, but keeps its captured bindings.
	flow, result, targets := e.flow, e.controlResult, e.loopTargets
	e.flow, e.controlResult, e.loopTargets = nil, fn.typ.Arguments()[0], nil
	defer func() { e.flow, e.controlResult, e.loopTargets = flow, result, targets }()
	v, err := e.structuredFunction(fn.node.Body, e.controlResult, env)
	if err != nil {
		return term{}, err
	}
	v.safe = all(safe, v.safe)
	return v, nil
}
