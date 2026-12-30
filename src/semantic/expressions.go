package semantic

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (r *resolver) expression(node ast.Expression, ctx context) {
	switch node := node.(type) {
	case nil, *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral, *ast.Boolean, *ast.StringLiteral, *ast.UnitLiteral:
		// Literal types are assigned by the subsequent type checker.
	case *ast.HoleExpression:
		if r.result.HoleScopes == nil {
			r.result.HoleScopes = make(map[*ast.HoleExpression]map[string]BindingID)
		}
		r.result.HoleScopes[node] = r.holeScope(ctx)
	case *ast.Identifier:
		r.reference(node, Read, ctx)
	case *ast.PrefixExpression:
		r.expression(node.Right, ctx)
	case *ast.InfixExpression:
		r.infix(node, ctx)
	default:
		r.composite(node, ctx)
	}
}

func (r *resolver) composite(node ast.Expression, ctx context) {
	switch node := node.(type) {
	case *ast.IfExpression:
		r.conditional(node, ctx)
	case *ast.MatchExpression:
		r.matchExpression(node, ctx)
	case *ast.FunctionLiteral:
		r.function(node, ctx)
	case *ast.CallExpression:
		r.call(node, ctx)
	case *ast.PropagateExpression:
		r.propagation(node, ctx)
	case *ast.MacroExpansion:
		local := r.child(ctx.scope, MacroScope, ctx.scope.info.Frame)
		local.context = node.Context
		ctx.scope = local
		ctx.origin = &MacroOrigin{Expansion: node, Parent: ctx.origin}
		r.block(node.Body, ctx)
	default:
		r.collectionExpression(node, ctx)
	}
}

func (r *resolver) collectionExpression(expr ast.Expression, ctx context) {
	switch node := expr.(type) {
	case *ast.ArrayLiteral:
		r.sequence(node.Elements, ctx)
	case *ast.MatrixLiteral:
		r.sequence(node.Elements, ctx)
	case *ast.TupleLiteral:
		if node.ModuleExports {
			r.moduleExports(node, ctx)
		} else {
			r.sequence(node.Elements, ctx)
		}
	case *ast.HashMapLiteral:
		r.hashMap(node, ctx)
	case *ast.RecordLiteral:
		r.recordLiteral(node, ctx)
	case *ast.FieldExpression:
		r.member(node, ctx)
	case *ast.SliceExpression:
		r.expression(node.Left, ctx)
		for _, bound := range node.Bounds() {
			r.expression(bound, ctx)
		}
	case *ast.IndexExpression:
		if r.memberBracket(node, ctx) {
			return
		}
		if node.Index == nil {
			r.errorAt(node.Span(), "type-only arguments require a generic call or declared type member")
			return
		}
		r.expression(node.Left, ctx)
		r.subscriptCoordinates(node.Indices(), ctx)
	default:
		r.errorAt(node.Span(), "unsupported executable expression %T (expand macros first)", node)
	}
}

func (r *resolver) infix(node *ast.InfixExpression, ctx context) {
	switch {
	case node.Operator == token.ASSIGN:
		r.assignment(node, Write, ctx)
	case token.CompoundOperator(node.Operator) != "":
		r.assignment(node, ReadWrite, ctx)
	case token.IsLogical(node.Operator):
		r.shortCircuit(node, ctx)
	default:
		left := ctx
		if node.Operator == ">" {
			left.spacedTypeArgument = spacedTypeArgument(node)
		}
		r.expression(node.Left, left)
		r.expression(node.Right, ctx)
	}
}

// A gap before '<' preserves comparison syntax. Only explain the alternative
// when resolution already failed on the name between the two operators.
func spacedTypeArgument(node *ast.InfixExpression) *ast.Identifier {
	left, ok := node.Left.(*ast.InfixExpression)
	if !ok || left.Operator != "<" {
		return nil
	}
	if left.Left.Span().End.Offset >= left.Token.Span.Start.Offset {
		return nil
	}
	rhs := node.Right.Span()
	if rhs.Source == nil || rhs.Start.Offset >= len(rhs.Source.Text) {
		return nil
	}
	if rhs.Source.Text[rhs.Start.Offset] != '(' {
		return nil
	}
	arg, _ := left.Right.(*ast.Identifier)
	return arg
}

