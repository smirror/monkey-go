package typecheck

import (
	"maps"
	"monkey-go/ast"
	"monkey-go/semantic"
	"monkey-go/token"
	"monkey-go/types"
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

func mergeNormalFlow(left *types.Type, l flowFacts, right *types.Type, r flowFacts) flowFacts {
	if left.Kind() == types.Never {
		return r
	}
	if right.Kind() == types.Never {
		return l
	}
	return mergeFlow(l, r)
}

func (c *checker) afterBranches(condition ast.Expression, left *types.Type, l flowFacts, right *types.Type, r flowFacts) {
	if literal, ok := condition.(*ast.Boolean); ok {
		if literal.Value {
			c.flow = l
		} else {
			c.flow = r
		}
		return
	}
	c.flow = mergeNormalFlow(left, l, right, r)
}

func (c *checker) refineCondition(node ast.Expression, truth bool, base flowFacts) flowFacts {
	facts := c.conditionFacts(node, truth, base)
	// A later subexpression may write a cell mentioned by an earlier
	// guard. Never resurrect a fact from before a write in this condition.
	return c.withoutWrittenFacts(node, facts)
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
	call, ok := node.(*ast.CallExpression)
	return ok && len(call.Arguments) == 0 && c.builtinName(call.Function) == "none"
}

func (c *checker) refinePredicate(node *ast.CallExpression, truth bool, base flowFacts) flowFacts {
	if len(node.Arguments) != 1 {
		return base
	}
	name, ok := node.Arguments[0].(*ast.Identifier)
	if !ok {
		return base
	}
	switch c.builtinName(node.Function) {
	case "is_some":
		return c.refineBinding(name, base, func(t *types.Type) *types.Type {
			return noneAlternative(t, !truth)
		})
	case "is_ok":
		return c.refineBinding(name, base, func(t *types.Type) *types.Type {
			return resultAlternative(t, truth)
		})
	}
	return base
}

func (c *checker) refineBinding(name *ast.Identifier, base flowFacts, refine func(*types.Type) *types.Type) flowFacts {
	id := c.result.Analysis.References[name].Binding
	binding, ok := c.result.Analysis.Bindings[id]
	if !ok || binding.ByName || binding.Recursive ||
		binding.Kind == semantic.BuiltinBinding || binding.Kind == semantic.ModuleBinding ||
		(binding.Mutable && !c.uncapturedLocal(binding)) {
		return base
	}
	typ := base[id]
	if typ == nil {
		typ = c.solver.Resolve(c.bindings[id])
	}
	// A generic variable may later be instantiated as None. Refining its
	// abstract type would silently specialize or exclude valid instances.
	if !types.Concrete(typ) {
		return base
	}
	narrowed := refine(typ)
	if narrowed == nil || narrowed.Kind() == types.Never || types.Equal(typ, narrowed) {
		// Keep checking impossible branches conservatively; do not let a
		// contradictory predicate become an arbitrary type assumption.
		return base
	}
	result := maps.Clone(base)
	result[id] = narrowed
	return result
}

// None is the absent Option tag. The complement of None inside Option[T]
// is still represented by Option[T], not an implicitly extracted T.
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


// Only non-global mutable cells that cannot be reached by closures or
// deferred/candidate argument frames are eligible for refinement.
func (c *checker) uncapturedLocal(binding semantic.Binding) bool {
	switch binding.Kind {
	case semantic.LocalBinding, semantic.ParameterBinding, semantic.IterationBinding:
	default:
		return false
	}
	for _, frame := range c.result.Analysis.Frames {
		if _, captured := frame.Captures[binding.ID]; captured {
			return false
		}
	}
	return true
}

func (c *checker) withoutMutableFacts(base flowFacts) flowFacts {
	result := maps.Clone(base)
	for id := range result {
		if c.result.Analysis.Bindings[id].Mutable {
			delete(result, id)
		}
	}
	return result
}

func (c *checker) withoutWrittenFacts(node ast.Expression, base flowFacts) flowFacts {
	result := maps.Clone(base)
	ast.Rewrite(node, func(n ast.Node) (ast.Node, bool) {
		if name, ok := n.(*ast.Identifier); ok {
			ref := c.result.Analysis.References[name]
			if ref.Use == semantic.Write || ref.Use == semantic.ReadWrite {
				delete(result, ref.Binding)
			}
		}
		return n, true
	})
	return result
}
