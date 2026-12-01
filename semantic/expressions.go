package semantic

import (
	"monkey-go/ast"
	"monkey-go/token"
)

func (r *resolver) expression(node ast.Expression, ctx context) {
	switch node := node.(type) {
	case nil, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.Boolean, *ast.StringLiteral, *ast.UnitLiteral:
		// Literal types are assigned by the subsequent type checker.
	case *ast.Identifier:
		r.reference(node, Read, ctx)
	case *ast.PrefixExpression:
		r.expression(node.Right, ctx)
	case *ast.InfixExpression:
		r.infix(node, ctx)
	case *ast.IfExpression:
		r.conditional(node, ctx)
	case *ast.MatchExpression:
		r.matchExpression(node, ctx)
	case *ast.FunctionLiteral:
		r.function(node, ctx)
	default:
		r.composite(node, ctx)
	}
}

func (r *resolver) composite(node ast.Expression, ctx context) {
	switch node := node.(type) {
	case *ast.CallExpression:
		r.call(node, ctx)
	case *ast.ArrayLiteral:
		for _, element := range node.Elements {
			r.expression(element, ctx)
		}
	case *ast.HashMapLiteral:
		r.hashMap(node, ctx)
	case *ast.IndexExpression:
		r.expression(node.Left, ctx)
		r.expression(node.Index, ctx)
	case *ast.MacroExpansion:
		local := r.child(ctx.scope, MacroScope, ctx.scope.info.Frame)
		local.context = node.Context
		ctx.scope = local
		r.block(node.Body, ctx)
	default:
		r.errorAt(node.Span(), "unsupported executable expression %T (expand macros first)", node)
	}
}

func (r *resolver) infix(node *ast.InfixExpression, ctx context) {
	switch node.Operator {
	case token.ASSIGN:
		r.assignment(node, Write, ctx)
	case token.PLUS_ASSIGN, token.MINUS_ASSIGN, token.ASTERISK_ASSIGN, token.SLASH_ASSIGN:
		r.assignment(node, ReadWrite, ctx)
	case token.AND, token.OR:
		r.shortCircuit(node, ctx)
	default:
		r.expression(node.Left, ctx)
		r.expression(node.Right, ctx)
	}
}

func (r *resolver) assignment(node *ast.InfixExpression, use Use, ctx context) {
	if name, ok := assignmentName(node.Left); ok {
		r.reference(name, use, ctx)
	} else {
		r.errorAt(node.Left.Span(), "left side of assignment must be an identifier")
	}
	r.expression(node.Right, ctx)
}

func assignmentName(expr ast.Expression) (*ast.Identifier, bool) {
	for {
		switch node := expr.(type) {
		case *ast.Identifier:
			return node, true
		case *ast.MacroExpansion:
			if node.Body == nil || len(node.Body.Statements) != 1 {
				return nil, false
			}
			stmt, ok := node.Body.Statements[0].(*ast.ExpressionStatement)
			if !ok {
				return nil, false
			}
			expr = stmt.Expression
		default:
			return nil, false
		}
	}
}

func (r *resolver) function(node *ast.FunctionLiteral, ctx context) {
	local := r.enterFrame(ctx, FunctionFrame, FunctionScope)
	r.result.Functions[node] = local.scope.info.Frame
	for _, param := range node.Parameters {
		id := r.declare(declaration{name: param, kind: ParameterBinding, mutable: param.Mutable}, local)
		if sig := annotationSignature(param.Annotation); sig.known {
			r.state.signatures[id] = sig
		}
	}
	r.block(node.Body, local)
}

func functionSignature(node *ast.FunctionLiteral) signature {
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, param := range node.Parameters {
		if param.ByName {
			modes[i] = ByName
		}
	}
	return signature{known: true, modes: modes}
}

func (r *resolver) callableSignature(expr ast.Expression) signature {
	switch node := expr.(type) {
	case *ast.FunctionLiteral:
		return functionSignature(node)
	case *ast.Identifier:
		id := r.result.References[node].Binding
		return r.state.signatures[id]
	default:
		return signature{}
	}
}


func annotationSignature(node *ast.TypeExpression) signature {
	if node == nil {
		return signature{}
	}
	if node.Form == ast.GroupedType && len(node.Arguments) == 1 {
		return annotationSignature(node.Arguments[0])
	}
	if node.Form != ast.FunctionType {
		return signature{}
	}
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, param := range node.Parameters {
		if param.ByName {
			modes[i] = ByName
		}
	}
	return signature{known: true, modes: modes}
}
