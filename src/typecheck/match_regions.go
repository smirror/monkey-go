package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// A region is a disjoint tag alternative. An opaque value is represented
// by WildcardPattern; only a binder/wildcard can cover that entire region.
// Nested tags partition their payload recursively.
type matchRegion struct {
	tag      ast.PatternKind
	typ      *types.Type
	child    *matchRegion
	variant  string          // nominal enum tag
	fields   [][]matchRegion // product of independent positional regions
	exact    string          // a finite scalar value, empty for an open domain
	excluded map[string]bool
	deferred bool // a recursive domain, expanded only when a nested pattern inspects it
}

// Cache immutable type domains within one match analysis. A closed enum
// can refer to earlier enums multiple times without eagerly expanding the
// entire repeated payload tree.
type regionBuilder map[types.ID][]matchRegion

func matchRegions(typ *types.Type) []matchRegion {
	return make(regionBuilder).regions(typ)
}

func (b regionBuilder) regions(typ *types.Type) []matchRegion {
	if cached, ok := b[typ.ID()]; ok {
		return cached
	}
	// Insert an opaque recursive domain before following payload layouts.
	// The type checker has already validated recursive inhabitance.
	// A binder consumes this whole domain; a structured pattern expands
	// it only as far as needed, so finite source patterns always terminate.
	b[typ.ID()] = []matchRegion{{tag: ast.WildcardPattern, typ: typ, deferred: true}}
	regions := b.build(typ)
	b[typ.ID()] = regions
	return regions
}

func (b regionBuilder) build(typ *types.Type) []matchRegion {
	switch typ.Kind() {
	case types.Invalid, types.Never:
		return nil
	case types.Union:
		return b.unionRegions(typ.Arguments())
	case types.None:
		return []matchRegion{{tag: ast.NonePattern, typ: types.NoneType}}
	case types.Option, types.Result:
		return b.taggedRegions(typ)
	case types.Boolean, types.Unit:
		return finiteScalarRegions(typ)
	case types.Tuple:
		return b.tupleRegions(typ)
	case types.Enum:
		return b.enumRegions(typ)
	case types.Struct:
		return b.structRegions(typ)
	default:
		return []matchRegion{{tag: ast.WildcardPattern, typ: typ}}
	}
}

func (b regionBuilder) unionRegions(members []*types.Type) []matchRegion {
	var regions []matchRegion
	for _, member := range members {
		regions = append(regions, b.regions(member)...)
	}
	return regions
}

func (b regionBuilder) taggedRegions(typ *types.Type) []matchRegion {
	args := typ.Arguments()
	if typ.Kind() == types.Option {
		return append([]matchRegion{{tag: ast.NonePattern, typ: types.NoneType}}, wrapMatchRegions(ast.SomePattern, b.regions(args[0]))...)
	}
	return append(wrapMatchRegions(ast.OkPattern, b.regions(args[0])),
		wrapMatchRegions(ast.ErrPattern, b.regions(args[1]))...)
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
	if region.deferred && pattern.Kind != ast.WildcardPattern && pattern.Kind != ast.BindingPattern {
		return splitMatchRegions(matchRegions(region.typ), pattern)
	}
	switch pattern.Kind {
	case ast.WildcardPattern, ast.BindingPattern:
		return single, nil
	case ast.LiteralPattern:
		return splitLiteralRegion(region, pattern.Literal)
	case ast.TuplePattern:
		return splitTupleRegion(region, pattern)
	case ast.EnumPattern:
		return splitEnumRegion(region, pattern)
	case ast.StructPattern:
		return splitStructRegion(region, pattern)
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
