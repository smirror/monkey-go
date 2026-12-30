package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/types"
)

func (c *checker) expression(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	if node == nil {
		return types.UnitType
	}
	wanted := c.solver.Resolve(expected)
	before := len(c.result.Diagnostics)
	actual := c.infer(node, wanted, ret)
	// Check all operands first, including diagnostics in unreachable syntax.
	// Apply confirmed non-completion before the parent uses the result for
	// construction, contextual specialization or assignability.
	if actual != nil && c.exitHints.known[node] {
		actual = types.NeverType
	}
	typ := c.specializeForContext(actual, wanted, node.Span())
	if actual.Kind() == types.Quantified && typ.Kind() == types.Function {
		c.result.polymorphicSources[node] = actual
		c.result.specializedValues[node] = typ
	}
	typ = c.coerceDynamic(node, typ, wanted)
	typ = c.coerceSequence(node, typ, wanted)
	if expected != nil && c.checkExpressionResult(node, before) {
		c.require(typ, expected, node.Span())
	}
	typ = c.solver.Resolve(typ)
	c.checkRigidScope(typ, node.Span())
	return c.note(node, typ)
}

func (c *checker) checkExpressionResult(node ast.Expression, before int) bool {
	if c.returnUses != nil && checksBranchTails(node) {
		return false
	}
	if len(c.result.Diagnostics) == before {
		return true
	}
	// A known signature fixes a call's result independently of argument
	// errors. Likewise, an if without an else yields Unit on fallthrough,
	// independently of errors in its body. Avoid rechecking branch joins.
	switch n := node.(type) {
	case *ast.CallExpression:
		return c.result.callSignatures[n] != nil
	case *ast.IfExpression:
		return n.Alternative == nil
	default:
		return false
	}
}

// These expressions already check every value-producing block against the
// same context. Defer the branch uses, not another use for their join. An
// if without else instead produces Unit independently of the body value.
func checksBranchTails(node ast.Expression) bool {
	switch n := node.(type) {
	case *ast.IfExpression:
		return n.Alternative != nil
	case *ast.MatchExpression, *ast.MacroExpansion:
		return true
	}
	return false
}

func (c *checker) infer(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	if fitsDefinedLiteral(node, expected) {
		base := expected.DefinedBase()
		actual := c.infer(node, base, ret)
		if !types.Equal(actual, base) {
			if actual != nil {
				c.errorAt(node.Span(), "scalar literal cannot fit %s", Display(expected))
			}
			return nil
		}
		return expected
	}
	switch n := node.(type) {
	case *ast.HoleExpression:
		return c.hole(n, expected)
	case *ast.IntegerLiteral:
		return c.integerLiteral(n, expected)
	case *ast.WideIntegerLiteral:
		return c.wideLiteral(n, expected)
	case *ast.FloatLiteral:
		return c.floatLiteral(n, expected)
	case *ast.Boolean:
		return types.Bool
	case *ast.StringLiteral:
		return types.Text
	case *ast.UnitLiteral:
		return types.UnitType
	case *ast.Identifier:
		if fn, handled := c.conversionValue(n, expected); handled {
			return fn
		}
		return c.read(n)
	case *ast.InfixExpression:
		return c.infix(n, expected, ret)
	case *ast.PrefixExpression:
		return c.prefix(n, expected, ret)
	default:
		return c.composite(n, expected, ret)
	}
}

func (c *checker) composite(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.IfExpression:
		return c.conditional(n, expected, ret)
	case *ast.MatchExpression:
		return c.matchExpression(n, expected, ret)
	case *ast.SliceExpression:
		return c.sliceExpression(n, expected, ret)
	default:
		return c.collectionExpression(node, expected, ret)
	}
}

func (c *checker) collectionExpression(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.ArrayLiteral:
		return c.array(n, expected, ret)
	case *ast.MatrixLiteral:
		return c.matrix(n, expected, ret)
	case *ast.TupleLiteral:
		return c.tuple(n, expected, ret)
	case *ast.HashMapLiteral:
		return c.hashMap(n, expected, ret)
	case *ast.RecordLiteral:
		return c.recordLiteral(n, expected, ret)
	case *ast.FieldExpression:
		return c.recordField(n, expected, ret)
	case *ast.IndexExpression:
		return c.subscript(n, ret)
	default:
		return c.callableOrMacro(node, expected, ret)
	}
}

func (c *checker) callableOrMacro(node ast.Expression, expected *types.Type, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.CallExpression:
		if ret != nil && ret.contract {
			return c.contractCall(n, expected, ret)
		}
		return c.call(n, expected, ret)
	case *ast.FunctionLiteral:
		return c.function(n, expected)
	case *ast.MacroExpansion:
		return c.blockExpected(n.Body, expected, ret)
	case *ast.PropagateExpression:
		return c.propagation(n, ret)
	default:
		c.errorAt(node.Span(), "unsupported expression %T", node)
		return nil
	}
}

func (c *checker) prefix(node *ast.PrefixExpression, expected *types.Type, ret *returns) *types.Type {
	if literalfit.WideLiteral(node) {
		return c.wideLiteral(node, expected)
	}
	if typ, handled := c.fixedLiteral(node, expected); handled {
		return typ
	}
	right := c.expression(node.Right, prefixHint(node, expected), ret)
	if right.Kind() == types.Never || right == nil {
		return right
	}
	if node.Operator == "!" && right.Kind() != types.Defined {
		return types.Bool
	}
	return c.valueUnary(node, right)
}
