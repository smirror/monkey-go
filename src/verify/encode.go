package verify

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"strconv"
)

type bindings map[semantic.BindingID]term

func unsupported(node ast.Node, message string) error {
	span := node.Span()
	if span.Source != nil {
		return fmt.Errorf("%s:%d:%d: verification unsupported: %s", span.Source.Name, span.Start.Line, span.Start.Column, message)
	}
	return fmt.Errorf("verification unsupported: %s", message)
}

func (e *encoder) apply(fn function, args []term) (term, error) {
	return e.applyWithBindings(fn, args, make(bindings))
}

func (e *encoder) applyWithBindings(fn function, args []term, env bindings) (term, error) {
	// A callee owns its return boundary, even during a propagating argument expression.
	previousFlow:=e.propagation
	e.propagation=nil
	defer func(){e.propagation=previousFlow}()
	// Control targets and returned values cannot cross a call boundary.
	previousResult,previousTargets:=e.controlResult,e.loopTargets
	e.controlResult=nil
	e.loopTargets=nil
	defer func(){e.controlResult,e.loopTargets=previousResult,previousTargets}()
	if err := e.signature(fn); err != nil { return term{}, unsupported(fn.node, err.Error()) }
	depth := e.active[fn.node]
	if depth > 0 && e.maxRecursionDepth == 0 {
		return term{}, unsupported(fn.node, "recursive calls require an explicit recursion bound")
	}
	safe, err := e.bindArguments(fn, args, env)
	if err != nil { return term{}, err }
	return e.applyBody(fn, env, depth, safe)
}

func (e *encoder) bindArguments(fn function, args []term, env bindings) (string, error) {
	if len(args) != len(fn.node.Parameters) { return "", fmt.Errorf("contract or call parameter count mismatch") }
	safe := "true"
	for i, param := range fn.node.Parameters {
		arg := args[i]
		var err error
		arg,err=e.widen(param,arg,fn.typ.Parameters()[i].Type);if err!=nil {return "",err}
		id := e.analysis.Declarations[param]
		if id == 0 { return "", unsupported(param, "missing resolved parameter") }
		env[id] = term{arg.value, "true", arg.typ}
		safe = app("and", safe, arg.safe)
	}
	return safe, nil
}

func (e *encoder) applyBody(fn function, env bindings, depth int, safe string) (term, error) {
	// A reachable cutoff is an unsatisfied safety obligation, never a
	// successful proof obtained by assuming recursion away.
	if depth > 0 && depth >= e.maxRecursionDepth {
		typ := fn.typ.Arguments()[0]
		return term{e.placeholder(typ), "false", typ}, nil
	}
	e.active[fn.node] = depth + 1
	defer func() {
		if depth == 0 { delete(e.active, fn.node) } else { e.active[fn.node] = depth }
	}()
	e.controlResult=fn.typ.Arguments()[0]
	if len(fn.node.Body.Statements) == 0 && types.Equal(e.controlResult, types.UnitType) { return controlUnit(safe), nil }
	body, err := e.functionBlock(fn.node.Body, fn.typ.Arguments()[0], env)
	if err != nil { return term{}, err }
	body,err=e.widen(fn.node,body,fn.typ.Arguments()[0]);if err!=nil {return term{},err}
	return e.result(body.typ, body.value, app("and", safe, body.safe)), nil
}

