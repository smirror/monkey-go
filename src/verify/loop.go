package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

// Merge only cells that existed before the body. New iteration locals are
// discarded, exactly as with the interpreter's fresh enclosed environment.
// Stable order makes SMT output reproducible.
func (e *encoder) mergeLoopState(env, next bindings, run string) {
	for _, id := range slices.Sorted(maps.Keys(env)) {
		old, updated := env[id], next[id]
		if run == "true" {
			env[id] = updated
			continue
		}
		if old.value != updated.value {
			out := term{e.define(e.sort(old.typ), app("ite", run, updated.value, old.value)), old.safe, old.typ}
			env[id] = e.joinMapKeys(out, updated, old)
		}
	}
}

func (e *encoder) loopTick(node ast.Node) error {
	e.budget--
	if e.budget < 0 {
		return unsupported(node, "expression expansion limit exceeded")
	}
	return nil
}

// The condition runs outside the loop's own control scope, including on
// the final cutoff check. Its local effects precede both exit and fallthrough.
func (e *encoder) whileCondition(n *ast.WhileStatement, next bindings) (controlOutcome, error) {
	cond, err := e.controlExpression(n.Condition, next)
	if err != nil {
		return controlOutcome{}, err
	}
	subject := cond.value
	if n.Pattern != nil {
		test, err := e.pattern(n.Pattern, subject.typ, subject.value, next)
		cond.value = term{test, subject.safe, types.Bool}
		return cond, err
	}
	if !controlBool(subject.typ) {
		return controlOutcome{}, unsupported(n, "while requires Bool")
	}
	return cond, nil
}

func (e *encoder) whileControl(n *ast.WhileStatement, env bindings) (controlOutcome, error) {
	if e.maxLoopIterations == 0 {
		return controlOutcome{}, unsupported(n, "while requires explicit loop verification")
	}
	out := normalControl(controlUnit("true"))
	active := "true"
	for i := 0; i <= e.maxLoopIterations; i++ {
		if err := e.loopTick(n); err != nil {
			return controlOutcome{}, err
		}
		next := maps.Clone(env)
		cond, err := e.whileCondition(n, next)
		if err != nil {
			return controlOutcome{}, err
		}
		check := e.step(&out, active, cond)
		e.mergeLoopState(env, next, check)
		run := e.define("Bool", all(active, normalSignal(out.signal), cond.value.value))
		if i == e.maxLoopIterations {
			out.value.safe = e.define("Bool", all(out.value.safe, app("not", run)))
			break
		}
		target := e.enterLoop(n.Label)
		body, err := e.controlBlock(n.Body, next)
		e.leaveLoop()
		if err != nil {
			return controlOutcome{}, err
		}
		out.value.safe = e.define("Bool", all(out.value.safe, app("=>", run, body.value.safe)))
		e.mergeLoopState(env, next, run)
		active = e.loopTransition(target, run, body, &out)
	}
	return out, nil
}

func (e *encoder) forControl(n *ast.ForInStatement, env bindings) (controlOutcome, error) {
	if e.maxLoopIterations == 0 {
		return controlOutcome{}, unsupported(n, "for requires explicit loop verification")
	}
	if n.PatternMutable {
		return controlOutcome{}, unsupported(n, "mutable iteration pattern")
	}
	if n.Variable != nil && n.Variable.Mutable {
		return controlOutcome{}, unsupported(n, "mutable iteration variable")
	}
	switch e.nodeType(n.Iterable).Kind() {
	case types.Array:
		return e.arrayForControl(n, env)
	case types.Never:
		return e.exitingFor(n, env)
	case types.Range:
		return e.rangeControl(n, env)
	}
	return controlOutcome{}, unsupported(n, "only Array and builtin range iteration are supported")
}

// An exiting iterable never installs an iteration binding or enters the
// loop. Still validate the body in isolation so unsupported code fails closed.
func (e *encoder) exitingFor(n *ast.ForInStatement, env bindings) (controlOutcome, error) {
	out, err := e.controlExpression(n.Iterable, env)
	if err != nil {
		return controlOutcome{}, err
	}
	local := maps.Clone(env)
	if n.Variable != nil {
		local[e.analysis.Declarations[n.Variable]] = out.value
	}
	e.enterLoop(n.Label)
	defer e.leaveLoop()
	_, err = e.controlBlock(n.Body, local)
	return out, err
}

func (e *encoder) rangeCall(n ast.Expression) (*ast.CallExpression, error) {
	call, ok := n.(*ast.CallExpression)
	if !ok {
		return nil, unsupported(n, "only builtin range iteration is supported")
	}
	name, ok := call.Function.(*ast.Identifier)
	if !ok || name.Value != "range" {
		return nil, unsupported(n, "only builtin range iteration is supported")
	}
	if e.analysis.References[name].Access != semantic.BuiltinAccess {
		return nil, unsupported(n, "unresolved range")
	}
	if len(call.Arguments) < 1 || len(call.Arguments) > 3 {
		return nil, unsupported(n, "range arity")
	}
	return call, nil
}

func (e *encoder) rangeArg(arg ast.Expression, env bindings, out *controlOutcome) (string, error) {
	next := maps.Clone(env)
	part, err := e.controlExpression(arg, next)
	if err != nil {
		return "", err
	}
	run := e.step(out, "true", part)
	e.mergeStatement(env, next, run)
	if part.value.typ.Kind() == types.Never {
		return "0", nil
	}
	if !types.Equal(part.value.typ, types.I64) {
		return "", unsupported(arg, "range arguments must be i64")
	}
	return part.value.value, nil
}

