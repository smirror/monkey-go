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
	if err := e.signature(fn); err != nil { return term{}, unsupported(fn.node, err.Error()) }
	depth := e.active[fn.node]
	if depth > 0 && e.maxRecursionDepth == 0 {
		return term{}, unsupported(fn.node, "recursive calls require an explicit recursion bound")
	}
	if len(args) != len(fn.node.Parameters) { return term{}, fmt.Errorf("contract or call parameter count mismatch") }
	env := make(bindings)
	safe := "true"
	for i, param := range fn.node.Parameters {
		arg := args[i]
		var err error
		arg,err=e.widen(param,arg,fn.typ.Parameters()[i].Type);if err!=nil {return term{},err}
		id := e.analysis.Declarations[param]
		if id == 0 { return term{}, unsupported(param, "missing resolved parameter") }
		env[id] = term{arg.value, "true", arg.typ}
		safe = app("and", safe, arg.safe)
	}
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
	previousHeap:=e.localHeap
	e.localHeap=make(map[string]term)
	defer func(){e.localHeap=previousHeap}()
	body, err := e.block(fn.node.Body, env, true, true)
	if err != nil { return term{}, err }
	body,err=e.widen(fn.node,body,fn.typ.Arguments()[0]);if err!=nil {return term{},err}
	return e.result(body.typ, body.value, app("and", safe, body.safe)), nil
}

// Only final returns in a function body are supported. Direct local state
// changes are allowed in a function or loop body when explicitly enabled;
// expression branches may not modify their incoming environment.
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
			if write,ok:=e.localWriteCall(n.Expression);ok {
				if !tailReturn || !e.localRefEffects {return term{},unsupported(n,"Ref writes require a straight-line function body and --local-ref-effects")}
				result,err=e.writeLocalRef(write,env)
			} else {result, err = e.statementExpression(n.Expression, env, allowState && e.maxLoopIterations > 0)}
		case *ast.LetStatement:
			if n.Constant || (n.Mutable && (!allowState || e.maxLoopIterations == 0)) { return term{}, unsupported(n, "mutable locals require explicit loop verification in a stateful block; const is unsupported") }
			id:=e.analysis.Declarations[n.Name]
			if id==0 {return term{},unsupported(n,"missing local binding")}
			target:=e.bindingType(id)
			if target.Kind()==types.Ref {
				if !tailReturn || !e.localRefEffects || n.Mutable {return term{},unsupported(n,"Ref bindings require immutable straight-line locals and --local-ref-effects")}
				result,err=e.bindLocalRef(n.Value,target,env)
			} else { result,err=e.expression(n.Value,env) }
			if err==nil {
				result,err=e.widen(n,result,target);if err!=nil{return term{},err}
				env[id]=term{result.value,"true",result.typ}
			}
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
			result, err = e.expression(n.ReturnValue, env)
		default:
			return term{}, unsupported(stmt, fmt.Sprintf("statement %T", stmt))
		}
		if err != nil { return term{}, err }
		safe = e.define("Bool", app("and", safe, result.safe))
	}
	return term{result.value, safe, result.typ}, nil
}

func (e *encoder) expression(node ast.Expression, env bindings) (term, error) {
	e.budget--
	if e.budget < 0 { return term{}, unsupported(node, "expression expansion limit exceeded") }
	typ := e.nodeType(node)
	if typ.Kind()==types.Ref {return e.localRefValue(node,typ,env)}
	if err := e.register(typ); err != nil { return term{}, unsupported(node, err.Error()) }
	if typ.Kind()==types.Float {
		e.usesFloat=true
		if literal,ok:=floatLiteralTerm(node,typ);ok {return literal,nil}
	}
	if value, ok := literalfit.IntegerValue(node); ok && typ.Kind() == types.Integer {
		if !types.IntegerFitsBig(typ, value) { return term{}, unsupported(node, "integer literal out of range") }
		return term{numeral(value), "true", typ}, nil
	}
	switch n := node.(type) {
	case *ast.Boolean:
		return term{strconv.FormatBool(n.Value), "true", typ}, nil
	case *ast.UnitLiteral:
		return term{"true","true",typ},nil
	case *ast.Identifier:
		ref := e.analysis.References[n]
		t, ok := env[ref.Binding]
		if !ok || ref.Use != semantic.Read {
			return term{}, unsupported(n, "nonlocal or unsupported binding")
		}
		return e.refine(n,t,typ)
	case *ast.PrefixExpression:
		return e.prefix(n, typ, env)
	case *ast.InfixExpression:
		return e.binary(n, typ, env)
	case *ast.IfExpression:
		return e.conditional(n, typ, env)
	case *ast.CallExpression:
		return e.call(n, typ, env)
	case *ast.RecordLiteral:
		return e.record(n, typ, env)
	case *ast.TupleLiteral:
		return e.tuple(n, typ, env)
	case *ast.FieldExpression:
		return e.field(n, typ, env)
	case *ast.IndexExpression:
		return e.index(n, typ, env)
	case *ast.ArrayLiteral:
		return e.arrayLiteral(n,typ,env)
	case *ast.MatrixLiteral:
		return e.matrixLiteral(n,typ,env)
	case *ast.MatchExpression:
		return e.match(n, typ, env)
	default:
		return term{}, unsupported(node, fmt.Sprintf("expression %T", node))
	}
}

