// Package synthesis searches a bounded fragment of expressions. It does not
// evaluate the program or claim that a type-correct term satisfies a contract.
package synthesis

import (
	"iter"
	"slices"
	"strings"

	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

const (
	maxLocals  = 24
	maxTrials  = 64
	maxResults = 32
)

type Search struct {
	Expressions []string
	Truncated   bool
}

// Replace requires a current, direct source occurrence. Parenthesize an
// expression when substituting it so that neighboring operators cannot bind it.
func Replace(source string, h typecheck.TypedHole, expression string) (string, bool) {
	if h.Span.Source == nil || h.Span.Source.Text != source {
		return "", false
	}
	a, b := h.Span.Start.Offset, h.Span.End.Offset
	if a < 0 || b > len(source) {
		return "", false
	}
	if b <= a || source[a:b] != "?"+h.Name {
		return "", false
	}
	return source[:a] + "(" + expression + ")" + source[b:], true
}

// Candidates visits leaves before one-operation terms. The checker callback
// must create a fresh analysis for each trial: no unifier, module state or
// inferred bindings are ever committed to the editor session.
func Candidates(r *typecheck.Result, h typecheck.TypedHole, limit int, check func(string) *typecheck.Result) Search {
	if h.Expected == nil || h.Span.Source == nil {
		return Search{}
	}
	if r.Analysis == nil {
		return Search{}
	}
	vars, clipped := locals(r, h)
	out := Search{Truncated: clipped}
	out.collect(expressions(vars, h.Expected), min(limit, maxResults), func(term string) bool {
		src, ok := Replace(h.Span.Source.Text, h, term)
		return ok && admissible(check(src), len(r.Holes)-1)
	})
	return out
}

// Only report truncation if there is another term beyond the budget.
func (s *Search) collect(terms iter.Seq[string], limit int, accept func(string) bool) {
	trials := 0
	for term := range terms {
		if len(s.Expressions) >= limit || trials >= maxTrials {
			s.Truncated = true
			return
		}
		trials++
		if accept(term) {
			s.Expressions = append(s.Expressions, term)
		}
	}
}

func admissible(r *typecheck.Result, remaining int) bool {
	if len(r.Holes) != remaining || len(r.Diagnostics) != remaining {
		return false
	}
	for _, d := range r.Diagnostics {
		if !strings.HasPrefix(d.Message, "typed hole ?") {
			return false
		}
	}
	return remaining > 0 || r.Next != nil
}

// A by-name read can perform arbitrary effects. Never synthesize
// calls, captures of delayed arguments or accesses to module fields.
func eagerLocal(a *semantic.Analysis, v typecheck.HoleBinding) bool {
	b, ok := a.Bindings[v.ID]
	if !ok || v.Type == nil {
		return false
	}
	switch b.Kind {
	case semantic.ParameterBinding, semantic.PatternBinding, semantic.IterationBinding, semantic.LocalBinding:
		return !b.ByName
	}
	return false
}

func locals(r *typecheck.Result, h typecheck.TypedHole) ([]typecheck.HoleBinding, bool) {
	var vars []typecheck.HoleBinding
	for _, v := range h.Scope {
		if !eagerLocal(r.Analysis, v) {
			continue
		}
		if len(vars) == maxLocals {
			return vars, true
		}
		vars = append(vars, v)
	}
	slices.SortFunc(vars, func(a, b typecheck.HoleBinding) int { return strings.Compare(a.Name, b.Name) })
	return vars, false
}

func names(vars []typecheck.HoleBinding, t *types.Type) []string {
	var result []string
	for _, v := range vars {
		if types.Equal(v.Type, t) {
			result = append(result, v.Name)
		}
	}
	return result
}

// No recursive expansion: even a recursive enum gets just a single layer.
// Generate lazily so both budgets can stop a Cartesian product early.
func expressions(vars []typecheck.HoleBinding, t *types.Type) iter.Seq[string] {
	return func(yield func(string) bool) {
		leaves := names(vars, t)
		for _, name := range leaves {
			if !yield(name) {
				return
			}
		}
		switch t.Kind() {
		case types.Integer:
			arithmetic(leaves, yield)
		case types.Enum:
			constructors(vars, t, yield)
		}
	}
}

func pairs(left, right []string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, x := range left {
			for _, y := range right {
				if !yield(x, y) {
					return
				}
			}
		}
	}
}

func arithmetic(leaves []string, yield func(string) bool) {
	for a, b := range pairs(leaves, leaves) {
		for _, op := range []string{" + ", " - ", " * "} {
			if !yield(a + op + b) {
				return
			}
		}
	}
}

func constructors(vars []typecheck.HoleBinding, t *types.Type, yield func(string) bool) {
	variants := t.Variants()
	slices.SortStableFunc(variants, func(a, b types.Variant) int { return len(a.Payload) - len(b.Payload) })
	for _, v := range variants {
		if !emitVariant(vars, t.EnumName()+"."+v.Name, v.Payload, yield) {
			return
		}
	}
}

func emitVariant(vars []typecheck.HoleBinding, name string, payload []*types.Type, yield func(string) bool) bool {
	switch len(payload) {
	case 0:
		return yield(name)
	case 1, 2:
		for args := range arguments(vars, payload) {
			if !yield(name + "(" + args + ")") {
				return false
			}
		}
	}
	return true
}

func arguments(vars []typecheck.HoleBinding, payload []*types.Type) iter.Seq[string] {
	left := names(vars, payload[0])
	if len(payload) == 1 {
		return slices.Values(left)
	}
	right := names(vars, payload[1])
	return func(yield func(string) bool) {
		for x, y := range pairs(left, right) {
			if !yield(x + ", " + y) {
				return
			}
		}
	}
}