type integerRange struct{ start, stop, step, positive string }

func (e *encoder) rangeHeader(node ast.Expression, env bindings, out *controlOutcome) (integerRange, error) {
	call, err := e.rangeCall(node)
	if err != nil {
		return integerRange{}, err
	}
	var args []string
	for _, arg := range call.Arguments {
		value, err := e.rangeArg(arg, env, out)
		if err != nil {
			return integerRange{}, err
		}
		args = append(args, value)
	}
	r := integerRange{start: "0", stop: args[0], step: "1"}
	if len(args) >= 2 {
		r.start, r.stop = args[0], args[1]
	}
	if len(args) == 3 {
		r.step = args[2]
	}
	r.positive = e.define("Bool", app(">", r.step, "0"))
	out.value.safe = e.define("Bool", all(out.value.safe, app("=>", normalSignal(out.signal), app("distinct", r.step, "0"))))
	return r, nil
}

// Range is not an SMT value. Execute any macro prefix before capturing the
// trailing builtin's arguments, still outside the new loop's control scope.
func (e *encoder) rangeSource(node ast.Expression, env bindings, out *controlOutcome) (integerRange, error) {
	macro, ok := node.(*ast.MacroExpansion)
	if !ok {
		return e.rangeHeader(node, env, out)
	}
	if err := e.charge(); err != nil {
		return integerRange{}, err
	}
	prefix := *macro.Body
	last := len(prefix.Statements) - 1
	if last < 0 {
		return integerRange{}, unsupported(node, "empty range macro")
	}
	tail, ok := prefix.Statements[last].(*ast.ExpressionStatement)
	if !ok {
		return integerRange{}, unsupported(node, "expected a trailing range expression")
	}
	prefix.Statements = prefix.Statements[:last]
	local := maps.Clone(env)
	part, err := e.controlBlock(&prefix, local)
	if err != nil {
		return integerRange{}, err
	}
	run := e.step(out, "true", part)
	r, err := e.rangeSource(tail.Expression, local, out)
	e.mergeLoopState(env, local, run)
	e.exportMacro(macro, env, local)
	return r, err
}

// Mathematical progression emits the same elements as stop-on-overflow:
// the first number beyond i64 cannot satisfy the exclusive stop comparison.
func (e *encoder) rangeControl(n *ast.ForInStatement, env bindings) (controlOutcome, error) {
	if n.Pattern != nil {
		return controlOutcome{}, unsupported(n, "destructuring verification requires Array iteration")
	}
	id := e.analysis.Declarations[n.Variable]
	if id == 0 || !types.Equal(e.bindingType(id), types.I64) {
		return controlOutcome{}, unsupported(n, "range iteration binding must be i64")
	}
	out := normalControl(controlUnit("true"))
	r, err := e.rangeSource(n.Iterable, env, &out)
	if err != nil {
		return controlOutcome{}, err
	}
	iteration := func(i string, next bindings) (string, string, error) {
		current := e.define("Int", app("+", r.start, app("*", i, r.step)))
		next[id] = term{current, "true", types.I64}
		inside := app("ite", r.positive, app("<", current, r.stop), app(">", current, r.stop))
		return all(app("distinct", r.step, "0"), inside), inRange(current, types.I64), nil
	}
	return e.unrollFor(n, env, out, iteration)
}

// The header has already run, before this loop becomes a control target.
// Each iteration supplies the continuation test and binding obligations.
type iterationBinding func(string, bindings) (string, string, error)

func (e *encoder) unrollFor(n *ast.ForInStatement, env bindings, out controlOutcome, bind iterationBinding) (controlOutcome, error) {
	target := e.enterLoop(n.Label)
	defer e.leaveLoop()
	active := normalSignal(out.signal)
	for i := 0; i <= e.maxLoopIterations; i++ {
		if err := e.loopTick(n); err != nil {
			return controlOutcome{}, err
		}
		next := maps.Clone(env)
		more, valid, err := bind(strconv.Itoa(i), next)
		if err != nil {
			return controlOutcome{}, err
		}
		run := e.define("Bool", all(active, more))
		if i == e.maxLoopIterations {
			out.value.safe = e.define("Bool", all(out.value.safe, app("not", run)))
			break
		}
		body, err := e.controlBlock(n.Body, next)
		if err != nil {
			return controlOutcome{}, err
		}
		out.value.safe = e.define("Bool", all(out.value.safe, app("=>", run, all(valid, body.value.safe))))
		e.mergeLoopState(env, next, run)
		active = e.loopTransition(target, run, body, &out)
	}
	return out, nil
}

func (e *encoder) arrayForControl(n *ast.ForInStatement, env bindings) (controlOutcome, error) {
	out, err := e.controlExpression(n.Iterable, env)
	if err != nil {
		return controlOutcome{}, err
	}
	// Snapshot once, even if the source is rebound while iterating.
	array := out.value
	out.value = controlUnit(array.safe)
	element := array.typ.Arguments()[0]
	id := e.analysis.Declarations[n.Variable]
	valid := id != 0 && types.Equal(e.bindingType(id), element)
	if n.Pattern == nil && !valid {
		return controlOutcome{}, unsupported(n, "array iteration binding type")
	}
	iteration := func(index string, next bindings) (string, string, error) {
		more := app("<", index, app("seq.len", array.value))
		item := app("seq.nth", array.value, index)
		if n.Pattern != nil {
			condition, err := e.pattern(n.Pattern, element, item, next)
			return more, condition, err
		}
		next[id] = term{item, "true", element}
		return more, "true", nil
	}
	return e.unrollFor(n, env, out, iteration)
}
