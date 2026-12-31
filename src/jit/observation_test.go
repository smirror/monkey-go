package jit

import (
	"context"
	"errors"
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/vm"
	"regexp"
	"testing"
)

func scalarObservation(value object.Object) observation {
	switch v := value.(type) {
	case *object.Integer:
		if v != nil {
			return observation{Kind: "i64", Value: v.Inspect()}
		}
	case *object.Boolean:
		if v != nil {
			return observation{Kind: "Bool", Value: v.Inspect()}
		}
	case *object.Unit:
		if v != nil {
			return observation{Kind: "Unit", Value: v.Inspect()}
		}
	}
	return observation{Problem: fmt.Sprintf("missing or unsupported scalar: %T", value)}
}

func faultObservation(kind, name string, pos token.Position) observation {
	if name != "jit.mk" {
		return observation{Problem: fmt.Sprintf("unexpected %s source: %q", kind, name)}
	}
	if pos.Line < 1 || pos.Column < 1 {
		return observation{Problem: fmt.Sprintf("invalid %s location: %s:%d:%d", kind, name, pos.Line, pos.Column)}
	}
	return observation{Kind: kind, Line: pos.Line, Column: pos.Column}
}

// The interpreter and VM report the operands in i64 overflow diagnostics.
var i64Overflow = regexp.MustCompile(`^integer overflow(: -?\d+ [-+*/] -?\d+| in negation: -9223372036854775808)$`)

func engineObservation(value object.Object, reports []diagnostic.Diagnostic) observation {
	if len(reports) == 0 {
		return scalarObservation(value)
	}
	if value != nil || len(reports) != 1 {
		return observation{Problem: fmt.Sprintf("unexpected diagnostics with %T: %v", value, reports)}
	}
	return diagnosticObservation(reports[0])
}

func diagnosticObservation(d diagnostic.Diagnostic) observation {
	if d.Kind != diagnostic.Runtime || d.Span.Source == nil {
		return observation{Problem: fmt.Sprintf("expected a located runtime fault: %v", d)}
	}
	kind := arithmeticKind(d.Message)
	if kind == "" {
		return observation{Problem: "unexpected runtime diagnostic: " + d.Message}
	}
	return faultObservation(kind, d.Span.Source.Name, d.Span.Start)
}

func arithmeticKind(message string) string {
	switch message {
	case "division by zero":
		return "division-by-zero"
	case "modulo by zero":
		return "modulo-by-zero"
	}
	if i64Overflow.MatchString(message) {
		return "overflow"
	}
	return ""
}

func nativeObservation(value object.Object, err error) observation {
	if err == nil {
		return scalarObservation(value)
	}
	var f *nativeFault
	if value != nil || !errors.As(err, &f) {
		return observation{Problem: fmt.Sprintf("unexpected native result with %T: %v", value, err)}
	}
	kind := map[error]string{
		ErrOverflow:       "overflow",
		ErrDivisionByZero: "division-by-zero",
		ErrModuloByZero:   "modulo-by-zero",
	}[f.cause]
	if kind == "" {
		return observation{Problem: "unexpected native fault: " + f.Error()}
	}
	return faultObservation(kind, f.name, f.position)
}

func TestScalarObservation(t *testing.T) {
	for _, tc := range []struct {
		value object.Object
		want  observation
	}{
		{&object.Integer{Value: -42}, observation{Kind: "i64", Value: "-42"}},
		{&object.Boolean{Value: true}, observation{Kind: "Bool", Value: "true"}},
		{&object.Boolean{}, observation{Kind: "Bool", Value: "false"}},
		{&object.Unit{}, observation{Kind: "Unit", Value: "()"}},
	} {
		if got := engineObservation(tc.value, nil); got != tc.want {
			t.Errorf("engine: %+v, want %+v", got, tc.want)
		}
		if got := nativeObservation(tc.value, nil); got != tc.want {
			t.Errorf("native: %+v, want %+v", got, tc.want)
		}
	}
}

func TestEngineFaultObservation(t *testing.T) {
	for _, tc := range []struct {
		source, kind string
		column       int
	}{
		{"let x=9223372036854775807;\n  x + 1", "overflow", 5},
		{"let x=-9223372036854775807-1;\n  -x", "overflow", 3},
		{"fn bad(x:i64)->i64{\n  42/x\n};bad(0)", "division-by-zero", 5},
		{"let mut x=42;\n  x %= 0", "modulo-by-zero", 5},
	} {
		want := observation{Kind: tc.kind, Line: 2, Column: tc.column}
		interp := engine.NewSession(engine.Options{Typed: true}).Execute("jit.mk", tc.source)
		if got := engineObservation(interp.Value, interp.Diagnostics); got != want {
			t.Errorf("%s interpreter: %+v, want %+v", tc.source, got, want)
		}
		p, reports := compiler.Compile(engine.AnalyzeTypes("jit.mk", tc.source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		stack := vm.Run(p)
		if got := engineObservation(stack.Value, stack.Diagnostics); got != want {
			t.Errorf("%s VM: %+v, want %+v", tc.source, got, want)
		}
	}
}

func TestNativeFaultObservation(t *testing.T) {
	span := token.Span{Source: &token.Source{Name: "jit.mk"}, Start: token.Position{Line: 2, Column: 5}}
	p := &bytecode.Program{Spans: []token.Span{{}, span}}
	for cause, kind := range map[error]string{ErrDivisionByZero: "division-by-zero", ErrModuloByZero: "modulo-by-zero", ErrOverflow: "overflow"} {
		err := sourceFault(p, "1\n", cause)
		if !errors.Is(err, cause) || err.Error() != "jit.mk:2:5: "+cause.Error() {
			t.Fatal(err)
		}
		want := observation{Kind: kind, Line: 2, Column: 5}
		if got := nativeObservation(nil, err); got != want {
			t.Errorf("%v: %+v, want %+v", err, got, want)
		}
	}
}

func TestObservationRejectsInvalidResults(t *testing.T) {
	span := token.Span{Source: &token.Source{Name: "jit.mk"}, Start: token.Position{Line: 1, Column: 2}}
	p := &bytecode.Program{Spans: []token.Span{{}, span, {Source: span.Source}}}
	d := diagnostic.Diagnostic{Kind: diagnostic.Runtime, Message: "division by zero", Span: span}
	for _, got := range []observation{
		engineObservation(nil, nil), nativeObservation(&object.String{Value: "()"}, nil),
		engineObservation(nil, []diagnostic.Diagnostic{d, d}),
		engineObservation(nil, []diagnostic.Diagnostic{{Kind: diagnostic.Syntax, Message: d.Message, Span: span}}),
		engineObservation(nil, []diagnostic.Diagnostic{{Kind: d.Kind, Message: "unexpected division by zero", Span: span}}),
		engineObservation(nil, []diagnostic.Diagnostic{{Kind: d.Kind, Message: d.Message}}),
		nativeObservation(nil, sourceFault(p, "0", ErrOverflow)),
		nativeObservation(nil, sourceFault(p, "2", ErrOverflow)),
		nativeObservation(nil, sourceFault(p, "3", ErrOverflow)),
		nativeObservation(nil, sourceFault(p, "1", errors.New("unsupported"))),
		nativeObservation(nil, fmt.Errorf("jit.mk:1:2: %w", ErrDivisionByZero)),
		nativeObservation(&object.Unit{}, context.DeadlineExceeded),
	} {
		if got.Problem == "" || got != (observation{Problem: got.Problem}) {
			t.Errorf("expected only a problem, got %+v", got)
		}
	}
}
