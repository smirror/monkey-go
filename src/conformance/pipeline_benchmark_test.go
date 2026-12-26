package conformance

import (
	"context"
	"fmt"
	"monkey-go/src/engine"
	"monkey-go/src/jit"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/verify"
	"os/exec"
	"testing"
	"time"
)

func BenchmarkPipelineLexer(b *testing.B) {
	for _, w := range performanceWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				lexWorkload(b, w.source)
			}
		})
	}
}

func lexWorkload(b *testing.B, source string) {
	l := lexer.NewWithFilename("bench.mk", source)
	for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
		if tok.Type == token.ILLEGAL {
			b.Fatal(tok)
		}
	}
}

func BenchmarkPipelineMatrix(b *testing.B) {
	for _, tc := range []struct{ name, source, want string }{
		{"transpose_matmul", "[1,2;3,4].transpose().matmul([5;6])", "Ok([23; 34])"},
		{"signed_sum", "[1,-2,3;4,5,-6].sum(-1)", "[2, 3]"},
		{"float_sum", "[1.0,2.0;3.0,4.0].sum(0)", "[4.0, 6.0]"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			program := lowerPerformance(b, checkPerformance(b, expandPerformance(b, parsePerformance(b, tc.source))))
			result := evalPerformance(program)
			b.ReportAllocs()
			for b.Loop() {
				result = evalPerformance(program)
			}
			if result == nil || result.Inspect() != tc.want {
				b.Fatalf("got %v, want %s", result, tc.want)
			}
		})
	}
}

func BenchmarkPipelineJIT(b *testing.B) {
	checked := engine.AnalyzeTypes("jit.mk", "if true { (10-3)*6 } else { 1/0 }")
	b.Run("lower", func(b *testing.B) {
		for b.Loop() {
			if ir, err := jit.Lower(checked); err != nil || ir == "" {
				b.Fatal(err)
			}
		}
	})
	b.Run("orc_process", func(b *testing.B) {
		benchmarkORCProcess(b, checked)
	})
}

func benchmarkORCProcess(b *testing.B, checked *typecheck.Result) {
	lli, err := exec.LookPath("lli")
	if err != nil {
		b.Skip(err)
	}
	for b.Loop() {
		ctx, cancel := context.WithTimeout(b.Context(), 10*time.Second)
		value, err := jit.Run(ctx, lli, checked)
		cancel()
		if err != nil {
			b.Fatal(err)
		}
		requirePerformanceValue(b, value, "INTEGER", "42")
	}
}

func BenchmarkPipelineSMT(b *testing.B) {
	checked := engine.AnalyzeTypes("proof.mk", "fn f(x:i64){x==0 || x/x==1}")
	opts := verify.Options{Function: "f", Prove: true}
	q, err := verify.Build(checked, opts)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("build", func(b *testing.B) {
		for b.Loop() {
			if _, err := verify.Build(checked, opts); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("script", func(b *testing.B) {
		for b.Loop() {
			q.Script()
		}
	})
	b.Run("z3_process", func(b *testing.B) {
		benchmarkZ3Process(b, q)
	})
}

func benchmarkZ3Process(b *testing.B, q verify.Query) {
	if _, err := exec.LookPath("z3"); err != nil {
		b.Skip(err)
	}
	for b.Loop() {
		ctx, cancel := context.WithTimeout(b.Context(), 10*time.Second)
		result, err := verify.Solve(ctx, q)
		cancel()
		if err != nil || result.Status != verify.Verified {
			b.Fatal(result, err)
		}
	}
}

func BenchmarkPipelineFilledReshape(b *testing.B) {
	base, ok := object.NewFilledTensor([]int{128, 64}, &object.Integer{Value: 3}, 8192)
	if !ok {
		b.Fatal("invalid fill")
	}
	var flat *object.Tensor
	for b.Loop() {
		flat, ok = base.Reshape([]int{8192})
	}
	if !ok || flat.Len() != 8192 {
		b.Fatal("invalid reshape")
	}
	value, _ := flat.At(-1)
	requirePerformanceValue(b, value, "INTEGER", "3")
}

func BenchmarkPipelineLoopScopes(b *testing.B) {
	for _, count := range []int{0, 1, 1000} {
		for _, tc := range []struct{ name, code string }{
			{"while", "let mut n=0;while n<%d{n+=1};n"},
			{"for", "let mut n=0;for i in range(%d){n+=1};n"},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, count), func(b *testing.B) {
				source := fmt.Sprintf(tc.code, count)
				program := lowerPerformance(b, checkPerformance(b, expandPerformance(b, parsePerformance(b, source))))
				var result object.Object
				for b.Loop() {
					result = evalPerformance(program)
				}
				requirePerformanceValue(b, result, "INTEGER", fmt.Sprint(count))
			})
		}
	}
}

func BenchmarkPipelineBitwise(b *testing.B) {
	for _, tc := range []struct{ width, kind string }{
		{"i64", "INTEGER"}, {"u8", "U8"}, {"u128", "U128"},
	} {
		source := "let mut x:" + tc.width + "=5; for i in range(128){x^=3;x|=2;x&=15;x<<=1;x>>=1};x"
		w := performanceWorkload{name: tc.width, source: source, kind: tc.kind, want: "7"}
		b.Run(tc.width, func(b *testing.B) { benchmarkPerformanceWorkload(b, w) })
	}
}
