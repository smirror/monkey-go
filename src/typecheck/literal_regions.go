package typecheck

import (
	"maps"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func finiteScalarRegions(typ *types.Type) []matchRegion {
	if typ.Kind() == types.Unit {
		return []matchRegion{{typ: typ, exact: "unit"}}
	}
	return []matchRegion{{typ: typ, exact: "true"}, {typ: typ, exact: "false"}}
}

// Subtract exactly one literal from an open scalar domain. Bool and Unit
// have finite coverage, so their last uncovered region can be eliminated.
// An integer and a float literal denoting the same exact value share a key.
func splitLiteralRegion(region matchRegion, literal ast.Expression) (matched, remaining []matchRegion) {
	single := []matchRegion{region}
	key, valid := literalKey(region.typ, literal)
	if !valid || region.excluded[key] {
		return nil, single
	}
	if region.exact != "" {
		if region.exact == key {
			return single, nil
		}
		return nil, single
	}
	rest := region
	rest.excluded = maps.Clone(region.excluded)
	if rest.excluded == nil {
		rest.excluded = make(map[string]bool)
	}
	rest.excluded[key] = true
	return single, []matchRegion{rest}
}

func literalKey(typ *types.Type, literal ast.Expression) (string, bool) {
	switch value := literal.(type) {
	case *ast.Boolean:
		if value.Value {
			return "true", typ.Kind() == types.Boolean
		}
		return "false", typ.Kind() == types.Boolean
	case *ast.UnitLiteral:
		return "unit", typ.Kind() == types.Unit
	case *ast.StringLiteral:
		return "string:" + value.Value, typ.Kind() == types.String
	default:
		return numericPatternKey(typ, literal)
	}
}

func numericPatternKey(typ *types.Type, literal ast.Expression) (string, bool) {
	rational := literalRational(literal)
	if rational == nil || !representablePatternNumber(typ, rational) {
		return "", false
	}
	return "number:" + rational.RatString(), true
}

func representablePatternNumber(typ *types.Type, rational *big.Rat) bool {
	switch typ.Kind() {
	case types.Integer:
		return rational.IsInt() && types.IntegerFitsBig(typ, rational.Num())
	case types.Float:
		if types.Equal(typ, types.F32) {
			_, exact := rational.Float32()
			return exact
		}
		_, exact := rational.Float64()
		return exact
	default:
		return false
	}
}

func literalRational(literal ast.Expression) *big.Rat {
	switch value := literal.(type) {
	case *ast.IntegerLiteral:
		return new(big.Rat).SetInt64(value.Value)
	case *ast.WideIntegerLiteral:
		integer, ok := new(big.Int).SetString(value.Magnitude, 10)
		if ok {
			return new(big.Rat).SetInt(integer)
		}
	case *ast.FloatLiteral:
		return new(big.Rat).SetFloat64(value.Value)
	case *ast.PrefixExpression:
		if value.Operator == "-" {
			if inner := literalRational(value.Right); inner != nil {
				return inner.Neg(inner)
			}
		}
	}
	return nil
}
