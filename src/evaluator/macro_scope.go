package evaluator

import (
	"monkey-go/src/ast"
	"slices"
)

type macroScope map[ast.Symbol]bool
type scopedMacroRewrite func(ast.Node, macroScope) (ast.Node, bool)

// macroSyntaxWalker keeps binder names out of template substitution and macro
// lookup. Each function and loop gets its own bindings; lets shadow references
// after their initializers in the surrounding sequence of statements.
type macroSyntaxWalker struct {
	scope   macroScope
	rewrite scopedMacroRewrite
	bind    func(*ast.Identifier) *ast.Identifier
}

func (w macroSyntaxWalker) walk(node ast.Node) ast.Node {
	return ast.Rewrite(node, func(current ast.Node) (ast.Node, bool) {
		rewritten, descend := w.rewrite(current, w.scope)
		if !descend {
			return rewritten, false
		}
		return w.walkBindings(rewritten)
	})
}

func (w macroSyntaxWalker) walkBindings(node ast.Node) (ast.Node, bool) {
	switch node := node.(type) {
	case *ast.Program:
		copyNode := *node
		copyNode.Statements = w.statements(node.Statements)
		return &copyNode, false
	case *ast.BlockStatement:
		return w.block(node), false
	case *ast.LetStatement:
		return w.letStatement(node), false
	case *ast.DestructureStatement:
		return w.destructureStatement(node), false
	case *ast.FunctionLiteral:
		copyNode := *node
		if node.TypeParameters != nil {
			copyNode.TypeParameters = make([]*ast.TypeExpression, len(node.TypeParameters))
			for i, parameter := range node.TypeParameters {
				copyNode.TypeParameters[i] = cloneTypeSyntax(parameter)
			}
		}
		copyNode.Parameters, copyNode.Body = w.functionBody(node.Parameters, node.Body)
		copyNode.ReturnType = cloneTypeSyntax(node.ReturnType)
		if node.Contract != nil {
			copyNode.Contract = w.child(node.Parameters...).contract(node.Contract)
		}
		return &copyNode, false
	case *ast.MacroLiteral:
		copyNode := *node
		copyNode.Parameters, copyNode.Body = w.functionBody(node.Parameters, node.Body)
		return &copyNode, false
	case *ast.ForInStatement:
		return w.forStatement(node), false
	case *ast.WhileStatement:
		return w.whileStatement(node), false
	case *ast.IfExpression:
		return w.ifExpression(node), false
	case *ast.MatchExpression:
		return w.matchExpression(node), false
	}
	return node, true
}

func (w macroSyntaxWalker) statements(statements []ast.Statement) []ast.Statement {
	result := make([]ast.Statement, len(statements))
	for i, statement := range statements {
		if statement != nil {
			result[i] = w.walk(statement).(ast.Statement)
		}
	}
	return result
}

func (w macroSyntaxWalker) block(block *ast.BlockStatement) *ast.BlockStatement {
	if block == nil {
		return nil
	}
	copyNode := *block
	copyNode.Statements = w.statements(block.Statements)
	return &copyNode
}

func (w macroSyntaxWalker) expression(expression ast.Expression) ast.Expression {
	if expression == nil {
		return nil
	}
	return w.walk(expression).(ast.Expression)
}

func (w macroSyntaxWalker) child(names ...*ast.Identifier) macroSyntaxWalker {
	child := macroSyntaxWalker{scope: make(macroScope, len(w.scope)+len(names)), rewrite: w.rewrite, bind: w.bind}
	for name := range w.scope {
		child.scope[name] = true
	}
	for _, name := range names {
		child.scope[name.Symbol()] = true
	}
	return child
}

func (w macroSyntaxWalker) letStatement(node *ast.LetStatement) *ast.LetStatement {
	copyNode := *node
	copyNode.Name = w.binding(node.Name)
	initializer := w
	switch node.Value.(type) {
	case *ast.FunctionLiteral, *ast.MacroLiteral:
		// A named function resolves recursive references after it is bound.
		initializer = w.child(node.Name)
	}
	copyNode.Value = initializer.expression(node.Value)
	w.scope[node.Name.Symbol()] = true
	return &copyNode
}

