package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"slices"
)

// NewModuleState adds typed primitives only to this module's lexical scope.
func NewModuleState(prelude []string, signatures map[string]*types.Type) *State {
	names := slices.Concat(prelude, slices.Collect(maps.Keys(signatures)))
	state := NewState(semantic.Options{Builtins: names})
	for name, typ := range signatures {
		binding, _ := state.names.Lookup(name)
		state.bindings[binding.ID] = typ
	}
	return state
}

// ModuleSnapshot pairs a namespace with its accepted source unit.
// Consumers receive no source provider or runtime capabilities.
type ModuleSnapshot struct {
	Layout  *types.Type
	Checked *Result
}

// ImportResolver returns a checked namespace descriptor, or located
// diagnostics from a dependency. It is invoked only for the resolved import
// builtin with one string literal argument, after macro expansion.
type ImportResolver func(path string, site token.Span) (*types.Type, []diagnostic.Diagnostic)

// AssociatedConstantResolver provides a fresh folded snapshot by nominal
// owner identity. The checker must authorize the public member first.
type AssociatedConstantResolver func(owner types.ID, name string) ast.Expression

type ModuleDependencies struct {
	Import             ImportResolver
	AssociatedConstant AssociatedConstantResolver
}

func (c *checker) staticImport(node *ast.CallExpression) *types.Type {
	if c.imports == nil {
		c.errorAt(node.Span(), "module loading is disabled; supply a module source")
		return nil
	}
	if cached := c.result.Imports[node]; cached != nil {
		return cached
	}
	if !c.arity(node, 1, 1) {
		return nil
	}
	path, ok := node.Arguments[0].(*ast.StringLiteral)
	if !ok {
		c.errorAt(node.Arguments[0].Span(), "typed import requires a literal module path")
		return nil
	}
	namespace, reports := c.imports(path.Value, node.Span())
	if len(reports) != 0 {
		c.result.Diagnostics = append(c.result.Diagnostics, reports...)
		return nil
	}
	if !namespace.IsModuleNamespace() {
		c.errorAt(node.Span(), "invalid checked module namespace")
		return nil
	}
	c.note(path, types.Text)
	c.note(node.Function, functionType([]types.Parameter{{Type: types.Text}}, namespace))
	c.result.CallModes[node] = []semantic.ArgumentMode{semantic.Eager}
	if c.result.Imports == nil {
		c.result.Imports = make(map[*ast.CallExpression]*types.Type)
	}
	c.result.Imports[node] = namespace
	return namespace
}

// Resolve dependency type metadata only. Do not activate methods/impls,
// evaluate module initialization or publish a value binding before its let.
func (c *checker) prepareForwardImports(nodes []ast.Statement) bool {
	if c.imports == nil {
		return true
	}
	before := len(c.result.Diagnostics)
	for _, stmt := range nodes {
		n, ok := stmt.(*ast.LetStatement)
		if !ok || !ast.ForwardImport(n) || !c.result.Analysis.RootModuleImports[n] {
			continue
		}
		ns := c.staticImport(n.Value.(*ast.CallExpression))
		if ns == nil {
			return false
		}
		c.bindings[c.binding(n.Name)] = ns
	}
	return len(c.result.Diagnostics) == before
}
