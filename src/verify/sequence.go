package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

func (e *encoder) widen(n ast.Node, value term, target *types.Type) (term, error) {
	if types.Equal(value.typ, target) {
		return value, nil
	}
	if err := e.register(target); err != nil {
		return term{}, unsupported(n, err.Error())
	}
	if !types.Assignable(value.typ, target) {
		return e.widenTensor(n, value, target)
	}
	if value.typ.Kind() == types.Never {
		return term{e.placeholder(target), "false", target}, nil
	}
	if value.typ.Kind() == types.Union {
		return e.convertUnion(n, value, target, false)
	}
	if target.Kind() == types.Union {
		return e.intoUnion(n, value, target, false)
	}
	if target.Kind() == types.Option {
		if value.typ.Kind() == types.None {
			return term{e.layouts[target.ID()].ctor(0), value.safe, target}, nil
		}
		if value.typ.Kind() == types.Option {
			return e.convertOption(n, value, target, false)
		}
	}
	if value.typ.Kind() == types.Result && target.Kind() == types.Result {
		return e.convertResult(n, value, target, false)
	}
	return term{}, unsupported(n, "unsupported type widening")
}

func (e *encoder) refine(n ast.Node, value term, target *types.Type) (term, error) {
	if types.Equal(value.typ, target) {
		return value, nil
	}
	if types.Assignable(value.typ, target) {
		return e.widen(n, value, target)
	}
	if err := e.register(target); err != nil {
		return term{}, unsupported(n, err.Error())
	}
	if value.typ.Kind() == types.Union {
		return e.convertUnion(n, value, target, true)
	}
	if target.Kind() == types.Union {
		return e.intoUnion(n, value, target, true)
	}
	if target.Kind() == types.None && value.typ.Kind() == types.Option {
		l := e.layouts[value.typ.ID()]
		return term{e.layouts[target.ID()].ctor(0), all(value.safe, l.test(0, value.value)), target}, nil
	}
	if value.typ.Kind() == types.Option && target.Kind() == types.Option {
		return e.convertOption(n, value, target, true)
	}
	if value.typ.Kind() == types.Result && target.Kind() == types.Result {
		return e.convertResult(n, value, target, true)
	}
	// Incompatible alternatives cannot satisfy this checked narrowing.
	// Keep the failure as an explicit safety obligation, never an assumption.
	return term{e.placeholder(target), "false", target}, nil
}

func (e *encoder) compareAggregate(n ast.Node, a, b term) (string, error) {
	return e.equalAcross(a.typ, a.value, b.typ, b.value)
}

func (e *encoder) quantifiedIndex(sequence string, body func(string) (string, error)) (string, error) {
	e.next++
	index := fmt.Sprintf("qi%d", e.next)
	value, err := body(index)
	if err != nil {
		return "", err
	}
	if value == "true" {
		return "true", nil
	}
	inside := all(app("<=", "0", index), app("<", index, app("seq.len", sequence)))
	return "(forall ((" + index + " Int)) " + app("=>", inside, value) + ")", nil
}

func (e *encoder) validSequence(t *types.Type, value string) (string, error) {
	if e.predicates != nil {
		return e.validSequenceStorage(t, value)
	}
	inside, err := e.quantifiedIndex(value, func(index string) (string, error) {
		return e.valid(t.Arguments()[0], app("seq.nth", value, index))
	})
	if err != nil {
		return "", err
	}
	return all(inRange(app("seq.len", value), types.I64), inside), nil
}

func (e *encoder) validMatrix(t *types.Type, value string) (string, error) {
	l := e.layouts[t.ID()]
	rows, cols, data := l.field(0, 0, value), l.field(0, 1, value), l.field(0, 2, value)
	valid, err := e.valid(l.variants[0][2], data)
	if err != nil {
		return "", err
	}
	return all(inRange(rows, types.I64), inRange(cols, types.I64), app(">=", rows, "0"), app(">=", cols, "0"), app("=", app("*", rows, cols), e.dataLength(l.variants[0][2], data)), valid), nil
}

