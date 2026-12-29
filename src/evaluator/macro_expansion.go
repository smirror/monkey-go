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
	return e.walker(scope, depth, false).walk(program)
}

func (e *macroExpander) walker(scope macroScope, depth int, deferBody bool) macroSyntaxWalker {
	return macroSyntaxWalker{
		scope: scope,
		rewrite: func(current ast.Node, scope macroScope) (ast.Node, bool) {
			if e.failure != nil {
				return current, false
			}
			switch node := current.(type) {
			case *ast.FunctionLiteral:
				// A template can move control flow past the parser's boundary.
				if node.DeferBody != deferBody {
					return e.walker(scope, depth, node.DeferBody).walkBindings(node)
				}
			case *ast.ReturnStatement, *ast.PropagateExpression:
				if deferBody {
					e.failure = newMacroExpansionError(node.Span(), "return or propagation cannot leave a defer block")
				}
			case *ast.ExpressionStatement:
				if node.Deferred {
					call, ok := node.Expression.(*ast.CallExpression)
					if !ok || e.lookupMacro(call, scope) != nil {
						e.failure = newMacroExpansionError(node.Span(), "defer requires a runtime call; use a defer block for a macro")
					}
				}
			case *ast.CallExpression:
				if macro := e.lookupMacro(node, scope); macro != nil {
					return e.expandCall(node, macro, scope, depth, deferBody), false
				}
			}
			return current, e.failure == nil
		},
	}
}

func (e *macroExpander) expandCall(call *ast.CallExpression, macro *object.Macro, scope macroScope, depth int, deferBody bool) ast.Node {
	const maxDepth = 32
	if depth >= maxDepth {
		e.failure = newMacroExpansionError(call.Span(), "macro expansion exceeded %d nested expansions", maxDepth)
		return call
	}
	replacement, err := e.expandMacroCall(call, macro)
	if err != nil {
		e.failure = err
		return call
	}
	// Process generated bindings before moving to the next caller statement.
	return e.walker(scope, depth+1, deferBody).walk(replacement)
}

func (e *macroExpander) lookupMacro(call *ast.CallExpression, scope macroScope) *object.Macro {
	identifier, ok := call.Function.(*ast.Identifier)
	if !ok || scope[identifier.Symbol()] {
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
