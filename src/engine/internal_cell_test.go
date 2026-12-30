package engine

import "testing"

// Lexical cells belong to closure environments, not to a public Ref value.
func TestClosureStateWithoutRef(t *testing.T) {
	for _, typed := range []bool{false, true} {
		s := NewSession(Options{Typed: typed})
		executeTypedWant(t, s, `fn counter(){let mut n=0; fn(){n+=1;n}};let next=counter();let alias=next;let independent=counter();(next(),alias(),independent(),next())`, "(1, 2, 1, 3)")
		executeTypedWant(t, s, `let callbacks=[next,alias];callbacks.get(0).unwrapOr(next)()`, "4")
		executeTypedWant(t, s, `next()`, "5")
	}
}
