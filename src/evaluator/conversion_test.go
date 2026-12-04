package evaluator

import (
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"testing"
)

func TestConversionBuiltinsInPrograms(t *testing.T) {
	for _, input := range []string{
		"type(1) == \"INTEGER\"",
		"type(1.0) == \"FLOAT\"",
		"type(fn() {}()) == \"UNIT\"",
		"type([].first()) == \"OPTION\"",
		"int(-3.9) == -3",
		"float(\"1.25e2\") == 125.0",
		"string(true) == \"true\"",
		"string(1.0) == \"1.0\"",
		"let parse = int; parse(\"42\") == 42",
		"let int = fn(x) { x }; int(\"42\") == \"42\"",
		"let mut n = 0; let next = fn() { n += 1; \"42\" }; int(next()); n == 1",
	} {
		t.Run(input, func(t *testing.T) {
			testBooleanObject(t, evalOperatorInput(t, input), true)
		})
	}
}

func TestConversionErrorsInPrograms(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"int(fn() {}())", "cannot convert UNIT to INTEGER"},
		{"float(fn() {}())", "cannot convert UNIT to FLOAT"},
		{"string(fn() {}())", "cannot convert UNIT to STRING"},
		{"int(1 / 0)", "division by zero"},
		{"int(missing)", "identifier not found: missing"},
		{"float(\"NaN\")", "invalid float string: \"NaN\""},
		{"int(\"9223372036854775808\")", "integer conversion overflow"},
		{"string([])", "cannot convert ARRAY to STRING"},
		{"int()", "wrong number of arguments to `int`. got=0, want=1"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			checkOperatorError(t, tc.input, tc.want)
		})
	}
}

func TestConversionDiagnosticSource(t *testing.T) {
	err := runtimeError(t, evalNamed(t, "convert.mk", "int(\"oops\")", object.NewEnvironment()))
	if err.Kind != diagnostic.Runtime {
		t.Fatalf("diagnostic kind = %s", err.Kind)
	}
	if err.Span.Source.Name != "convert.mk" {
		t.Fatalf("unexpected diagnostic source: %+v", err.Span)
	}
	if err.Span.Start.Column != 1 {
		t.Fatalf("unexpected diagnostic location: %+v", err.Span)
	}
}
