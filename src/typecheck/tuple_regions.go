package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
)

// Store a product of field domains, not their Cartesian expansion. A
// tuple of N booleans initially occupies O(N) space rather than 2^N rows.
func tupleMatchRegions(typ *types.Type) []matchRegion {
	args := typ.Arguments()
	fields := make([][]matchRegion, len(args))
	for i, arg := range args {
		fields[i] = matchRegions(arg)
		if len(fields[i]) == 0 {
			return nil // an uninhabited element makes the product empty
		}
	}
	return []matchRegion{{tag: ast.TuplePattern, typ: typ, fields: fields}}
}

// Subtract a rectangular pattern from a product: partition by the first
// field that fails. Previous fields have matched, later fields are
// unrestricted. This preserves correlation between positions without
// enumerating every combination of finite alternatives.
func splitTupleRegion(region matchRegion, pattern *ast.Pattern) (matched, remaining []matchRegion) {
	if region.tag != ast.TuplePattern || len(region.fields) != len(pattern.Elements) {
		return nil, []matchRegion{region}
	}
	prefix := region
	for i, element := range pattern.Elements {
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
	// Keep the original tuple descriptor for whole-value bindings. The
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
