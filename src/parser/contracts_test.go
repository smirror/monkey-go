package parser

// Design experiment (#561). Only this test entry point accepts inline clauses.
// Production ParseProgram and the execution engines retain their current grammar.
import (
	"context"
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/verify"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

type contractDraft struct {
	name                    string
	header                  callableHeader
	requires, ensures, body *ast.BlockStatement
	result                  *ast.Identifier
}

func parseDraft(source string) (contractDraft, error) {
	p := New(lexer.NewWithFilename("draft.mk", source))
	var c contractDraft
	if err := c.signature(p); err != nil {
		return c, err
	}
	if clauseAhead(p, "requires") {
		p.nextToken()
		c.requires = conditionBody(p, "requires")
	}
	if clauseAhead(p, "ensures") {
		c.result = c.resultBinder(p)
		c.ensures = conditionBody(p, "ensures")
	}
	if p.peekTokenIs(token.IDENT) {
		return c, fmt.Errorf("duplicate, misplaced or unknown clause %s", p.peekToken.Literal)
	}
	c.body = p.parseCallableBody()
	if len(p.Diagnostics()) != 0 || !p.peekTokenIs(token.EOF) {
		return c, fmt.Errorf("invalid contract or trailing input: %v", p.Errors())
	}
	return c, nil
}

func (c *contractDraft) signature(p *Parser) error {
	if !p.curTokenIs(token.FUNCTION) || !p.expectPeek(token.IDENT) {
		return fmt.Errorf("expected named function")
	}
	c.name = p.curToken.Literal
	header, ok := p.parseCallableHeader(token.FUNCTION)
	if !ok || !explicitSignature(header) {
		return fmt.Errorf("expected explicit monomorphic signature")
	}
	c.header = header
	return nil
}

func explicitSignature(header callableHeader) bool {
	if header.result == nil || len(header.typeParams) != 0 {
		return false
	}
	for _, param := range header.params {
		if param.Mutable || param.ByName {
			return false
		}
		if param.Annotation == nil {
			return false
		}
	}
	return true
}

func clauseAhead(p *Parser, name string) bool {
	return p.peekTokenIs(token.IDENT) && p.peekToken.Literal == name
}

func (c contractDraft) resultBinder(p *Parser) *ast.Identifier {
	p.nextToken()
	if !p.expectPeek(token.LPAREN) || !p.expectPeek(token.IDENT) {
		p.addError("expected ensures(result) binder", p.curToken)
		return nil
	}
	result := identifier(p.curToken)
	result.Annotation = c.header.result
	for _, param := range c.header.params {
		if param.Value == result.Value {
			p.addError("result shadows argument "+param.Value, p.curToken)
		}
	}
	if !p.expectPeek(token.RPAREN) {
		p.addError("expected a single result binder", p.curToken)
	}
	return result
}

func conditionBody(p *Parser, name string) *ast.BlockStatement {
	at := p.curToken
	body := p.parseCallableBody()
	if !pureCondition(body) {
		p.addError(name+" expects one pure expression", at)
	}
	return body
}

func pureCondition(block *ast.BlockStatement) bool {
	if block == nil || len(block.Statements) != 1 {
		return false
	}
	expr, ok := block.Statements[0].(*ast.ExpressionStatement)
	return ok && pureFormula(expr.Expression)
}

func pureFormula(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.Boolean:
		return true
	case *ast.InfixExpression:
		return pureFormula(n.Left) && pureFormula(n.Right)
	case *ast.PrefixExpression:
		return pureFormula(n.Right)
	}
	return false
}

// Use separate binders so resolution cannot confuse the body and its
// predicates. The dollar-prefixed predicate names cannot be spelled in source.
func (c contractDraft) declaration(name string, block *ast.BlockStatement) ast.Statement {
	fn := &ast.FunctionLiteral{Token: token.Token{Type: token.FUNCTION, Literal: "fn"}, Body: block}
	for _, param := range c.header.params {
		binder := *param
		fn.Parameters = append(fn.Parameters, &binder)
	}
	if name == c.name {
		fn.ReturnType = c.header.result
	}
	if block == c.ensures {
		fn.Parameters = append(fn.Parameters, c.result)
	}
	return &ast.LetStatement{Name: identifier(token.Token{Type: token.IDENT, Literal: name}), Value: fn}
}