func semanticEqualityRequired(t *types.Type) bool {
	seen := make(map[types.ID]bool)
	var visit func(*types.Type) bool
	visit = func(t *types.Type) bool {
		t = types.ScalarBase(t)
		if seen[t.ID()] {
			return false
		}
		seen[t.ID()] = true
		if t.Kind() == types.Float || t.Kind() == types.Union {
			return true
		}
		if slices.ContainsFunc(t.Arguments(), visit) {
			return true
		}
		for _, field := range t.Fields() {
			if visit(field.Type) {
				return true
			}
		}
		return slices.ContainsFunc(t.Variants(), func(v types.Variant) bool {
			return slices.ContainsFunc(v.Payload, visit)
		})
	}
	return visit(t)
}

func (e *encoder) equalSequence(t *types.Type, a, b string) (string, error) {
	if !semanticEqualityRequired(t) {
		return app("=", a, b), nil
	}
	inside, err := e.quantifiedIndex(a, func(index string) (string, error) {
		return e.equalValue(t.Arguments()[0], app("seq.nth", a, index), app("seq.nth", b, index))
	})
	if err != nil {
		return "", err
	}
	return all(app("=", app("seq.len", a), app("seq.len", b)), inside), nil
}

func (e *encoder) sequenceLiteral(n ast.Node, array *types.Type, items []ast.Expression, env bindings) (term, error) {
	if array.Kind() != types.Array {
		return term{}, unsupported(n, "array literal layout")
	}
	if err := e.register(array); err != nil {
		return term{}, unsupported(n, err.Error())
	}
	element := array.Arguments()[0]
	var units, safety []string
	var elements []term
	for _, expr := range items {
		value, err := e.expression(expr, env)
		if err != nil {
			return term{}, err
		}
		value, err = e.widen(expr, value, element)
		if err != nil {
			return term{}, err
		}
		elements = append(elements, term{value.value, "true", element})
		units = append(units, app("seq.unit", value.value))
		safety = append(safety, value.safe)
	}
	out := e.result(array, sequenceUnits(e.sort(array), units), all(safety...))
	e.arrayItems[out.value] = elements
	return e.shaped(out, []int{len(items)}), nil
}

func (e *encoder) arrayLiteral(n *ast.ArrayLiteral, t *types.Type, env bindings) (term, error) {
	return e.sequenceLiteral(n, t, n.Elements, env)
}
func (e *encoder) matrixLiteral(n *ast.MatrixLiteral, t *types.Type, env bindings) (term, error) {
	if t.Kind() != types.Matrix || !n.ValidShape() {
		return term{}, unsupported(n, "matrix literal shape")
	}
	l := e.layouts[t.ID()]
	data, err := e.sequenceLiteral(n, l.variants[0][2], n.Elements, env)
	if err != nil {
		return term{}, err
	}
	out := e.result(t, l.construct(0, []string{strconv.Itoa(n.Rows), strconv.Itoa(n.Columns), data.value}), data.safe)
	return e.shaped(out, []int{n.Rows, n.Columns}), nil
}

func (e *encoder) tag(n ast.Node, tag string, items []ast.Expression, t *types.Type, env bindings) (term, error) {
	switch tag {
	case "none":
		if len(items) != 0 || (t.Kind() != types.None && t.Kind() != types.Option) {
			return term{}, unsupported(n, "None constructor layout")
		}
		return e.result(t, e.layouts[t.ID()].ctor(0), "true"), nil
	case "ok", "err":
		if len(items) != 1 || t.Kind() != types.Result {
			return term{}, unsupported(n, "Result constructor layout")
		}
		v := 0
		if tag == "err" {
			v = 1
		}
		return e.constructFields(n, t, v, items, env)
	case "some":
		if len(items) != 1 || t.Kind() != types.Option {
			return term{}, unsupported(n, "Some constructor layout")
		}
		return e.constructFields(n, t, 1, items, env)
	default:
		return term{}, unsupported(n, "unsupported tagged constructor")
	}
}

// Normalize in mathematical integers: a negative source i64 plus a valid
// nonnegative length cannot overflow its source range.
func position(length, index string) (string, string) {
	p := app("ite", app("<", index, "0"), app("+", length, index), index)
	return p, all(app("<=", "0", p), app("<", p, length))
}

