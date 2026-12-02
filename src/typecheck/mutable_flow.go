package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
)

// Preserve the original immutable rule. Mutable bindings additionally need
// a local, eager cell that cannot be accessed through another frame.
func (c *checker) refinableBinding(binding semantic.Binding) bool {
	if !binding.Mutable {
		return stableBinding(binding)
	}
	if binding.ByName || binding.Recursive {
		return false
	}
	switch binding.Kind {
	case semantic.LocalBinding, semantic.ParameterBinding, semantic.IterationBinding:
		return !c.captured(binding.ID)
	default:
		return false
	}
}

func (c *checker) captured(id semantic.BindingID) bool {
	for _, frame := range c.result.Analysis.Frames {
		if _, ok := frame.Captures[id]; ok {
			return true
		}
	}
	return false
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

// Conditions may evaluate multiple subexpressions. A later write can
// invalidate an earlier guard, so do not reconstruct facts for written cells.
// The visitor only inspects resolved syntax; it never runs user code.
func (c *checker) withoutConditionWrites(node ast.Expression, base flowFacts) flowFacts {
	result := maps.Clone(base)
	ast.Rewrite(node, func(n ast.Node) (ast.Node, bool) {
		name, ok := n.(*ast.Identifier)
		if ok {
			c.invalidateWrite(name, result)
		}
		return n, true
	})
	return result
}

func (c *checker) invalidateWrite(name *ast.Identifier, facts flowFacts) {
	ref, ok := c.result.Analysis.References[name]
	if !ok {
		return
	}
	switch ref.Use {
	case semantic.Write, semantic.ReadWrite:
		delete(facts, ref.Binding)
	}
}
