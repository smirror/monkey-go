package dependent

import (
	"bytes"
	"math"
	"monkey-go/src/bytecode"
	"monkey-go/src/compiler"
	"monkey-go/src/engine"
	"monkey-go/src/vm"
	"strings"
	"testing"
)

func erase(t testing.TB, defs []Pi, main Block) string {
	t.Helper()
	source, err := Erase(defs, main)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func reject(t *testing.T, defs []Pi, main Block, want string) {
	t.Helper()
	source, err := Erase(defs, main)
	if source != "" || err == nil {
		t.Fatalf("unexpected erasure %q, %v", source, err)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func runBoth(t *testing.T, source, want string) *bytecode.Program {
	t.Helper()
	program, d := compiler.Compile(engine.AnalyzeTypes("erased.mk", source))
	if len(d) != 0 {
		t.Fatalf("%s\n%v", source, d)
	}
	actual := vm.Run(program)
	interp := engine.NewSession(engine.Options{Typed: true}).Execute("erased.mk", source)
	if len(actual.Diagnostics)+len(interp.Diagnostics) != 0 {
		t.Fatal(actual.Diagnostics, interp.Diagnostics)
	}
	if actual.Value.Inspect() != want || interp.Value.Inspect() != want {
		t.Fatalf("VM %s, interpreter %s, want %s", actual.Value.Inspect(), interp.Value.Inspect(), want)
	}
	return program
}

func workload(x, y Literal) ([]Pi, Block) {
	return []Pi{Append(), Filter()}, Block{Steps: []Step{x, y,
		Call{Function: 0, Args: []int{0, 1}}, Call{Function: 1, Args: []int{2}},
	}, Return: 3}
}

func TestAppendFilter(t *testing.T) {
	for _, tc := range []struct {
		x, y             Literal
		joined, filtered string
	}{
		{Literal{}, Literal{}, "[]", "(0, [])"},
		{Literal{-1, 2}, Literal{0, 4}, "[-1, 2, 0, 4]", "(2, [2, 4])"},
		{Literal{-3, 0}, Literal{-2, -4}, "[-3, 0, -2, -4]", "(0, [])"},
		{Literal{1, 1}, Literal{3, 2}, "[1, 1, 3, 2]", "(4, [1, 1, 3, 2])"},
		{Literal{}, Literal{math.MinInt64, 5}, "[-9223372036854775808, 5]", "(1, [5])"},
	} {
		defs, main := workload(tc.x, tc.y)
		p := runBoth(t, erase(t, defs, main), tc.filtered)
		if len(p.Functions) != 2 {
			t.Fatal("expected two erased functions")
		}
		if p.Functions[0].Arity != 2 || p.Functions[1].Arity != 1 {
			t.Fatal("runtime index parameter")
		}
		main.Return = 2
		runBoth(t, erase(t, defs, main), tc.joined)
	}
}

func sameLength() Pi {
	return Pi{Binders: 1, Inputs: []Index{Var(0), Var(0)}, Result: Family{Length: Var(0)}, Body: Block{Return: 0}}
}

func TestApplicationAndProjection(t *testing.T) {
	defs, main := workload(Literal{-1, 2}, Literal{5})
	defs = append(defs, sameLength())
	main.Steps = append(main.Steps, Literal{1, 2, 3}, Call{Function: 2, Args: []int{2, 4}})
	main.Return = 5
	runBoth(t, erase(t, defs, main), "[-1, 2, 5]")
	main.Steps[4] = Literal{1, 2}
	reject(t, defs, main, "expected 2, got 3")
	main.Steps[4] = Open{3}
	reject(t, defs, main, "length mismatch")
	main.Steps[5] = Call{Function: 2, Args: []int{4, 4}}
	runBoth(t, erase(t, defs, main), "[2, 5]")
	// Independent packages cannot share witnesses, even at equal inputs.
	main.Steps = append(main.Steps, Call{Function: 1, Args: []int{2}}, Open{6}, Call{Function: 2, Args: []int{4, 7}})
	reject(t, defs, main, "length mismatch")
}

func TestExplicitIndices(t *testing.T) {
	n := Add(Nat(1), Var(0))
	fn := Pi{Binders: 1, Inputs: []Index{n}, Result: Family{Length: n}, Body: Block{Return: 0}}
	call := Call{Args: []int{0}}
	main := Block{Steps: []Step{Literal{1, 2, 3}, call}, Return: 1}
	reject(t, []Pi{fn}, main, "cannot infer")
	call.Indices = []Index{Add(Nat(1), Nat(1))}
	main.Steps[1] = call
	runBoth(t, erase(t, []Pi{fn}, main), "[1, 2, 3]")
	call.Indices = []Index{Nat(3)}
	main.Steps[1] = call
	reject(t, []Pi{fn}, main, "expected 4, got 3")
}

func TestRejectBadDefinitions(t *testing.T) {
	badAppend := Append()
	badAppend.Body.Return = 0
	badWitness := Filter()
	badWitness.Body.Steps[1] = Pack{0, 1, Var(1)}
	wrongFamily := Filter()
	wrongFamily.Result.Length = Var(0)
	missingPair := Filter()
	missingPair.Body.Return = 1
	unbound := Append()
	unbound.Result.Length = Var(2)
	for _, tc := range []struct {
		fn   Pi
		want string
	}{
		{badAppend, "length mismatch"}, {badWitness, "length mismatch"}, {wrongFamily, "length mismatch"},
		{missingPair, "Sigma vs Vec"}, {unbound, "unbound Nat"},
	} {
		reject(t, []Pi{tc.fn}, Block{Steps: []Step{Literal{}}}, tc.want)
	}
}

func TestNormalizationBoundary(t *testing.T) {
	large := Nat(1)
	for range 13 {
		large = Add(large, large)
	}
	for _, tc := range []struct {
		idx  Index
		want string
	}{
		{Nat(-1), "negative length"}, {Add(Nat(math.MaxInt64), Nat(1)), "overflow"},
		{large, "index too large"}, {Add(Nat(0), Apply("loop", Nat(0))), "call loop"},
		{Apply("divideByZero", Nat(0)), "not a total"}, {Apply("add", Nat(2)), "not a total"},
	} {
		fn := Append()
		fn.Result.Length = tc.idx
		reject(t, []Pi{fn}, Block{}, tc.want)
	}
}

func TestDefinitionOrLemma(t *testing.T) {
	n := Var(0)
	fn := Pi{Binders: 1, Inputs: []Index{n}, Result: Family{Length: n},
		Body: Block{Steps: []Step{Literal{}, Call{Function: 0, Args: []int{1, 0}}}, Return: 2}}
	main := Block{Steps: []Step{Literal{1, 2}, Call{Function: 1, Args: []int{0}}}, Return: 1}
	// 0 + n computes definitionally, n + 0 is stuck under the binder.
	runBoth(t, erase(t, []Pi{Append(), fn}, main), "[1, 2]")
	fn.Body.Steps[1] = Call{Function: 0, Args: []int{0, 1}}
	reject(t, []Pi{Append(), fn}, main, "expected n0, got (n0+0)")
	fn.Result.Length = Add(n, Nat(0))
	plain := erase(t, []Pi{Append(), fn}, main)
	fn.Result.Length = n
	rule := Rewrite{Input: 2, Proof: Lemma{Add(n, Nat(0)), n}, At: n}
	fn.Body.Steps = append(fn.Body.Steps, rule)
	fn.Body.Return = 3
	proved := erase(t, []Pi{Append(), fn}, main)
	if proved != plain {
		t.Fatal("rewrite changed executable source")
	}
	before := runBoth(t, plain, "[1, 2]")
	after := runBoth(t, proved, "[1, 2]")
	if !bytes.Equal(before.Code, after.Code) {
		t.Fatal("proof changed bytecode")
	}
	rule.At = Nat(0)
	fn.Body.Steps[2] = rule
	reject(t, []Pi{Append(), fn}, main, "length mismatch")
}

func TestFalseLemmas(t *testing.T) {
	n := Var(0)
	for _, tc := range []struct {
		right Index
		want  string
	}{
		{Nat(1), "induction base"}, {Nat(0), "induction step"}, {Add(n, n), "induction step"},
		{Apply("partial", n), "not a total"},
	} {
		step := Rewrite{Input: 0, Proof: Lemma{n, tc.right}, At: Nat(0)}
		reject(t, nil, Block{Steps: []Step{Literal{}, step}, Return: 1}, tc.want)
	}
}

func TestFoldNeedsAnInvariant(t *testing.T) {
	fn := Append()
	// Discarding either operand breaks a distinct induction obligation,
	// even when the caller also changes the declared return type to match.
	for _, tc := range []struct {
		idx  Index
		want string
	}{
		{Var(1), "initial length"}, {Var(0), "push length"},
	} {
		fn.Result.Length = tc.idx
		fn.Body.Steps[0] = PushFold{0, 1, tc.idx}
		reject(t, []Pi{fn}, Block{}, tc.want)
	}
}

func TestOpenWitness(t *testing.T) {
	// The payload of Sigma k.Vec(1+k) can be passed to a function that
	// requires an explicit k, but k must not escape the opening block.
	length := Add(Nat(1), Var(0))
	producer := Pi{Result: Family{Sigma: true, Length: length},
		Body: Block{Steps: []Step{Literal{3}, Literal{2, 3}, Pack{0, 1, length}}, Return: 2}}
	consumer := Pi{Binders: 1, Inputs: []Index{length}, Result: Family{Length: length}, Body: Block{Return: 0}}
	main := Block{Steps: []Step{Call{}, Open{0}, Call{Function: 1, Args: []int{1}, Indices: []Index{Var(0)}}}, Return: 2}
	defs := []Pi{producer, consumer}
	runBoth(t, erase(t, defs, main), "[2, 3]")
	escape := Pi{Result: Family{Length: length}, Body: main}
	reject(t, append(defs, escape), main, "unbound Nat")
	main.Steps[2] = Call{Function: 1, Args: []int{1}, Indices: []Index{Nat(1)}}
	reject(t, defs, main, "length mismatch")
	reject(t, nil, Block{Steps: []Step{Literal{1}, Literal{}, Pack{0, 1, Var(0)}}}, "length mismatch")
}

func TestRejectInvalidElimination(t *testing.T) {
	defs, main := workload(Literal{}, Literal{})
	for _, tc := range []struct {
		step Step
		want string
	}{
		{Open{2}, "expected Sigma"},
		{Call{Function: 1, Args: []int{3}}, "expected Vec"},
		{Call{Function: 1, Args: []int{4}}, "unbound slot"},
		{Call{Function: 0, Args: []int{1}}, "vector arity"},
		{Call{Function: 0, Args: []int{0, 1}, Indices: []Index{Nat(0)}}, "Nat arity"},
		{Call{Function: 0, Args: []int{0, 1}, Indices: []Index{Nat(0), Apply("loop", Nat(0))}}, "not a total"},
	} {
		bad := Block{Steps: append(main.Steps, tc.step), Return: 4}
		reject(t, defs, bad, tc.want)
	}
	self := Append()
	self.Body.Steps[0] = Call{Function: 0, Args: []int{0, 1}}
	reject(t, []Pi{self}, main, "unknown function")
}
