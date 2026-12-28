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
	if checked == nil || checked.Next == nil || len(checked.Diagnostics) != 0 || checked.Analysis == nil || checked.Analysis.Program == nil || checked.Analysis.Next == nil {
		return nil, fmt.Errorf("successful static analysis required")
	}
	if opts.Requires != "" || opts.Ensures != "" || opts.MaxLoopIterations != 0 || opts.MaxRecursionDepth != 0 {
		return nil, fmt.Errorf("external contracts and unrolling are unsupported")
	}
	a := checked.Analysis
	binding, ok := a.Next.Lookup(opts.Function)
	if !ok {
		return nil, fmt.Errorf("unknown function %q", opts.Function)
	}
	for _, stmt := range a.Program.Statements {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || decl.Mutable || decl.Constant || a.Declarations[decl.Name] != binding.ID {
			continue
		}
		if fn, ok := decl.Value.(*ast.FunctionLiteral); ok {
			return prepare(a, fn, a.BindingTypes[binding.ID], opts.Prove)
		}
	}
	return nil, fmt.Errorf("expected an immutable top-level function")
}

func prepare(a *semantic.Analysis, fn *ast.FunctionLiteral, sig *types.Type, prove bool) (*source, error) {
	if sig.Kind() != types.Function || len(sig.Parameters()) != len(fn.Parameters) {
		return nil, fmt.Errorf("monomorphic function required")
	}
	ret := sig.Arguments()[0]
	if ret.Kind() != types.Boolean && (prove || ret.Kind() != types.Integer) {
		return nil, fmt.Errorf("unsupported result type %s (prove requires Bool)", ret)
	}
	s := &source{count: 1, prove: prove, returnType: ret}
	allowed := make(map[ast.Symbol]semantic.BindingID)
	for i, p := range sig.Parameters() {
		name := fn.Parameters[i]
		if p.ByName || name.Mutable || allowed[name.Symbol()] != 0 {
			return nil, fmt.Errorf("expected distinct immutable eager parameters")
		}
		allowed[name.Symbol()] = a.Declarations[name]
		in := input{param: name, typ: p.Type, size: 2}
		switch p.Type.Kind() {
		case types.Boolean:
		case types.Integer:
			if p.Type.NumericWidth() > 16 {
				return nil, fmt.Errorf("unsupported input type %s", p.Type)
			}
			in.size = 1 << p.Type.NumericWidth()
			if p.Type.Signed() {
				in.low = -in.size / 2
			}
		default:
			return nil, fmt.Errorf("unsupported input type %s", p.Type)
		}
		if s.count > 65536/in.size {
			return nil, fmt.Errorf("domain exceeds 65536 assignments")
		}
		s.count *= in.size
		s.inputs = append(s.inputs, in)
	}
	var err error
	s.body, err = lower(a, allowed, fn.Body)
	if err != nil {
		return nil, err
	}
	if c := fn.Contract; c != nil {
		if c.Requires != nil {
			s.pre, err = lower(a, allowed, c.Requires)
			if err != nil {
				return nil, err
			}
		}
		if c.Ensures != nil {
			s.result = c.Result
			allowed[c.Result.Symbol()] = a.Declarations[c.Result]
			s.post, err = lower(a, allowed, c.Ensures)
			if err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// Validate both arms before running anything. The interpreter needs fixed
// literals materialized at their checked widths, including signed minima.
func lower(a *semantic.Analysis, allowed map[ast.Symbol]semantic.BindingID, block *ast.BlockStatement) (ast.Node, error) {
	var err error
	node := ast.Rewrite(block, func(n ast.Node) (ast.Node, bool) {
		if err != nil {
			return n, false
		}
		if expr, ok := n.(ast.Expression); ok {
			t := a.Types[n]
			if t.Kind() != types.Boolean && t.Kind() != types.Integer {
				err = fmt.Errorf("unsupported expression type %v", t)
				return n, false
			}
			if literal := literalfit.Materialize(expr, t); literal != nil {
				return literal, false
			}
		}
		switch x := n.(type) {
		case *ast.BlockStatement, *ast.ExpressionStatement, *ast.IfExpression:
			return n, true
		case *ast.Boolean, *ast.IntegerLiteral:
			return n, false
		case *ast.Identifier:
			if id := allowed[x.Symbol()]; id != 0 && id == a.References[x].Binding {
				return x, false
			}
		case *ast.PrefixExpression:
			if x.Operator == "-" || x.Operator == "!" {
				return x, true
			}
		case *ast.InfixExpression:
			switch x.Operator {
			case "+", "-", "*", "/", "%", "==", "!=", "<", "<=", ">", ">=", "&&", "||":
				return x, true
			}
		}
		err = fmt.Errorf("unsupported source node %T", n)
		return n, false
	})
	return node, err
}

// Only checked arithmetic faults are violations. Unexpected interpreter
// diagnostics must not be mistaken for confirmation of a SAT answer.
func evaluate(n ast.Node, env *object.Environment, want *types.Type) (object.Object, error) {
	v := evaluator.Eval(n, env)
	switch x := v.(type) {
	case *object.Error:
		if strings.HasPrefix(x.Message, "integer overflow") || x.Message == "division by zero" || x.Message == "modulo by zero" {
			return nil, nil
		}
		return nil, fmt.Errorf("unexpected interpreter error: %s", x.Message)
	case *object.Boolean:
		if want.Kind() == types.Boolean {
			return v, nil
		}
	case *object.Integer, *object.FixedInteger:
		if types.Equal(want, object.NumberDescriptor(v)) {
			return v, nil
		}
	}
	return nil, fmt.Errorf("unexpected interpreter value %T", v)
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
