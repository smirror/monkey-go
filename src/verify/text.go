package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strings"
)

// Only a literal encoding or a fresh definition with a known value can
// enter this table. An input constrained by a contract is still symbolic.
func (e *encoder) rememberText(v term, text string) term {
	if e.knownText == nil {
		e.knownText = make(map[string]string)
	}
	e.knownText[v.value] = text
	return v
}

func (e *encoder) concatText(t *types.Type, a, b term) term {
	out := e.result(t, app("seq.++", a.value, b.value), all(a.safe, b.safe))
	x, left := e.knownText[a.value]
	y, right := e.knownText[b.value]
	if !left || !right {
		return out
	}
	if len(x)+len(y) > e.budget {
		return out
	}
	return e.rememberText(out, x+y)
}

func (e *encoder) textMethod(n *ast.CallExpression, r term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	switch name {
	case "len":
		return e.result(t, app("seq.len", e.textUnits(e.unitCountSource(r.value))), r.safe), nil
	case "get":
		return e.collectionLookup(lookupSite{n, t, true}, r, args)
	case "contains", "startsWith", "endsWith":
		return e.textPredicate(name, r, args[0]), nil
	case "upper", "lower":
		return e.caseText(n, r, t, name == "upper")
	case "split", "trim", "replace":
		return e.transformText(n, r, args, t)
	default:
		return term{}, unsupported(n, "unsupported collection method "+name)
	}
}

func (e *encoder) textPredicate(name string, r, arg term) term {
	var value string
	switch name {
	case "contains":
		value = app("seq.contains", r.value, arg.value)
	case "startsWith":
		value = app("seq.prefixof", arg.value, r.value)
	case "endsWith":
		value = app("seq.suffixof", arg.value, r.value)
	}
	return e.result(types.Bool, value, all(r.safe, arg.safe))
}

func (e *encoder) transformText(n *ast.CallExpression, r term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	text, known := e.knownText[r.value]
	values := make([]string, len(args))
	safe := r.safe
	for i, arg := range args {
		var ok bool
		values[i], ok = e.knownText[arg.value]
		known = known && ok
		safe = all(safe, arg.safe)
	}
	if e.emptySeparator(name, args) {
		return e.result(t, e.textUnits(r.value), safe), nil
	}
	if known {
		return e.constantTextMethod(n, text, values, safe)
	}
	value, err := e.symbolicText(n, name, r, args)
	if err != nil {
		return term{}, err
	}
	return e.result(t, value, safe), nil
}

func (e *encoder) emptySeparator(name string, args []term) bool {
	if name != "split" {
		return false
	}
	sep, known := e.knownText[args[0].value]
	return known && sep == ""
}

// Use the runtime's Go tables and matching rules for known operands. Charge
// output bytes before expanding a replacement, even if the source is small.
func (e *encoder) constantTextMethod(n *ast.CallExpression, text string, args []string, safe string) (term, error) {
	switch e.callField(n).Name.Literal {
	case "trim":
		text = strings.TrimSpace(text)
	case "upper":
		text = strings.ToUpper(text)
	case "lower":
		text = strings.ToLower(text)
	case "replace":
		count := strings.Count(text, args[0])
		if len(text)+count*(len(args[1])-len(args[0])) > e.budget {
			return term{}, unsupported(n, "string replacement expansion limit exceeded")
		}
		text = strings.ReplaceAll(text, args[0], args[1])
	case "split":
		return e.constantSplit(n, text, args[0], safe)
	}
	value, err := e.textLiteral(&ast.StringLiteral{SourceLocation: n.SourceLocation, Value: text}, types.Text)
	if err != nil {
		return term{}, err
	}
	value.safe = safe
	return value, nil
}

func (e *encoder) constantSplit(n *ast.CallExpression, text, sep, safe string) (term, error) {
	var units []string
	for part := range strings.SplitSeq(text, sep) {
		if err := e.charge(); err != nil {
			return term{}, unsupported(n, err.Error())
		}
		value, err := e.textLiteral(&ast.StringLiteral{SourceLocation: n.SourceLocation, Value: part}, types.Text)
		if err != nil {
			return term{}, err
		}
		units = append(units, app("seq.unit", value.value))
	}
	t := e.nodeType(n)
	out := e.result(t, sequenceUnits(e.sort(t), units), safe)
	return e.shaped(out, []int{len(units)}), nil
}
