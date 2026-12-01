package typecheck

import (
	"maps"
	"math/big"
	"monkey-go/ast"
	"monkey-go/types"
)

type regionTag uint8

const (
	opaqueRegion regionTag = iota
	noneRegion
	someRegion
	okRegion
	errRegion
	trueRegion
	falseRegion
	unitRegion
)

// A region represents an uncovered set of possible values. Unary tags
// partition their payload recursively; scalar literal arms subtract exact
// values from otherwise opaque regions. No runtime expressions are run.
type patternRegion struct {
	tag regionTag
	typ *types.Type
	child *patternRegion
	excluded map[string]bool
}

func regionsForType(typ *types.Type) []patternRegion {
	switch typ.Kind() {
	case types.Invalid, types.Never:
		return nil
	case types.Union:
		var regions []patternRegion
		for _, member := range typ.Arguments() {
			regions = append(regions, regionsForType(member)...)
		}
		return regions
	case types.None:
		return []patternRegion{{tag: noneRegion, typ: types.NoneType}}
	case types.Option:
		return append([]patternRegion{{tag: noneRegion, typ: types.NoneType}}, wrapRegions(someRegion, regionsForType(typ.Arguments()[0]))...)
	case types.Result:
		args := typ.Arguments()
		return append(wrapRegions(okRegion, regionsForType(args[0])), wrapRegions(errRegion, regionsForType(args[1]))...)
	case types.Boolean:
		return []patternRegion{{tag: trueRegion, typ: types.Bool}, {tag: falseRegion, typ: types.Bool}}
	case types.Unit:
		return []patternRegion{{tag: unitRegion, typ: types.UnitType}}
	default:
		return []patternRegion{{tag: opaqueRegion, typ: typ}}
	}
}

func wrapRegions(tag regionTag, children []patternRegion) []patternRegion {
	regions := make([]patternRegion, 0, len(children))
	for _, child := range children {
		regions = append(regions, wrapRegion(tag, child))
	}
	return regions
}

func wrapRegion(tag regionTag, child patternRegion) patternRegion {
	var typ *types.Type
	switch tag {
	case someRegion:
		typ = construct(types.Option, child.typ)
	case okRegion:
		typ = construct(types.Result, child.typ, types.NeverType)
	case errRegion:
		typ = construct(types.Result, types.NeverType, child.typ)
	}
	return patternRegion{tag: tag, typ: typ, child: &child}
}

func splitRegions(regions []patternRegion, pattern *ast.Pattern) (matched, remaining []patternRegion) {
	for _, region := range regions {
		yes, no := splitRegion(region, pattern)
		matched = append(matched, yes...)
		remaining = append(remaining, no...)
	}
	return matched, remaining
}

func splitRegion(region patternRegion, pattern *ast.Pattern) (matched, remaining []patternRegion) {
	single := []patternRegion{region}
	switch pattern.Kind {
	case ast.WildcardPattern, ast.BindingPattern:
		return single, nil
	case ast.NonePattern:
		if region.tag == noneRegion {
			return single, nil
		}
	case ast.SomePattern, ast.OkPattern, ast.ErrPattern:
		tag := map[ast.PatternKind]regionTag{ast.SomePattern: someRegion, ast.OkPattern: okRegion, ast.ErrPattern: errRegion}[pattern.Kind]
		if region.tag == tag {
			yes, no := splitRegion(*region.child, pattern.Payload)
			return wrapRegions(tag, yes), wrapRegions(tag, no)
		}
	case ast.LiteralPattern:
		return splitLiteral(region, pattern.Literal)
	}
	return nil, single
}

func splitLiteral(region patternRegion, literal ast.Expression) (matched, remaining []patternRegion) {
	single := []patternRegion{region}
	if value, ok := literal.(*ast.Boolean); ok {
		if region.tag == trueRegion && value.Value || region.tag == falseRegion && !value.Value {
			return single, nil
		}
		return nil, single
	}
	if _, ok := literal.(*ast.UnitLiteral); ok {
		if region.tag == unitRegion {
			return single, nil
		}
		return nil, single
	}
	if region.tag != opaqueRegion {
		return nil, single
	}
	key, valid := scalarPatternKey(region.typ, literal)
	if !valid || region.excluded[key] {
		return nil, single
	}
	rest := region
	rest.excluded = maps.Clone(region.excluded)
	if rest.excluded == nil {
		rest.excluded = make(map[string]bool)
	}
	rest.excluded[key] = true
	return single, []patternRegion{rest}
}

func scalarPatternKey(typ *types.Type, literal ast.Expression) (string, bool) {
	if text, ok := literal.(*ast.StringLiteral); ok {
		return "text:" + text.Value, types.Equal(typ, types.Text)
	}
	rational := literalRational(literal)
	if rational == nil {
		return "", false
	}
	switch typ.Kind() {
	case types.Integer:
		if !rational.IsInt() || !rational.Num().IsInt64() {
			return "", false
		}
	case types.Float:
		if _, exact := rational.Float64(); !exact {
			return "", false
		}
	default:
		return "", false
	}
	return "number:" + rational.RatString(), true
}

func literalRational(literal ast.Expression) *big.Rat {
	switch value := literal.(type) {
	case *ast.IntegerLiteral:
		return new(big.Rat).SetInt64(value.Value)
	case *ast.FloatLiteral:
		return new(big.Rat).SetFloat64(value.Value)
	case *ast.PrefixExpression:
		if value.Operator == "-" {
			if rational := literalRational(value.Right); rational != nil {
				return rational.Neg(rational)
			}
		}
	}
	return nil
}
