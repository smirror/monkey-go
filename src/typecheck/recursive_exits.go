package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// A mixed component can hide a non-returning call inside a tuple, a
// polymorphic argument or any other expression. Reconcile strict parents in a
// fresh checker so the ordinary rules construct all enclosing types and
// specializations from live operands. No type variables cross passes.
type recursiveExitHints struct {
	known, found map[ast.Expression]bool
}

// Compute the least fixed point for normal completion. A newly reachable
// exit only wakes callers that depended on it. This pass reads checked syntax;
// it neither type-checks a body again nor emits provisional diagnostics.
func (c *checker) markReturnPaths(group []recursiveFunction) []ast.Expression {
	paths := returnPaths{checker: c, members: make(map[semantic.BindingID]int), group: group}
	var queue []int
	for i, f := range group {
		if !f.shape.explicitResult {
			paths.members[c.binding(f.decl.Name)] = i
			queue = append(queue, i)
		}
	}
	users := make([][]int, len(group))
	queued := make([]bool, len(group))
	for _, i := range queue {
		queued[i] = true
		a := c.result.Analysis
		for id := range a.Frames[a.Functions[group[i].fn]].Captures {
			if j, ok := paths.members[id]; ok {
				users[j] = append(users[j], i)
			}
		}
	}
	for len(queue) != 0 {
		i := queue[0]
		queue = queue[1:]
		queued[i] = false
		if paths.bodyExits(group[i].fn.Body) == nil {
			continue
		}
		group[i].canReturn = true
		for _, j := range users[i] {
			if !queued[j] && !group[j].canReturn {
				queued[j] = true
				queue = append(queue, j)
			}
		}
	}
	// The first exit found by the worklist need not be the last. With all
	// callees settled, collect each reachable explicit return and normal tail.
	paths.collect = true
	for i, f := range group {
		if f.shape.explicitResult {
			continue
		}
		// Collect strict expression sites even in a body with no exits. A
		// provisional comparison result, for example, must not force Bool
		// on an enclosing operator when the comparison never completes.
		group[i].reachable = paths.bodyExits(f.fn.Body)
		if !f.canReturn {
			group[i].reachable = types.NeverType
		}
	}
	return paths.divergent
}

type returnPaths struct {
	*checker
	members   map[semantic.BindingID]int
	group     []recursiveFunction
	collect   bool
	explicit  *types.Type
	locals    map[semantic.BindingID]localExit
	aliases   map[semantic.BindingID]*returnTarget
	targets   map[ast.Expression]*returnTarget
	divergent []ast.Expression
}

type localExit struct {
	checked, reachable *types.Type
}

// A nil path has no fallthrough. Explicit returns accumulate separately:
// a return in one branch cannot make the next statement reachable in another.
func (p *returnPaths) bodyExits(body *ast.BlockStatement) *types.Type {
	p.explicit = nil
	p.locals = nil
	p.aliases, p.targets = nil, nil
	tail := p.block(body)
	return p.merge(p.explicit, tail)
}

func (p *returnPaths) merge(a, b *types.Type) *types.Type {
	if a == nil {
		return b
	}
	if b == nil || !p.collect || types.Equal(a, b) {
		return a
	}
	return p.join(a, b)
}

func (p *returnPaths) value(node ast.Node) *types.Type {
	t := p.nodes[node]
	if t.Kind() == types.Never {
		return nil
	}
	if t == nil {
		// Some syntax (e.g. a type used as a callee) has no value entry.
		return types.UnitType
	}
	return t
}

func (p *returnPaths) block(block *ast.BlockStatement) *types.Type {
	last := types.UnitType
	if block == nil {
		return last
	}
	for _, stmt := range block.Statements {
		if last == nil {
			break
		}
		switch n := stmt.(type) {
		case *ast.ExpressionStatement:
			last = p.expression(n.Expression)
		case *ast.LetStatement:
			last = p.expression(n.Value)
			if last == nil {
				break
			}
			if !n.Mutable {
				p.bindTarget(n.Name, p.target(n.Value))
			}
			if n.Name.Annotation != nil || !types.Equal(p.nodes[n.Value], p.nodes[n]) {
				last = p.value(n)
			} else if p.collect && !n.Mutable && !types.Equal(last, p.nodes[n]) {
				// A local alias must not reintroduce a discarded branch. Keep
				// contextual specializations and flow-narrowed reads intact.
				if p.locals == nil {
					p.locals = make(map[semantic.BindingID]localExit)
				}
				p.locals[p.binding(n.Name)] = localExit{p.nodes[n], last}
			}
		case *ast.DestructureStatement:
			last = p.expression(n.Value)
			if last != nil && !n.Mutable {
				p.bindPatternTarget(n.Pattern, p.target(n.Value))
			}
			if last != nil && n.Annotation != nil {
				last = p.value(n)
			}
		case *ast.ReturnStatement:
			value := p.expression(n.ReturnValue)
			p.explicit = p.merge(p.explicit, value)
			return nil
		case *ast.BlockStatement:
			last = p.block(n)
		case *ast.ForInStatement:
			last = p.loop(n.Iterable, n.Body)
		case *ast.WhileStatement:
			last = p.loop(n.Condition, n.Body)
		case *ast.BreakStatement, *ast.ContinueStatement:
			return nil
		default:
			// Declaring a type or method doesn't run its body.
			last = p.value(stmt)
		}
	}
	return last
}

