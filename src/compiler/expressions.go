package compiler

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/literalfit"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *compiler) expression(node ast.Expression) {
	if c.packDynamic(node) {
		return
	}
	if c.widenSequence(node) {
		return
	}
	c.expressionValue(node)
	switch node.(type) {
	case *ast.Identifier, *ast.FieldExpression, *ast.FunctionLiteral:
		return
	}
	if poly := c.checked.PolymorphicSource(node); poly != nil {
		c.resolveGeneric(types.Substitute(poly, c.substitution), c.nodeType(node), node)
	}
}

func (c *compiler) expressionValue(node ast.Expression) {
	typ := c.nodeType(node)
	if typ.Kind() == types.Defined && c.definedLiteral(node, typ) {
		return
	}
	if fixed, ok := node.(*ast.FixedLiteral); ok {
		c.fixedLiteral(fixed)
		return
	}
	if types.FixedNumeric(typ) && literalfit.NumericLiteral(node) {
		if fixed, ok := literalfit.Materialize(node, typ).(*ast.FixedLiteral); ok {
			c.fixedLiteral(fixed)
			return
		}
		c.fail(node, "could not materialize checked fixed numeric literal")
		return
	}
	if literalfit.WideLiteral(node) {
		if lowered := literalfit.Materialize(node, c.nodeType(node)); lowered != nil {
			c.expression(lowered)
			return
		}
	}
	if value, ok := c.literal(node); ok {
		c.constant(value, node.Span())
		return
	}
	switch n := node.(type) {
	case *ast.Identifier:
		c.loadIdentifier(n, typ)
	case *ast.InfixExpression:
		c.infix(n)
	case *ast.PrefixExpression:
		c.prefix(n)
	case *ast.IfExpression:
		c.conditional(n)
	case *ast.FunctionLiteral:
		c.functionValue(n)
	case *ast.CallExpression:
		c.callExpression(n, typ)
	default:
		c.collection(node)
	}
}

// A non-returning callee or receiver prevents argument evaluation and
// deferred registration. The outer call has no signature to lower.
func (c *compiler) callExpression(n *ast.CallExpression, typ *types.Type) {
	if typ.Kind() == types.Never && c.emitExitingCallee(n) {
		return
	}
	if !c.conversionCall(n) {
		c.callValue(n)
	}
}

func (c *compiler) emitExitingCallee(n *ast.CallExpression) bool {
	target := n.Function
	if field, ok := target.(*ast.FieldExpression); ok && c.nodeType(field.Left).Kind() == types.Never {
		target = field.Left
	}
	if c.nodeType(target).Kind() != types.Never {
		return false
	}
	if c.deferredCall == n {
		c.deferredCall = nil
	}
	c.expression(target)
	return true
}

func (c *compiler) literal(node ast.Expression) (bytecode.Literal, bool) {
	switch n := node.(type) {
	case *ast.IntegerLiteral:
		if types.Equal(c.nodeType(n), types.F64) {
			return bytecode.Literal{Kind: types.Float, Float: float64(n.Value)}, true
		}
		return bytecode.Literal{Kind: types.Integer, Integer: n.Value}, true
	case *ast.FloatLiteral:
		return bytecode.Literal{Kind: types.Float, Float: n.Value}, true
	case *ast.Boolean:
		return bytecode.Literal{Kind: types.Boolean, Bool: n.Value}, true
	case *ast.StringLiteral:
		return bytecode.Literal{Kind: types.String, Text: n.Value}, true
	case *ast.UnitLiteral:
		return bytecode.Literal{Kind: types.Unit}, true
	default:
		return bytecode.Literal{}, false
	}
}

func (c *compiler) collection(node ast.Expression) {
	switch n := node.(type) {
	case *ast.ArrayLiteral:
		c.sequenceLiteral(n.Elements, bytecode.Array, n.Span())
	case *ast.MatrixLiteral:
		c.matrixLiteral(n)
	case *ast.TupleLiteral:
		c.tupleLiteral(n)
	case *ast.HashMapLiteral:
		for _, pair := range n.Pairs {
			c.expression(pair.Key)
			c.emit(bytecode.CheckHashKey, 0, pair.Key.Span())
			c.expression(pair.Value)
		}
		c.emit(bytecode.HashMap, uint32(len(n.Pairs)), n.Span())
	case *ast.SliceExpression:
		if c.nodeType(n.Left).Kind() == types.Never {
			c.expression(n.Left)
			return
		}
		c.sliceExpression(n)
	case *ast.IndexExpression:
		if c.nodeType(n.Left).Kind() == types.Never {
			c.expression(n.Left)
			return
		}
		c.indexExpression(n)
	default:
		c.recordExpression(node)
	}
}

func (c *compiler) prefix(node *ast.PrefixExpression) {
	c.expression(node.Right)
	switch node.Operator {
	case "-":
		c.emit(bytecode.Negate, 0, node.Token.Span)
	case "~":
		c.emit(bytecode.Complement, 0, node.Token.Span)
	case "!":
		c.emit(bytecode.Not, 0, node.Token.Span)
	default:
		c.fail(node, "unsupported compiled prefix operator %s", node.Operator)
	}
}

