package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (b regionBuilder) enumRegions(typ *types.Type) []matchRegion {
	var regions []matchRegion
	for _, variant := range typ.Variants() {
		fields, inhabited := b.productFields(variant.Payload)
		if inhabited {
			regions = append(regions, matchRegion{tag: ast.EnumPattern, typ: typ, variant: variant.Name, fields: fields})
		}
	}
	return regions
}

func splitEnumRegion(region matchRegion, pattern *ast.Pattern) (matched, remaining []matchRegion) {
	if region.tag != ast.EnumPattern || !types.Equal(region.typ, pattern.EnumLayout) || region.variant != pattern.Variant.Literal {
		return nil, []matchRegion{region}
	}
	return splitProductRegion(region, pattern.Elements)
}

// Resolve type qualifiers on a separate pattern tree for coverage, keeping
// the original syntax and binding identities intact. Checked lowering
// obtains nominal layouts from the type notes on the original qualifiers.
func (c *checker) resolveMatchPattern(pattern *ast.Pattern) (*ast.Pattern, bool) {
	out := *pattern
	if pattern.Kind == ast.StructPattern {
		layout := c.structPatternLayout(pattern)
		if layout == nil {
			return nil, false
		}
		out.StructLayout = layout
	}
	if pattern.Kind == ast.EnumPattern {
		layout, _ := c.enumVariant(pattern.EnumType, pattern.Variant, len(pattern.Elements))
		if layout == nil {
			return nil, false
		}
		c.requireRuntimeLayout(pattern.EnumType, layout)
		out.EnumLayout = layout
	}
	if pattern.Payload != nil {
		payload, ok := c.resolveMatchPattern(pattern.Payload)
		if !ok {
			return nil, false
		}
		out.Payload = payload
	}
	if len(pattern.Elements) != 0 {
		out.Elements = make([]*ast.Pattern, len(pattern.Elements))
		for i, element := range pattern.Elements {
			resolved, ok := c.resolveMatchPattern(element)
			if !ok {
				return nil, false
			}
			out.Elements[i] = resolved
		}
	}
	return &out, true
}
