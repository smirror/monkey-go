package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/semantic"
)

func (c *checker) checkNoneBinding(p *ast.Pattern, matched []matchRegion) {
	if p.Kind != ast.BindingPattern {
		return
	}
	if p.Name.Value != "none" || p.Name.Context != nil {
		return
	}
	// A prior arm may already have consumed None from the subject type.
	for _, region := range matched {
		if region.tag == ast.NonePattern && !c.usesNoneBinding(p.Name) {
			c.result.Warnings = append(c.result.Warnings, diagnostic.Diagnostic{
				Kind: diagnostic.Warning, Span: p.Token.Span,
				Message: "'none' binds every remaining value. Use 'None' to match absence or '_' to ignore the value.",
			})
			return
		}
	}
}

func (c *checker) usesNoneBinding(name *ast.Identifier) bool {
	if c.usedNoneBindings == nil {
		c.usedNoneBindings = make(map[semantic.BindingID]bool)
		for id, ref := range c.result.Analysis.References {
			if id.Value == "none" {
				c.usedNoneBindings[ref.Binding] = true
			}
		}
	}
	return c.usedNoneBindings[c.binding(name)]
}