func (p *returnPaths) loop(input ast.Expression, body *ast.BlockStatement) *types.Type {
	if p.expression(input) == nil {
		return nil
	}
	p.block(body) // possible returns, but zero iterations are also possible
	return types.UnitType
}

func (p *returnPaths) expression(expr ast.Expression) *types.Type {
	switch n := expr.(type) {
	case nil:
		return types.UnitType
	case *ast.Identifier:
		if local, ok := p.locals[p.result.Analysis.References[n].Binding]; ok && types.Equal(p.nodes[n], local.checked) {
			return local.reachable
		}
	case *ast.IfExpression:
		if p.expression(n.Condition) == nil {
			return nil
		}
		left := p.block(n.Consequence)
		if n.Alternative == nil {
			if left == nil && definitelyExits(n.Condition, types.NeverType) {
				return nil
			}
			return p.value(n) // no else: a normal exit yields Unit
		}
		right := p.block(n.Alternative)
		p.mergeTarget(n, nil, n.Consequence, left)
		p.mergeTarget(n, left, n.Alternative, right)
		return p.merge(left, right)
	case *ast.MatchExpression:
		if p.expression(n.Subject) == nil {
			return nil
		}
		var normal *types.Type
		for _, arm := range n.Arms {
			if p.expression(arm.Guard) != nil {
				value := p.block(arm.Body)
				p.mergeTarget(n, normal, arm.Body, value)
				normal = p.merge(normal, value)
			}
		}
		return normal
	case *ast.MacroExpansion:
		value := p.block(n.Body)
		p.mergeTarget(n, nil, n.Body, value)
		return value
	}
	if !p.operands(expr) {
		// A strict parent cannot produce its declared type when an operand
		// cannot finish. Record the whole chain, not just the recursive leaf.
		// Recompute from operands, never from this expression's prior hint.
		if p.collect {
			p.divergent = append(p.divergent, expr)
		}
		return nil
	}
	return p.value(expr)
}

// Walk operands in evaluation order. Short-circuiting here also prevents
// collecting explicit returns from later operands of a non-returning call.
func (p *returnPaths) operands(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.PrefixExpression:
		return p.expression(n.Right) != nil
	case *ast.InfixExpression:
		if p.expression(n.Left) == nil {
			p.skippedOperand(n.Right)
			return false
		}
		switch rightEvaluation(n) {
		case rightSkipped:
			p.skippedOperand(n.Right)
			return true
		case rightRequired:
			return p.expression(n.Right) != nil
		default:
			p.expression(n.Right) // possible returns, but the skip path survives
			return true
		}
	case *ast.CallExpression:
		return p.callPaths(n)
	case *ast.TupleLiteral:
		return p.elements(n.Elements)
	case *ast.ArrayLiteral:
		return p.elements(n.Elements)
	case *ast.MatrixLiteral:
		return p.elements(n.Elements)
	case *ast.EnumLiteral:
		return p.elements(n.Elements)
	case *ast.RecordLiteral:
		for _, field := range n.Fields {
			if p.expression(field.Value) == nil {
				return false
			}
		}
	case *ast.HashMapLiteral:
		for _, pair := range n.Pairs {
			if p.expression(pair.Key) == nil || p.expression(pair.Value) == nil {
				return false
			}
		}
	case *ast.FieldExpression:
		return p.expression(n.Left) != nil
	case *ast.IndexExpression:
		return p.expression(n.Left) != nil && p.expression(n.Index) != nil && p.elements(n.AdditionalIndices)
	case *ast.SliceExpression:
		return p.slicePaths(n)
	case *ast.PropagateExpression:
		// Propagation requires an explicitly annotated result, not inferred here.
		return p.expression(n.Operand) != nil
	case *ast.DynamicExpression:
		return p.expression(n.Value) != nil
	case *ast.SpecializedExpression:
		return p.expression(n.Value) != nil
	}
	return true
}

// Skipped syntax is type-checked too. Discover Never sites inside it so a
// provisional result cannot leak into overload resolution, but never export
// its explicit returns or let it affect the normal-completion worklist.
func (p *returnPaths) skippedOperand(expr ast.Expression) {
	if !p.collect {
		return
	}
	explicit := p.explicit
	p.expression(expr)
	p.explicit = explicit
}

func (p *returnPaths) slicePaths(n *ast.SliceExpression) bool {
	receiver := p.expression(n.Left)
	if receiver == nil { return false }
	if n.Indexed() && receiver.Kind() == types.None { return true }
	optional := n.Indexed() && noneAlternative(receiver, true).Kind() == types.None
	return p.elements(n.Bounds()) || optional
}

func (p *returnPaths) elements(elements []ast.Expression) bool {
	for _, element := range elements {
		if p.expression(element) == nil {
			return false
		}
	}
	return true
}

func (p *returnPaths) callPaths(n *ast.CallExpression) bool {
	if p.expression(n.Function) == nil {
		return false
	}
	modes := p.result.CallModes[n]
	for i, arg := range n.Arguments {
		if i >= len(modes) || modes[i] == semantic.UnresolvedMode {
			p.expression(arg) // possibly eager during error recovery
		} else if modes[i] == semantic.Eager && p.expression(arg) == nil {
			return false
		}
	}
	// Direct calls are the common case; no product descriptor is needed.
	if name, ok := n.Function.(*ast.Identifier); ok {
		if i, found := p.members[p.result.Analysis.References[name].Binding]; found {
			return p.group[i].canReturn
		}
	}
	if target := p.target(n.Function); target != nil && target.member != nil {
		return target.member.canReturn
	}
	return true
}
