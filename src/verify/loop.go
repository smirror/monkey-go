package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

func (e *encoder) statementExpression(node ast.Expression, env bindings, allowState bool) (term, error) {
	n, ok := node.(*ast.InfixExpression)
	if !ok { return e.statementValue(node,env,allowState) }
	if !token.IsAssignment(n.Operator) {
		return e.statementValue(node, env, allowState)
	}
	arithmetic := token.CompoundOperator(n.Operator)
	if !allowState || e.maxLoopIterations==0 { return term{}, unsupported(n, "assignment requires explicit local-state verification") }
	if hasControl(n.Left) {return term{},unsupported(n,"control transfer in assignment target")}
	path:=ast.AssignmentPathOf(n.Left)
	if path.Root==nil {return term{},unsupported(n,"unsupported assignment path")}
	ref:=e.analysis.References[path.Root]
	root,present:=env[ref.Binding]
	binding:=e.analysis.Bindings[ref.Binding]
	if !present || !binding.Mutable || (ref.Use!=semantic.Write && ref.Use!=semantic.ReadWrite) {
		return term{},unsupported(n,"assignment requires a mutable local value")
	}
	old,slots,err:=e.captureValuePath(path,root,env,n.Operator=="=")
	if err!=nil{return term{},err}
	// Capturing the target can already fault before the RHS exits.
	if e.flow!=nil { e.requireNormal(old.safe) }
	value,err:=e.expression(n.Right,env)
	if err!=nil{return term{},err}
	if e.flow!=nil && value.typ.Kind()==types.Never && e.nodeType(n).Kind()==types.Never {return value,nil}
	value,err=e.widen(n,value,old.typ);if err!=nil{return term{},err}
	if !types.Equal(e.nodeType(n),old.typ){return term{},unsupported(n,"assignment result type mismatch")}
	if arithmetic!="" {
		base := types.ScalarBase(old.typ)
		if base.Kind() != types.Integer {
			return term{}, unsupported(n, "compound assignment requires integer operands")
		}
		value = e.arithmetic(arithmetic, base, old, value)
		value.typ = old.typ
	}
	safe:=all(old.safe,value.safe)
	replacement:=value
	for i:=len(slots)-1;i>=0;i-- {replacement=slots[i].replace(e,replacement)}
	if e.flow!=nil {
		// An exit on the RHS skips the store, not earlier local writes.
		replacement.value=e.define(e.sort(root.typ),app("ite",normalSignal(e.flow.signal),replacement.value,env[ref.Binding].value))
	}
	env[ref.Binding]=term{replacement.value,"true",root.typ}
	return e.result(value.typ,value.value,safe),nil
}

// Merge only cells that existed before the body. New iteration locals are
// discarded, exactly as with the interpreter's fresh enclosed environment.
// Stable order makes SMT output reproducible.
func (e *encoder) mergeLoopState(env, next bindings, run string) {
	for _, id := range slices.Sorted(maps.Keys(env)) {
		old, updated := env[id], next[id]
		if old.value != updated.value {
			env[id] = term{e.define(e.sort(old.typ), app("ite", run, updated.value, old.value)), "true", old.typ}
		}
	}
}

func (e *encoder) loopTick(node ast.Node) error {
	e.budget--
	if e.budget < 0 { return unsupported(node, "expression expansion limit exceeded") }
	return nil
}

func (e *encoder) whileLoop(n *ast.WhileStatement,env bindings)(term,error){
	return e.plainLoop(e.whileControl(n,env))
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
		body, err := e.scopedControlBlock(n.Body, next)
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

func (e *encoder) forLoop(n *ast.ForInStatement,env bindings)(term,error){
	return e.plainLoop(e.forControl(n,env))
}
func (e *encoder) forControl(n *ast.ForInStatement, env bindings) (controlOutcome, error) {
	if n.PatternMutable || (n.Variable != nil && n.Variable.Mutable) {
		return controlOutcome{}, unsupported(n, "mutable iteration variables")
	}
	if n.Pattern != nil && e.nodeType(n.Iterable).Kind() != types.Array {
		return controlOutcome{}, unsupported(n, "destructuring verification requires Array iteration")
	}
	if e.nodeType(n.Iterable).Kind()==types.Array{return e.arrayForControl(n,env)}
	out:=normalControl(controlUnit("true"))
	call, ok := n.Iterable.(*ast.CallExpression)
	if !ok { return controlOutcome{}, unsupported(n, "only builtin range iteration is supported") }
	name, ok := call.Function.(*ast.Identifier)
	if !ok || name.Value != "range" || e.analysis.References[name].Access != semantic.BuiltinAccess {
		return controlOutcome{}, unsupported(n, "only resolved builtin range iteration is supported")
	}
	if len(call.Arguments) < 1 || len(call.Arguments) > 3 { return controlOutcome{}, unsupported(n, "range arity") }
	id := e.analysis.Declarations[n.Variable]
	if id == 0 || !types.Equal(e.bindingType(id), types.I64) {
		return controlOutcome{}, unsupported(n, "range iteration binding must be i64")
	}
	var args []term
	for _, arg := range call.Arguments {
		next:=maps.Clone(env)
		part, err := e.controlExpression(arg, next)
		if err != nil { return controlOutcome{}, err }
		run:=e.step(&out,"true",part)
		e.mergeLoopState(env,next,run)
		t:=part.value
		if !types.Equal(t.typ, types.I64) { return controlOutcome{}, unsupported(arg, "range arguments must be i64") }
		args = append(args, t)
	}
	start, stop, step := "0", args[0].value, "1"
	if len(args) >= 2 { start, stop = args[0].value, args[1].value }
	if len(args) == 3 { step = args[2].value }
	target:=e.enterLoop(n.Label)
	defer e.leaveLoop()
	active:=normalSignal(out.signal)
	safe := e.define("Bool", all(out.value.safe, app("=>",active,app("distinct", step, "0"))))
	positive := e.define("Bool", app(">", step, "0"))
	// The interpreter stops on an overflowing range advance. Mathematical
	// progression has the same emitted elements: the next number beyond
	// i64 cannot satisfy the exclusive in-range stop comparison.
	for i := 0; i <= e.maxLoopIterations; i++ {
		if err := e.loopTick(n); err != nil { return controlOutcome{}, err }
		current := e.define("Int", app("+", start, app("*", strconv.Itoa(i), step)))
		run := e.define("Bool", all(active, app("distinct", step, "0"), app("ite", positive, app("<", current, stop), app(">", current, stop))))
		if i == e.maxLoopIterations {
			safe = e.define("Bool", app("and", safe, app("not", run)))
			break
		}
		next := maps.Clone(env)
		next[id] = term{current, "true", types.I64}
		body,err:=e.scopedControlBlock(n.Body,next)
		if err != nil { return controlOutcome{}, err }
		safe = e.define("Bool", app("and", safe, app("=>", run, app("and", inRange(current, types.I64), body.value.safe))))
		e.mergeLoopState(env,next,run)
		active=e.loopTransition(target,run,body,&out)
	}
	out.value=controlUnit(safe)
	return out,nil
}