func (c *compiler) infix(node *ast.InfixExpression) {
	switch {
	case token.IsLogical(node.Operator):
		c.logical(node)
	case token.IsAssignment(node.Operator):
		c.assignment(node)
	default:
		c.binary(node)
	}
}

func (c *compiler) assignment(node *ast.InfixExpression) {
	name, ok := node.Left.(*ast.Identifier)
	if !ok {
		c.recordAssignment(node)
		return
	}
	slot, ok := c.slot(name)
	if !ok {
		return
	}
	if node.Operator != "=" {
		operand, valid := bytecode.BinaryOperand(token.CompoundOperator(node.Operator))
		if _, checked := c.checked.Operations[node]; !valid || !checked {
			c.fail(node, "missing checked compound operator")
			return
		}
		c.expression(name)
		c.expression(node.Right)
		c.emit(bytecode.Binary, operand, node.Token.Span)
	} else {
		c.expression(node.Right)
	}
	c.emit(bytecode.Store, slot, node.Token.Span)
}

func (c *compiler) binary(node *ast.InfixExpression) {
	if c.nodeType(node.Left).Kind() == types.Never {
		c.expression(node.Left)
		return
	}
	if c.nodeType(node.Right).Kind() == types.Never {
		c.expression(node.Left)
		c.emit(bytecode.Pop, 0, node.Left.Span())
		c.expression(node.Right)
		return
	}
	operand, ok := bytecode.BinaryOperand(node.Operator)
	if !ok {
		c.fail(node, "unsupported compiled binary operator %s", node.Operator)
		return
	}
	if _, ok := c.checked.Operations[node]; !ok {
		c.fail(node, "missing checked operator information")
		return
	}
	c.expression(node.Left)
	c.expression(node.Right)
	c.emit(bytecode.Binary, operand, node.Token.Span)
}

func (c *compiler) sequenceLiteral(elements []ast.Expression, op bytecode.Opcode, span token.Span) {
	for _, item := range elements {
		c.expression(item)
	}
	c.emit(op, uint32(len(elements)), span)
}

func (c *compiler) matrixLiteral(n *ast.MatrixLiteral) {
	if !n.ValidShape() || len(n.Elements) > bytecode.MaxStack {
		c.fail(n, "invalid or oversized matrix literal")
		return
	}
	for _, item := range n.Elements {
		c.expression(item)
	}
	c.emit(bytecode.Matrix, bytecode.MatrixOperand(n.Rows, n.Columns), n.Span())
}

func (c *compiler) tupleLiteral(node *ast.TupleLiteral) {
	if node.ModuleExports {
		c.moduleExportTuple(node)
		return
	}
	c.sequenceLiteral(node.Elements, bytecode.Tuple, node.Span())
}

func (c *compiler) indexExpression(n *ast.IndexExpression) {
	if c.checked.Analysis.TypeApplications[n] {
		c.explicitSpecialization(n)
		return
	}
	if len(n.AdditionalIndices) != 0 || c.nodeType(n.Left).Kind() == types.Tensor {
		c.readCoordinates(n)
		return
	}
	c.expression(n.Left)
	c.expression(n.Index)
	c.emit(bytecode.Index, 0, n.Span())
}

func (c *compiler) explicitSpecialization(n *ast.IndexExpression) {
	switch target := n.Left.(type) {
	case *ast.Identifier:
		c.loadIdentifier(target, c.nodeType(n))
	case *ast.FieldExpression:
		c.fieldWithType(target, c.nodeType(n))
	case *ast.CallExpression, *ast.IndexExpression:
		// expression emits ResolveGeneric for the checked polymorphic source.
		c.expression(target)
	default:
		c.fail(n, "unsupported explicit specialization target")
	}
}

func (c *compiler) sliceExpression(n *ast.SliceExpression) {
	c.expression(n.Left)
	if n.Indexed() {
		guard := c.emit(bytecode.SliceGuard, 0, n.Span())
		defer c.patch(guard)
	}
	c.sliceBound(n.Start, 0, n.Span())
	c.sliceBound(n.Stop, math.MaxInt64, n.Span())
	op, _ := bytecode.MemberCallOperand("slice", 3)
	if cols := n.Columns; cols != nil {
		c.sliceBound(cols.Start, 0, n.Span())
		c.sliceBound(cols.Stop, math.MaxInt64, n.Span())
		op, _ = bytecode.MemberCallOperand("matrixSlice", 5)
	}
	c.emit(bytecode.CollectionMember, op, n.Span())
}

func (c *compiler) sliceBound(bound ast.Expression, fallback int64, span token.Span) {
	if bound == nil {
		c.constant(bytecode.Literal{Kind: types.Integer, Integer: fallback}, span)
		return
	}
	c.expression(bound)
}