// Plain blocks carry ordinary values only. Structured statement-level
// exits are encoded by controlBlock; nested expression contexts remain
// conservative about control transfer and caller state.
func (e *encoder) block(block *ast.BlockStatement, env bindings, tailReturn, allowState bool) (term, error) {
	if block == nil { return term{}, fmt.Errorf("verification requires a value-producing block") }
	if len(block.Statements) == 0 {
		if allowState && !tailReturn { return term{"true", "true", types.UnitType}, nil }
		return term{}, unsupported(block, "empty block")
	}
	safe := "true"
	var result term
	for i, stmt := range block.Statements {
		var err error
		switch n := stmt.(type) {
		case *ast.ExpressionStatement:
			result, err = e.statementExpression(n.Expression, env, allowState)
		case *ast.LetStatement:
			if n.Constant || (n.Mutable && (!allowState || e.maxLoopIterations == 0)) { return term{}, unsupported(n, "mutable locals require explicit loop verification in a stateful block; const is unsupported") }
			id:=e.analysis.Declarations[n.Name]
			if id==0 {return term{},unsupported(n,"missing local binding")}
			if e.localCallback(n, block) {continue}
			result,err=e.initializeLocal(n,id,env,allowState)
		case *ast.DestructureStatement:
			result,err=e.immutableDestructure(n,env)
		case *ast.WhileStatement:
			if !allowState || e.maxLoopIterations == 0 { return term{}, unsupported(n, "while requires explicit loop verification in a stateful block") }
			result, err = e.whileLoop(n, env)
		case *ast.ForInStatement:
			if !allowState || e.maxLoopIterations == 0 { return term{}, unsupported(n, "for requires explicit loop verification in a stateful block") }
			result, err = e.forLoop(n, env)
		case *ast.ReturnStatement:
			if !tailReturn || i != len(block.Statements)-1 || n.ReturnValue == nil {
				return term{}, unsupported(n, "only a final value return is supported")
			}
			result, err = e.statementValue(n.ReturnValue, env,allowState)
		default:
			return term{}, unsupported(stmt, fmt.Sprintf("statement %T", stmt))
		}
		if err != nil { return term{}, err }
		safe = e.define("Bool", app("and", safe, result.safe))
	}
	return term{result.value, safe, result.typ}, nil
}

func (e *encoder) initializeLocal(n *ast.LetStatement, id semantic.BindingID, env bindings, allowState bool) (term, error) {
	value, err := e.statementValue(n.Value, env, allowState)
	if err != nil { return term{}, err }
	value, err = e.widen(n, value, e.bindingType(id))
	if err != nil { return term{}, err }
	env[id] = term{value.value, "true", value.typ}
	return value, nil
}

func (e *encoder) expression(node ast.Expression, env bindings) (term, error) {
	value,err:=e.packedExpression(node,env)
	if err==nil && e.propagation!=nil {e.propagation.require(e,value.safe)}
	return value,err
}

func checkedLiteral(node ast.Expression, typ *types.Type) (term, bool, error) {
	switch n := node.(type) {
	case *ast.Boolean:
		return term{strconv.FormatBool(n.Value), "true", typ}, true, nil
	case *ast.UnitLiteral:
		return term{"true", "true", typ}, true, nil
	}
	if definedScalar(typ) {
		value, ok := definedLiteral(node, typ)
		return value, ok, nil
	}
	if typ.Kind() == types.Float {
		value, ok := floatLiteralTerm(node, typ)
		return value, ok, nil
	}
	if typ.Kind() != types.Integer {
		return term{}, false, nil
	}
	value, ok := literalfit.IntegerValue(node)
	if !ok {
		return term{}, false, nil
	}
	if !types.IntegerFitsBig(typ, value) {
		return term{}, true, unsupported(node, "integer literal out of range")
	}
	return term{numeral(value), "true", typ}, true, nil
}

func (e *encoder) identifier(n *ast.Identifier,typ *types.Type,env bindings)(term,error){
	ref:=e.analysis.References[n]
	if decl:=e.constants[ref.Binding];decl!=nil{return e.checkedConstant(decl,typ)}
	t,ok:=env[ref.Binding]
	if !ok||ref.Use!=semantic.Read{return term{},unsupported(n,"nonlocal or unsupported binding")}
	return e.refine(n,t,typ)
}

