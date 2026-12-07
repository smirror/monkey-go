package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// ImportResolver returns a checked namespace descriptor, or located
// diagnostics from a dependency. It is invoked only for the resolved import
// builtin with one string literal argument, after macro expansion.
type ImportResolver func(path string, site token.Span) (*types.Type, []diagnostic.Diagnostic)

func (c *checker) staticImport(node *ast.CallExpression) *types.Type {
	if !c.arity(node,1,1) {return nil}
	path,ok:=node.Arguments[0].(*ast.StringLiteral)
	if !ok {
		c.errorAt(node.Arguments[0].Span(),"typed import requires a literal module path")
		return nil
	}
	namespace,reports:=c.imports(path.Value,node.Span())
	if len(reports)!=0 {
		c.result.Diagnostics=append(c.result.Diagnostics,reports...)
		return nil
	}
	if !namespace.IsModuleNamespace() {
		c.errorAt(node.Span(),"invalid checked module namespace")
		return nil
	}
	c.note(path,types.Text)
	c.note(node.Function,functionType([]types.Parameter{{Type:types.Text}},namespace))
	c.result.CallModes[node]=[]semantic.ArgumentMode{semantic.Eager}
	return namespace
}
