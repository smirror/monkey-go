package conformance

import (
	"strings"
	"testing"

	"monkey-go/src/object"
)

// The bindings control performs the same arithmetic without literal RHSs.
var integerOperandCases = []struct{ name, source, want string }{
	{"literals", `let mut x=17;for i in range(1000){x=(x*33+i)%1000003};x`, "283656"},
	{"bindings", `let a=33;let b=1000003;let mut x=17;for i in range(1000){x=(x*a+i)%b};x`, "283656"},
	{"negative", `let mut x=-17;for i in range(1000){x=(x*257+i)%1000033};x`, "-170552"},
	{"branch", `let mut x=17;for i in range(1000){if i%2==0{x=(x*33+i)%1000003}else{x=x+1}};x`, "925633"},
}

func BenchmarkPipelineIntegerOperands(b *testing.B) {
	for _, tc := range integerOperandCases {
		b.Run(tc.name, func(b *testing.B) {
			checked := checkPerformance(b, expandPerformance(b, parsePerformance(b, tc.source)))
			program := lowerPerformance(b, checked)
			code := compilePerformance(b, checked)
			b.Run("interp", func(b *testing.B) {
				var result object.Object
				for b.Loop() {
					result = evalPerformance(program)
				}
				requirePerformanceValue(b, result, "INTEGER", tc.want)
			})
			b.Run("vm", func(b *testing.B) {
				var result object.Object
				for b.Loop() {
					result = runPerformanceVM(b, code)
				}
				requirePerformanceValue(b, result, "INTEGER", tc.want)
			})
		})
	}
}

func TestIntegerOperandHostIsolation(t *testing.T) {
	source := `let mut n=0;fn read(){n+1000003};[read(),read(),1000003]`
	checked := checkPerformance(t, expandPerformance(t, parsePerformance(t, source)))
	program := lowerPerformance(t, checked)
	code := compilePerformance(t, checked)
	for name, run := range map[string]func() object.Object{
		"interp": func() object.Object { return evalPerformance(program) },
		"vm":     func() object.Object { return runPerformanceVM(t, code) },
	} {
		t.Run(name, func(t *testing.T) {
			array := run().(*object.Array)
			first, _ := array.At(0)
			first.(*object.Integer).Value = 0
			requirePerformanceValue(t, array, "ARRAY", "[0, 1000003, 1000003]")
			literal, _ := array.At(2)
			literal.(*object.Integer).Value = 0
			requirePerformanceValue(t, run(), "ARRAY", "[1000003, 1000003, 1000003]")
		})
	}
}

func TestIntegerOperandParity(t *testing.T) {
	for _, tc := range integerOperandCases {
		t.Run(tc.name, func(t *testing.T) { checkValue(t, tc.source, tc.want) })
	}
	checkValue(t, `let mut n=0;fn next(){n+=1;n};(next()*3,next()+2,n)`, "(3, 4, 2)")
	checkValue(t, `let x=9007199254740993;(x==9007199254740992,x!=9007199254740992,x>9007199254740992)`, "(false, true, true)")
	checkValue(t, `let x:u8=127;(x+1,x>>2,5<<3,-9/2,-9%2)`, "(128, 31, 40, -4, -1)")
}

func TestIntegerOperandDiagnostics(t *testing.T) {
	for _, tc := range []struct{ expr, message string }{
		{"x/0", "division by zero"}, {"x%0", "modulo by zero"},
		{"x+1", "integer overflow"}, {"x*2", "integer overflow"},
	} {
		source := `macro via(a){a};fn fail(x:i64)->i64{via(` + tc.expr + `)};fail(9223372036854775807)`
		got := compareChecked(t, source)
		if len(got.Diagnostics) != 1 {
			t.Fatalf("%s: %+v", source, got)
		}
		d := got.Diagnostics[0]
		if !strings.Contains(d.Message, tc.message) || d.Column != strings.Index(source, tc.expr)+2 {
			t.Fatalf("%s: %+v", source, d)
		}
		if len(d.Stack) != 2 {
			t.Fatalf("%s: expected two frames, got %+v", source, d.Stack)
		}
		if d.Stack[0].Name != "via" || d.Stack[1].Name != "fail" {
			t.Fatalf("%s: wrong call order: %+v", source, d.Stack)
		}
	}
}
