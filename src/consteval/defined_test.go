package consteval

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func definedFixture(t *testing.T, base *types.Type) *types.Type {
	t.Helper()
	typ, err := types.NewDefined("Label", base)
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

func conversion(typ *types.Type, arg ast.Expression) *ast.CallExpression {
	return &ast.CallExpression{Function: &ast.Identifier{Value: "Label"}, ConversionTarget: typ, Arguments: []ast.Expression{arg}}
}

func TestFoldDefinedValueAndReference(t *testing.T) {
	typ := definedFixture(t, types.Text)
	call := conversion(typ, &ast.StringLiteral{Value: "a"})
	frozen, err := Fold(call, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	wrapped := frozen.(*ast.CallExpression)
	if !types.Equal(wrapped.ConversionTarget, typ) {
		t.Fatal("lost nominal descriptor")
	}
	name := &ast.Identifier{Value: "a"}
	lookup := func(*ast.Identifier) ast.Expression { return frozen }
	next, err := Fold(&ast.InfixExpression{Operator: "+", Left: name, Right: conversion(typ, &ast.StringLiteral{Value: "b"})}, lookup, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := next.(*ast.CallExpression).Arguments[0].(*ast.StringLiteral).Value; got != "ab" {
		t.Fatal(got)
	}
}

func TestFoldAuthorizedSourceConversion(t *testing.T) {
	typ := definedFixture(t, types.I64)
	call := conversion(nil, &ast.IntegerLiteral{Value: 42})
	allowed := func(*ast.CallExpression) *types.Type { return typ }
	if err := Validate(call, nil); err == nil {
		t.Fatal("unresolved call accepted")
	}
	frozen, err := FoldConversions(call, nil, nil, allowed)
	if err != nil {
		t.Fatal(err)
	}
	if got := frozen.(*ast.CallExpression).Arguments[0].(*ast.IntegerLiteral).Value; got != 42 {
		t.Fatal(got)
	}
}

func TestValidateConversionBoundaries(t *testing.T) {
	typ := definedFixture(t, types.I64)
	for _, call := range []*ast.CallExpression{
		conversion(nil, &ast.IntegerLiteral{Value: 1}),
		conversion(typ, &ast.Identifier{Value: "runtime"}),
		{ConversionTarget: typ},
		conversion(types.UnitType, &ast.IntegerLiteral{Value: 1}),
	} {
		if err := Validate(call, nil); err == nil {
			t.Fatal("invalid call accepted")
		}
	}
	name := &ast.Identifier{Value: "runtime"}
	if err := Validate(name, func(*ast.Identifier) ast.Expression { return conversion(nil, &ast.IntegerLiteral{}) }); err == nil {
		t.Fatal("invalid reference accepted")
	}
}

func TestFoldConversionRuntimeBoundaries(t *testing.T) {
	typ := definedFixture(t, types.I64)
	for _, tc := range []struct {
		node *ast.CallExpression
		want string
	}{
		{conversion(types.I64, &ast.IntegerLiteral{Value: 1}), "only defined scalar conversions"},
		{conversion(typ, &ast.StringLiteral{Value: "a"}), "cannot convert"},
		{conversion(typ, &ast.InfixExpression{Operator: "/", Left: &ast.IntegerLiteral{Value: 1}, Right: &ast.IntegerLiteral{Value: 0}}), "division by zero"},
	} {
		_, err := Fold(tc.node, nil, nil)
		if err == nil || !strings.Contains(err.Message, tc.want) {
			t.Fatalf("got %v want %s", err, tc.want)
		}
	}
	f := folder{}
	if _, err := f.scalarConversion(conversion(nil, &ast.IntegerLiteral{}), 0); err == nil {
		t.Fatal("unchecked conversion accepted")
	}
}

func TestFoldNominalStringBudget(t *testing.T) {
	typ := definedFixture(t, types.Text)
	a := conversion(typ, &ast.StringLiteral{Value: strings.Repeat("x", 40000)})
	b := conversion(typ, &ast.StringLiteral{Value: strings.Repeat("y", 40000)})
	_, err := Fold(&ast.InfixExpression{Operator: "+", Left: a, Right: b}, nil, nil)
	if err == nil || !strings.Contains(err.Message, "constant string exceeds") {
		t.Fatal(err)
	}
}
func TestFoldFrozenNominalUnwrap(t *testing.T) {
	typ := definedFixture(t, types.Bool)
	value, _ := object.NewDefinedValue(typ, &object.Boolean{Value: true})
	node := freeze(value, token.Span{})
	frozen, err := Fold(conversion(types.Bool, node), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !frozen.(*ast.Boolean).Value {
		t.Fatal("wrong Bool")
	}
}

func TestFoldCompositeDefinedConstant(t *testing.T) {
	base, _ := types.Apply(types.Array, types.I64)
	typ := definedFixture(t, base)
	array := &ast.ArrayLiteral{Elements: []ast.Expression{&ast.IntegerLiteral{Value: 42}}}
	frozen, err := Fold(conversion(typ, array), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Fold(conversion(base, frozen), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.(*ast.ArrayLiteral).Elements[0].(*ast.IntegerLiteral).Value; got != 42 {
		t.Fatal(got)
	}
}
