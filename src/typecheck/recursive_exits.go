package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Return types alone miss calls whose values are discarded. Compute a
// separate least fixed point for normal completion. No body is type-checked
// again: a newly reachable exit only wakes callers that depended on it.
// Unknown constructs conservatively allow a return; this isn't a general
// termination test.
func (c *checker) markReturnPaths(group []recursiveFunction) {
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
		if paths.block(group[i].fn.Body) == 0 {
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
}

type returnPaths struct {
	*checker
	members map[semantic.BindingID]int
	group   []recursiveFunction
}

// Zero means no exit. An explicit return escapes the surrounding sequence;
// only a fallthrough path can reach its next statement.
type exits uint8

const (
	continues exits = 1 << iota
	returnsValue
)

func (e exits) then(next exits) exits {
	if e&continues == 0 {
		return e
	}
	return e&returnsValue | next
}

func (p returnPaths) block(block *ast.BlockStatement) exits {
	paths := continues
	if block == nil {
		return paths
	}
	for _, stmt := range block.Statements {
		if paths&continues == 0 {
			break
		}
		switch n := stmt.(type) {
		case *ast.ExpressionStatement:
			paths = paths.then(p.expression(n.Expression))
		case *ast.LetStatement:
			paths = paths.then(p.expression(n.Value))
		case *ast.DestructureStatement:
			paths = paths.then(p.expression(n.Value))
		case *ast.ReturnStatement:
			return paths.then(p.expression(n.ReturnValue).then(returnsValue))
		case *ast.BlockStatement:
			paths = paths.then(p.block(n))
		case *ast.ForInStatement:
			paths = paths.then(p.loop(n.Iterable, n.Body))
		case *ast.WhileStatement:
			paths = paths.then(p.loop(n.Condition, n.Body))
		case *ast.BreakStatement, *ast.ContinueStatement:
			return paths & returnsValue
		case *ast.StructStatement, *ast.EnumStatement, *ast.TypeAliasStatement,
			*ast.MethodStatement, *ast.InterfaceStatement, *ast.ImplStatement:
			// Declaring a type or method doesn't run its body.
		default:
			paths |= returnsValue
		}
	}
	return paths
}

func (p returnPaths) loop(input ast.Expression, body *ast.BlockStatement) exits {
	// The input is mandatory, but the loop may take zero iterations.
	return p.expression(input).then(continues | p.block(body)&returnsValue)
}

func (p returnPaths) expression(expr ast.Expression) exits {
	switch n := expr.(type) {
	case nil, *ast.Identifier, *ast.IntegerLiteral, *ast.Boolean, *ast.StringLiteral,
		*ast.FloatLiteral, *ast.FixedLiteral, *ast.WideIntegerLiteral, *ast.UnitLiteral,
		*ast.FunctionLiteral, *ast.MacroLiteral:
		return continues
	case *ast.PrefixExpression:
		return p.expression(n.Right)
	case *ast.InfixExpression:
		right := p.expression(n.Right)
		if token.IsLogical(n.Operator) {
			right |= continues
		}
		return p.expression(n.Left).then(right)
	case *ast.IfExpression:
		return p.expression(n.Condition).then(p.block(n.Consequence) | p.block(n.Alternative))
	case *ast.MatchExpression:
		var branches exits
		for _, arm := range n.Arms {
			branches |= p.expression(arm.Guard).then(p.block(arm.Body))
		}
		return p.expression(n.Subject).then(branches)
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
		paths := continues
		for _, field := range n.Fields {
			paths = paths.then(p.expression(field.Value))
		}
		return paths
	case *ast.HashMapLiteral:
		paths := continues
		for _, pair := range n.Pairs {
			paths = paths.then(p.expression(pair.Key)).then(p.expression(pair.Value))
		}
		return paths
	case *ast.FieldExpression:
		return p.expression(n.Left)
	case *ast.IndexExpression:
		return p.expression(n.Left).then(p.expression(n.Index)).then(p.elements(n.AdditionalIndices))
	case *ast.SliceExpression:
		return p.expression(n.Left).then(p.expression(n.Start)).then(p.expression(n.Stop))
	case *ast.MacroExpansion:
		return p.block(n.Body)
	case *ast.PropagateExpression:
		return p.expression(n.Operand).then(continues | returnsValue)
	case *ast.DynamicExpression:
		return p.expression(n.Value)
	case *ast.SpecializedExpression:
		return p.expression(n.Value)
	}
	return continues | returnsValue
}

func (p returnPaths) elements(elements []ast.Expression) exits {
	paths := continues
	for _, element := range elements {
		paths = paths.then(p.expression(element))
	}
	return paths
}

func (p returnPaths) callPaths(n *ast.CallExpression) exits {
	paths := p.expression(n.Function)
	modes := p.result.CallModes[n]
	for i, arg := range n.Arguments {
		if i >= len(modes) || modes[i] == semantic.UnresolvedMode {
			// A missing mode (e.g. during error recovery) can make an
			// argument optional, but cannot invent a return in its caller.
			paths = paths.then(continues | p.expression(arg)&returnsValue)
		} else if modes[i] == semantic.Eager {
			paths = paths.then(p.expression(arg))
		}
	}
	if name, ok := n.Function.(*ast.Identifier); ok {
		if j, found := p.members[p.result.Analysis.References[name].Binding]; found && !p.group[j].canReturn {
			return paths.then(0)
		}
	}
	if p.nodes[n].Kind() == types.Never {
		return paths.then(0)
	}
	return paths
}
