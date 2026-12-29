package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// The two layouts order their constructors differently: None/Some and Ok/Err.
func taggedVariant(kind types.Kind, name string) (int, bool) {
	switch kind {
	case types.Option, types.None:
		switch name {
		case "map", "andThen":
			return 1, true
		case "orElse":
			return 0, true
		}
	case types.Result:
		switch name {
		case "map", "andThen":
			return 0, true
		case "mapErr", "orElse":
			return 1, true
		}
	}
	return 0, false
}

type taggedCall struct {
	node   *ast.CallExpression
	fn     function
	active int
	result *types.Type
}

// The callback expression itself is eager, even when its body won't run.
// Only accept forms whose creation cannot hide a computation or a fault.
func (e *encoder) taggedCallback(expr ast.Expression) (function, error) {
	switch arg := expr.(type) {
	case *ast.FunctionLiteral:
		return function{e.proofUnit, arg, e.nodeType(arg)}, nil
	case *ast.Identifier:
		if fn, ok := e.functions[e.analysis.References[arg].Binding]; ok {
			return fn, nil
		}
	}
	return function{}, unsupported(expr, "tagged callback requires a function literal or checked immutable top-level function")
}

func (e *encoder) taggedMethod(n *ast.CallExpression, active int, env bindings) (term, error) {
	r, err := e.expression(e.callField(n).Left, env)
	if err != nil {
		return term{}, err
	}
	fn, err := e.taggedCallback(n.Arguments[0])
	if err != nil {
		return term{}, err
	}
	return e.guardedTaggedCall(taggedCall{n, fn, active, e.nodeType(n)}, r)
}

func (e *encoder) guardedTaggedCall(call taggedCall, r term) (term, error) {
	src := e.layouts[r.typ.ID()]
	// A bare None has no Some selector. Likewise, never invoke a callback
	// with the dummy value of an uninhabited Result variant.
	value, safe := e.placeholder(call.result), "false"
	for tag, fields := range src.variants {
		if len(fields) != 0 && fields[0].Kind() == types.Never {
			continue
		}
		var args []term
		for i, typ := range fields {
			args = append(args, term{src.field(tag, i, r.value), "true", typ})
		}
		branch, err := e.taggedBranch(call, tag, args)
		if err != nil {
			return term{}, err
		}
		selected := src.test(tag, r.value)
		value = app("ite", selected, branch.value, value)
		safe = app("ite", selected, branch.safe, safe)
	}
	return e.result(call.result, value, all(r.safe, safe)), nil
}

func (e *encoder) taggedBranch(call taggedCall, tag int, args []term) (term, error) {
	if tag != call.active {
		return e.rewrapTagged(call, tag, args)
	}
	out, err := e.invokeTagged(call, args)
	if err != nil {
		return term{}, err
	}
	switch e.callField(call.node).Name.Literal {
	case "andThen", "orElse":
		return e.widen(call.node, out, call.result)
	}
	return e.rewrapTagged(call, tag, []term{out})
}

// Rebuild even the inactive tag: the destination layout can change,
// and a chain may join the unchanged payload with a wider alternative.
func (e *encoder) rewrapTagged(call taggedCall, tag int, args []term) (term, error) {
	dst := e.layouts[call.result.ID()]
	if len(args) == 0 {
		return term{dst.ctor(0), "true", call.result}, nil
	}
	payload, err := e.widen(call.node, args[0], dst.variants[tag][0])
	if err != nil {
		return term{}, err
	}
	return term{dst.construct(tag, []string{payload.value}), payload.safe, call.result}, nil
}

func (e *encoder) invokeTagged(call taggedCall, args []term) (term, error) {
	arg := call.node.Arguments[0]
	if _, literal := arg.(*ast.FunctionLiteral); literal {
		// Keep the enclosing generic specialization for a nested literal.
		return e.apply(call.fn, args)
	}
	return e.applyInstance(call.node, call.fn, e.nodeType(arg), args)
}
