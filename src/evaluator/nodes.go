package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
	"monkey-go/src/object"
)

func evalStatement(node ast.Statement, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.BlockStatement:
		return evalBlockStatement(node, env)
	case *ast.ExpressionStatement:
		return eval(node.Expression, env)
	case *ast.LetStatement:
		return evalLetStatement(node, env)
	case *ast.DestructureStatement:
		return evalDestructure(node, env)
	case *ast.MethodStatement:
		return evalMethodDeclaration(node, env)
	case *ast.TypeAliasStatement, *ast.StructStatement, *ast.EnumStatement, *ast.InterfaceStatement, *ast.ImplStatement:
		return newError("type declarations require static checking")
	default:
		return evalControlStatement(node, env)
	}
}

func evalControlStatement(node ast.Statement, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.ForInStatement:
		return evalForInStatement(node, env)
	case *ast.WhileStatement:
		return evalWhileStatement(node, env)
	case *ast.ReturnStatement:
		return evalReturnStatement(node, env)
	case *ast.BreakStatement:
		return &loopControl{keyword: "break", span: node.Span(), label: node.Label}
	case *ast.ContinueStatement:
		return &loopControl{keyword: "continue", span: node.Span(), label: node.Label}
	}
	return nil
}

func evalExpression(node ast.Expression, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.PrefixExpression:
		return evalPrefixExpressionNode(node, env)
	case *ast.InfixExpression:
		return evalInfixExpressionNode(node, env)
	case *ast.IfExpression:
		return evalIfExpression(node, env)
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.CallExpression:
		return evalCallExpression(node, env)
	case *ast.DynamicExpression:
		return evalDynamicExpression(node,env)
	case *ast.SpecializedExpression:
		value:=eval(node.Value,env)
		if isEvaluationExit(value){return value}
		return specializeCallable(value,node.Signature,node.Owner)
	case *ast.MacroExpansion:
		return evalMacroExpansion(node, env)
	case *ast.IndexExpression:
		return evalIndexExpressionNode(node, env)
	case *ast.SliceExpression:
		return evalSliceExpression(node, env)
	case *ast.PropagateExpression:
		return evalPropagation(node, env)
	default:
		return evalLiteral(node, env)
	}
}

func evalLiteral(node ast.Expression, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.WideIntegerLiteral:
		return newError("integer literal out of range for i64; provide a wider checked type")
	case *ast.FloatLiteral:
		return finiteFloat(node.Value)
	case *ast.FixedLiteral:
		return FixedLiteralValue(node)
	case *ast.Boolean:
		return nativeBoolToBooleanObject(node.Value)
	case *ast.UnitLiteral:
		return UNIT
	case *ast.StringLiteral:
		return &object.String{Value: node.Value}
	default:
		return evalCompositeExpression(node, env)
	}
}

func evalCompositeExpression(node ast.Expression, env *object.Environment) object.Object {
	switch node := node.(type) {
	case *ast.MatchExpression:
		return evalMatchExpression(node, env)
	case *ast.FunctionLiteral:
		if err := unsupportedFunctionAnnotation(node); err != nil {
			return err
		}
		return &object.Function{Parameters: node.Parameters, Env: env.CaptureFunction(node.LocalCaptures), Body: node.Body, Signature:node.CheckedSignature}
	case *ast.MacroLiteral:
		return newError("macro literals are only supported in top-level declarations")
	default:
		return evalCollectionExpression(node, env)
	}
}

func evalCollectionExpression(node ast.Expression, env *object.Environment) object.Object {
	switch n := node.(type) {
	case *ast.ArrayLiteral:
		return evalSequence(n.Elements, env, false)
	case *ast.MatrixLiteral:
		return evalMatrixLiteral(n, env)
	case *ast.TupleLiteral:
		return evalSequence(n.Elements, env, true)
	case *ast.HashMapLiteral:
		return evalHashMapLiteral(n, env)
	case *ast.RecordLiteral:
		return evalRecordLiteral(n, env)
	case *ast.EnumLiteral:
		return evalEnumLiteral(n, env)
	case *ast.FieldExpression:
		return evalRecordField(n, env)
	default:
		return nil
	}
}

func evalReturnStatement(node *ast.ReturnStatement, env *object.Environment) object.Object {
	if node.ReturnValue == nil {
		return &object.ReturnValue{Value: UNIT}
	}
	value := eval(node.ReturnValue, env)
	if isEvaluationExit(value) {
		return value
	}
	return &object.ReturnValue{Value: value}
}

func evalPrefixExpressionNode(node *ast.PrefixExpression, env *object.Environment) object.Object {
	if literalfit.WideLiteral(node) {
		value,err:=literalfit.MaterializeWide(node,types.I64)
		if err!=nil {return newError("%s",err.Error())}
		return eval(value,env)
	}
	right := eval(node.Right, env)
	if isEvaluationExit(right) {
		return right
	}
	return evalPrefixExpression(node.Operator, right)
}

func evalLetStatement(node *ast.LetStatement, env *object.Environment) object.Object {
	if node.AssociatedType!=nil&&node.ResolvedBinding==0{return newError("associated declarations require static checking")}
	if node.Constant {
		return newError("const declarations require static checking")
	}
	if node.Name.Annotation != nil {
		return unsupportedAnnotation(node.Name.Annotation)
	}
	if literal, ok := node.Value.(*ast.FunctionLiteral); ok {
		return registerAssociated(node,declareFunction(node,literal,env),env)
	}
	value := eval(node.Value, env)
	if isEvaluationExit(value) {
		return value
	}
	env.DeclareResolvedSymbol(node.Name.Symbol(), value, node.Mutable, node.ResolvedBinding)
	return registerAssociated(node,value,env)
}

