package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// A result can be discarded or consumed by an operator. In that case the
// return equations alone cannot see that every way out first requires a
// recursive call to finish. Find cycles of mandatory calls separately. Only
// follow a strict prefix: don't look through a branch, thunk or constructor.
func (c *checker) excludeUnreachableTails(group []recursiveFunction) {
	positions := make(map[semantic.BindingID]int, len(group))
	for i, f := range group {
		if !f.shape.explicitResult {
			positions[c.binding(f.decl.Name)] = i
		}
	}
	edges := make([][]int, len(group))
	for i, f := range group {
		if f.shape.explicitResult || len(f.fn.Body.Statements) == 0 {
			continue
		}
		var expr ast.Expression
		switch n := f.fn.Body.Statements[0].(type) {
		case *ast.ExpressionStatement:
			expr = n.Expression
		case *ast.ReturnStatement:
			expr = n.ReturnValue
		case *ast.LetStatement:
			expr = n.Value
		}
		if j, ok := positions[c.strictCallee(expr)]; ok {
			edges[i] = []int{j}
		}
	}
	components(edges, func(indices []int) {
		i := indices[0]
		if len(indices) == 1 && (len(edges[i]) == 0 || edges[i][0] != i) {
			return
		}
		for _, j := range indices {
			group[j].body = types.NeverType
		}
	})
}

func (c *checker) strictCallee(expr ast.Expression) semantic.BindingID {
	switch n := expr.(type) {
	case *ast.CallExpression:
		name, ok := n.Function.(*ast.Identifier)
		if !ok {
			return 0
		}
		// An argument can itself exit the enclosing function before the
		// callee is entered. Only use simple, exit-free arguments as proof.
		for _, arg := range n.Arguments {
			if !simpleOperand(arg) {
				return 0
			}
		}
		return c.result.Analysis.References[name].Binding
	case *ast.InfixExpression:
		if token.IsStrictBinary(n.Operator) {
			if simpleOperand(n.Left) {
				return c.strictCallee(n.Right)
			}
			return c.strictCallee(n.Left)
		}
	}
	return 0
}

// In particular, do not look through a block that may return from the
// enclosing function before the next operand or the call is reached.
func simpleOperand(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.Boolean, *ast.StringLiteral, *ast.FloatLiteral, *ast.UnitLiteral:
		return true
	case *ast.PrefixExpression:
		return simpleOperand(n.Right)
	case *ast.InfixExpression:
		return token.IsStrictBinary(n.Operator) && simpleOperand(n.Left) && simpleOperand(n.Right)
	}
	return false
}
