package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strings"
)

// Monkey compares String bytes. A sequence of bytes also preserves all UTF-8
// scalars without depending on the smaller SMT-LIB String alphabet.
const textSort = "(Seq (_ BitVec 8))"

func (e *encoder) textLiteral(n *ast.StringLiteral, typ *types.Type) (term, error) {
	if len(n.Value) > e.budget {
		return term{}, unsupported(n, "string literal expansion limit exceeded")
	}
	e.budget -= len(n.Value)
	if len(n.Value) == 0 {
		return e.rememberText(term{"(as seq.empty " + textSort + ")", "true", typ}, ""), nil
	}
	var out strings.Builder
	if len(n.Value) > 1 {
		out.WriteString("(seq.++ ")
	}
	for i := 0; i < len(n.Value); i++ {
		fmt.Fprintf(&out, "(seq.unit #x%02x)", n.Value[i])
	}
	if len(n.Value) > 1 {
		out.WriteByte(')')
	}
	return e.rememberText(term{out.String(), "true", typ}, n.Value), nil
}

// A callable, range or iterator input exposes only reference identity.
// There is no inference about a callback body or its effects from this ID.
func identityKind(t *types.Type) types.Kind {
	// Specializations retain the identity of the originating closure.
	if t.Kind() == types.Quantified {
		return types.Function
	}
	return t.Kind()
}

func identityOnly(t *types.Type) bool {
	switch identityKind(t) {
	case types.Function, types.Range, types.Iterator:
		return true
	default:
		return false
	}
}

// Tokens encode callable identity or, for open packages, value equality.
// An internal dynamic layout instead needs checked variants for dispatch.
func (e *encoder) tokenInput(t *types.Type) bool {
	if t.Kind() == types.Dynamic {
		return e.declaringInputs
	}
	return identityOnly(t) && types.Concrete(t)
}

func (e *encoder) registerAtomic(t *types.Type) bool {
	var sort string
	switch {
	case scalar(t):
		if t.Kind() == types.Float {
			e.usesFloat = true
		}
		return true
	case t.Kind() == types.String:
		sort = textSort
	case e.tokenInput(t):
		sort = "Int"
	default:
		return false
	}
	if e.layouts == nil {
		e.layouts = make(map[types.ID]layout)
	}
	e.layouts[t.ID()] = layout{name: sort}
	return true
}
