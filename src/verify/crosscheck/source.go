package crosscheck

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/evaluator"
	"monkey-go/src/literalfit"
	"monkey-go/src/object"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"monkey-go/src/verify"
	"strings"
)

type input struct {
	param     *ast.Identifier
	typ       *types.Type
	low, size int
}

type source struct {
	inputs          []input
	count           int
	pre, body, post ast.Node
	result          *ast.Identifier
	returnType      *types.Type
	prove           bool
}

func readSource(checked *typecheck.Result, opts verify.Options) (*source, error) {
	if !successful(checked) {
		return nil, fmt.Errorf("successful static analysis required")
	}
	if err := validateOptions(opts); err != nil {
		return nil, err
	}
	a := checked.Analysis
	binding, ok := a.Next.Lookup(opts.Function)
	if !ok {
		return nil, fmt.Errorf("unknown function %q", opts.Function)
	}
	fn := findFunction(a, binding.ID)
	if fn == nil {
		return nil, fmt.Errorf("expected an immutable top-level function")
	}
	return prepare(a, fn, a.BindingTypes[binding.ID], opts.Prove)
}

func validateOptions(opts verify.Options) error {
	if opts.Requires != "" || opts.Ensures != "" {
		return fmt.Errorf("external contracts are unsupported")
	}
	if opts.MaxLoopIterations != 0 || opts.MaxRecursionDepth != 0 {
		return fmt.Errorf("unrolling is unsupported")
	}
	return nil
}

func successful(r *typecheck.Result) bool {
	if r == nil || r.Next == nil {
		return false
	}
	if len(r.Diagnostics) != 0 || r.Analysis == nil {
		return false
	}
	return r.Analysis.Program != nil && r.Analysis.Next != nil
}

func findFunction(a *semantic.Analysis, id semantic.BindingID) *ast.FunctionLiteral {
	for _, stmt := range a.Program.Statements {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || a.Declarations[decl.Name] != id {
			continue
		}
		if decl.Mutable || decl.Constant {
			return nil
		}
		fn, _ := decl.Value.(*ast.FunctionLiteral)
		return fn
	}
	return nil
}

type lowering struct {
	analysis *semantic.Analysis
	allowed  map[ast.Symbol]semantic.BindingID
}

func prepare(a *semantic.Analysis, fn *ast.FunctionLiteral, sig *types.Type, prove bool) (*source, error) {
	ret, err := resultType(sig, len(fn.Parameters), prove)
	if err != nil {
		return nil, err
	}
	s := &source{count: 1, prove: prove, returnType: ret}
	l := lowering{a, make(map[ast.Symbol]semantic.BindingID)}
	if err := l.parameters(s, fn.Parameters, sig.Parameters()); err != nil {
		return nil, err
	}
	if err := l.blocks(s, fn); err != nil {
		return nil, err
	}
	return s, nil
}

func resultType(sig *types.Type, arity int, prove bool) (*types.Type, error) {
	if sig.Kind() != types.Function || len(sig.Parameters()) != arity {
		return nil, fmt.Errorf("monomorphic function required")
	}
	ret := sig.Arguments()[0]
	if !scalar(ret) {
		return nil, fmt.Errorf("unsupported result type %s", ret)
	}
	if prove && ret.Kind() != types.Boolean {
		return nil, fmt.Errorf("prove requires Bool")
	}
	return ret, nil
}

func scalar(t *types.Type) bool { return t.Kind() == types.Boolean || t.Kind() == types.Integer }

func (l lowering) parameters(s *source, names []*ast.Identifier, params []types.Parameter) error {
	for i, p := range params {
		name := names[i]
		in, err := l.parameter(name, p)
		if err != nil {
			return err
		}
		if s.count > 65536/in.size {
			return fmt.Errorf("domain exceeds 65536 assignments")
		}
		s.count *= in.size
		s.inputs = append(s.inputs, in)
	}
	return nil
}

func (l lowering) parameter(name *ast.Identifier, p types.Parameter) (input, error) {
	if p.ByName || name.Mutable {
		return input{}, fmt.Errorf("expected immutable eager parameters")
	}
	if l.allowed[name.Symbol()] != 0 {
		return input{}, fmt.Errorf("expected distinct parameters")
	}
	l.allowed[name.Symbol()] = l.analysis.Declarations[name]
	return domain(name, p.Type)
}