func (w macroSyntaxWalker) contract(c *ast.Contract) *ast.Contract {
	out := &ast.Contract{SourceLocation: c.SourceLocation, Requires: w.block(c.Requires)}
	if c.Result != nil {
		out.Result = w.binding(c.Result)
		out.Ensures = w.child(c.Result).block(c.Ensures)
	}
	return out
}

func (w macroSyntaxWalker) functionBody(parameters []*ast.Identifier, body *ast.BlockStatement) ([]*ast.Identifier, *ast.BlockStatement) {
	copied := make([]*ast.Identifier, len(parameters))
	for i, parameter := range parameters {
		copied[i] = w.binding(parameter)
	}
	return copied, w.child(parameters...).block(body)
}

func (w macroSyntaxWalker) forStatement(node *ast.ForInStatement) *ast.ForInStatement {
	copyNode := *node
	copyNode.Iterable = w.expression(node.Iterable)
	if node.Pattern != nil {
		copyNode.Pattern = w.matchPattern(node.Pattern)
		copyNode.Body = w.child(node.Pattern.Binders()...).block(node.Body)
	} else {
		copyNode.Variable = w.binding(node.Variable)
		copyNode.Body = w.child(node.Variable).block(node.Body)
	}
	return &copyNode
}

func (w macroSyntaxWalker) binding(identifier *ast.Identifier) *ast.Identifier {
	if w.bind != nil {
		return w.bind(identifier)
	}
	return cloneMacroSyntax(identifier).(*ast.Identifier)
}

func (w macroSyntaxWalker) whileStatement(node *ast.WhileStatement) *ast.WhileStatement {
	copyNode := *node
	copyNode.Condition = w.expression(node.Condition)
	var binders []*ast.Identifier
	if node.Pattern != nil {
		copyNode.Pattern = w.matchPattern(node.Pattern)
		binders = node.Pattern.Binders()
	}
	copyNode.Body = w.child(binders...).block(node.Body)
	return &copyNode
}

func (w macroSyntaxWalker) ifExpression(node *ast.IfExpression) *ast.IfExpression {
	copyNode := *node
	copyNode.Condition = w.expression(node.Condition)
	// Neither branch is executed during expansion. Keep its bindings local to
	// its syntax so an untaken branch cannot hide references in its sibling.
	copyNode.Consequence = w.child().block(node.Consequence)
	copyNode.Alternative = w.child().block(node.Alternative)
	return &copyNode
}

func (w macroSyntaxWalker) matchExpression(node *ast.MatchExpression) *ast.MatchExpression {
	copyNode := *node
	copyNode.Subject = w.expression(node.Subject)
	copyNode.Arms = make([]ast.MatchArm, len(node.Arms))
	for i, arm := range node.Arms {
		local := w.child(arm.Pattern.Binders()...)
		copyNode.Arms[i] = ast.MatchArm{
			Pattern: w.matchPattern(arm.Pattern),
			Guard:   local.expression(arm.Guard),
			Body:    local.block(arm.Body),
		}
	}
	return &copyNode
}

func (w macroSyntaxWalker) matchPattern(pattern *ast.Pattern) *ast.Pattern {
	copyNode := *pattern
	if pattern.Name != nil {
		copyNode.Name = w.binding(pattern.Name)
	}
	if pattern.Payload != nil {
		copyNode.Payload = w.matchPattern(pattern.Payload)
	}
	if pattern.Literal != nil {
		copyNode.Literal = cloneMacroSyntax(pattern.Literal).(ast.Expression)
	}
	copyNode.Elements = w.tuplePatterns(pattern.Elements)
	copyNode.EnumType = cloneTypeSyntax(pattern.EnumType)
	copyNode.StructType = cloneTypeSyntax(pattern.StructType)
	copyNode.FieldNames = slices.Clone(pattern.FieldNames)
	return &copyNode
}

func (w macroSyntaxWalker) tuplePatterns(elements []*ast.Pattern) []*ast.Pattern {
	if elements == nil {
		return nil
	}
	result := make([]*ast.Pattern, len(elements))
	for i, element := range elements {
		result[i] = w.matchPattern(element)
	}
	return result
}