func (e *encoder) expressionValue(node ast.Expression, env bindings) (term, error) {
	e.budget--
	if e.budget < 0 { return term{}, unsupported(node, "expression expansion limit exceeded") }
	typ := e.nodeType(node)
	if err := e.register(typ); err != nil { return term{}, unsupported(node, err.Error()) }
	if literal, ok, err := checkedLiteral(node, typ); ok {
		return literal, err
	}
	switch n := node.(type) {
	case *ast.PropagateExpression:
		return e.propagate(n,typ,env)
	case *ast.StringLiteral:
		return e.textLiteral(n, typ)
	case *ast.Identifier:
		return e.identifier(n,typ,env)
	case *ast.PrefixExpression:
		return e.prefix(n, typ, env)
	case *ast.InfixExpression:
		return e.binary(n, typ, env)
	case *ast.IfExpression:
		return e.conditional(n, typ, env,false)
	case *ast.CallExpression:
		return e.call(n, typ, env)
	case *ast.MatchExpression:
		return e.match(n, typ, env)
	case *ast.FunctionLiteral:
		return term{}, unsupported(n, "first-class closures and bound method values")
	case *ast.MacroExpansion:
		return e.macroValue(n, typ, env)
	default:
		return e.compositeExpression(node, typ, env)
	}
}

// Use the checked body as an expression block. Do not give it a return
// boundary or let it grant stateful operations to the surrounding expression.
func (e *encoder) macroValue(n *ast.MacroExpansion, typ *types.Type, env bindings) (term, error) {
	if len(n.Body.Statements) == 0 {
		return term{"true", "true", types.UnitType}, nil
	}
	value, err := e.block(n.Body, maps.Clone(env), false, false)
	if err != nil {
		return term{}, err
	}
	return e.widen(n, value, typ)
}

func (e *encoder) compositeExpression(node ast.Expression, typ *types.Type, env bindings) (term, error) {
	switch n := node.(type) {
	case *ast.RecordLiteral:
		return e.record(n, typ, env)
	case *ast.TupleLiteral:
		return e.tuple(n, typ, env)
	case *ast.FieldExpression:
		return e.field(n, typ, env)
	case *ast.IndexExpression:
		return e.index(n, typ, env)
	case *ast.SliceExpression:
		return e.slice(n, typ, env)
	default:
		return e.collectionLiteral(node, typ, env)
	}
}

func (e *encoder) collectionLiteral(node ast.Expression, typ *types.Type, env bindings) (term, error) {
	switch n := node.(type) {
	case *ast.ArrayLiteral:
		return e.arrayLiteral(n,typ,env)
	case *ast.HashMapLiteral:
		return e.mapLiteral(n,typ,env)
	case *ast.MatrixLiteral:
		return e.matrixLiteral(n,typ,env)
	default:
		return term{}, unsupported(node, fmt.Sprintf("expression %T", node))
	}
}

func (e *encoder) prefix(n *ast.PrefixExpression, typ *types.Type, env bindings) (term, error) {
	x, err := e.expression(n.Right, env)
	if err != nil { return term{}, err }
	if !types.Equal(x.typ, typ) {
		return term{}, unsupported(n, "prefix operand type")
	}
	base := types.ScalarBase(typ)
	switch {
	case n.Operator == "!" && types.Equal(typ, types.Bool):
		return e.result(typ, app("not", x.value), x.safe), nil
	case n.Operator == "~" && base.Kind() == types.Integer:
		out := e.bitwise("~", base, x, term{safe: "true"})
		out.typ = typ
		return out, nil
	case n.Operator == "-" && base.Kind() == types.Float:
		return e.result(typ, app("fp.neg", x.value), x.safe), nil
	case n.Operator == "-" && base.Kind() == types.Integer && base.Signed():
		v := e.define("Int", app("-", x.value))
		return e.result(typ, v, all(x.safe, inRange(v, base))), nil
	default:
		return term{}, unsupported(n, "prefix operation")
	}
}

// Only a statement-level conditional may update surrounding local values.
func (e *encoder) statementValue(n ast.Expression,env bindings,allowState bool)(term,error){
	if e.propagation==nil && allowState && e.maxLoopIterations>0 {
		if x,ok:=n.(*ast.IfExpression);ok {
			if err:=e.charge();err!=nil{return term{},err}
			typ:=e.nodeType(n)
			if err:=e.register(typ);err!=nil{return term{},unsupported(n,err.Error())}
			return e.conditional(x,typ,env,true)
		}
	}
	return e.expression(n,env)
}

