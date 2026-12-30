package engine

import "testing"

func TestWideHashMapProjectionAndLength(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `let h={"a":1,"b":2}; h.len()`, "2")
		executeTypedWant(t, s, `{"a":1,"a":2}.len()`, "1")
		executeTypedWant(t, s, `let mut a={"a":1}; let old=a; a["b"]=2; (old.len(),a.len())`, "(1, 2)")
		if !typed {
			executeTypedWant(t, s, `{}.len()`, "0")
		}
	}
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, `let empty:HashMap<String,i64>={}; empty.len()`, "0")
	executeTypedWant(t, s, `let h:HashMap<u128,i64>={0:10,18446744073709551616:20}; (h.keys(),h.values())`, "([0, 18446744073709551616], [10, 20])")
	executeTypedWant(t, s, `h.len()`, "2")
}

func TestHashMapSetExample(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `let names={"main":(),"test":()}
			let active=names.merge({"app":()}).remove("test");
			(names.contains("test"),active.keys(),active.contains("test"))`, "(true, [app, main], false)")
	}
}
