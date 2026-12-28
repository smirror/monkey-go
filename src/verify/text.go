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
	if left && right && len(x)+len(y) <= e.budget {
		return e.rememberText(out, x+y)
	}
	return out
}

func (e *encoder) textMethod(n *ast.CallExpression, name string, r term, args []term, t *types.Type) (term, error) {
	switch name {
	case "len":
		return e.result(t, app("seq.len", e.textUnits(r.value)), r.safe), nil
	case "get":
		return e.collectionLookup(n, r, args, t, true)
	case "contains":
		return e.result(t, app("seq.contains", r.value, args[0].value), all(r.safe, args[0].safe)), nil
	case "startsWith", "endsWith":
		op := "seq.prefixof"
		if name == "endsWith" {
			op = "seq.suffixof"
		}
		return e.result(t, app(op, args[0].value, r.value), all(r.safe, args[0].safe)), nil
	case "split":
		if sep, known := e.knownText[args[0].value]; known && sep == "" {
			return e.result(t, e.textUnits(r.value), all(r.safe, args[0].safe)), nil
		}
	case "trim", "upper", "lower", "replace":
	default:
		return term{}, unsupported(n, "unsupported collection method "+name)
	}
	return e.constantTextMethod(n, name, r, args, t)
}

// Use the same Go Unicode tables and non-overlapping matches as the
// runtime. Charge emitted bytes and fields, even for empty split fields.
func (e *encoder) constantTextMethod(n *ast.CallExpression, name string, r term, args []term, t *types.Type) (term, error) {
	text, known := e.knownText[r.value]
	values := make([]string, len(args))
	safe := r.safe
	for i, arg := range args {
		var ok bool
		values[i], ok = e.knownText[arg.value]
		known = known && ok
		safe = all(safe, arg.safe)
	}
	if !known {
		return term{}, unsupported(n, "unsupported collection method "+name+" on symbolic text")
	}
	switch name {
	case "trim":
		text = strings.TrimSpace(text)
	case "upper":
		text = strings.ToUpper(text)
	case "lower":
		text = strings.ToLower(text)
	case "replace":
		count := strings.Count(text, values[0])
		if len(text)+count*(len(values[1])-len(values[0])) > e.budget {
			return term{}, unsupported(n, "string replacement expansion limit exceeded")
		}
		text = strings.ReplaceAll(text, values[0], values[1])
	case "split":
		var units []string
		for part := range strings.SplitSeq(text, values[0]) {
			if err := e.charge(); err != nil {
				return term{}, unsupported(n, err.Error())
			}
			value, err := e.textLiteral(&ast.StringLiteral{SourceLocation: n.SourceLocation, Value: part}, types.Text)
			if err != nil {
				return term{}, err
			}
			units = append(units, app("seq.unit", value.value))
		}
		out := e.result(t, sequenceUnits(e.sort(t), units), safe)
		return e.shaped(out, []int{len(units)}), nil
	}
	value, err := e.textLiteral(&ast.StringLiteral{SourceLocation: n.SourceLocation, Value: text}, t)
	if err != nil {
		return term{}, err
	}
	value.safe = safe
	return value, nil
}

func (e *encoder) textLookup(n ast.Node, r term, coords []term, t *types.Type, explicit bool) (term, error) {
	if len(coords) != 1 {
		return term{}, unsupported(n, "string lookup arity")
	}
	units := e.textUnits(r.value)
	p, present := position(app("seq.len", units), coords[0].value)
	return e.lookupValue(n, t, types.Text, present, app("seq.nth", units, p), all(r.safe, coords[0].safe), explicit)
}