func (e *encoder) lookupValue(n ast.Node, t, element *types.Type, present, value, safe string, explicit bool) (term, error) {
	if explicit {
		if t.Kind() != types.Option || !types.Equal(t.Arguments()[0], element) {
			return term{}, unsupported(n, "get must preserve its checked Option type")
		}
		l := e.layouts[t.ID()]
		return e.result(t, app("ite", present, l.construct(1, []string{value}), l.ctor(0)), safe), nil
	}
	// A raw read removes only the outer lookup tag. Its result may itself
	// be a union or Option (including a stored None).
	if err := e.register(types.NoneType); err != nil {
		return term{}, err
	}
	found, err := e.widen(n, term{value, "true", element}, t)
	if err != nil {
		return term{}, err
	}
	absent, err := e.widen(n, term{e.layouts[types.NoneType.ID()].ctor(0), "true", types.NoneType}, t)
	if err != nil {
		return term{}, err
	}
	return e.result(t, app("ite", present, found.value, absent.value), all(safe, app("ite", present, found.safe, absent.safe))), nil
}

func (e *encoder) arrayItem(receiver term, p string) string {
	// Bound seq.nth even on dead branches. Modulo leaves every present index unchanged.
	if shape := e.knownShapes[receiver.value]; len(shape) == 1 && shape[0] > 0 {
		p = app("mod", p, strconv.Itoa(shape[0]))
	}
	return app("seq.nth", receiver.value, p)
}

type lookupSite struct {
	node     ast.Node
	result   *types.Type
	explicit bool // get wraps a present payload in Option; raw reads do not.
}

func (e *encoder) collectionLookup(site lookupSite, r term, coords []term) (term, error) {
	if r.typ.Kind() == types.HashMap {
		return e.mapLookup(site.node, r, coords, site.result, site.explicit)
	}
	for _, coord := range coords {
		if !types.Equal(coord.typ, types.I64) {
			return term{}, unsupported(site.node, "coordinates must be i64")
		}
	}
	switch r.typ.Kind() {
	case types.String, types.Array:
		return e.linearLookup(site, r, coords)
	case types.Tensor, types.Matrix:
		p := e.eagerAddress(r, coords)
		return e.lookupValue(site.node, site.result, r.typ.Arguments()[0], p.present, p.item(), p.safe, site.explicit)
	default:
		return term{}, unsupported(site.node, "unsupported collection lookup")
	}
}

func (e *encoder) linearLookup(site lookupSite, r term, coords []term) (term, error) {
	if len(coords) != 1 {
		if r.typ.Kind() == types.String {
			return term{}, unsupported(site.node, "string lookup arity")
		}
		return term{}, unsupported(site.node, "array lookup arity")
	}
	element := types.Text
	if r.typ.Kind() == types.String {
		r.value = e.textUnits(r.value)
	} else {
		element = r.typ.Arguments()[0]
	}
	p, present := position(app("seq.len", r.value), coords[0].value)
	safe := all(r.safe, coords[0].safe)
	return e.lookupValue(site.node, site.result, element, present, e.arrayItem(r, p), safe, site.explicit)
}

func (e *encoder) collectionMethod(n *ast.CallExpression, field *ast.FieldExpression, t *types.Type, env bindings) (term, error) {
	if field.Name.Literal == "iter" || e.nodeType(field.Left).Kind() == types.Iterator {
		return e.iteratorMethod(n, field, env)
	}
	if field.Name.Literal == "sort" && e.nodeType(field.Left).Kind() == types.Array {
		return e.arrayOrder(n, field.Left, env)
	}
	receiver, err := e.expression(field.Left, env)
	if err != nil {
		return term{}, err
	}
	if isTransformMethod(field.Name.Literal) {
		return e.transformCallback(n, receiver, env)
	}
	args, err := e.callArguments(n, env)
	if err != nil {
		return term{}, err
	}
	if field.Name.Literal == "format" {
		return e.scalarFormat(n, receiver, args[0])
	}
	// All eager arguments have contributed their guarded effects. A Never
	// coordinate cannot reach the lookup, or be used as an SMT index.
	if field.Name.Literal == "get" && slices.ContainsFunc(args, neverArgument) {
		return term{e.placeholder(t), "false", t}, nil
	}
	return e.collectionCall(n, receiver, args, t)
}

