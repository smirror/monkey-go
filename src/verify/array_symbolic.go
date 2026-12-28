package verify

import (
	"fmt"
	"monkey-go/src/types"
	"strings"
)

// A callback on an unknown-length sequence is a pair of unary SMT functions.
// Definitions made while translating the body must remain under the binder,
// including locals and intermediates from any expanded helper calls.
type callbackScope struct {
	prefix string
	lets   strings.Builder
	count  int
}

func (s *callbackScope) bind(name, value string) string {
	name = s.prefix + name
	fmt.Fprintf(&s.lets, "(let ((%s %s)) ", name, value)
	s.count++
	return name
}

func (s *callbackScope) body(value string) string {
	return s.lets.String() + value + strings.Repeat(")", s.count)
}

func (e *encoder) callbackFunctions(cb arrayCallback, element *types.Type) (term, error) {
	if e.callbackScope != nil {
		return term{}, unsupported(cb.node, "nested symbolic Array callback")
	}
	e.next++
	scope := &callbackScope{prefix: fmt.Sprintf("cb%d_", e.next)}
	arg := scope.prefix + "item"
	start := e.out.Len()
	e.callbackScope = scope
	v, err := cb.invoke(e, term{arg, "true", element})
	e.callbackScope = nil
	if err != nil {
		return term{}, err
	}
	// Global declarations for layouts and closed helpers are fine. An
	// auxiliary assertion or recursive definition depending on this local
	// binder would instead need its own parameterization (e.g. reverse).
	if strings.Contains(e.out.String()[start:], scope.prefix) {
		return term{}, unsupported(cb.node, "Array callback requires an element-dependent global definition")
	}
	params := app(arg, e.sort(element))
	value, safe := scope.prefix+"value", scope.prefix+"safe"
	fmt.Fprintf(&e.out, "(define-fun %s (%s) %s %s)\n", value, params, e.sort(v.typ), scope.body(v.value))
	fmt.Fprintf(&e.out, "(define-fun %s (%s) Bool %s)\n", safe, params, scope.body(v.safe))
	return term{value, safe, v.typ}, nil
}

func (e *encoder) symbolicArrayCallback(cb arrayCallback, r term) (term, error) {
	fn, err := e.callbackFunctions(cb, r.typ.Arguments()[0])
	if err != nil {
		return term{}, err
	}
	safe := e.everyItem(r, func(_, x string) string { return app(fn.safe, x) })
	out := term{e.placeholder(cb.result), all(r.safe, safe), cb.result}
	// These equations have a solution for every input, even on dead or
	// faulting paths. Never assert that a callback succeeds.
	rule := e.arrayEquation(cb, r, out, fn)
	out.safe = e.define("Bool", out.safe)
	fmt.Fprintf(&e.out, "(assert %s)\n", app("=>", out.safe, rule))
	return out, nil
}

// All operands here are already checked; building the pointwise formula
// cannot fail. Only the in-bounds domain participates.
func (e *encoder) everyItem(src term, body func(string, string) string) string {
	result, _ := e.quantifiedIndex(src.value, func(i string) (string, error) { return body(i, app("seq.nth", src.value, i)), nil })
	return result
}

func (e *encoder) arrayEquation(cb arrayCallback, src, out, fn term) string {
	if cb.filter {
		return e.filterEquation(src, out, fn)
	}
	items := e.everyItem(src, func(i, x string) string { return app("=", app("seq.nth", out.value, i), app(fn.value, x)) })
	rule := all(app("=", app("seq.len", out.value), app("seq.len", src.value)), items)
	if !types.Equal(src.typ, out.typ) {
		return rule
	}
	// Expose extensionality directly: sequence solvers need not derive it
	// from a quantified nth equality. Use SMT identity, not Monkey equality.
	unchanged := e.everyItem(src, func(_, x string) string { return app("=", app(fn.value, x), x) })
	return all(rule, app("=>", unchanged, app("=", out.value, src.value)))
}

// rank(i) counts the accepted elements strictly before i. The recurrence
// covers every input index, so no slot can be omitted, reordered or invented.
func (e *encoder) filterEquation(src, out, fn term) string {
	e.next++
	rank := fmt.Sprintf("rank%d", e.next)
	fmt.Fprintf(&e.out, "(declare-fun %s (Int) Int)\n", rank)
	n, m := app("seq.len", src.value), app("seq.len", out.value)
	steps := e.everyItem(src, func(i, x string) string {
		pos := app(rank, i)
		keep := app(fn.value, x)
		next := app("=", app(rank, app("+", i, "1")), app("+", pos, app("ite", keep, "1", "0")))
		copyItem := app("=>", keep, all(app("<", pos, m), app("=", app("seq.nth", out.value, pos), x)))
		return all(app("<=", "0", pos), app("<=", pos, i), next, copyItem)
	})
	// Redundant consequences expose the length and predicate invariants
	// directly, without asking the solver for induction over the rank.
	predicate := func(_, x string) string { return app(fn.value, x) }
	kept := e.everyItem(out, predicate)
	unchanged := app("=>", e.everyItem(src, predicate), app("=", out.value, src.value))
	// Expose the singleton case for model finding without rank induction.
	single := app("ite", app(fn.value, app("seq.nth", src.value, "0")), app("=", out.value, src.value), app("=", m, "0"))
	longer := all(unchanged, app("=", app(rank, "0"), "0"), app("=", app(rank, n), m), steps)
	return all(app("<=", m, n), kept, app("ite", app("=", n, "1"), single, longer))
}
