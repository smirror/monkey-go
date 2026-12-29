package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
)

// DefineMacros registers top-level macro declarations and removes them from
// the runtime program. Definitions persist when the same environment is reused.
func DefineMacros(program *ast.Program, env *object.Environment) {
	remaining := make([]ast.Statement, 0, len(program.Statements))
	for _, statement := range program.Statements {
		declaration, ok := statement.(*ast.LetStatement)
		if !ok || declaration.Constant || declaration.Value == nil {
			remaining = append(remaining, statement)
			continue
		}
		literal, ok := declaration.Value.(*ast.MacroLiteral)
		if !ok {
			remaining = append(remaining, statement)
			continue
		}
		env.Set(declaration.Name.Value, &object.Macro{
			Parameters: literal.Parameters,
			Body:       literal.Body,
		})
	}
	program.Statements = remaining
}

// ExpandMacros replaces macro calls with syntax templates before runtime.
// Templates expand from the outside in, so unused arguments are never visited.
// Limit both recursive calls and the syntax copied by repeated substitution.
func ExpandMacros(program ast.Node, env *object.Environment) (ast.Node, error) {
	expander := &macroExpander{env: env, root: make(macroScope), remaining: macroNodeLimit}
	result := expander.expand(program, expander.root, 0)
	if expander.failure != nil {
		return nil, expander.failure
	}
	return result, nil
}

const macroNodeLimit = 1 << 16

type macroExpander struct {
	env       *object.Environment
	root      macroScope
	failure   error
	remaining int
}

func (e *macroExpander) expand(program ast.Node, scope macroScope, depth int) ast.Node {
	ctx := expansionContext{macroExpander: e, depth: depth}
	return ctx.walker(scope).walk(program)
}

// Depth and defer boundaries are local to a traversal branch. All branches
// share the expander's failure and syntax budget.
type expansionContext struct {
	*macroExpander
	depth     int
	deferBody bool
}

func (ctx expansionContext) walker(scope macroScope) macroSyntaxWalker {
	return macroSyntaxWalker{scope: scope, rewrite: ctx.rewrite}
}

func (ctx expansionContext) rewrite(current ast.Node, scope macroScope) (ast.Node, bool) {
	if ctx.failure != nil {
		return current, false
	}
	switch node := current.(type) {
	case *ast.FunctionLiteral:
		// A template can move control flow past the parser's boundary.
		ctx.deferBody = node.DeferBody
		return ctx.walker(scope).walkBindings(node)
	case *ast.ReturnStatement, *ast.PropagateExpression:
		if ctx.deferBody {
			ctx.failure = newMacroExpansionError(node.Span(), "return or propagation cannot leave a defer block")
		}
	case *ast.ExpressionStatement:
		ctx.checkDeferredCall(node, scope)
	case *ast.CallExpression:
		return ctx.expandCall(node, scope)
	}
	return current, ctx.failure == nil
}

func (ctx expansionContext) checkDeferredCall(stmt *ast.ExpressionStatement, scope macroScope) {
	if !stmt.Deferred {
		return
	}
	call, ok := stmt.Expression.(*ast.CallExpression)
	if !ok || ctx.lookupMacro(call, scope) != nil {
		ctx.failure = newMacroExpansionError(stmt.Span(), "defer requires a runtime call; use a defer block for a macro")
	}
}

func (ctx expansionContext) expandCall(call *ast.CallExpression, scope macroScope) (ast.Node, bool) {
	macro := ctx.lookupMacro(call, scope)
	if macro == nil {
		return call, true
	}
	const maxDepth = 32
	if ctx.depth >= maxDepth {
		ctx.failure = newMacroExpansionError(call.Span(), "macro expansion exceeded %d nested expansions", maxDepth)
		return call, false
	}
	replacement, err := ctx.expandMacroCall(call, macro)
	if err != nil {
		ctx.failure = err
		return call, false
	}
	// Process generated bindings before moving to the next caller statement.
	ctx.depth++
	return ctx.walker(scope).walk(replacement), false
}

func (e *macroExpander) lookupMacro(call *ast.CallExpression, scope macroScope) *object.Macro {
	identifier, ok := call.Function.(*ast.Identifier)
	if !ok || identifier.ModuleImport {
		return nil
	}
	if scope[identifier.Symbol()] {
		return nil
	}
	// A template's free macro name belongs to the definition's top-level
	// scope, never to a same-spelled parameter or local at the call site.
	if identifier.Context != nil && e.root[ast.Symbol{Name: identifier.Value}] {
		return nil
	}
	value, _ := e.env.Get(identifier.Value)
	macro, _ := value.(*object.Macro)
	return macro
}

func (e *macroExpander) expandMacroCall(call *ast.CallExpression, macro *object.Macro) (ast.Expression, error) {
	if len(call.Arguments) != len(macro.Parameters) {
		return nil, newMacroExpansionError(call.Span(), "macro %s expects %d arguments, got %d", call.Function.String(), len(macro.Parameters), len(call.Arguments))
	}
	for i, parameter := range macro.Parameters {
		if parameter.IdentifierParameter {
			if _, ok := call.Arguments[i].(*ast.Identifier); !ok {
				return nil, newMacroExpansionError(call.Arguments[i].Span(), "macro %s expects identifier for parameter %s", call.Function.String(), parameter.Value)
			}
		}
	}
	context := ast.NewSyntaxContext()
	body := e.substituteMacroBody(macro, call.Arguments, context)
	if e.remaining < 0 {
		return nil, newMacroExpansionError(call.Span(), "macro expansion exceeded %d syntax nodes", macroNodeLimit)
	}
	expanded := &ast.MacroExpansion{
		Body:    body,
		Call:    cloneMacroSyntax(call).(*ast.CallExpression),
		Context: context,
	}
	ast.SetSpan(expanded, call.Span())
	return expanded, nil
}