func neverArgument(arg term) bool { return arg.typ.Kind() == types.Never }

func (e *encoder) collectionCall(n *ast.CallExpression, r term, args []term, t *types.Type) (term, error) {
	switch r.typ.Kind() {
	case types.String:
		return e.textMethod(n, r, args, t)
	case types.HashMap:
		return e.mapMethod(n, r, args, t)
	case types.Array, types.Matrix, types.Tensor:
		return e.sequenceMethod(n, r, args, t)
	case types.Tuple:
		return e.tupleMethod(n, r, args, t)
	case types.Result:
		return e.resultMethod(n, e.callField(n).Name.Literal, r, args, t)
	case types.Option, types.None:
		return e.optionMethod(n, e.callField(n).Name.Literal, r, args, t)
	}
	return term{}, unsupported(n, "unsupported collection method "+e.callField(n).Name.Literal)
}

func (e *encoder) tupleMethod(n *ast.CallExpression, r term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	if name == "get" && len(args) == 1 {
		return e.tupleLookup(lookupSite{n, t, true}, r, n.Arguments[0], args[0])
	}
	if name == "len" && len(args) == 0 {
		if types.Equal(t, types.I64) {
			return e.result(t, strconv.Itoa(len(r.typ.Arguments())), r.safe), nil
		}
	}
	return term{}, unsupported(n, "unsupported collection method "+name)
}

func (e *encoder) arrayMethod(n *ast.CallExpression, r term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	switch name {
	case "shape", "len", "size", "rank", "flatten":
		return e.sequenceMetadata(n, name, r, t)
	case "first", "last":
		if len(args) != 0 {
			return term{}, unsupported(n, "unsupported array method "+name)
		}
		p := "0"
		if name == "last" {
			p = "(- 1)"
		}
		return e.collectionLookup(lookupSite{n, t, true}, r, []term{{p, "true", types.I64}})
	}
	if !types.Equal(t, r.typ) {
		return term{}, unsupported(n, "unsupported array method "+name)
	}
	return e.arrayTransform(n, r, args)
}

func (e *encoder) arrayTransform(n *ast.CallExpression, r term, args []term) (term, error) {
	name := e.callField(n).Name.Literal
	if name == "push" && len(args) == 1 {
		arg, err := e.widen(n, args[0], r.typ.Arguments()[0])
		if err != nil {
			return term{}, err
		}
		value := e.define(e.sort(r.typ), app("seq.++", r.value, app("seq.unit", arg.value)))
		return e.result(r.typ, value, all(r.safe, arg.safe, inRange(app("seq.len", value), types.I64))), nil
	}
	if name == "reverse" && len(args) == 0 {
		return e.reverseArray(r)
	}
	if name == "rest" && len(args) == 0 {
		length := app("seq.len", r.value)
		value := app("seq.extract", r.value, "1", app("-", length, "1"))
		empty := app("as seq.empty", e.sort(r.typ))
		return e.result(r.typ, app("ite", app("=", "0", length), empty, value), r.safe), nil
	}
	return term{}, unsupported(n, "unsupported array method "+name)
}

func (e *encoder) optionMethod(n ast.Node, name string, receiver term, args []term, t *types.Type) (term, error) {
	l := e.layouts[receiver.typ.ID()]
	present := "false"
	if receiver.typ.Kind() == types.Option {
		present = l.test(1, receiver.value)
	}
	switch name {
	case "isSome":
		if len(args) == 0 && types.Equal(t, types.Bool) {
			return e.result(t, present, receiver.safe), nil
		}
	case "unwrapOr":
		if len(args) == 1 {
			fallback, err := e.widen(n, args[0], t)
			if err != nil {
				return term{}, err
			}
			safe := all(receiver.safe, fallback.safe)
			if receiver.typ.Kind() == types.None {
				return e.result(t, fallback.value, safe), nil
			}
			value, err := e.widen(n, term{l.field(1, 0, receiver.value), "true", receiver.typ.Arguments()[0]}, t)
			if err != nil {
				return term{}, err
			}
			return e.result(t, app("ite", present, value.value, fallback.value), safe), nil
		}
	}
	return term{}, unsupported(n, "unsupported Option method "+name)
}
