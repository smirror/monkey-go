package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) mapOptionType(t *types.Type) *types.Type {
	opt, _ := types.Apply(types.Option, t.Arguments()[1])
	return opt
}

func (e *encoder) mapOption(t *types.Type) layout {
	return e.layouts[e.mapOptionType(t).ID()]
}

func (e *encoder) registerMap(t *types.Type) error {
	args := t.Arguments()
	key := types.ScalarBase(args[0])
	if !types.Concrete(t) {
		return fmt.Errorf("open HashMap type")
	}
	switch key.Kind() {
	case types.Integer, types.Boolean, types.String:
	default:
		return fmt.Errorf("HashMap requires a closed integer, String or Bool key type")
	}
	if err := e.register(args[0]); err != nil {
		return err
	}
	opt := e.mapOptionType(t)
	if err := e.register(opt); err != nil {
		return err
	}
	if e.layouts == nil {
		e.layouts = make(map[types.ID]layout)
	}
	if e.pending[e.registering[t.ID()]].recursive {
		e.registerMapStorage(t, opt)
		return nil
	}
	e.layouts[t.ID()] = layout{name: app("Array", e.sort(args[0]), e.sort(opt))}
	return nil
}

// Never emit define-fun terms containing the bound variable: the returned
// body stays inside its own quantifier, including nested map/array domains.
func (e *encoder) quantifyMapKey(t *types.Type, body func(string) (string, error)) (string, error) {
	e.next++
	key := "mk" + strconv.Itoa(e.next)
	check, err := body(key)
	if err != nil {
		return "", err
	}
	return "(forall ((" + key + " " + e.sort(t.Arguments()[0]) + ")) " + check + ")", nil
}

func (e *encoder) validMap(t *types.Type, value string) (string, error) {
	key := types.ScalarBase(t.Arguments()[0])
	opt := e.mapOptionType(t)
	l := e.mapOption(t)
	return e.quantifyMapKey(t, func(k string) (string, error) {
		entry := app("select", value, k)
		valid, err := e.valid(opt, entry)
		if err != nil {
			return "", err
		}
		if key.Kind() != types.Integer {
			return valid, nil
		}
		return app("ite", inRange(k, key), valid, l.test(0, entry)), nil
	})
}

func (e *encoder) equalMap(t *types.Type, a, b string) (string, error) {
	if !semanticEqualityRequired(t) {
		return app("=", a, b), nil
	}
	return e.quantifyMapKey(t, func(k string) (string, error) {
		return e.equalValue(e.mapOptionType(t), app("select", a, k), app("select", b, k))
	})
}

// Each store overwrites the previous entry for an equal key.
func (e *encoder) mapLiteral(n *ast.HashMapLiteral, t *types.Type, env bindings) (term, error) {
	if t.Kind() != types.HashMap {
		return term{}, unsupported(n, "HashMap literal type")
	}
	args := t.Arguments()
	l := e.mapOption(t)
	storage := e.layouts[t.ID()]
	out := storage.mapEmpty(l)
	var safety, keys []string
	for _, pair := range n.Pairs {
		key, err := e.expression(pair.Key, env)
		if err != nil {
			return term{}, err
		}
		if !types.Equal(key.typ, args[0]) {
			return term{}, unsupported(pair.Key, "HashMap key type mismatch")
		}
		value, err := e.expression(pair.Value, env)
		if err != nil {
			return term{}, err
		}
		value, err = e.widen(n, value, args[1])
		if err != nil {
			return term{}, err
		}
		safety = append(safety, key.safe, value.safe)
		keys = append(keys, key.value)
		out = e.define(e.sort(t), storage.mapWrite(out, key.value, l.construct(1, []string{value.value})))
	}
	return e.withMapKeys(e.result(t, out, all(safety...)), keys), nil
}

func (e *encoder) mapLookup(n ast.Node, receiver term, coords []term, t *types.Type, explicit bool) (term, error) {
	args := receiver.typ.Arguments()
	if len(coords) != 1 || !types.Equal(coords[0].typ, args[0]) {
		return term{}, unsupported(n, "HashMap requires one key of its declared type")
	}
	opt := e.mapOptionType(receiver.typ)
	l := e.mapOption(receiver.typ)
	entry := e.define(e.sort(opt), e.layouts[receiver.typ.ID()].mapRead(receiver.value, coords[0].value))
	safe := all(receiver.safe, coords[0].safe)
	if explicit {
		if !types.Equal(t, opt) {
			return term{}, unsupported(n, "HashMap get result type")
		}
		return e.result(t, entry, safe), nil
	}
	return e.lookupValue(n, t, args[1], l.test(1, entry), l.field(1, 0, entry), safe, false)
}

func (e *encoder) mapMethod(n *ast.CallExpression, receiver term, args []term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	if name == "get" {
		return e.mapLookup(n, receiver, args, t, true)
	}
	if len(args) == 0 {
		return e.mapProjection(n, receiver, t)
	}
	if len(args) != 1 {
		return term{}, unsupported(n, "unsupported collection method "+name)
	}
	arg := args[0]
	if name == "merge" && types.Equal(arg.typ, receiver.typ) {
		return e.mergeMaps(receiver, arg)
	}
	return e.keyMethod(n, receiver, arg, t)
}

func (e *encoder) keyMethod(n *ast.CallExpression, receiver, arg term, t *types.Type) (term, error) {
	name := e.callField(n).Name.Literal
	safe := all(receiver.safe, arg.safe)
	if !types.Equal(arg.typ, receiver.typ.Arguments()[0]) {
		return term{}, unsupported(n, "HashMap key type mismatch")
	}
	l := e.mapOption(receiver.typ)
	switch name {
	case "contains":
		return e.result(t, l.test(1, e.layouts[receiver.typ.ID()].mapRead(receiver.value, arg.value)), safe), nil
	case "remove":
		out := e.result(t, e.layouts[receiver.typ.ID()].mapWrite(receiver.value, arg.value, l.ctor(0)), safe)
		return e.inheritMapKeys(out, receiver), nil
	}
	return term{}, unsupported(n, "unsupported collection method "+name)
}

// Constrain a fresh array pointwise. Z3 4.13 can return unknown when
// comparing lambda arrays, even for a Bool key and a simple counterexample.
func (e *encoder) mergeMaps(left, right term) (term, error) {
	if l := e.layouts[left.typ.ID()]; l.recursive {
		return e.result(left.typ, app("merge"+l.name, left.value, right.value), all(left.safe, right.safe)), nil
	}
	if support := e.mapSupports[right.value]; support != nil && support.views == nil {
		return e.mergeFiniteRight(left, right, support.keys)
	}
	e.next++
	name := "merged" + strconv.Itoa(e.next)
	rule, err := e.quantifyMapKey(left.typ, func(key string) (string, error) {
		return app("=", app("select", name, key), e.mergedEntry(left, right, key)), nil
	})
	if err != nil {
		return term{}, err
	}
	fmt.Fprintf(&e.out, "(declare-const %s %s)\n(assert %s)\n", name, e.sort(left.typ), rule)
	out := e.result(left.typ, name, all(left.safe, right.safe))
	return e.joinMapKeys(out, left, right), nil
}
