package synthesis

import (
	"context"
	"fmt"
	"time"

	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/lexer"
	"monkey-go/src/parser"
	"monkey-go/src/typecheck"
	"monkey-go/src/verify"
)

type Trial struct {
	Expression string
	verify.Assessment
}
type Request struct {
	Filename, Source, Function string
	Expressions                []string // nil selects bounded generation
	PerCandidate               time.Duration
}

// Prove checks the selected function, not merely an expression in isolation.
// The caller owns the shared deadline. A partial batch must not be confused
// with a completed search. There are no writes to the original submission.
func Prove(ctx context.Context, req Request) ([]Trial, error) {
	if _, ok := ctx.Deadline(); !ok || req.PerCandidate <= 0 {
		return nil, fmt.Errorf("positive per-candidate and overall deadlines required")
	}
	if len(req.Expressions) > 32 {
		return nil, fmt.Errorf("at most 32 candidates")
	}
	h, terms, err := req.prepare(ctx)
	if err != nil {
		return nil, err
	}
	var results []Trial
	for _, term := range terms {
		if err := ctx.Err(); err != nil {
			return results, err
		}
		result := req.check(ctx, h, term)
		results = append(results, Trial{term, result})
	}
	return results, ctx.Err()
}

func (req Request) prepare(ctx context.Context) (typecheck.TypedHole, []string, error) {
	r := engine.AnalyzeTypes(req.Filename, req.Source)
	if len(r.Holes) != 1 || !admissible(r, 1) {
		return typecheck.TypedHole{}, nil, fmt.Errorf("expected exactly one typed hole and no other errors")
	}
	h := r.Holes[0]
	if !inTarget(r, h, req.Function) {
		return h, nil, fmt.Errorf("hole must be inside the selected function body")
	}
	if len(req.Expressions) > 0 {
		return h, req.Expressions, nil
	}
	terms := Candidates(r, h, 32, func(source string) *typecheck.Result {
		if ctx.Err() != nil {
			return &typecheck.Result{}
		}
		return engine.AnalyzeTypes(req.Filename, source)
	})
	return h, terms.Expressions, ctx.Err()
}

func inTarget(r *typecheck.Result, h typecheck.TypedHole, name string) bool {
	// Match the verifier's final visible binding, not an earlier declaration
	// that happens to have the same spelling.
	target, ok := r.Analysis.Next.Lookup(name)
	if !ok {
		return false
	}
	for _, st := range r.Analysis.Program.Statements {
		decl, ok := st.(*ast.LetStatement)
		if !ok || r.Analysis.Declarations[decl.Name] != target.ID {
			continue
		}
		fn, ok := decl.Value.(*ast.FunctionLiteral)
		if !ok {
			continue
		}
		return containsHole(fn, h)
	}
	return false
}

func containsHole(fn *ast.FunctionLiteral, h typecheck.TypedHole) bool {
	span := fn.Body.Span()
	if span.Source != h.Span.Source {
		return false
	}
	return span.Start.Offset <= h.Span.Start.Offset && h.Span.End.Offset <= span.End.Offset
}

func (req Request) check(parent context.Context, h typecheck.TypedHole, term string) verify.Assessment {
	ctx, cancel := context.WithTimeout(parent, req.PerCandidate)
	defer cancel()
	if !singleExpression(term) {
		return verify.Assessment{Status: verify.Unsupported, Detail: "expected one expression (up to 4096 bytes)"}
	}
	src, ok := Replace(req.Source, h, term)
	if !ok {
		return verify.Assessment{Status: verify.Unsupported, Detail: "not a direct source hole"}
	}
	r := engine.AnalyzeTypes(req.Filename, src)
	if len(r.Diagnostics) > 0 {
		return verify.Assessment{Status: verify.Unsupported, Detail: r.Diagnostics[0].Message}
	}
	return verify.Assess(ctx, r, verify.Options{Function: req.Function})
}

func singleExpression(source string) bool {
	if len(source) > 4096 {
		return false
	}
	p := parser.New(lexer.New(source))
	prog := p.ParseProgram()
	if len(p.Diagnostics()) != 0 || len(prog.Statements) != 1 {
		return false
	}
	_, ok := prog.Statements[0].(*ast.ExpressionStatement)
	return ok
}
