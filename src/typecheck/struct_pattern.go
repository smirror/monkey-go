package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) structPatternLayout(p *ast.Pattern) *types.Type {
	layout := c.annotation(p.StructType)
	if layout.Kind() != types.Struct || layout.IsModuleNamespace() {
		c.errorAt(p.Span(), "struct pattern requires a nominal Struct type")
		return nil
	}
	seen := make(map[string]bool)
	for _, name := range p.FieldNames {
		_, _, ok := layout.FieldIndex(name.Literal)
		if !ok || seen[name.Literal] {
			c.errorAt(name.Span, "unknown or duplicate struct pattern field %s", name.Literal)
			return nil
		}
		seen[name.Literal] = true
	}
	c.requireRuntimeLayout(p.StructType, layout)
	return layout
}
func (b regionBuilder) structRegions(t *types.Type) []matchRegion {
	if t.IsModuleNamespace() {
		return []matchRegion{{tag: ast.WildcardPattern, typ: t}}
	}
	var args []*types.Type
	for _, f := range t.Fields() {
		args = append(args, f.Type)
	}
	fields, ok := b.productFields(args)
	if !ok {
		return nil
	}
	return []matchRegion{{tag: ast.StructPattern, typ: t, fields: fields}}
}
func splitStructRegion(region matchRegion, p *ast.Pattern) (matched, remaining []matchRegion) {
	if region.tag != ast.StructPattern || !types.Equal(region.typ, p.StructLayout) {
		return nil, []matchRegion{region}
	}
	elements := make([]*ast.Pattern, len(region.fields))
	for i := range elements {
		elements[i] = &ast.Pattern{Kind: ast.WildcardPattern}
	}
	for i, name := range p.FieldNames {
		index, _, _ := region.typ.FieldIndex(name.Literal)
		elements[index] = p.Elements[i]
	}
	return splitProductRegion(region, elements)
}
func patternFieldIndex(p *ast.Pattern, t *types.Type, i int) int {
	if p.Kind != ast.StructPattern {
		return i
	}
	index, _, _ := t.FieldIndex(p.FieldNames[i].Literal)
	return index
}
func (c *checker) bindStructFields(p *ast.Pattern, t *types.Type, specialize bool) {
	layout := c.structPatternLayout(p)
	if layout == nil {
		return
	}
	if t.Kind() != types.Never && !types.Equal(c.solver.Resolve(t), layout) {
		c.errorAt(p.Span(), "struct destructuring requires %s, got %s", Display(layout), Display(t))
		return
	}
	for i, element := range p.Elements {
		_, field, _ := layout.FieldIndex(p.FieldNames[i].Literal)
		c.bindDestructure(element, field, specialize)
	}
}
