package effects

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

type target struct {
	fn      *function
	builtin string
}

func (u *unit) call(v *vertex, x *ast.CallExpression) {
	call := u.Calls[x]
	// A value subscript or receiver can itself call user code.
	u.walk(v, x.Function)
	if layout := u.root.Imports[x]; layout != nil {
		u.importModule(v, layout, x.Span())
		return
	}
	t := u.resolve(call)
	if call.Kind != semantic.TypeCall {
		u.invoke(v, t, x.Span())
	}
	for i, arg := range x.Arguments {
		if !t.unusedLazy(call, i) {
			u.walk(v, arg)
		}
		if t.mayCallArgument(call, i) && u.Types[arg].Kind() == types.Function {
			u.invoke(v, u.resolveValue(arg), arg.Span())
		}
	}
}

func (u *unit) importModule(v *vertex, layout *types.Type, span token.Span) {
	if m := u.namespaces[layout]; m != nil {
		v.call(m.init, "import", span)
	} else {
		u.mark(v, Unknown, "unresolved import", span)
	}
}

func (u *unit) invoke(v *vertex, t target, span token.Span) {
	switch {
	case t.fn != nil:
		v.call(t.fn.vertex, "call", span)
	case t.builtin != "":
		for _, kind := range builtinEffects(t.builtin) {
			u.mark(v, kind, t.builtin, span)
		}
	default:
		u.mark(v, Unknown, "unresolved call", span)
	}
}

func (u *unit) resolve(c semantic.Call) target {
	switch c.Kind {
	case semantic.IntrinsicCall:
		return target{builtin: c.Intrinsic}
	case semantic.MethodCall, semantic.TypeMemberCall:
		if c.Binding != 0 {
			return u.resolveValue(u.values[c.Binding])
		}
	case semantic.ValueCall, semantic.FieldCall, semantic.BindingCall:
		return u.resolveValue(c.Callee)
	}
	return target{}
}

// Follow only immutable aliases. A lexical binding, record field spelling
// or identical module path alone does not identify a function implementation.
func (u *unit) resolveValue(x ast.Expression) target {
	seen := map[ast.Expression]bool{}
	for x != nil && !seen[x] {
		seen[x] = true
		switch a := x.(type) {
		case *ast.FunctionLiteral:
			return target{fn: u.functions[a]}
		case *ast.Identifier:
			binding, ok := u.immutableBinding(a)
			if !ok {
				return target{}
			}
			if binding.Kind == semantic.BuiltinBinding {
				return target{builtin: binding.Symbol.Name}
			}
			x = u.values[binding.ID]
		default:
			u, x = u.projectedCallee(x)
		}
	}
	return target{}
}

func (u *unit) immutableBinding(id *ast.Identifier) (semantic.Binding, bool) {
	binding, ok := u.Bindings[u.References[id].Binding]
	return binding, ok && !binding.Mutable
}

// A module selection crosses into the unit that owns the exported syntax.
// Type application stays in the same unit; a runtime index is not an alias.
func (u *unit) projectedCallee(x ast.Expression) (*unit, ast.Expression) {
	switch a := x.(type) {
	case *ast.FieldExpression:
		if module := u.namespaces[u.Types[a.Left]]; module != nil {
			return module, module.exports[a.Name.Literal]
		}
	case *ast.IndexExpression:
		if u.TypeApplications[a] {
			return u, a.Left
		}
	}
	return nil, nil
}

// A by-name argument can be skipped only if a known body never references
// its parameter. Unresolved calls and conditional uses may force the thunk.
func (t target) unusedLazy(call semantic.Call, i int) bool {
	return i < len(call.Arguments) && call.Arguments[i].Mode == semantic.ByName && !t.readsParameter(call, i)
}

// Higher-order summaries remain open (Unknown at the indirect call). Link
// concrete callbacks at their own call sites, never globally to every caller.
func (t target) mayCallArgument(call semantic.Call, i int) bool {
	if t.builtin != "" {
		return callbackBuiltin(t.builtin)
	}
	return t.readsParameter(call, i)
}

func (t target) readsParameter(call semantic.Call, i int) bool {
	if call.Kind == semantic.MethodCall {
		i++ // implicit self
	}
	if t.fn == nil || i >= len(t.fn.literal.Parameters) {
		return true
	}
	u := t.fn.unit
	id := u.Declarations[t.fn.literal.Parameters[i]]
	return id == 0 || u.reads[id]
}
