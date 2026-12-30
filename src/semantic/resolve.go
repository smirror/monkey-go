package semantic

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

type resolver struct {
	result    *Analysis
	state     *State
	callModes map[*ast.CallExpression][]ArgumentMode // checked member signatures from a prior analysis pass
}

type context struct {
	spacedTypeArgument *ast.Identifier // diagnostic only; never changes lookup
	origin             *MacroOrigin
	function           *ast.FunctionLiteral // lexical function, including across argument frames
	contract           bool                 // only parameters and the postcondition result are in scope
	scope              *scope
	loops              []activeLoop
}

type activeLoop struct {
	id    LoopID
	label ast.LoopLabel
}

// Resolve accepts macro-expanded, successfully parsed syntax. It is a pure
// analysis: no evaluator, module source, host builtin or IO is invoked.
// The caller can retain previous on failure or use Next after acceptance.
func Resolve(program *ast.Program, previous *State) *Analysis {
	return ResolveWithCallModes(program, previous, nil)
}

// ResolveWithCallModes rebuilds lexical identities, scopes and captures using
// the supplied source-call modes. The caller must verify these modes against
// the checked callable signatures before publishing the resulting analysis.
// No provisional analysis or its state is reused.
func ResolveWithCallModes(program *ast.Program, previous *State, modes map[*ast.CallExpression][]ArgumentMode) *Analysis {
	if previous == nil || previous.names == nil {
		previous = NewState(Options{})
	}
	state := previous.copy()
	result := newAnalysis(program, state)
	r := resolver{result: result, state: state, callModes: modes}
	root := &scope{info: result.Scopes[rootScopeID], names: state.names}
	if program == nil {
		r.errorAt(token.Span{}, "missing program")
		return result
	}
	r.rootStatements(program.Statements, context{scope: root})
	if len(result.Diagnostics) == 0 {
		result.Next = r.nextState(root)
	}
	return result
}

func newAnalysis(program *ast.Program, state *State) *Analysis {
	return &Analysis{
		Program: program, Bindings: maps.Clone(state.bindings),
		Declarations: make(map[*ast.Identifier]BindingID), References: make(map[*ast.Identifier]Reference),
		Frames:    map[FrameID]*Frame{rootFrameID: {ID: rootFrameID, Kind: RootFrame, Slots: state.rootSlots}},
		Scopes:    map[ScopeID]Scope{rootScopeID: {ID: rootScopeID, Frame: rootFrameID, Kind: RootScope}},
		Functions: make(map[*ast.FunctionLiteral]FrameID),
		Loops:     make(map[ast.Statement]Loop), Controls: make(map[ast.Statement]LoopID),
		Calls: make(map[*ast.CallExpression]Call), TypeApplications: make(map[*ast.IndexExpression]bool),
		CandidateBoundaryErrors: make(map[FrameID]bool),
		MemberBrackets:          make(map[*ast.IndexExpression]bool),
		TypeCalls:               make(map[*ast.CallExpression]bool),
		RootModuleImports:       make(map[*ast.LetStatement]bool),
		ImportedMethodCalls:     make(map[*ast.CallExpression]types.ModuleMethod),
		TypeExports:             make(map[*ast.Identifier]bool),
		TypeQualifiers:          make(map[*ast.TypeExpression]BindingID),
		TypeMembers:             make(map[*ast.FieldExpression]bool),
		MethodCalls:             make(map[*ast.CallExpression]BindingID),
		ConstraintCalls:         make(map[*ast.CallExpression]*types.Interface),
		Types:                   make(map[ast.Node]*types.Type), BindingTypes: make(map[BindingID]*types.Type),
	}
}

func (r *resolver) nextState(root *scope) *State {
	next := r.state
	next.names = maps.Clone(root.names)
	// Only new root slots can add bindings to an earlier immutable snapshot.
	if slots := r.result.Frames[rootFrameID].Slots; slots != next.rootSlots {
		next.rootSlots = slots
		next.bindings = maps.Clone(next.bindings)
		r.retainGlobalBindings()
	}
	maps.DeleteFunc(next.signatures, func(id BindingID, _ signature) bool {
		_, ok := next.bindings[id]
		return !ok
	})
	return next
}

