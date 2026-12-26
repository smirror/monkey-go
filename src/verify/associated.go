package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func (e *encoder) callField(n *ast.CallExpression) *ast.FieldExpression {
	callee := n.Function
	if index, ok := callee.(*ast.IndexExpression); ok && e.analysis.TypeApplications[index] {
		callee = index.Left
	}
	field, _ := callee.(*ast.FieldExpression)
	return field
}

// Only checked, pure const declarations are expanded. Their lexical
// scope and owner parameters are independent of the calling function.
func (e *encoder) checkedConstant(decl *ast.LetStatement, t *types.Type) (term, error) {
	source := e.analysis.Types[decl.Name]
	var s types.Solver
	if err := s.Unify(source, t); err != nil {
		return term{}, unsupported(decl, "constant type mismatch")
	}
	previous := e.substitution
	defer func() { e.substitution = previous }()
	e.substitution = make(map[types.ID]*types.Type)
	for id, p := range types.FreeVariables(source) {
		e.substitution[id] = s.Resolve(p)
	}
	value, err := e.expression(decl.Value, nil)
	if err != nil {
		return term{}, err
	}
	return e.widen(decl, value, t)
}

func (e *encoder) parseLiteral(n *ast.CallExpression, target, result *types.Type) (term, error) {
	lit, ok := n.Arguments[0].(*ast.StringLiteral)
	if !ok {
		return term{}, unsupported(n, "symbolic numeric parse")
	}
	if len(lit.Value) > e.budget {
		return term{}, unsupported(n, "parse literal expansion limit exceeded")
	}
	e.budget -= len(lit.Value)
	parsed, ok := builtin.ParseNumeric(target, &object.String{Value: lit.Value}).(*object.Result)
	if !ok {
		return term{}, unsupported(n, "invalid parse target")
	}
	v, success := parsed.Get()
	l := e.layouts[result.ID()]
	if !success {
		message, err := e.textLiteral(&ast.StringLiteral{Value: v.(*object.String).Value}, types.Text)
		if err != nil {
			return term{}, err
		}
		return e.result(result, l.construct(1, []string{message.value}), "true"), nil
	}
	value, ok := parsedNumber(v)
	if !ok {
		return term{}, unsupported(n, "invalid parsed number")
	}
	return e.result(result, l.construct(0, []string{value}), "true"), nil
}

func parsedNumber(v object.Object) (string, bool) {
	switch x := v.(type) {
	case object.DefinedValue:
		return parsedNumber(x.BaseValue())
	case *object.Float32:
		t, ok := floatLiteralTerm(&ast.FixedLiteral{Float: x.Value}, types.F32)
		return t.value, ok
	case *object.Float:
		t, ok := floatLiteralTerm(&ast.FloatLiteral{Value: x.Value}, types.F64)
		return t.value, ok
	}
	n, ok := object.BigIntegerNumber(v)
	if !ok {
		return "", false
	}
	return numeral(n), true
}
