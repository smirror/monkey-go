package compiler_test

import (
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"testing"
)

func TestCheckedBytecodeLoopsMatchInterpreter(t *testing.T) {
	for _, source := range []string{
		"while false { 1/0 }",
		"while true { break; }",
		"let mut n=0; while n<5 {n+=1};n",
		"let mut total=0;for n in range(100){total+=n};total",
		"let mut total=0;for n in range(5,0,-2){total+=n};total",
		"let mut total=0;for n in [1,2,3]{let local=n*2;total+=local};total",
		"let mut total=0;for n in range(0){total+=n};total",
		"let mut n=0;while n<5{n+=1;if n==2{continue;};if n==4{break;}};n",
		"let mut total=0;outer: for i in range(4){for j in range(4){if j==2{continue outer;};total+=1}};total",
		"let mut total=0;outer: while true{for i in range(3){total+=1;if i==1{break outer;}}};total",
		"let mut n=0;while n<4{n+=1;1+if n==2{continue;}else{3}};n",
		"let mut n=0;while n<3{n+=1;1+if n==2{break;}else{3}};n",
		"while true{return 42;};0",
		"let mut n=0;for i in range(if true{n+=1;3}else{0}){n+=i};n",
	} {
		t.Run(source, func(t *testing.T) {
			p, reports := compiler.Compile(engine.AnalyzeTypes("loop.mk", source))
			if len(reports) != 0 {
				t.Fatal(reports)
			}
			got := vm.Run(p)
			want := engine.NewSession(engine.Options{Typed: true}).Execute("loop.mk", source)
			if len(got.Diagnostics) != 0 || len(want.Diagnostics) != 0 {
				t.Fatal(got.Diagnostics, want.Diagnostics)
			}
			assertSameValue(t, got.Value, want.Value)
		})
	}
}

func TestCheckedBytecodeLoopErrors(t *testing.T) {
	for _, source := range []string{"for i in range(0,2,0){i}", "let mut n=0;while n<1{n+=1;n/=0}"} {
		p, reports := compiler.Compile(engine.AnalyzeTypes("loop.mk", source))
		if len(reports) != 0 {
			t.Fatal(reports)
		}
		got := vm.Run(p)
		want := engine.NewSession(engine.Options{Typed: true}).Execute("loop.mk", source)
		if len(got.Diagnostics) != 1 || len(want.Diagnostics) != 1 {
			t.Fatal(got.Diagnostics, want.Diagnostics)
		}
		if got.Diagnostics[0].Message != want.Diagnostics[0].Message || got.Diagnostics[0].Kind != want.Diagnostics[0].Kind {
			t.Fatal(got.Diagnostics, want.Diagnostics)
		}
	}
}