// Direct named function declarations bind themselves before capturing the
// lexical environment, enabling recursion even when shadowing an older name.
func declareFunction(node *ast.LetStatement, literal *ast.FunctionLiteral, env *object.Environment) object.Object {
	if err := unsupportedFunctionAnnotation(literal); err != nil {
		return err
	}
	fn := &object.Function{Parameters: literal.Parameters, Body: literal.Body, Signature:literal.CheckedSignature}
	env.DeclareResolvedSymbol(node.Name.Symbol(), fn, node.Mutable, node.ResolvedBinding)
	fn.Env = env.CaptureFunction(literal.LocalCaptures)
	return fn
}

func evalCallExpression(node *ast.CallExpression, env *object.Environment) object.Object {
	if node.TensorZerosTarget!=nil{return evalTensorZeros(node,env)}
	if node.TensorNarrowTarget!=nil{return evalTensorNarrow(node,env)}
	if node.NumericParseTarget!=nil{return evalNumericParse(node.NumericParseTarget,node.Arguments,env)}
	if node.ConversionTarget!=nil {
		return evalFixedConversion(node,env)
	}
	if node.BuiltinTarget!="" {
		return evalBuiltinConstructor(node.BuiltinTarget,node.Arguments,env)
	}
	if name,ok:=node.Function.(*ast.Identifier);ok {
		if target,ok:=types.SourcePrimitive(name.Value);ok && types.ScalarConversionTarget(target) && !visibleValue(name,env) {
			// Unchecked code can use the same scalar conversion syntax;
			// source aliases still require successful static analysis.
			copy:=*node
			copy.ConversionTarget=target
			return evalFixedConversion(&copy,env)
		}
	}
	if field, ok := node.Function.(*ast.FieldExpression); ok {
		return evalMemberCall(node, field, env)
	}
	function := eval(node.Function, env)
	return evalResolvedCall(node, function, env)
}

func evalResolvedCall(node *ast.CallExpression, function object.Object, env *object.Environment) object.Object {
	if isEvaluationExit(function) {
		return function
	}
	function=specializeCallable(function,node.CheckedSignature,nil)
	if isEvaluationExit(function){return function}
	fn, entered := function.(*object.Function)
	var parameters []*ast.Identifier
	if entered {
		parameters = fn.Parameters
	}
	args := evalArguments(node.Arguments, parameters, env)
	if len(args) == 1 && isEvaluationExit(args[0]) {
		return args[0]
	}
	value := applyFunction(function, args)
	if traceFunctionCall(function, len(args)) {
		return withCallFrame(value, node)
	}
	return value
}

func traceFunctionCall(function object.Object, argc int) bool {
	switch fn := function.(type) {
	case *object.Function:
		return argc == len(fn.Parameters)
	case *object.Builtin:
		return fn.TraceCall
	default:
		return false
	}
}

func evalSequence(nodes []ast.Expression, env *object.Environment, tuple bool) object.Object {
	elements := evalExpressions(nodes, env)
	if len(elements) == 1 && isEvaluationExit(elements[0]) {
		return elements[0]
	}
	if tuple {
		return &object.Tuple{Elements: elements}
	}
	return env.NewArray(elements)
}

func evalIndexExpressionNode(node *ast.IndexExpression, env *object.Environment) object.Object {
	if node.Index == nil {
		return newError("explicit type arguments require static checking")
	}
	left := eval(node.Left, env)
	if isEvaluationExit(left) {
		return left
	}
	// Checked type applications are erased before evaluation. Never evaluate
	// their type names as coordinates on an unchecked function.
	if len(node.TypeArguments) != 0 {
		switch left.(type) {
		case *object.Function, *object.Builtin:
			return newError("explicit type arguments require static checking")
		}
	}
	if matrix, ok := left.(*object.Matrix); ok {
		return evalMatrixSubscript(matrix, node.Indices(), env)
	}
	if tensor,ok:=left.(*object.Tensor);ok{return evalTensorSubscript(tensor,node.Indices(),env)}
	if len(node.AdditionalIndices) == 0 {
		index := eval(node.Index, env)
		if isEvaluationExit(index) {
			return index
		}
		return evalIndexExpression(left, index)
	}
	return evalSubscriptCoordinates(left, node.Indices(), env)
}

func evalSubscriptCoordinates(value object.Object, coordinates []ast.Expression, env *object.Environment) object.Object {
	for i, coordinate := range coordinates {
		if matrix, ok := value.(*object.Matrix); ok {
			return evalMatrixSubscript(matrix, coordinates[i:], env)
		}
		if tensor,ok:=value.(*object.Tensor);ok{return evalTensorSubscript(tensor,coordinates[i:],env)}
		index := eval(coordinate, env)
		if isEvaluationExit(index) {
			return index
		}
		if i == len(coordinates)-1 {
			return evalIndexExpression(value, index)
		}
		found := builtin.Get(value, index)
		if isEvaluationExit(found) {
			return found
		}
		payload, present := found.(*object.Option).Get()
		if !present {
			return found
		}
		value = payload
	}
	return value
}

func evalMacroExpansion(node *ast.MacroExpansion, env *object.Environment) object.Object {
	// Only introduced names belong to this frame. Caller syntax and explicit
	// exports still bind in the caller. This is not a control-flow boundary.
	local := object.NewMacroEnvironment(env, node.Context)
	return withCallFrame(eval(node.Body, local), node.Call)
}
