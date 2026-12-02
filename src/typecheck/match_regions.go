package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// A region is a disjoint tag alternative. An opaque value is represented
// by WildcardPattern; only a binder/wildcard can cover that entire region.
// Nested tags partition their payload recursively.
type matchRegion struct {
	tag   ast.PatternKind
	typ   *types.Type
	child *matchRegion
	fields [][]matchRegion // product of independent positional regions
	exact string // a finite scalar value, empty for an open domain
	excluded map[string]bool
}

func matchRegions(typ *types.Type) []matchRegion {
	switch typ.Kind() {
	case types.Invalid, types.Never:
		return nil
	case types.Union:
		return unionMatchRegions(typ.Arguments())
	case types.None:
		return []matchRegion{{tag: ast.NonePattern, typ: types.NoneType}}
	case types.Option, types.Result:
		return taggedMatchRegions(typ)
	case types.Boolean, types.Unit:
		return finiteScalarRegions(typ)
	case types.Tuple:
		return tupleMatchRegions(typ)
	default:
		return []matchRegion{{tag: ast.WildcardPattern, typ: typ}}
	}
}

func unionMatchRegions(members []*types.Type) []matchRegion {
	var regions []matchRegion
	for _, member := range members {
		regions = append(regions, matchRegions(member)...)
	}
	return regions
}

func taggedMatchRegions(typ *types.Type) []matchRegion {
	args := typ.Arguments()
	if typ.Kind() == types.Option {
		return append(matchRegions(types.NoneType), wrapMatchRegions(ast.SomePattern, matchRegions(args[0]))...)
	}
	return append(wrapMatchRegions(ast.OkPattern, matchRegions(args[0])),
		wrapMatchRegions(ast.ErrPattern, matchRegions(args[1]))...)
}

func wrapMatchRegions(tag ast.PatternKind, children []matchRegion) []matchRegion {
	regions := make([]matchRegion, 0, len(children))
	for _, child := range children {
		regions = append(regions, matchRegion{tag: tag, typ: taggedRegionType(tag, child.typ), child: &child})
	}
	return regions
}

func taggedRegionType(tag ast.PatternKind, child *types.Type) *types.Type {
	switch tag {
	case ast.SomePattern:
		return construct(types.Option, child)
	case ast.OkPattern:
		return construct(types.Result, child, types.NeverType)
	default:
		return construct(types.Result, types.NeverType, child)
	}
}

func splitMatchRegions(regions []matchRegion, pattern *ast.Pattern) (matched, remaining []matchRegion) {
	for _, region := range regions {
		yes, no := splitMatchRegion(region, pattern)
		matched = append(matched, yes...)
		remaining = append(remaining, no...)
	}
	return matched, remaining
}

func splitMatchRegion(region matchRegion, pattern *ast.Pattern) (matched, remaining []matchRegion) {
	single := []matchRegion{region}
	switch pattern.Kind {
	case ast.WildcardPattern, ast.BindingPattern:
		return single, nil
	case ast.LiteralPattern:
		return splitLiteralRegion(region, pattern.Literal)
	case ast.TuplePattern:
		return splitTupleRegion(region, pattern)
	}
	if region.tag != pattern.Kind {
		return nil, single
	}
	if pattern.Kind == ast.NonePattern {
		return single, nil
	}
	yes, no := splitMatchRegion(*region.child, pattern.Payload)
	return wrapMatchRegions(region.tag, yes), wrapMatchRegions(region.tag, no)
}

func regionsType(regions []matchRegion) *types.Type {
	alternatives := make([]*types.Type, len(regions))
	for i, region := range regions {
		alternatives[i] = region.typ
	}
	typ, _ := types.Join(alternatives...)
	return typ
}

func regionPayloads(regions []matchRegion) []matchRegion {
	payloads := make([]matchRegion, 0, len(regions))
	for _, region := range regions {
		payloads = append(payloads, *region.child)
	}
	return payloads
}