func (e *encoder) conditional(n *ast.IfExpression, typ *types.Type, env bindings,allowState bool) (term, error) {
	cond, err := e.expression(n.Condition, env)
	if err != nil { return term{}, err }
	if !types.Equal(cond.typ,types.Bool){return term{},unsupported(n,"if requires Bool")}
	left,right:=maps.Clone(env),maps.Clone(env)
	a,err:=e.block(n.Consequence,left,false,allowState)
	if err!=nil{return term{},err}
	b:=term{"true","true",types.UnitType}
	if n.Alternative!=nil {
		b,err=e.block(n.Alternative,right,false,allowState)
		if err!=nil{return term{},err}
		a,err=e.widen(n,a,typ);if err!=nil{return term{},err}
		b,err=e.widen(n,b,typ);if err!=nil{return term{},err}
	} else {
		if !types.Equal(typ,types.UnitType){return term{},unsupported(n,"if without else must yield Unit")}
		a=term{"true",a.safe,types.UnitType}
	}
	if allowState {
		// Both branches start from the same state. Select the false branch
		// first, then override with true-branch values. No new branch-local
		// binding is visible after the join.
		e.mergeLoopState(env,right,app("not",cond.value))
		e.mergeLoopState(env,left,cond.value)
	}
	return e.result(typ,app("ite",cond.value,a.value,b.value),all(cond.safe,app("ite",cond.value,a.safe,b.safe))),nil
}

func (e *encoder) call(n *ast.CallExpression, typ *types.Type, env bindings) (term, error) {
	if e.checked.ConversionTarget(n) != nil {
		if typ.Kind()==types.Defined || (len(n.Arguments)==1 && e.nodeType(n.Arguments[0]).Kind()==types.Defined){return e.definedConversion(n,typ,env)}
		return e.numericConversion(n,typ,env)
	}
	if op,target:=e.checked.TensorConstructor(n);target!=nil{return e.tensorConstructor(n,op,env)}
	if field:=e.callField(n);field!=nil{return e.fieldCall(n,field,env)}
	name, ok := n.Function.(*ast.Identifier)
	if index,explicit:=n.Function.(*ast.IndexExpression);explicit && e.analysis.TypeApplications[index] {
		name,ok=index.Left.(*ast.Identifier)
	}
	if !ok { return term{}, unsupported(n, "only direct calls to checked top-level functions are supported") }
	binding:=e.analysis.Bindings[e.analysis.References[name].Binding]
	if binding.Kind==semantic.BuiltinBinding && (binding.Symbol.Name=="none" || binding.Symbol.Name=="some" || binding.Symbol.Name=="ok" || binding.Symbol.Name=="err") {
		return e.tag(n,binding.Symbol.Name,n.Arguments,typ,env)
	}
	return e.directCall(n,e.functions[e.analysis.References[name].Binding],env)
}

func(e *encoder)directCall(n *ast.CallExpression,fn function,env bindings)(term,error){
	if fn.node==nil { return term{}, unsupported(n, "builtin, dynamic or local function call") }
	typ:=e.nodeType(n)
	var args []term
	for _, arg := range n.Arguments {
		t, err := e.expression(arg, env)
		if err != nil { return term{}, err }
		args = append(args, t)
	}
	out, err := e.applySpecialized(n,fn,args)
	if err == nil && !types.Equal(out.typ, typ) {
		return term{}, unsupported(n, "call result type mismatch")
	}
	return out, err
}

// The cutoff value is immaterial on safe paths. It must still be well-sorted.
func cutoffValue(typ *types.Type) string {
	if definedScalar(typ){typ=types.ScalarBase(typ)}
	switch typ.Kind() {
	case types.Boolean:
		return "false"
	case types.Float:
		if types.Equal(typ, types.F32) { return "(_ +zero 8 24)" }
		return "(_ +zero 11 53)"
	default:
		return "0"
	}
}