func (c contractDraft) query(opts verify.Options) (verify.Query, error) {
	opts.Function = c.name
	program := &ast.Program{Statements: []ast.Statement{c.declaration(c.name, c.body)}}
	if c.requires != nil && opts.Requires != "" {
		return verify.Query{}, fmt.Errorf("duplicate --requires")
	}
	if c.ensures != nil && opts.Ensures != "" {
		return verify.Query{}, fmt.Errorf("duplicate --ensures")
	}
	if c.requires != nil {
		opts.Requires = "$pre"
		program.Statements = append(program.Statements, c.declaration(opts.Requires, c.requires))
	}
	if c.ensures != nil {
		opts.Ensures = "$post"
		program.Statements = append(program.Statements, c.declaration(opts.Ensures, c.ensures))
	}
	checked := typecheck.Check(program, nil)
	if len(checked.Diagnostics) > 0 {
		return verify.Query{}, fmt.Errorf("%s", checked.Diagnostics[0].Message)
	}
	return verify.Build(checked, opts)
}

const incrementDraft = `fn inc(x: i64) -> i64
    requires { x < 9223372036854775807 }
    ensures(r) { r - 1 == x }
{ x + 1 }`

// Canonical layout for the single-expression fixtures, without comments.
func (c contractDraft) formatted() string {
	var params []string
	for _, p := range c.header.params {
		params = append(params, p.ParameterString())
	}
	var out strings.Builder
	fmt.Fprintf(&out, "fn %s(%s) -> %s\n", c.name, strings.Join(params, ", "), c.header.result)
	if c.requires != nil {
		fmt.Fprintf(&out, "    requires { %s }\n", c.requires)
	}
	if c.ensures != nil {
		fmt.Fprintf(&out, "    ensures(%s) { %s }\n", c.result, c.ensures)
	}
	fmt.Fprintf(&out, "{ %s }", c.body)
	return out.String()
}

func draftQuery(t *testing.T, source string) verify.Query {
	t.Helper()
	c, err := parseDraft(source)
	if err != nil {
		t.Fatal(err)
	}
	q, err := c.query(verify.Options{})
	if err != nil {
		t.Fatal(err)
	}
	layout := c.formatted()
	again, err := parseDraft(layout)
	if err != nil || again.formatted() != layout {
		t.Fatalf("unstable draft layout %q: %v", layout, err)
	}
	reparsed, err := again.query(verify.Options{})
	if err != nil || reparsed.Script() != q.Script() {
		t.Fatalf("layout changed query %q: %v", layout, err)
	}
	return q
}

func externalQuery(t *testing.T, source string, opts verify.Options) verify.Query {
	t.Helper()
	p := New(lexer.New(source))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatal(p.Errors())
	}
	q, err := verify.Build(typecheck.Check(program, nil), opts)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestDraftContractMatchesExternal(t *testing.T) {
	const fits = "x < 9223372036854775807"
	const exact = "r - 1 == x"
	for _, tc := range []struct {
		name, pre, post string
		want            verify.Status
	}{
		{"increment", fits, exact, verify.Verified},
		{"unbounded", "", exact, verify.Failed},
		{"invalidResult", fits, "r == x", verify.Failed},
		{"unsafePre", "1 / x == 1", exact, verify.Failed},
		{"unsafePost", fits, "1 / (r - r) == 1", verify.Failed},
		{"emptyDomain", "false", "false", verify.Verified},
		{"trivialPost", fits, "true", verify.Verified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := verify.Options{Function: "inc", Ensures: "exact"}
			external := "fn inc(x:i64)->i64{x+1}\nfn exact(x:i64,r:i64)->Bool{" + tc.post + "}"
			draft := "fn inc(x:i64)->i64 "
			if tc.pre != "" {
				opts.Requires = "fits"
				external += "\nfn fits(x:i64)->Bool{" + tc.pre + "}"
				draft += "requires{" + tc.pre + "}"
			}
			draft += "ensures(r){" + tc.post + "}{x+1}"
			got, want := draftQuery(t, draft), externalQuery(t, external, opts)
			if got.Script() != want.Script() {
				t.Fatal(got.Script(), want.Script())
			}
			if tc.name == "increment" && draftQuery(t, incrementDraft).Script() != got.Script() {
				t.Fatal("layout changed query")
			}
			t.Run("Z3", func(t *testing.T) { checkDraftStatus(t, got, tc.want) })
		})
	}
}

