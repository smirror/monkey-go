package jit

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/evaluator"
	"monkey-go/src/object"
	"monkey-go/src/typecheck"
	"monkey-go/src/vm"
)

const loopProgram = "fn sum(limit:i64)->i64{let mut total=0;for i in range(limit){total+=i};total};sum(1000)"

func BenchmarkORC(b *testing.B) {
	checked := engine.AnalyzeTypes("loop.mk", loopProgram)
	ast, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		b.Fatal(err)
	}
	p, reports := compiler.Compile(checked)
	if len(reports) != 0 {
		b.Fatal(reports)
	}
	writeBenchmarkIR(b, p)
	b.Run("interpreter", func(b *testing.B) {
		var v object.Object
		for b.Loop() {
			v = evaluator.Eval(ast, evaluator.NewRuntimeEnvironment(io.Discard, nil))
		}
		checkSum(b, v)
	})
	b.Run("vm", func(b *testing.B) {
		var r vm.Result
		for b.Loop() {
			r = vm.Run(p)
		}
		checkSum(b, r.Value)
	})
	b.Run("lower", func(b *testing.B) {
		for b.Loop() {
			if _, err := lowerProgram(p); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("process", func(b *testing.B) {
		benchmarkProcess(b, checked)
	})
}

func checkSum(b *testing.B, v object.Object) {
	b.Helper()
	n, ok := v.(*object.Integer)
	if !ok || n.Value != 499500 {
		b.Fatalf("invalid sum: %v", v)
	}
}

func writeBenchmarkIR(b *testing.B, p *bytecode.Program) {
	ir, err := lowerProgram(p)
	if err != nil {
		b.Fatal(err)
	}
	if path := os.Getenv("MONKEY_BENCH_IR"); path != "" {
		if err := os.WriteFile(path, []byte(ir), 0600); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkProcess(b *testing.B, checked *typecheck.Result) {
	lli := lliForTest(b)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	for b.Loop() {
		v, err := Run(ctx, lli, checked)
		if err != nil {
			b.Fatal(err)
		}
		checkSum(b, v)
	}
}
