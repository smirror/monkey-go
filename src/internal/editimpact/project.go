package editimpact

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
)

// Project pairs the accepted analysis with exactly the files checked in one
// fresh session. The snapshots below are observations, never cache keys.
type Project struct {
	Entry   string
	Files   map[string]string
	Root    *typecheck.Result
	Modules []typecheck.ModuleSnapshot
}

type unit struct {
	path    string
	checked *typecheck.Result
	layout  *types.Type
}

func (p Project) units() []unit {
	units := []unit{{p.Entry, p.Root, nil}}
	for _, m := range p.Modules {
		units = append(units, unit{m.Layout.ModulePath(), m.Checked, m.Layout})
	}
	return units
}

// Namespace IDs are local to a check. Compare exported names and scalar
// signatures instead. Non-value exports are outside the precision boundary.
func (u unit) surface() string {
	if u.layout == nil {
		return u.checked.Type.String()
	}
	var s strings.Builder
	for _, f := range u.layout.Fields() {
		fmt.Fprintf(&s, "%q:%q;", f.Name, f.Type.String())
	}
	return s.String()
}

// Ignore leading trivia for semantic impact, not for rebuilding source maps.
// Macro registration disappears before resolution; without an expansion
// provenance graph we cannot certify even an apparently identical expansion.
func sourceBody(text string) (string, bool) {
	l := lexer.New(text)
	first := l.NextToken()
	for t := first; t.Type != token.EOF; t = l.NextToken() {
		if t.Type == token.MACRO {
			return text, true
		}
	}
	return text[first.Span.Start.Offset:], false
}

func (u unit) base(files map[string]string) Definition {
	source, found := files[u.path]
	body, macro := sourceBody(source)
	d := Definition{Signature: u.surface(), Body: body, Kind: "module", Unknown: !found}
	u.classify(&d)
	if macro {
		d.Kind, d.Unknown = "macro", true
	}
	return d
}

// ByModule only needs import edges and the exported surface. It does not
// build a definition graph and then charge its cost to both alternatives.
func (p Project) ByModule() Snapshot {
	out := Snapshot{}
	for _, u := range p.units() {
		d := u.base(p.Files)
		for _, ns := range u.checked.Imports {
			d.Uses = append(d.Uses, ID{Module: ns.ModulePath()})
		}
		out[ID{Module: u.path}] = d
	}
	return out
}

// Definitions gives inner bindings the lifetime of their enclosing top-level
// declaration. The synthetic $init owns entry expressions and export assembly.
func (p Project) Definitions() Snapshot {
	return p.snapshot(false)
}

// TestDefinitions models execution, not rechecking. Each test runs setup,
// but creating a closure (including a new test) does not execute its body.
func (p Project) TestDefinitions() Snapshot {
	return p.snapshot(true)
}

func (p Project) snapshot(test bool) Snapshot {
	out := Snapshot{}
	for _, u := range p.units() {
		init := u.base(p.Files)
		if test && init.Unknown {
			// In particular, expansion has erased macro registration.
			out[ID{u.path, "$init"}] = init
			continue
		}
		u.definitions(out, init, test)
	}
	return out
}

func (u unit) definitions(out Snapshot, init Definition, test bool) {
	index := u.indexBindings()
	var body strings.Builder
	for _, stmt := range u.checked.Analysis.Program.Statements {
		decl, ok := stmt.(*ast.LetStatement)
		if ok && !u.checked.Analysis.RootModuleImports[decl] {
			id, def := index.declaration(decl)
			out[id] = def
			if test && !evaluated(&init, id, def) {
				continue
			}
			fmt.Fprintf(&body, "let:%q;", id.Name)
			continue
		}
		// A validated namespace tuple only publishes bindings. Actual
		// consumers already have precise edges to the exported definitions.
		if !test || !isExportTuple(stmt) {
			index.initializer(&init, stmt)
		}
		fmt.Fprintf(&body, "%q;", sourceOf(stmt))
	}
	init.Body = body.String()
	out[ID{u.path, "$init"}] = init
}

func sourceOf(stmt ast.Statement) string {
	s := stmt.Span()
	if s.Source == nil {
		return stmt.String()
	}
	return s.Source.Text[s.Start.Offset:s.End.Offset]
}

func isExportTuple(stmt ast.Statement) bool {
	expr, ok := stmt.(*ast.ExpressionStatement)
	if !ok {
		return false
	}
	tuple, ok := expr.Expression.(*ast.TupleLiteral)
	return ok && tuple.ModuleExports
}

func evaluated(init *Definition, id ID, def Definition) bool {
	if def.Kind == "function" {
		return false
	}
	// A callable value can be an alias. Its initializer summary does not
	// describe invoking the resulting closure as a test.
	if def.Kind == "value" {
		init.Unknown = true
	}
	init.Uses = append(init.Uses, id)
	return true
}
