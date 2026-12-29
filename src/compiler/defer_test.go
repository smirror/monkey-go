package compiler

import (
	"monkey-go/src/bytecode"
	"slices"
	"testing"
)

func TestDeferInvocationLowering(t *testing.T) {
	p := compileCalls(t, `fn next(){1}
fn consume<T>(lazy x:T){print(x)}
struct P{x:i64}; method P.show(self){print(self.x)}
fn f(){
  defer print(next());
  defer some(()).unwrapOr(());
  defer consume<i64>(next());
  defer P{x:next()}.show();
  defer { print(next()) };
  defer print(if true { defer print(0); 1 } else { 2 });
  ()
}`)
	got := deferredOperations(t, p)
	want := []string{"enter", "print", "member", "consume", "show", "<anonymous>", "enter", "print", "leave", "print", "leave"}
	if !slices.Equal(got, want) {
		t.Fatalf("defer operations %v, want %v", got, want)
	}
	if !slices.ContainsFunc(p.Functions, func(fn bytecode.Function) bool { return fn.Thunk }) {
		t.Fatal("missing lazy argument thunk")
	}
}

func deferredOperations(t *testing.T, p *bytecode.Program) []string {
	t.Helper()
	var got []string
	for pc := 0; pc < len(p.Spans); pc++ {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil {
			t.Fatal(err)
		}
		switch inst.Op {
		case bytecode.OpDeferEnter:
			got = append(got, "enter")
		case bytecode.OpDeferLeave:
			got = append(got, "leave")
		case bytecode.OpDefer:
			got = append(got, deferredTarget(t, p, pc+1))
		}
	}
	return got
}

func deferredTarget(t *testing.T, p *bytecode.Program, pc int) string {
	t.Helper()
	next, err := bytecode.Decode(p.Code, pc)
	if err != nil {
		t.Fatal(err)
	}
	switch next.Op {
	case bytecode.CollectionMember:
		return "member"
	case bytecode.Print:
		return "print"
	default:
		return p.CallNames[pc]
	}
}

func TestDeferLoopTransferDepth(t *testing.T) {
	p := compileCalls(t, `fn f(){
  defer print(0);
  outer: for i in range(3) {
    defer print(i);
    while true {
      defer print(2);
      match i { 0 => { defer print(3); continue outer }, 1 => { break }, _ => { break outer } }
    }
  }
}`)
	var got []int
	leaves := 0
	for pc := 0; pc < len(p.Spans); pc++ {
		inst, err := bytecode.Decode(p.Code, pc)
		if err != nil {
			t.Fatal(err)
		}
		if inst.Op == bytecode.OpDeferLeave {
			leaves++
			continue
		}
		if inst.Op == bytecode.LoopReset {
			got = append(got, leaves)
		}
		leaves = 0
	}
	if want := []int{3, 1, 2}; !slices.Equal(got, want) {
		t.Fatalf("scope exits %v, want %v", got, want)
	}
}

func TestDeferNonReturningCallee(t *testing.T) {
	compileCalls(t, `fn f(b:Bool)->i64 { defer (if b { return 1 } else { return 2 })(); 3 }`)
}
