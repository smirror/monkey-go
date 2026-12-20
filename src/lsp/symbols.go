package lsp

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

type location struct {
	URI   string `json:"uri"`
	Range extent `json:"range"`
}

type symbol struct {
	detail          string
	use, definition token.Span
}

func (w *workspace) definition(s symbol) *location {
	if s.definition.Source == nil {
		return nil
	}
	uri := w.uri(s.definition.Source.Name)
	if uri == "" {
		return nil
	}
	return &location{uri, coordinates(s.definition)}
}

func (d *document) symbolAt(n int) symbol {
	if len(d.result.Diagnostics) != 0 {
		return symbol{}
	}
	a := d.result.Analysis
	if id, binding := bindingAt(a, n); id != nil {
		t := a.BindingTypes[binding]
		if t == nil {
			t = a.Types[id]
		}
		if t == nil {
			return symbol{}
		}
		return symbol{id.Value + ": " + typecheck.SourceType(t), id.Token.Span, a.Bindings[binding].Span}
	}
	return d.memberAt(a, n)
}

func (d *document) memberAt(a *semantic.Analysis, n int) symbol {
	for node, t := range a.Types {
		if field, ok := node.(*ast.FieldExpression); ok && contains(field.Name.Span, n) {
			return d.member(field.Name, a.Types[field.Left], t)
		}
	}
	return d.qualifierAt(a, n)
}

func (d *document) qualifierAt(a *semantic.Analysis, n int) symbol {
	for expr, binding := range a.TypeQualifiers {
		if contains(expr.Token.Span, n) {
			return d.member(expr.Token, a.BindingTypes[binding], nil)
		}
	}
	return symbol{}
}

func bindingAt(a *semantic.Analysis, n int) (*ast.Identifier, semantic.BindingID) {
	if id := identifierAt(a.References, n); id != nil {
		return id, a.References[id].Binding
	}
	id := identifierAt(a.Declarations, n)
	return id, a.Declarations[id]
}

func identifierAt[T any](nodes map[*ast.Identifier]T, n int) *ast.Identifier {
	for id := range nodes {
		if id.Context == nil && contains(id.Token.Span, n) {
			return id
		}
	}
	return nil
}

func contains(s token.Span, n int) bool {
	return s.Start.Offset <= n && n < s.End.Offset
}

func (d *document) member(name token.Token, receiver, t *types.Type) symbol {
	for _, x := range d.session.ModuleExports(receiver) {
		if x.Name == name.Literal {
			return symbol{x.Signature, name.Span, x.Definition}
		}
	}
	if t == nil {
		return symbol{}
	}
	return symbol{detail: name.Literal + ": " + typecheck.SourceType(t), use: name.Span}
}

type completion struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

// Remove the incomplete member access, keeping enclosing blocks intact.
// If the rest is incomplete too, try just the prefix. Never use stale types.
func (w *workspace) receiverContext(d *document, dot, n int) *document {
	if len(d.result.Diagnostics) == 0 {
		return d
	}
	probe := &document{name: d.name, text: d.text[:dot]}
	if n < len(d.text) {
		probe.text += d.text[n:]
		w.analyze(probe, false)
		if len(probe.result.Diagnostics) == 0 {
			return probe
		}
		probe.text = d.text[:dot]
	}
	w.analyze(probe, false)
	return probe
}

func (w *workspace) complete(d *document, n int) []completion {
	receiver, dot, ok := accessPrefix(d.text[:n])
	if !ok {
		return nil
	}
	d = w.receiverContext(d, dot, n)
	if len(d.result.Diagnostics) != 0 {
		return nil
	}
	a := d.result.Analysis
	id, binding := bindingAt(a, receiver)
	if id == nil {
		return nil
	}
	return d.members(a.BindingTypes[binding])
}

func (d *document) members(layout *types.Type) []completion {
	var out []completion
	if layout.IsModuleNamespace() {
		for _, x := range d.session.ModuleExports(layout) {
			out = append(out, completion{x.Name, x.Signature})
		}
		return out
	}
	for _, x := range layout.Fields() {
		out = append(out, completion{x.Name, typecheck.SourceType(x.Type)})
	}
	return out
}

func accessPrefix(text string) (int, int, bool) {
	l := lexer.New(text)
	var a, b, c token.Token
	for t := l.NextToken(); t.Type != token.EOF; t = l.NextToken() {
		a, b, c = b, c, t
	}
	if c.Span.End.Offset != len(text) {
		return 0, 0, false
	}
	if c.Type == token.IDENT {
		b, c = a, b
	}
	return b.Span.Start.Offset, c.Span.Start.Offset, b.Type == token.IDENT && c.Type == token.DOT
}
