package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (e *encoder) fieldCall(n *ast.CallExpression, field *ast.FieldExpression, env bindings) (term, error) {
	call := e.analysis.Calls[n]
	switch call.Kind {
	case semantic.MethodCall:
		return e.checkedMethodCall(n, e.functions[call.Binding], env)
	case semantic.ConstraintCall:
		return e.constrainedCall(n, e.analysis.ConstraintCalls[n], env)
	case semantic.ImportedMethodCall:
		return e.checkedMethodCall(n, e.importedMethod(e.analysis.ImportedMethodCalls[n]), env)
	}
	t := e.nodeType(n)
	if target := e.checked.NumericParser(field); target != nil {
		return e.parseLiteral(n, target, t)
	}
	if u, id := e.memberBinding(field); u != nil {
		return e.directCall(n, u.functions[id], env)
	}
	if call.Kind == semantic.TypeMemberCall {
		return e.constructorCall(n, field, t, env)
	}
	if active, ok := taggedVariant(e.nodeType(field.Left).Kind(), field.Name.Literal); ok {
		return e.taggedMethod(n, active, env)
	}
	return e.collectionMethod(n, field, t, env)
}

func (e *encoder) constructorCall(n *ast.CallExpression, field *ast.FieldExpression, t *types.Type, env bindings) (term, error) {
	if ast.BuiltinConstructor(field) == "Iterator.unfold" {
		return e.iteratorUnfold(n, env)
	}
	if tag := ast.TaggedConstructor(field); tag != "" {
		return e.tag(n, tag, n.Arguments, t, env)
	}
	if t.Kind() == types.Enum {
		return e.enumValue(field, n.Arguments, t, env)
	}
	return term{}, unsupported(n, "unsupported type member call")
}

// Evaluate the receiver once, before the eager arguments.
func (e *encoder) methodArguments(n *ast.CallExpression, env bindings) ([]term, error) {
	field := e.callField(n)
	receiver, err := e.expression(field.Left, env)
	if err != nil {
		return nil, err
	}
	args := []term{receiver}
	for _, expr := range n.Arguments {
		t, err := e.expression(expr, env)
		if err != nil {
			return nil, err
		}
		args = append(args, t)
	}
	return args, nil
}

func (e *encoder) checkedMethodCall(n *ast.CallExpression, fn function, env bindings) (term, error) {
	args, err := e.methodArguments(n, env)
	if err != nil {
		return term{}, err
	}
	return e.invokeMethod(n, fn, args)
}

func (e *encoder) invokeMethod(n *ast.CallExpression, fn function, args []term) (term, error) {
	if fn.node == nil {
		return term{}, unsupported(n, "method body is not available in this verification unit")
	}
	bound := e.nodeType(n.Function)
	if bound.Kind() != types.Function || !types.Concrete(bound) {
		return term{}, unsupported(n, "method requires a concrete checked signature")
	}
	params := append([]types.Parameter{{Type: args[0].typ}}, bound.Parameters()...)
	instance, err := types.Callable(params, bound.Arguments()[0])
	if err != nil || !types.Equal(instance.Arguments()[0], e.nodeType(n)) {
		return term{}, unsupported(n, "method result specialization")
	}
	if fn.typ.Kind() != types.Quantified && !types.Equal(fn.typ, instance) {
		return term{}, unsupported(n, "method signature mismatch")
	}
	return e.applyInstance(n, fn, instance, args)
}

func (e *encoder) constrainedCall(n *ast.CallExpression, contract *types.Interface, env bindings) (term, error) {
	args, err := e.methodArguments(n, env)
	if err != nil {
		return term{}, err
	}
	if args[0].typ.Kind() == types.Dynamic {
		return e.dynamicCall(n, contract, args)
	}
	fn, err := e.constraintWitness(n, contract, args[0].typ)
	if err != nil {
		return term{}, err
	}
	return e.invokeMethod(n, fn, args)
}

type checkedWitness struct {
	semantic.ConstraintWitness
	unit *proofUnit
}

type witnessRequest struct {
	required types.Requirement
	contract *types.Interface
	receiver *types.Type
}

func (r witnessRequest) matches(w semantic.ConstraintWitness) bool {
	if !types.Equal(w.Argument, r.receiver) || !r.contract.Includes(w.Contract) {
		return false
	}
	signature, ok := w.Contract.Method(r.required.Name)
	return ok && types.Equal(signature, r.required.Signature)
}

// A generic defined by a dependency can be instantiated by its caller.
// Use only checked conformance evidence and retain the defining unit.
func (e *encoder) constraintWitness(n *ast.CallExpression, contract *types.Interface, receiver *types.Type) (function, error) {
	if types.IntrinsicReceiver(receiver) {
		return function{}, unsupported(n, "builtin interface dispatch is unsupported")
	}
	name := e.callField(n).Name.Literal
	required, ok := contract.Method(name)
	if !ok {
		return function{}, unsupported(n, "missing checked constraint method")
	}

	request := witnessRequest{types.Requirement{Name: name, Signature: required}, contract, receiver}
	return e.selectWitness(n, request)
}

func (e *encoder) selectWitness(n *ast.CallExpression, request witnessRequest) (function, error) {
	var selected function
	for _, w := range e.witnesses {
		if !request.matches(w.ConstraintWitness) {
			continue
		}
		fn := e.witnessMethod(w, request.required.Name)
		if fn.node == nil {
			return function{}, unsupported(n, "missing checked method body")
		}
		if selected.node != nil && selected.node != fn.node {
			return function{}, unsupported(n, "ambiguous checked constraint witness")
		}
		selected = fn
	}
	if selected.node == nil {
		return function{}, unsupported(n, "missing concrete checked constraint witness")
	}
	return selected, nil
}

func (e *encoder) witnessMethod(w checkedWitness, name string) function {
	if method := w.ImportedMethods[name]; method.Signature != nil {
		return e.importedMethod(method)
	}
	return w.unit.functions[w.Methods[name]]
}
