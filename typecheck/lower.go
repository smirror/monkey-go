package typecheck

import (
	"fmt"
	"monkey-go/ast"
	"monkey-go/token"
	"monkey-go/types"
)

// LowerInterpreter creates an executable copy only from a successful
// check. It erases annotation syntax, selects resolved type applications,
// materializes contextual numeric literal fitting, and preserves declaration
// identities and spans. The checked AST and its compiler side tables remain
// unchanged. Runtime values still use the interpreter's existing objects.
func LowerInterpreter(result *Result) (*ast.Program, error) {
	if result == nil || result.Next == nil || result.Analysis == nil ||
		len(result.Diagnostics) != 0 || result.Analysis.Program == nil {
		return nil, fmt.Errorf("interpreter lowering requires a successful type check")
	}
	lower := interpreterLowering{result: result}
	program := ast.Rewrite(result.Analysis.Program, lower.node).(*ast.Program)
	return program, nil
}

type interpreterLowering struct {
	result *Result
}

func (l interpreterLowering) node(node ast.Node) (ast.Node, bool) {
	switch n := node.(type) {
	case *ast.LetStatement:
		out := *n
		name := *n.Name
		name.Annotation = nil
		out.Name = &name
		out.ResolvedBinding = uint64(l.result.Analysis.Declarations[n.Name])
		return &out, true
	case *ast.FunctionLiteral:
		return eraseFunctionAnnotations(n), true
	case *ast.IntegerLiteral:
		if types.Equal(l.result.Analysis.Types[n], types.F64) {
			tok := n.Token
			tok.Type = token.FLOAT
			literal := &ast.FloatLiteral{Token: tok, Value: float64(n.Value)}
			ast.SetSpan(literal, n.Span())
			return literal, false
		}
	case *ast.IndexExpression:
		if l.result.Analysis.TypeApplications[n] {
			return n.Left, true
		}
		if len(n.TypeArguments) != 0 {
			out := *n
			out.TypeArguments = nil
			return &out, true
		}
	}
	return node, true
}

func eraseFunctionAnnotations(node *ast.FunctionLiteral) *ast.FunctionLiteral {
	out := *node
	out.TypeParameters = nil
	out.ReturnType = nil
	out.Parameters = make([]*ast.Identifier, len(node.Parameters))
	for i, param := range node.Parameters {
		copy := *param
		copy.Annotation = nil
		out.Parameters[i] = &copy
	}
	return &out
}
