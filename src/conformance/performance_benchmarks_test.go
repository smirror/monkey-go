package conformance

import (
	"io"
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/evaluator"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/parser"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
	"strconv"
	"testing"
)

// Each phase uses the same source as the end-to-end correctness fixture.
// The setup for a phase is outside b.Loop, so prior-stage work is not timed.
func parsePerformance(t testing.TB, source string) *ast.Program {
	p := parser.New(lexer.NewWithFilename("bench.mk", source))
	program := p.ParseProgram()
	if reports := p.Diagnostics(); len(reports) != 0 {
		t.Fatal(reports)
	}
	return program
}

func expandPerformance(t testing.TB, parsed *ast.Program) *ast.Program {
	// DefineMacros replaces the root statement slice; ExpandMacros copies
	// children. Do not mutate the reusable parsed AST between iterations.
	program := *parsed
	macros := object.NewEnvironment()
	evaluator.DefineMacros(&program, macros)
	expanded, err := evaluator.ExpandMacros(&program, macros)
	if err != nil {
		t.Fatal(err)
	}
	return expanded.(*ast.Program)
}

func checkPerformance(t testing.TB, program *ast.Program) *typecheck.Result {
	state := typecheck.NewState(semantic.Options{Builtins: evaluator.BuiltinNames()})
	checked := typecheck.Check(program, state)
	if len(checked.Diagnostics) != 0 || checked.Next == nil {
		t.Fatalf("check: %+v", checked.Diagnostics)
	}
	return checked
}

func lowerPerformance(t testing.TB, checked *typecheck.Result) *ast.Program {
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func evalPerformance(program *ast.Program) object.Object {
	return evaluator.Eval(program, evaluator.NewRuntimeEnvironment(io.Discard, nil))
}

func compilePerformance(t testing.TB, checked *typecheck.Result) *bytecode.Program {
	program, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		t.Fatal(reports)
	}
	return program
}

func runPerformanceVM(t testing.TB, program *bytecode.Program) object.Object {
	result := vm.Run(program)
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	return result.Value
}

func BenchmarkPerformanceWorkloads(b *testing.B) {
	for _, w := range performanceWorkloads() {
		b.Run(w.name, func(b *testing.B) { benchmarkPerformanceWorkload(b, w) })
	}
}

func benchmarkPerformanceWorkload(b *testing.B, w performanceWorkload) {
	b.Run("fresh_typed", func(b *testing.B) {
		b.ReportAllocs()
		var result engine.Result
		for b.Loop() {
			result = newPerformanceSession().Execute("bench.mk", w.source)
		}
		requirePerformanceResult(b, result, w.kind, w.want)
	})
	parsed := parsePerformance(b, w.source)
	b.Run("parse", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			parsePerformance(b, w.source)
		}
	})
	expanded := expandPerformance(b, parsed)
	b.Run("expand", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			expandPerformance(b, parsed)
		}
	})
	checked := checkPerformance(b, expanded)
	b.Run("check", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			checkPerformance(b, expanded)
		}
	})
	program := lowerPerformance(b, checked)
	b.Run("lower", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			lowerPerformance(b, checked)
		}
	})
	b.Run("interp_execute", func(b *testing.B) {
		b.ReportAllocs()
		var value object.Object
		for b.Loop() {
			value = evalPerformance(program)
		}
		requirePerformanceValue(b, value, w.kind, w.want)
	})
	benchmarkPerformanceVM(b, w, checked)
}

func benchmarkPerformanceVM(b *testing.B, w performanceWorkload, checked *typecheck.Result) {
	program := compilePerformance(b, checked)
	b.Run("vm_compile", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			compilePerformance(b, checked)
		}
	})
	b.Run("vm_execute", func(b *testing.B) {
		b.ReportAllocs()
		var value object.Object
		for b.Loop() {
			value = runPerformanceVM(b, program)
		}
		requirePerformanceValue(b, value, w.kind, w.want)
	})
	b.Run("vm_fresh", func(b *testing.B) {
		b.ReportAllocs()
		var value object.Object
		for b.Loop() {
			parsed := parsePerformance(b, w.source)
			checked := checkPerformance(b, expandPerformance(b, parsed))
			value = runPerformanceVM(b, compilePerformance(b, checked))
		}
		requirePerformanceValue(b, value, w.kind, w.want)
	})
}