func checkDraftStatus(t *testing.T, q verify.Query, want verify.Status) {
	t.Helper()
	if _, err := exec.LookPath("z3"); err != nil && os.Getenv("MONKEY_REQUIRE_Z3") != "1" {
		t.Skip("optional Z3 unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r, err := verify.Solve(ctx, q)
	if err != nil || r.Status != want {
		t.Fatalf("want %s, got %+v: %v", want, r, err)
	}
	t.Log(r.Status, r.Counterexample)
}

// Run these probes only after verifying safety of the predicates. A
// counterexample to !pre is an input in the domain. A universally true post
// over arbitrary argument/result pairs cannot constrain the implementation.
func TestDraftContractFeasibility(t *testing.T) {
	for _, tc := range []struct {
		name, predicate string
		want            verify.Status
	}{
		{"empty", "fn probe(x:i64)->Bool { !false }", verify.Verified},
		{"inhabited", "fn probe(x:i64)->Bool { !(x < 9223372036854775807) }", verify.Failed},
		{"unconstrained", "fn probe(x:i64,r:i64)->Bool { true }", verify.Verified},
		{"constrained", "fn probe(x:i64,r:i64)->Bool { r == x }", verify.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := externalQuery(t, tc.predicate, verify.Options{Function: "probe", Prove: true})
			checkDraftStatus(t, q, tc.want)
		})
	}
}

func draftError(source string) error {
	c, err := parseDraft(source)
	if err != nil {
		return err
	}
	_, err = c.query(verify.Options{})
	return err
}

func TestDraftContractDiagnostics(t *testing.T) {
	for _, tc := range []struct{ clause, message string }{
		{"requires { x }", "Bool"},
		{"ensures(r){r}", "Bool"},
		{"ensures(x){true}", "shadows"},
		{"requires { r == x } ensures(r){true}", "identifier not found: r"},
		{"ensures(r){true} requires{true}", "misplaced"},
		{"requires{true} requires{true}", "duplicate"},
		{"ensures(r){true} ensures(s){true}", "duplicate"},
		{"ensures {true}", "binder"},
		{"ensures(r,s){true}", "single result binder"},
		{"requires{print(x)}", "pure"},
		{"requires{true;false}", "pure"},
	} {
		err := draftError("fn f(x:i64)->i64 " + tc.clause + " { x }")
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: %v", tc.clause, err)
		}
	}
}

func TestDraftContractDuplicateFlags(t *testing.T) {
	c, err := parseDraft(incrementDraft)
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []verify.Options{{Requires: "p"}, {Ensures: "q"}} {
		if _, err = c.query(opts); err == nil || !strings.Contains(err.Error(), "duplicate --") {
			t.Fatal(err)
		}
	}
}

func TestDraftContractScope(t *testing.T) {
	const old = "fn requires(ensures:i64)->i64 { ensures }"
	if draftQuery(t, old).Script() != externalQuery(t, old, verify.Options{Function: "requires"}).Script() {
		t.Fatal("identifier changed")
	}
	for _, s := range []string{
		"fn f(x)->i64 requires{true}{x}",
		"fn f(lazy x:i64)->i64 requires{true}{x}",
		"fn f(mut x:i64)->i64 requires{true}{x}",
		"fn f[T](x:T)->T requires{true}{x}",
		"fn f(x:i64)->i64 ensures(r){true}{r}",
		"fn f(x:i64)->i64 requires{true}{x} fn g(){1}",
	} {
		if draftError(s) == nil {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestDraftContractRejectedByOrdinaryParser(t *testing.T) {
	p := New(lexer.New(incrementDraft))
	p.ParseProgram()
	if len(p.Errors()) == 0 {
		t.Fatal("production parser silently ignored contracts")
	}
}
