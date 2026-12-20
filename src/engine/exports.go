package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
)

// ModuleExport describes a final export-map entry, including type-only names.
// A direct value or type binding points to its declaration. Other entries point to
// the exported expression, which may be a re-export or a computed value.
type ModuleExport struct {
	Name       string
	Signature  string
	Definition token.Span
}

// ModuleExports reads the checked tree without loading or executing a module.
// A layout from a different session cannot identify this session's source.
func (s *TypeSession) ModuleExports(layout *types.Type) []ModuleExport {
	if s.modules == nil || !layout.IsModuleNamespace() {
		return nil
	}
	plan := s.modules.plans[modulePath(layout.ModulePath())]
	if plan == nil || plan.layout != layout {
		return nil
	}
	return plan.describeExports()
}

func (plan *checkedModule) describeExports() []ModuleExport {
	if len(plan.exportNames) == 0 {
		return nil
	}
	a := plan.checked.Analysis
	stmts := a.Program.Statements
	values := stmts[len(stmts)-1].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral).Elements
	typeSites := declarationSites(stmts)
	signatures := plan.checked.Type.Arguments()
	out := make([]ModuleExport, len(values))
	for i, name := range plan.exportNames {
		signature := name + ": " + typecheck.SourceType(signatures[i])
		if entry, ok := plan.layout.ExportedType(name); ok {
			signature = typeSignature(name, entry)
		}
		out[i] = ModuleExport{name, signature, exportSite(plan.checked, values[i], typeSites)}
	}
	return out
}

func declarationSites(stmts []ast.Statement) map[string]token.Span {
	sites := make(map[string]token.Span)
	for _, stmt := range stmts {
		var name token.Token
		switch n := stmt.(type) {
		case *ast.TypeAliasStatement:
			name = n.Name
		case *ast.InterfaceStatement:
			name = n.Name
		case *ast.StructStatement:
			name = n.Name
		case *ast.EnumStatement:
			name = n.Name
		default:
			continue
		}
		sites[name.Literal] = name.Span
	}
	return sites
}

func exportSite(r *typecheck.Result, value ast.Expression, sites map[string]token.Span) token.Span {
	if id, ok := value.(*ast.Identifier); ok {
		if r.Analysis.TypeExports[id] {
			if site, ok := sites[id.Value]; ok {
				return site
			}
			return id.Span()
		}
		binding := r.Analysis.References[id].Binding
		if site := r.Analysis.Bindings[binding].Span; site.Source != nil {
			return site
		}
	}
	return value.Span()
}

func typeSignature(name string, entry types.ExportedType) string {
	switch {
	case entry.Contract != nil:
		return "interface " + name
	case entry.Generic != nil:
		return "type " + name + typeParameters(entry.Generic.Parameters())
	case entry.Alias != nil:
		return "alias " + name + typeParameters(entry.Alias.Parameters()) + " = " + typecheck.SourceType(entry.Alias.Target())
	default:
		display := typecheck.SourceType(entry.Closed)
		if display == name {
			return "type " + name
		}
		return "type " + name + " (" + display + ")"
	}
}

func typeParameters(params []*types.Type) string {
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = typecheck.SourceType(p)
	}
	return "[" + strings.Join(names, ",") + "]"
}