func (e *encoder) prefix(n *ast.PrefixExpression, typ *types.Type, env bindings) (term, error) {
	x, err := e.expression(n.Right, env)
	if err != nil { return term{}, err }
	switch {
	case n.Operator == "!" && types.Equal(x.typ, types.Bool) && types.Equal(typ, types.Bool):
		return e.result(typ, app("not", x.value), x.safe), nil
	case n.Operator=="-" && x.typ.Kind()==types.Float && types.Equal(x.typ,typ):
		return e.result(typ,app("fp.neg",x.value),x.safe),nil
	case n.Operator == "-" && x.typ.Kind() == types.Integer && x.typ.Signed() && types.Equal(x.typ, typ):
		v := e.define("Int", app("-", x.value))
		return e.result(typ, v, app("and", x.safe, inRange(v, typ))), nil
	default:
		return term{}, unsupported(n, "prefix operation")
	}
}

func (e *encoder) conditional(n *ast.IfExpression, typ *types.Type, env bindings) (term, error) {
	cond, err := e.expression(n.Condition, env)
	if err != nil { return term{}, err }
	if !types.Equal(cond.typ, types.Bool) || n.Alternative == nil {
		return term{}, unsupported(n, "if requires Bool and two value branches")
	}
	a, err := e.block(n.Consequence, maps.Clone(env), false, false)
	if err != nil { return term{}, err }
	b, err := e.block(n.Alternative, maps.Clone(env), false, false)
	if err != nil { return term{}, err }
	a,err=e.widen(n,a,typ);if err!=nil {return term{},err}
	b,err=e.widen(n,b,typ);if err!=nil {return term{},err}
	return e.result(typ, app("ite", cond.value, a.value, b.value),
		app("and", cond.safe, app("ite", cond.value, a.safe, b.safe))), nil
}

func (e *encoder) call(n *ast.CallExpression, typ *types.Type, env bindings) (term, error) {
	if e.analysis.TypeCalls[n] { return e.numericConversion(n,typ,env) }
	if field,ok:=n.Function.(*ast.FieldExpression);ok {
		if e.analysis.TypeMembers[field] {
			if tag:=ast.TaggedConstructor(field);tag!="" {return e.tag(n,tag,n.Arguments,typ,env)}
			if typ.Kind()==types.Enum {return e.enumValue(field,n.Arguments,typ,env)}
			return term{},unsupported(n,"unsupported type member call")
		}
		return e.collectionMethod(n,field,typ,env)
	}
	name, ok := n.Function.(*ast.Identifier)
	if index,explicit:=n.Function.(*ast.IndexExpression);explicit && e.analysis.TypeApplications[index] {
		name,ok=index.Left.(*ast.Identifier)
	}
	if !ok { return term{}, unsupported(n, "only direct calls to checked top-level functions are supported") }
	binding:=e.analysis.Bindings[e.analysis.References[name].Binding]
	if binding.Kind==semantic.BuiltinBinding && (binding.Symbol.Name=="none" || binding.Symbol.Name=="some") {
		return e.tag(n,binding.Symbol.Name,n.Arguments,typ,env)
	}
	if binding.Kind==semantic.BuiltinBinding && (binding.Symbol.Name=="int" || binding.Symbol.Name=="float") {return e.numericConversion(n,typ,env)}
	fn, ok := e.functions[e.analysis.References[name].Binding]
	if !ok { return term{}, unsupported(n, "builtin, dynamic or local function call") }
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
