package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// flowFacts refine reads, never the declared type used for assignment or
// persistent session state. Only stable bindings can acquire facts.
type flowFacts map[semantic.BindingID]*types.Type

func (c *checker) inFlow(facts flowFacts, check func() *types.Type) (*types.Type, flowFacts) {
	previous := c.flow
	c.flow = maps.Clone(facts)
	defer func() { c.flow = previous }()
	result := check()
	return result, c.flow
}

// A fact absent on either path cannot be used after their join.
func mergeFlow(left, right flowFacts) flowFacts {
	result := make(flowFacts)
	for id, a := range left {
		if b := right[id]; b != nil {
			joined, _ := types.Join(a, b)
			result[id] = joined
		}
	}
	return result
}

type flowBranch struct {
	typ   *types.Type
	facts flowFacts
}

func mergeNormalFlow(left, right flowBranch) flowFacts {
	if left.typ.Kind() == types.Never {
		return right.facts
	}
	if right.typ.Kind() == types.Never {
		return left.facts
	}
	return mergeFlow(left.facts, right.facts)
}

func (c *checker) afterBranches(condition ast.Expression, left, right flowBranch) {
	literal, ok := condition.(*ast.Boolean)
	if !ok {
		c.flow = mergeNormalFlow(left, right)
		return
	}
	if literal.Value {
		c.flow = left.facts
	} else {
		c.flow = right.facts
	}
}

func (c *checker) refineCondition(node ast.Expression, truth bool, base flowFacts) flowFacts {
	facts := c.conditionFacts(node, truth, base)
	return c.withoutConditionWrites(node, facts)
}

func (c *checker) conditionFacts(node ast.Expression, truth bool, base flowFacts) flowFacts {
	switch n := node.(type) {
	case *ast.PrefixExpression:
		if n.Operator == token.BANG {
			return c.refineCondition(n.Right, !truth, base)
		}
	case *ast.InfixExpression:
		return c.refineInfix(n, truth, base)
	case *ast.CallExpression:
		return c.refinePredicate(n, truth, base)
	}
	return base
}

func (c *checker) refineInfix(node *ast.InfixExpression, truth bool, base flowFacts) flowFacts {
	switch node.Operator {
	case token.AND, token.OR:
		take := node.Operator == token.AND
		left := c.refineCondition(node.Left, take, base)
		right := c.refineCondition(node.Right, truth, left)
		if truth == take {
			return right
		}
		return mergeFlow(c.refineCondition(node.Left, !take, base), right)
	case token.EQ, token.NOT_EQ:
		absent := truth == (node.Operator == token.EQ)
		name, ok := c.noneComparison(node)
		if ok {
			return c.refineBinding(name, base, func(t *types.Type) *types.Type {
				return noneAlternative(t, absent)
			})
		}
	}
	return base
}

func (c *checker) noneComparison(node *ast.InfixExpression) (*ast.Identifier, bool) {
	if name, ok := node.Left.(*ast.Identifier); ok && c.isNoneCall(node.Right) {
		return name, true
	}
	if name, ok := node.Right.(*ast.Identifier); ok && c.isNoneCall(node.Left) {
		return name, true
	}
	return nil, false
}

func (c *checker) isNoneCall(node ast.Expression) bool {
	if field, ok := node.(*ast.FieldExpression); ok {
		return c.result.Analysis.TypeMembers[field] && ast.TaggedConstructor(field) == "none"
	}
	call, ok := node.(*ast.CallExpression)
	if !ok || len(call.Arguments) != 0 {
		return false
	}
	if field, ok := call.Function.(*ast.FieldExpression); ok {
		return c.result.Analysis.TypeMembers[field] && ast.TaggedConstructor(field) == "none"
	}
	return c.builtinName(call.Function) == "none"
}

func (c *checker) refinePredicate(node *ast.CallExpression, truth bool, base flowFacts) flowFacts {
	field, ok := node.Function.(*ast.FieldExpression)
	if !ok || len(node.Arguments) != 0 || c.result.Analysis.TypeMembers[field] || c.result.Analysis.MethodCalls[node] != 0 || c.result.Analysis.ConstraintCalls[node] != nil || c.result.Analysis.ImportedMethodCalls[node].Receiver != nil || c.nodes[field.Left].Kind() == types.Struct {
		return base
	}
	name, ok := field.Left.(*ast.Identifier)
	if !ok {
		return base
	}
	switch field.Name.Literal {
	case "isSome":
		return c.refineBinding(name, base, func(t *types.Type) *types.Type {
			return noneAlternative(t, !truth)
		})
	case "isOk":
		return c.refineBinding(name, base, func(t *types.Type) *types.Type {
			return resultAlternative(t, truth)
		})
	}
	return base
}

func (c *checker) refineBinding(name *ast.Identifier, base flowFacts, refine func(*types.Type) *types.Type) flowFacts {
	id := c.result.Analysis.References[name].Binding
	binding, ok := c.result.Analysis.Bindings[id]
	if !ok || !c.refinableBinding(binding) {
		return base
	}
	typ := c.flowType(id, base)
	// Unresolved generic parameters may later be instantiated as None.
	if !types.Concrete(typ) {
		return base
	}
	return addRefinement(base, id, typ, refine(typ))
}

func stableBinding(binding semantic.Binding) bool {
	switch binding.Kind {
	case semantic.BuiltinBinding, semantic.ModuleBinding:
		return false
	}
	if binding.Mutable || binding.ByName {
		return false
	}
	return !binding.Recursive
}

func (c *checker) flowType(id semantic.BindingID, base flowFacts) *types.Type {
	if typ := base[id]; typ != nil {
		return typ
	}
	return c.solver.Resolve(c.bindings[id])
}

// Contradictory branches are checked conservatively; do not use an
// impossible predicate as evidence for an arbitrary type.
func addRefinement(base flowFacts, id semantic.BindingID, original, narrowed *types.Type) flowFacts {
	if narrowed == nil || narrowed.Kind() == types.Never {
		return base
	}
	if types.Equal(original, narrowed) {
		return base
	}
	result := maps.Clone(base)
	if result == nil {
		result = make(flowFacts)
	}
	result[id] = narrowed
	return result
}

// None is the absent Option tag. The complement of None inside Option<T>
// is still represented by Option<T>, not an implicitly extracted T.
func noneAlternative(typ *types.Type, absent bool) *types.Type {
	if typ.Kind() == types.Union {
		return refineUnion(typ, func(t *types.Type) *types.Type { return noneAlternative(t, absent) })
	}
	if absent {
		if typ.Kind() == types.None || typ.Kind() == types.Option {
			return types.NoneType
		}
		return types.NeverType
	}
	if typ.Kind() == types.None {
		return types.NeverType
	}
	return typ
}

func resultAlternative(typ *types.Type, success bool) *types.Type {
	if typ.Kind() == types.Union {
		return refineUnion(typ, func(t *types.Type) *types.Type { return resultAlternative(t, success) })
	}
	if typ.Kind() != types.Result {
		return typ
	}
	args := typ.Arguments()
	active := 0
	if !success {
		active = 1
	}
	args[1-active] = types.NeverType
	return construct(types.Result, args...)
}

func refineUnion(typ *types.Type, refine func(*types.Type) *types.Type) *types.Type {
	members := typ.Arguments()
	for i, member := range members {
		members[i] = refine(member)
	}
	result, _ := types.Join(members...)
	return result
}
