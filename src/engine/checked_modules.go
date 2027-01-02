package engine

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/diagnostic"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

// A checked module pins the exact analyzed source and namespace identity.
// Initialization must use this executable, never read or recheck the file.
type checkedModule struct {
	program     *ast.Program
	checked     *typecheck.Result
	layout      *types.Type
	exportNames []string
	constants   map[associatedConstantKey]ast.Expression
}

// moduleGraph belongs to one serialized session. Each submission stages
// its dependency reads and only publishes the graph after successful
// checking (and lowering for runtime sessions).
type moduleGraph struct {
	options ModuleOptions
	plans   map[modulePath]*checkedModule
	order   []modulePath
	loading map[modulePath]bool
	trace   *analysisTrace
	edit    *editPass // only for a fresh, transactional project build
}

func newModuleGraph(options ModuleOptions) *moduleGraph {
	return &moduleGraph{options: options, plans: make(map[modulePath]*checkedModule), loading: make(map[modulePath]bool)}
}

func (g *moduleGraph) stage() *moduleGraph {
	out := newModuleGraph(g.options)
	out.plans = maps.Clone(g.plans)
	out.order = slices.Clone(g.order)
	return out
}

func (g *moduleGraph) importer(importer modulePath) typecheck.ImportResolver {
	return func(name string, site token.Span) (*types.Type, []diagnostic.Diagnostic) {
		resolved, err := g.options.resolve(importer, name)
		if err != nil {
			return nil, moduleReports(site, "%s", err)
		}
		if g.loading[resolved] || resolved == modulePath(g.options.Entry) {
			return nil, moduleReports(site, "cyclic module import: %s", resolved)
		}
		if plan := g.plans[resolved]; plan != nil {
			return plan.layout, nil
		}
		if len(g.loading) >= maxModuleDepth {
			return nil, moduleReports(site, "module import depth exceeds %d", maxModuleDepth)
		}
		g.loading[resolved] = true
		defer delete(g.loading, resolved)
		plan, reports := g.check(resolved)
		g.resumeCheck(importer)
		if len(reports) != 0 {
			return nil, importReports(reports, site)
		}
		g.plans[resolved] = plan
		g.order = append(g.order, resolved)
		return plan.layout, nil
	}
}

func moduleReports(site token.Span, format string, args ...any) []diagnostic.Diagnostic {
	return []diagnostic.Diagnostic{{Kind: typecheck.DiagnosticKind, Message: fmt.Sprintf(format, args...), Span: site}}
}

func importReports(reports []diagnostic.Diagnostic, site token.Span) []diagnostic.Diagnostic {
	if site.Source == nil {
		return reports
	}
	out := slices.Clone(reports)
	for i, report := range out {
		if report.Span.Source == nil {
			out[i].Span = site
		}
		out[i].Stack = append(slices.Clone(report.Stack), diagnostic.Frame{Name: "import", Span: site})
	}
	return out
}

func (g *moduleGraph) check(name modulePath) (*checkedModule, []diagnostic.Diagnostic) {
	g.trace.phase("load", string(name))
	source, failure := g.options.checkedSource(name)
	if failure != "" {
		return nil, moduleReports(token.Span{}, "cannot import %s: %s", name, failure)
	}
	if g.edit != nil {
		return g.edit.module(name, source)
	}
	return g.checkSource(name, source)
}

func (g *moduleGraph) checkSource(name modulePath, source string) (*checkedModule, []diagnostic.Diagnostic) {
	g.trace.phase("parse", string(name))
	if err := validateModuleSource(source); err != nil {
		return nil, moduleReports(token.Span{}, "%s", err.Message)
	}
	parsed, holes, reports := prepareModule(name, source, true)
	if len(reports) != 0 {
		return nil, reports
	}
	program, names, reports := moduleExportProgram(parsed)
	if len(reports) != 0 {
		return nil, reports
	}
	g.trace.phase("check", string(name))
	checked := typecheck.CheckModuleWithDependencies(program, moduleTypeState(name), g.dependencies(name))
	rejectUnreportedHoles(checked, holes)
	if len(checked.Diagnostics) != 0 {
		return nil, checked.Diagnostics
	}
	layout, reports := moduleLayout(name, names, checked)
	if len(reports) != 0 {
		return nil, reports
	}
	executable, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		return nil, moduleReports(program.Span(), "module lowering: %s", err)
	}
	return &checkedModule{program: executable, checked: checked, layout: layout, exportNames: names, constants: g.moduleConstants(checked.Next, layout)}, nil
}

func moduleLayout(name modulePath, names []string, checked *typecheck.Result) (*types.Type, []diagnostic.Diagnostic) {
	// Export identities belong to the checked tree after expression expansion.
	program := checked.Analysis.Program
	typ, site := checked.Type, program.Span()
	if len(names) == 0 && !types.Equal(typ, types.UnitType) ||
		len(names) != 0 && typ.Kind() != types.Tuple {
		return nil, moduleReports(site, "typed module must complete with its declared exports")
	}
	var fields []types.Field
	exported := make(map[string]types.ExportedType)
	if len(names) != 0 {
		values := typ.Arguments()
		if len(values) != len(names) {
			return nil, moduleReports(site, "invalid checked module export layout")
		}
		tuple := program.Statements[len(program.Statements)-1].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral)
		for i, key := range names {
			if id, ok := tuple.Elements[i].(*ast.Identifier); ok && checked.Analysis.TypeExports[id] {
				entry, ok := checked.Next.ExportedType(id.Value)
				if !ok {
					return nil, moduleReports(id.Span(), "invalid checked type export %s", id.Value)
				}
				exported[key] = entry
				continue
			}
			fields = append(fields, types.Field{Name: key, Type: values[i]})
		}
	}
	layout, err := types.NewModuleNamespaceWithMembers(string(name), fields, exported, checked.Next.PublicModuleMembers(exported))
	if err != nil {
		return nil, moduleReports(site, "invalid module exports: %s", err)
	}
	return layout, nil
}

func (l *moduleLoader) evaluateChecked(name modulePath) object.Object {
	plan := l.checked.plans[name]
	if plan == nil {
		return moduleError("typed import has no checked source snapshot: %s", name)
	}
	env := l.environment(name)
	for fn := range builtin.ModuleFunctionsWithTrace(string(name), l.runtime.Files, l.host, l.runtime.Trace) {
		env.Set(fn.Name, fn.Value)
	}
	finish := env.BeginNominalMethodTransaction()
	committed := false
	defer func() { finish(committed) }()
	value := evaluator.Eval(plan.program, env)
	if failure, ok := value.(*object.Error); ok {
		return failure
	}
	var values []object.Object
	switch result := value.(type) {
	case *object.Tuple:
		values = result.Elements
	case *object.Unit:
	default:
		return moduleError("invalid checked module exports: %s", name)
	}
	namespace, ok := object.NewRecord(plan.layout, values)
	if !ok {
		return moduleError("invalid checked module namespace: %s", name)
	}
	committed = true
	return namespace
}

// The checked state may only retain capabilities of namespaces whose
// initialization has actually completed. A cached source plan is not enough.
func (l *moduleLoader) initializedNamespaces() map[types.ID]bool {
	ready := make(map[types.ID]bool)
	if l.checked == nil {
		return ready
	}
	for path := range l.ready {
		if plan := l.checked.plans[path]; plan != nil {
			ready[plan.layout.ID()] = true
		}
	}
	return ready
}
