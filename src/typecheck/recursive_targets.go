package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
)

// Keep callable identity separate from its signature. A nil target means
// unknown, not non-returning. Immutable products preserve identity per slot.
type returnTarget struct {
	member *recursiveFunction
	slots  []*returnTarget
}

func (p *returnPaths) bindTarget(name *ast.Identifier, target *returnTarget) {
	if target == nil {
		return
	}
	if p.aliases == nil {
		p.aliases = make(map[semantic.BindingID]*returnTarget)
	}
	p.aliases[p.binding(name)] = target
}

func (p *returnPaths) bindPatternTarget(pattern *ast.Pattern, target *returnTarget) {
	if target == nil || pattern == nil {
		return
	}
	switch pattern.Kind {
	case ast.BindingPattern:
		p.bindTarget(pattern.Name, target)
	case ast.TuplePattern:
		if len(pattern.Elements) == len(target.slots) {
			for i, element := range pattern.Elements {
				p.bindPatternTarget(element, target.slots[i])
			}
		}
	}
}

func (p *returnPaths) target(expr ast.Expression) *returnTarget {
	switch n := expr.(type) {
	case *ast.Identifier:
		id := p.result.Analysis.References[n].Binding
		if i, ok := p.members[id]; ok {
			return &returnTarget{member: &p.group[i]}
		}
		return p.aliases[id]
	case *ast.TupleLiteral:
		var result *returnTarget
		for i, item := range n.Elements {
			if value := p.target(item); value != nil {
				if result == nil {
					result = &returnTarget{slots: make([]*returnTarget, len(n.Elements))}
				}
				result.slots[i] = value
			}
		}
		return result
	case *ast.IndexExpression:
		if index, known := literalTuplePosition(n.Index); known && len(n.AdditionalIndices) == 0 {
			if product := p.target(n.Left); product != nil {
				item, _ := sequence.At(product.slots, index)
				return item
			}
		}
	}
	return p.targets[expr]
}

// Intersect target information across normal exits. One differing tuple
// element must not erase a shared callable in another position.
func commonTarget(a, b *returnTarget) *returnTarget {
	if a == nil || b == nil {
		return nil
	}
	if a == b || a.member != nil && a.member == b.member {
		return a
	}
	if len(a.slots) != len(b.slots) {
		return nil
	}
	var result *returnTarget
	for i, left := range a.slots {
		if item := commonTarget(left, b.slots[i]); item != nil {
			if result == nil {
				result = &returnTarget{slots: make([]*returnTarget, len(a.slots))}
			}
			result.slots[i] = item
		}
	}
	return result
}

func (p *returnPaths) mergeTarget(expr ast.Expression, prior *types.Type, block *ast.BlockStatement, value *types.Type) {
	if value == nil {
		return // this arm did not fall through
	}
	var target *returnTarget
	if block != nil && len(block.Statements) != 0 {
		switch tail := block.Statements[len(block.Statements)-1].(type) {
		case *ast.ExpressionStatement:
			target = p.target(tail.Expression)
		case *ast.LetStatement:
			target = p.aliases[p.binding(tail.Name)]
		case *ast.DestructureStatement:
			target = p.target(tail.Value)
		}
	}
	if prior != nil {
		target = commonTarget(p.targets[expr], target)
	}
	if target == nil {
		delete(p.targets, expr)
		return
	}
	if p.targets == nil {
		p.targets = make(map[ast.Expression]*returnTarget)
	}
	p.targets[expr] = target
}
