package consteval

import (
	"math"
	"monkey-go/src/ast"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
)

// Fold returns a fresh literal tree, independent of runtime objects. Integer
// literal fitting uses the checked type of each original source literal.
func Fold(expr ast.Expression, lookup Lookup, materialize func(ast.Expression) ast.Expression) (ast.Expression, *Failure) {
	if f := Validate(expr, lookup); f != nil {
		return nil, f
	}
	folder := folder{lookup: lookup, materialize: materialize}
	value, failure := folder.expression(expr, 0)
	if failure != nil {
		return nil, failure
	}
	return freeze(value, expr.Span()), nil
}

type folder struct {
	lookup Lookup
	materialize func(ast.Expression) ast.Expression
	nodes, bytes int
}

func (f *folder) expression(expr ast.Expression, depth int) (object.Object, *Failure) {
	f.nodes++
	if f.nodes > maxNodes || depth > maxDepth {
		return nil, fail(expr, "constant expression exceeds evaluation limit")
	}
	if f.materialize!=nil {
		if literal:=f.materialize(expr);literal!=nil {
			expr=literal
		}
	}
	switch n := expr.(type) {
	case *ast.IntegerLiteral:
		return &object.Integer{Value: n.Value}, nil
	case *ast.FixedLiteral:
		return checkedValue(n,evaluator.FixedLiteralValue(n))
	case *ast.FloatLiteral:
		if math.IsNaN(n.Value) || math.IsInf(n.Value, 0) {
			return nil, fail(n, "non-finite float value")
		}
		return &object.Float{Value: n.Value}, nil
	case *ast.Boolean:
		return &object.Boolean{Value: n.Value}, nil
	case *ast.StringLiteral:
		if failure := f.chargeString(n, len(n.Value)); failure != nil {
			return nil, failure
		}
		return &object.String{Value: n.Value}, nil
	case *ast.UnitLiteral:
		return &object.Unit{}, nil
	case *ast.Identifier:
		// The lookup returns an already folded, closed literal tree. Visiting
		// it again charges its entire expanded size, bounding repeated aliases.
		var value ast.Expression
		if f.lookup != nil {
			value = f.lookup(n)
		}
		if value == nil {
			return nil, fail(n, "constant reference is unavailable: %s", n.Value)
		}
		result, failure := f.expression(value, depth+1)
		if failure != nil {
			return nil, fail(n, "%s", failure.Message)
		}
		return result, nil
	case *ast.PrefixExpression:
		right, failure := f.expression(n.Right, depth+1)
		if failure != nil {
			return nil, failure
		}
		return checkedValue(n, evaluator.ApplyUnary(n.Operator, right, n.Span()))
	case *ast.InfixExpression:
		return f.infix(n, depth)
	default:
		return f.composite(expr, depth)
	}
}

func (f *folder) composite(expr ast.Expression, depth int) (object.Object, *Failure) {
	switch n := expr.(type) {
	case *ast.ArrayLiteral:
		values, failure := f.sequence(n, n.Elements, depth)
		if failure != nil {
			return nil, failure
		}
		return &object.Array{Elements: values}, nil
	case *ast.TupleLiteral:
		values, failure := f.sequence(n, n.Elements, depth)
		if failure != nil {
			return nil, failure
		}
		return &object.Tuple{Elements: values}, nil
	case *ast.MatrixLiteral:
		values, failure := f.sequence(n, n.Elements, depth)
		if failure != nil {
			return nil, failure
		}
		matrix, ok := object.NewMatrix(n.Rows, n.Columns, values)
		if !ok {
			return nil, fail(n, "invalid rectangular matrix shape")
		}
		return matrix, nil
	case *ast.IfExpression:
		condition, failure := f.expression(n.Condition, depth+1)
		if failure != nil {
			return nil, failure
		}
		b, ok := condition.(*object.Boolean)
		if !ok {
			return nil, fail(n.Condition, "constant condition requires Bool")
		}
		block := n.Alternative
		if b.Value {
			block = n.Consequence
		}
		return f.expression(singleExpression(block), depth+1)
	case *ast.MacroExpansion:
		return f.expression(singleExpression(n.Body), depth+1)
	default:
		return nil, fail(expr, "expression %T is not allowed in a constant expression", expr)
	}
}

func (f *folder) sequence(owner ast.Node, elements []ast.Expression, depth int) ([]object.Object, *Failure) {
	if len(elements) > maxNodes-f.nodes {
		return nil, fail(owner, "constant expression exceeds evaluation limit")
	}
	values := make([]object.Object, len(elements))
	for i, element := range elements {
		value, failure := f.expression(element, depth+1)
		if failure != nil {
			return nil, failure
		}
		values[i] = value
	}
	return values, nil
}

func (f *folder) infix(n *ast.InfixExpression, depth int) (object.Object, *Failure) {
	left, failure := f.expression(n.Left, depth+1)
	if failure != nil {
		return nil, failure
	}
	if n.Operator == "&&" || n.Operator == "||" {
		return f.logical(n, left, depth)
	}
	right, failure := f.expression(n.Right, depth+1)
	if failure != nil {
		return nil, failure
	}
	if n.Operator == "+" {
		a, aok := left.(*object.String)
		b, bok := right.(*object.String)
		if aok && bok {
			if failure := f.chargeString(n, len(a.Value)+len(b.Value)); failure != nil {
				return nil, failure
			}
		}
	}
	return checkedValue(n, evaluator.ApplyBinary(n.Operator, left, right, n.Span()))
}

func (f *folder) logical(n *ast.InfixExpression, left object.Object, depth int) (object.Object, *Failure) {
	b, ok := left.(*object.Boolean)
	if !ok {
		return nil, fail(n.Left, "constant logical operand requires Bool")
	}
	if b.Value != (n.Operator == "&&") {
		return &object.Boolean{Value: b.Value}, nil
	}
	right, failure := f.expression(n.Right, depth+1)
	if failure != nil {
		return nil, failure
	}
	if _, ok := right.(*object.Boolean); !ok {
		return nil, fail(n.Right, "constant logical operand requires Bool")
	}
	return right, nil
}

func (f *folder) chargeString(node ast.Node, size int) *Failure {
	if size > maxStringBytes || size > maxTotalBytes-f.bytes {
		return fail(node, "constant string exceeds evaluation limit")
	}
	f.bytes += size
	return nil
}

func checkedValue(node ast.Node, value object.Object) (object.Object, *Failure) {
	if err, ok := value.(*object.Error); ok {
		return nil, fail(node, "%s", err.Message)
	}
	if value == nil {
		return nil, fail(node, "invalid constant value")
	}
	return value, nil
}