func BenchmarkPerformanceSessions(b *testing.B) {
	b.Run("repl_repeat", func(b *testing.B) {
		s := newPerformanceSession()
		requirePerformanceResult(b, s.Execute("repl.mk", performanceREPLSetup), "UNIT", "()")
		b.ReportAllocs()
		var result engine.Result
		for b.Loop() {
			result = s.Execute("repl.mk", performanceREPLCall)
		}
		requirePerformanceResult(b, result, "INTEGER", "42")
	})
	b.Run("module_first_import", func(b *testing.B) {
		b.ReportAllocs()
		var result engine.Result
		var source *performanceModules
		for b.Loop() {
			s, m := newPerformanceModuleSession()
			source = m
			result = s.Execute("entry.mk", performanceModuleCall)
		}
		requirePerformanceResult(b, result, "INTEGER", "42")
		if source.reads != 1 {
			b.Fatalf("cold module read %d times", source.reads)
		}
	})
	b.Run("module_cached_import", func(b *testing.B) {
		s, source := newPerformanceModuleSession()
		requirePerformanceResult(b, s.Execute("entry.mk", performanceModuleCall), "INTEGER", "42")
		b.ReportAllocs()
		var result engine.Result
		for b.Loop() {
			result = s.Execute("entry.mk", performanceModuleCall)
		}
		requirePerformanceResult(b, result, "INTEGER", "42")
		if source.reads != 1 {
			b.Fatalf("cached module read %d times", source.reads)
		}
	})
}

// A finite, identical 32-submission batch avoids measuring an unbounded
// append-only code image and includes session startup in both backends.
func BenchmarkPerformanceREPLBatch(b *testing.B) {
	factories := []struct {
		name       string
		newSession func() interface {
			Execute(string, string) engine.Result
		}
	}{
		{"interp", func() interface {
			Execute(string, string) engine.Result
		} {
			return newPerformanceSession()
		}},
		{"vm", func() interface {
			Execute(string, string) engine.Result
		} {
			return vmrepl.NewSession(vm.Options{Stdout: io.Discard})
		}},
	}
	for _, factory := range factories {
		b.Run(factory.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				runREPLBatch(b, factory.newSession())
			}
		})
	}
}

func runREPLBatch(t testing.TB, s interface {
	Execute(string, string) engine.Result
}) {
	requirePerformanceResult(t, s.Execute("repl.mk", performanceREPLSetup), "UNIT", "()")
	for range 32 {
		requirePerformanceResult(t, s.Execute("repl.mk", performanceREPLCall), "INTEGER", "42")
	}
}

func TestPerformanceVMREPLBatch(t *testing.T) {
	runREPLBatch(t, vmrepl.NewSession(vm.Options{Stdout: io.Discard}))
}

// Bound the VM image size and verify that cached imports never reopen the source.
func BenchmarkPerformanceModuleBatch(b *testing.B) {
	for _, backend := range []string{"interp", "vm"} {
		for _, calls := range []int{1, 32} {
			b.Run(backend+"/"+strconv.Itoa(calls), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					runModuleBatch(b, backend, calls)
				}
			})
		}
	}
}

func runModuleBatch(t testing.TB, backend string, calls int) {
	source := &performanceModules{}
	modules := engine.ModuleOptions{Source: source}
	var session Session
	if backend == "vm" {
		session = vmrepl.NewSessionWithModules(vm.Options{Stdout: io.Discard}, modules)
	} else {
		session = engine.NewSession(engine.Options{Typed: true, Stdout: io.Discard, Modules: modules})
	}
	for range calls {
		requirePerformanceResult(t, session.Execute("entry.mk", performanceModuleCall), "INTEGER", "42")
	}
	if source.reads != 1 {
		t.Fatalf("source read %d times", source.reads)
	}
}

func TestPerformanceModuleBatch(t *testing.T) {
	runModuleBatch(t, "interp", 32)
	runModuleBatch(t, "vm", 32)
}
