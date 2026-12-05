package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
)

// Store a product of field domains, not their Cartesian expansion. A
// tuple of N booleans initially occupies O(N) space rather than 2^N rows.
func tupleMatchRegions(typ *types.Type) []matchRegion {
	return make(regionBuilder).tupleRegions(typ)
}

func (b regionBuilder) tupleRegions(typ *types.Type) []matchRegion {
	fields, inhabited := b.productFields(typ.Arguments())
	if !inhabited {
		return nil
	}
	return []matchRegion{{tag: ast.TuplePattern, typ: typ, fields: fields}}
}

func (b regionBuilder) productFields(args []*types.Type) ([][]matchRegion, bool) {
	fields := make([][]matchRegion, len(args))
	for i, arg := range args {
		fields[i] = b.regions(arg)
		if len(fields[i]) == 0 {
			return nil, false
		}
	}
	return fields, true
}

// Subtract a rectangular pattern from a product: partition by the first
// field that fails. Previous fields have matched, later fields are
// unrestricted. This preserves correlation between positions without
// enumerating every combination of finite alternatives.
func splitTupleRegion(region matchRegion, pattern *ast.Pattern) (matched, remaining []matchRegion) {
	if region.tag != ast.TuplePattern {
		return nil, []matchRegion{region}
	}
	return splitProductRegion(region, pattern.Elements)
}

func splitProductRegion(region matchRegion, elements []*ast.Pattern) (matched, remaining []matchRegion) {
	if len(region.fields) != len(elements) {
		return nil, []matchRegion{region}
	}
	prefix := region
	for i, element := range elements {
		yes, no := splitMatchRegions(prefix.fields[i], element)
		if len(no) != 0 {
			remaining = append(remaining, withTupleField(prefix, i, no))
		}
		if len(yes) == 0 {
			return nil, remaining
		}
		prefix = withTupleField(prefix, i, yes)
	}
	return []matchRegion{prefix}, remaining
}

func withTupleField(region matchRegion, index int, field []matchRegion) matchRegion {
	region.fields = slices.Clone(region.fields)
	region.fields[index] = field
	// Keep the original composite descriptor for whole-value bindings. The
	// separate region domains provide precise positional binder types.
	return region
}

func tupleFieldRegions(regions []matchRegion, index int) []matchRegion {
	var fields []matchRegion
	for _, region := range regions {
		fields = append(fields, region.fields[index]...)
	}
	return fields
}