// Keep global cells (including shadowed globals captured by earlier code)
// and builtins, not the local frames of every past submission.
func (r *resolver) retainGlobalBindings() {
	for id, binding := range r.result.Bindings {
		if binding.Frame == rootFrameID && binding.Scope == rootScopeID {
			r.state.bindings[id] = binding
		}
	}
}

func (r *resolver) errorAt(span token.Span, format string, args ...any) {
	r.result.Diagnostics = append(r.result.Diagnostics, diagnostic.Diagnostic{
		Kind: DiagnosticKind, Span: span, Message: fmt.Sprintf(format, args...),
	})
}

func (r *resolver) child(parent *scope, kind ScopeKind, frame FrameID) *scope {
	r.state.ids.scope++
	info := Scope{ID: r.state.ids.scope, Parent: parent.info.ID, Frame: frame, Kind: kind}
	r.result.Scopes[info.ID] = info
	return &scope{info: info, outer: parent, names: make(map[ast.Symbol]BindingID)}
}

func (r *resolver) enterFrame(parent context, kind FrameKind, scopeKind ScopeKind) context {
	r.state.ids.frame++
	id := r.state.ids.frame
	r.result.Frames[id] = &Frame{ID: id, Parent: parent.scope.info.Frame, Kind: kind, Captures: make(map[BindingID]Capture)}
	return context{scope: r.child(parent.scope, scopeKind, id), origin: parent.origin, function: parent.function}
}

func (r *resolver) statements(nodes []ast.Statement, ctx context) {
	for i := 0; i < len(nodes); {
		if count := r.functionGroup(nodes[i:], ctx); count != 0 {
			i += count
			continue
		}
		r.statement(nodes[i], ctx)
		i++
	}
}

func (r *resolver) block(block *ast.BlockStatement, ctx context) {
	if block != nil {
		r.statements(block.Statements, ctx)
	}
}

func (r *resolver) statement(node ast.Statement, ctx context) {
	switch node := node.(type) {
	case *ast.ExpressionStatement:
		r.expressionStatement(node, ctx)
	case *ast.LetStatement:
		r.let(node, ctx)
	case *ast.DestructureStatement:
		r.destructure(node, ctx)
	case *ast.TypeStatement, *ast.StructStatement, *ast.EnumStatement, *ast.InterfaceStatement, *ast.ImplStatement:
		r.errorAt(node.Span(), "type declarations must be direct top-level statements")
	case *ast.MethodStatement:
		r.errorAt(node.Span(), "method declarations must be direct top-level statements")
	case *ast.BlockStatement:
		r.block(node, ctx)
	case *ast.ReturnStatement:
		r.returnStatement(node, ctx)
	default:
		r.controlStatement(node, ctx)
	}
}

func (r *resolver) expressionStatement(node *ast.ExpressionStatement, ctx context) {
	if node.Deferred {
		if ctx.function == nil || ctx.contract {
			r.errorAt(node.Span(), "defer requires a function body")
		}
		if _, ok := node.Expression.(*ast.CallExpression); !ok {
			r.errorAt(node.Span(), "defer requires a call or block")
		}
	}
	r.expression(node.Expression, ctx)
}

func (r *resolver) controlStatement(node ast.Statement, ctx context) {
	switch node := node.(type) {
	case *ast.ForInStatement:
		r.forLoop(node, ctx)
	case *ast.WhileStatement:
		r.whileLoop(node, ctx)
	case *ast.BreakStatement:
		r.control(node, node.Label, ctx)
	case *ast.ContinueStatement:
		r.control(node, node.Label, ctx)
	default:
		if node != nil {
			r.errorAt(node.Span(), "unsupported statement %T", node)
		}
	}
}

func (r *resolver) returnStatement(node *ast.ReturnStatement, ctx context) {
	if ctx.function != nil && ctx.function.DeferBody {
		r.errorAt(node.Span(), "return is not allowed in a defer block")
	} else if r.markCandidateBoundary(ctx.scope.info.Frame) {
		r.errorAt(node.Span(), "return in argument requires a resolved evaluation mode")
	}
	r.expression(node.ReturnValue, ctx)
}

// Keep mode-sensitive lexical failures separate from ordinary diagnostics.
// Only a caller whose candidate frame actually failed can be retried.
func (r *resolver) markCandidateBoundary(id FrameID) bool {
	if r.result.Frames[id].Kind != CandidateFrame {
		return false
	}
	r.result.CandidateBoundaryErrors[id] = true
	return true
}
