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
			next, err := bytecode.Decode(p.Code, pc+1)
			if err != nil {
				t.Fatal(err)
			}
			switch next.Op {
			case bytecode.CollectionMember:
				got = append(got, "member")
			case bytecode.Print:
				got = append(got, "print")
			default:
				got = append(got, p.CallNames[pc+1])
			}
		}
	}
	want := []string{"enter", "print", "member", "consume", "show", "<anonymous>", "enter", "print", "leave", "print", "leave"}
	if !slices.Equal(got, want) {
		t.Fatalf("defer operations %v, want %v", got, want)
	}
	if !slices.ContainsFunc(p.Functions, func(fn bytecode.Function) bool { return fn.Thunk }) {
		t.Fatal("missing lazy argument thunk")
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
