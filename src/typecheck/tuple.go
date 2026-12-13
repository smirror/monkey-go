package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) tuple(node *ast.TupleLiteral, expected *types.Type, ret *returns) *types.Type {
	hints := c.tupleHints(node, expected)
	values := make([]*types.Type, len(node.Elements))
	exits := false
	for i, element := range node.Elements {
		if name,ok:=element.(*ast.Identifier);node.ModuleExports && ok && c.result.Analysis.TypeExports[name] {
			if _,ok:=c.exportedType(name.Value);!ok {
				if _, generic := c.genericAliases[name.Value]; generic {
					c.errorAt(name.Span(),"exporting a generic alias is not supported yet; export a concrete application")
				} else { c.errorAt(name.Span(),"only declared types and interface contracts can be exported as types") }
			}
			values[i]=c.note(name,types.UnitType) // analysis-only placeholder; erased before execution
			continue
		}
		actual := c.expression(element, contextualParameterType(hints, i), ret)
		values[i] = actual
		if actual.Kind() == types.Never {
			exits = true
		}
	}
	if exits {
		return types.NeverType
	}
	// Contextual construction checks each position before adopting the
	// expected descriptor. Subsequent tuple assignments stay invariant.
	if hints != nil {
		return expected
	}
	return construct(types.Tuple, values...)
}

func (c *checker) tupleHints(node *ast.TupleLiteral, expected *types.Type) []*types.Type {
	if expected.Kind() != types.Tuple {
		return nil
	}
	hints := expected.Arguments()
	if len(hints) != len(node.Elements) {
		c.errorAt(node.Span(), "Tuple has %d elements, expected %d", len(node.Elements), len(hints))
		return nil
	}
	return hints
}

func contextualParameterType(hints []*types.Type, i int) *types.Type {
	if i < len(hints) {
		return hints[i]
	}
	return nil
}

// A fixed tuple length makes literal positions precise. Computed indices
// retain the ordinary value-or-None contract and get wraps the payload.
type indexSite struct {
	syntax ast.Expression
	span token.Span
	optional bool
}

func (c *checker) positionalIndexType(collection, index *types.Type, site indexSite) *types.Type {
	collection = c.solver.Resolve(collection)
	if collection.Kind() != types.Tuple {
		return c.indexType(collection, index, site.span, site.optional)
	}
	if !c.require(index, types.I64, site.span) {
		return nil
	}
	if index.Kind() == types.Never {
		return index
	}
	return c.tupleIndexType(collection.Arguments(), site.syntax, site.optional)
}

func (c *checker) tupleIndexType(elements []*types.Type, syntax ast.Expression, optional bool) *types.Type {
	if position, known := literalTuplePosition(syntax); known {
		payload := tuplePositionType(elements, position)
		if optional {
			return construct(types.Option, payload)
		}
		if payload.Kind() == types.Never {
			return types.NoneType
		}
		return payload
	}
	payload := c.join(elements...)
	if optional {
		return construct(types.Option, payload)
	}
	return c.join(payload, types.NoneType)
}

func literalTuplePosition(expr ast.Expression) (int64, bool) {
	switch node := expr.(type) {
	case *ast.IntegerLiteral:
		return node.Value, true
	case *ast.PrefixExpression:
		if node.Operator == "-" {
			if literal, ok := node.Right.(*ast.IntegerLiteral); ok {
				return -literal.Value, true
			}
		}
	}
	return 0, false
}

func tuplePositionType(elements []*types.Type, index int64) *types.Type {
	element, present := sequence.At(elements, index)
	if !present {
		return types.NeverType
	}
	return element
}