func (r *resolver) assignment(node *ast.InfixExpression, use Use, ctx context) {
	path := ast.AssignmentPathOf(node.Left)
	if path.Root == nil {
		r.errorAt(node.Left.Span(), "left side of assignment must be an identifier")
	} else {
		r.assignmentPath(path, use, ctx)
	}
	r.expression(node.Right, ctx)
}

func (r *resolver) assignmentPath(path ast.AssignmentPath, use Use, ctx context) {
	if len(path.Steps) != 0 {
		if field, ok := path.Steps[0].(*ast.FieldExpression); ok && r.qualifiedMember(field, ctx, true) {
			return
		}
		use = ReadWrite
	}
	r.reference(path.Root, use, ctx)
	for _, step := range path.Steps {
		if subscript, ok := step.(*ast.IndexExpression); ok {
			r.sequence(subscript.Indices(), ctx)
		}
	}
}

func (r *resolver) function(node *ast.FunctionLiteral, ctx context) {
	for _, param := range node.TypeParameters {
		r.typeSyntax(param, ctx)
	}
	for _, param := range node.Parameters {
		r.typeSyntax(param.Annotation, ctx)
	}
	r.typeSyntax(node.ReturnType, ctx)
	local := r.enterFrame(ctx, FunctionFrame, FunctionScope)
	local.function = node
	r.result.Functions[node] = local.scope.info.Frame
	for _, param := range node.Parameters {
		id := r.declare(declaration{name: param, kind: ParameterBinding, mutable: param.Mutable}, local)
		r.recordAnnotatedSignature(id, param.Annotation)
	}
	if node.Contract != nil {
		r.contract(node.Contract, local)
	}
	r.block(node.Body, local)
}

func (r *resolver) contract(c *ast.Contract, local context) {
	if local.scope.outer.info.ID != rootScopeID {
		r.errorAt(c.Span(), "contracts require a top-level function")
		return
	}
	local.contract = true
	r.block(c.Requires, local)
	if c.Ensures == nil {
		return
	}
	// The result has no slot in the executable function.
	post := r.enterFrame(local, FunctionFrame, FunctionScope)
	post.contract = true
	r.declare(declaration{name: c.Result, kind: ParameterBinding}, post)
	r.block(c.Ensures, post)
}

func (r *resolver) functionSignature(node *ast.FunctionLiteral) signature {
	modes := make([]ArgumentMode, len(node.Parameters))
	for i, param := range node.Parameters {
		if param.ByName {
			modes[i] = ByName
		}
	}
	return r.signatureWithResult(modes, node.ReturnType)
}

func (r *resolver) callableSignature(expr ast.Expression) signature {
	switch node := expr.(type) {
	case *ast.FunctionLiteral:
		return r.functionSignature(node)
	case *ast.Identifier:
		id := r.result.References[node].Binding
		return r.state.signatures[id]
	case *ast.CallExpression:
		return r.callableSignature(node.Function).returnedCallable()
	case *ast.IndexExpression:
		if r.result.TypeApplications[node] {
			return r.callableSignature(node.Left)
		}
		return signature{}
	default:
		return signature{}
	}
}

func (r *resolver) sequence(elements []ast.Expression, ctx context) {
	for _, element := range elements {
		r.expression(element, ctx)
	}
}

// The first coordinate is eager; each later coordinate can be skipped
// when the preceding lookup is absent. Keep names from the active path
// available to subsequent coordinates, but merge every possible exit
// before resolving the surrounding expression.
func (r *resolver) subscriptCoordinates(indices []ast.Expression, ctx context) {
	if len(indices) == 0 {
		return
	}
	r.expression(indices[0], ctx)
	if len(indices) == 1 {
		return
	}
	active := ctx
	active.scope = ctx.scope.fork()
	for _, index := range indices[1:] {
		r.expression(index, active)
		mergeScopes(ctx.scope, ctx.scope.fork(), active.scope)
	}
}