func domain(name *ast.Identifier, t *types.Type) (input, error) {
	in := input{param: name, typ: t, size: 2}
	if t.Kind() == types.Boolean {
		return in, nil
	}
	if t.Kind() != types.Integer || t.NumericWidth() > 16 {
		return input{}, fmt.Errorf("unsupported input type %s", t)
	}
	in.size = 1 << t.NumericWidth()
	if t.Signed() {
		in.low = -in.size / 2
	}
	return in, nil
}

func (l lowering) blocks(s *source, fn *ast.FunctionLiteral) error {
	var err error
	s.body, err = l.lower(fn.Body)
	if err != nil || fn.Contract == nil {
		return err
	}
	c := fn.Contract
	if c.Requires != nil {
		s.pre, err = l.lower(c.Requires)
		if err != nil {
			return err
		}
	}
	if c.Ensures == nil {
		return nil
	}
	s.result = c.Result
	l.allowed[c.Result.Symbol()] = l.analysis.Declarations[c.Result]
	s.post, err = l.lower(c.Ensures)
	return err
}

// Validate both arms before running anything. The interpreter needs fixed
// literals materialized at their checked widths, including signed minima.
func (l lowering) lower(block *ast.BlockStatement) (ast.Node, error) {
	var err error
	node := ast.Rewrite(block, func(n ast.Node) (ast.Node, bool) {
		if err != nil {
			return n, false
		}
		switch x := n.(type) {
		case *ast.BlockStatement, *ast.ExpressionStatement:
			return n, true
		case ast.Expression:
			var descend bool
			n, descend, err = l.expression(x)
			return n, descend
		default:
			err = fmt.Errorf("unsupported source node %T", n)
			return n, false
		}
	})
	return node, err
}

func (l lowering) expression(expr ast.Expression) (ast.Node, bool, error) {
	t := l.analysis.Types[expr]
	if !scalar(t) {
		return expr, false, fmt.Errorf("unsupported expression type %v", t)
	}
	if literal := literalfit.Materialize(expr, t); literal != nil {
		return literal, false, nil
	}
	if !l.supported(expr) {
		return expr, false, fmt.Errorf("unsupported source node %T", expr)
	}
	return expr, true, nil
}

func (l lowering) supported(expr ast.Expression) bool {
	switch x := expr.(type) {
	case *ast.Boolean, *ast.IntegerLiteral, *ast.IfExpression:
		return true
	case *ast.Identifier:
		id := l.allowed[x.Symbol()]
		return id != 0 && id == l.analysis.References[x].Binding
	case *ast.PrefixExpression:
		return x.Operator == "-" || x.Operator == "!"
	case *ast.InfixExpression:
		return supportedBinary(x.Operator)
	}
	return false
}

func supportedBinary(op string) bool {
	switch op {
	case "+", "-", "*", "/", "%", "==", "!=", "<", "<=", ">", ">=", "&&", "||":
		return true
	}
	return false
}

// Only checked arithmetic faults are violations. Unexpected interpreter
// diagnostics must not be mistaken for confirmation of a SAT answer.
func evaluate(n ast.Node, env *object.Environment, want *types.Type) (object.Object, error) {
	v := evaluator.Eval(n, env)
	if fault, ok := v.(*object.Error); ok {
		if arithmeticFault(fault.Message) {
			return nil, nil
		}
		return nil, fmt.Errorf("unexpected interpreter error: %s", fault.Message)
	}
	if !matches(v, want) {
		return nil, fmt.Errorf("unexpected interpreter value %T", v)
	}
	return v, nil
}

func arithmeticFault(message string) bool {
	if strings.HasPrefix(message, "integer overflow") {
		return true
	}
	return message == "division by zero" || message == "modulo by zero"
}

func matches(v object.Object, want *types.Type) bool {
	if want.Kind() == types.Boolean {
		_, ok := v.(*object.Boolean)
		return ok
	}
	return types.Equal(want, object.NumberDescriptor(v))
}

func (s *source) violation(env *object.Environment) (bool, error) {
	if s.pre != nil {
		v, err := evaluate(s.pre, env, types.Bool)
		if err != nil || v == nil {
			return true, err
		}
		if !v.(*object.Boolean).Value {
			return false, nil
		}
	}
	body, err := evaluate(s.body, env, s.returnType)
	if err != nil || body == nil {
		return true, err
	}
	return s.postViolation(env, body)
}

func (s *source) postViolation(env *object.Environment, body object.Object) (bool, error) {
	if s.prove && !body.(*object.Boolean).Value {
		return true, nil
	}
	if s.post == nil {
		return false, nil
	}
	env.DeclareSymbol(s.result.Symbol(), body, false)
	post, err := evaluate(s.post, env, types.Bool)
	return post == nil || !post.(*object.Boolean).Value, err
}
