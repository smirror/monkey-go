package typecheck

import (
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) require(from, to *types.Type, span token.Span) bool {
	if from == nil || to == nil {
		return false // Earlier diagnostic already explains the missing type.
	}
	if c.returnUses != nil && c.deferReturnUse(from, to, span) {
		return true
	}
	if c.assignable(from, to) {
		return true
	}
	c.errorAt(span, "cannot assign %s to %s", Display(c.solver.Resolve(from)), Display(c.solver.Resolve(to)))
	return false
}

func (c *checker) assignable(from, to *types.Type) bool {
	from, to = c.solver.Resolve(from), c.solver.Resolve(to)
	if directlyAssignable(from, to) {
		return true
	}
	if taggedPair(from, to) {
		return c.assignPayloads(from.Arguments(), to.Arguments())
	}
	if !types.Concrete(from) || !types.Concrete(to) {
		if c.solver.Unify(from, to) != nil {
			return false
		}
		c.solveOperators()
		return true
	}
	return false
}

func directlyAssignable(from, to *types.Type) bool {
	if types.Equal(from, to) || from.Kind() == types.Never {
		return true
	}
	if from.Kind() == types.None && to.Kind() == types.Option {
		return true
	}
	return types.AssignableAbstract(from, to)
}

func taggedPair(from, to *types.Type) bool {
	if from.Kind() != to.Kind() {
		return false
	}
	return from.Kind() == types.Option || from.Kind() == types.Result
}

func (c *checker) assignPayloads(from, to []*types.Type) bool {
	for i, payload := range from {
		if !c.assignable(payload, to[i]) {
			return false
		}
	}
	return true
}

func hashable(typ *types.Type) bool {
	switch typ.Kind() {
	case types.Integer, types.Boolean, types.String, types.Never:
		return true
	case types.Defined:
		return types.DefinedHashable(typ)
	case types.Union:
		for _, member := range typ.Arguments() {
			if !hashable(member) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func typeArgument(typ *types.Type, kind types.Kind, index int) *types.Type {
	if typ.Kind() != kind {
		return nil
	}
	return typ.Arguments()[index]
}
