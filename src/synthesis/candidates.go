// Package synthesis searches a bounded fragment of expressions. It does not
// evaluate the program or claim that a type-correct term satisfies a contract.
package synthesis

import (
	"slices"
	"strings"

	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

type Search struct {
	Expressions []string
	Truncated   bool
}

// Replace requires a current, direct source occurrence. Parenthesize an
// expression when substituting it so that neighboring operators cannot bind it.
func Replace(source string, h typecheck.TypedHole, expression string) (string, bool) {
	a, b := h.Span.Start.Offset, h.Span.End.Offset
	if h.Span.Source == nil || h.Span.Source.Text != source || a < 0 || b > len(source) || b <= a || source[a:b] != "?"+h.Name {
		return "", false
	}
	return source[:a] + "(" + expression + ")" + source[b:], true
}

// Candidates visits leaves before one-operation terms. The checker callback
// must create a fresh analysis for each trial: no unifier, module state or
// inferred bindings are ever committed to the editor session.
func Candidates(r *typecheck.Result, h typecheck.TypedHole, limit int, check func(string) *typecheck.Result) Search {
	if h.Expected == nil || r.Analysis == nil || h.Span.Source == nil {
		return Search{}
	}
	vars, clipped := locals(r, h)
	terms := expressions(vars, h.Expected)
	out := Search{Truncated: clipped}
	limit = min(limit, 32)
	for i, term := range terms {
		if len(out.Expressions) >= limit || i >= 64 {
			out.Truncated = true
			break
		}
		src, ok := Replace(h.Span.Source.Text, h, term)
		if ok && admissible(check(src), len(r.Holes)-1) {
			out.Expressions = append(out.Expressions, term)
		}
	}
	return out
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

func locals(r *typecheck.Result, h typecheck.TypedHole) ([]typecheck.HoleBinding, bool) {
	var vars []typecheck.HoleBinding
	for _, v := range h.Scope {
		b, ok := r.Analysis.Bindings[v.ID]
		// A by-name read can perform arbitrary effects. Never synthesize
		// calls, captures of delayed arguments or accesses to module fields.
		if !ok || b.ByName || v.Type == nil {
			continue
		}
		switch b.Kind {
		case semantic.ParameterBinding, semantic.PatternBinding, semantic.IterationBinding, semantic.LocalBinding:
			if len(vars) == 24 {
				return vars, true
			}
			vars = append(vars, v)
		}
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
// Stop producing terms at the trial budget, not after a Cartesian product.
func expressions(vars []typecheck.HoleBinding, t *types.Type) []string {
	leaves := names(vars, t)
	terms := slices.Clone(leaves)
	switch t.Kind() {
	case types.Integer:
		for _, a := range leaves {
			for _, b := range leaves {
				for _, op := range []string{" + ", " - ", " * "} {
					terms = append(terms, a+op+b)
				}
				if len(terms) > 64 {
					return terms
				}
			}
		}
	case types.Enum:
		terms = constructors(terms, vars, t)
	}
	return terms
}

func constructors(terms []string, vars []typecheck.HoleBinding, t *types.Type) []string {
	variants := t.Variants()
	slices.SortStableFunc(variants, func(a, b types.Variant) int { return len(a.Payload) - len(b.Payload) })
	for _, v := range variants {
		name := t.EnumName() + "." + v.Name
		switch len(v.Payload) {
		case 0:
			terms = append(terms, name)
		case 1:
			for _, x := range names(vars, v.Payload[0]) {
				terms = append(terms, name+"("+x+")")
			}
		case 2:
			for _, x := range names(vars, v.Payload[0]) {
				for _, y := range names(vars, v.Payload[1]) {
					terms = append(terms, name+"("+x+", "+y+")")
				}
				if len(terms) > 64 {
					break
				}
			}
		}
		if len(terms) > 64 {
			break
		}
	}
	return terms
}
