package consteval

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// The folder can produce only these closed value kinds. Materialize them
// as literal syntax rather than keeping mutable Go object pointers in a
// persistent static analysis snapshot.
func freeze(value object.Object, span token.Span) ast.Expression {
	var expr ast.Expression
	switch v := value.(type) {
	case object.DefinedValue:
		expr = freezeDefined(v, span)
	case *object.Integer:
		expr = &ast.IntegerLiteral{Token: constantToken(token.INT, v.Inspect(), span), Value: v.Value}
	case *object.Float:
		expr = &ast.FloatLiteral{Token: constantToken(token.FLOAT, v.Inspect(), span), Value: v.Value}
	case *object.FixedInteger:
		integer, _ := object.FixedIntegerNumber(v)
		expr = &ast.FixedLiteral{Token: constantToken(token.INT, v.Inspect(), span), Descriptor: v.Descriptor(), Integer: integer}
	case *object.Float32:
		expr = &ast.FixedLiteral{Token: constantToken(token.FLOAT, v.Inspect(), span), Descriptor: types.F32, Float: v.Value}
	case *object.Boolean:
		kind := token.FALSE
		if v.Value {
			kind = token.TRUE
		}
		expr = &ast.Boolean{Token: constantToken(token.TokenType(kind), v.Inspect(), span), Value: v.Value}
	case *object.String:
		expr = &ast.StringLiteral{Token: constantToken(token.STRING, v.Value, span), Value: v.Value}
	case *object.Unit:
		expr = &ast.UnitLiteral{Token: constantToken(token.LPAREN, "(", span)}
	case *object.Array:
		expr = &ast.ArrayLiteral{Token: constantToken(token.LBRACKET, "[", span), Elements: freezeSequence(v.Elements, span)}
	case *object.Tuple:
		expr = &ast.TupleLiteral{Token: constantToken(token.LPAREN, "(", span), Elements: freezeSequence(v.Elements, span)}
	case *object.Matrix:
		rows, columns := v.Shape()
		elements := make([]ast.Expression, 0, rows*columns)
		for row := 0; row < rows; row++ {
			for column := 0; column < columns; column++ {
				cell, _ := v.At(int64(row), int64(column))
				elements = append(elements, freeze(cell, span))
			}
		}
		expr = &ast.MatrixLiteral{Token: constantToken(token.LBRACKET, "[", span), Rows: rows, Columns: columns, Elements: elements}
	default:
		panic("consteval: unexpected value kind")
	}
	ast.SetSpan(expr, span)
	return expr
}

func freezeSequence(values []object.Object, span token.Span) []ast.Expression {
	elements := make([]ast.Expression, len(values))
	for i, value := range values {
		elements[i] = freeze(value, span)
	}
	return elements
}

func constantToken(kind token.TokenType, literal string, span token.Span) token.Token {
	return token.Token{Type: kind, Literal: literal, Span: span}
}

func freezeDefined(v object.DefinedValue, span token.Span) ast.Expression {
	typ := v.DefinedType()
	tok := constantToken(token.IDENT, typ.DefinedName(), span)
	name := &ast.Identifier{Token: tok, Value: tok.Literal}
	ast.SetSpan(name, span)
	return &ast.CallExpression{Token: tok, Function: name, ConversionTarget: typ, Arguments: []ast.Expression{freeze(v.BaseValue(), span)}}
}
