package ast

import (
	"maps"
	"slices"
)

// Modifier transforms AST nodes. Modify traverses children before their parents
// and copies nodes so reusable macro definitions are not mutated.
type Modifier func(Node) Node

func Modify(node Node, fn Modifier) Node {
	if node == nil {
		return nil
	}
	return fn(copyChildren(node, func(child Node) Node {
		return Modify(child, fn)
	}))
}

// Rewriter replaces a node before visiting its children. Returning false stops
// traversal at the replacement, which is useful when inserting argument syntax.
// The callback must treat its input as immutable and owns skipped replacements.
type Rewriter func(Node) (Node, bool)

func Rewrite(node Node, fn Rewriter) Node {
	if node == nil {
		return nil
	}
	replacement, descend := fn(node)
	if !descend {
		return replacement
	}
	return copyChildren(replacement, func(child Node) Node {
		return Rewrite(child, fn)
	})
}

func copyChildren(node Node, visit Modifier) Node {
	switch n := node.(type) {
	case *Program:
		copyNode := *n
		copyNode.Statements = modifyNodes(n.Statements, visit)
		return &copyNode
	case *Contract:
		return n.copy(visit)
	case *TypeExpression:
		return modifyTypeChildren(n, visit)
	case *Pattern:
		return modifyPattern(n, visit)
	case *MatchExpression:
		return modifyMatch(n, visit)
	case Statement:
		return modifyStatementChildren(n, visit)
	case Expression:
		return modifyExpressionChildren(n, visit)
	}
	return node
}

func modifyStatementChildren(node Statement, visit Modifier) Statement {
	switch n := node.(type) {
	case *ExpressionStatement:
		copyNode := *n
		copyNode.Expression = modifyExpression(n.Expression, visit)
		return &copyNode
	case *ReturnStatement:
		copyNode := *n
		copyNode.ReturnValue = modifyExpression(n.ReturnValue, visit)
		return &copyNode
	case *BreakStatement:
		return copyValue(n)
	case *ContinueStatement:
		return copyValue(n)
	case *ForInStatement:
		copyNode := *n
		if n.Variable != nil {
			copyNode.Variable = copyIdentifier(n.Variable, visit)
		}
		copyNode.Pattern = copyPattern(n.Pattern, visit)
		copyNode.ResolvedBindings = maps.Clone(n.ResolvedBindings)
		copyNode.Iterable = modifyExpression(n.Iterable, visit)
		copyNode.Body = modifyBlock(n.Body, visit)
		return &copyNode
	case *WhileStatement:
		copyNode := *n
		copyNode.Pattern = copyPattern(n.Pattern, visit)
		copyNode.Condition = modifyExpression(n.Condition, visit)
		copyNode.Body = modifyBlock(n.Body, visit)
		return &copyNode
	case *BlockStatement:
		copyNode := *n
		copyNode.Statements = modifyNodes(n.Statements, visit)
		return &copyNode
	}
	return modifyDeclarationChildren(node, visit)
}

func modifyDeclarationChildren(node Statement, visit Modifier) Statement {
	switch n := node.(type) {
	case *DestructureStatement:
		return modifyDestructure(n, visit)
	case *TypeStatement:
		return modifyTypeStatement(n, visit)
	case *StructStatement:
		return modifyStruct(n, visit)
	case *EnumStatement:
		return modifyEnum(n, visit)
	case *InterfaceStatement:
		return modifyInterface(n,visit)
	case *ImplStatement:
		return modifyImpl(n, visit)
	case *MethodStatement:
		out := *n
		out.Binding = copyIdentifier(n.Binding, visit)
		out.Receiver = modifyType(n.Receiver, visit)
		out.ReceiverParameters=modifyNodes(n.ReceiverParameters,visit)
		out.Function = visit(n.Function).(*FunctionLiteral)
		return &out
	case *LetStatement:
		copyNode := *n
		copyNode.Name = copyIdentifier(n.Name, visit)
		copyNode.AssociatedType = modifyType(n.AssociatedType,visit)
		copyNode.Value = modifyExpression(n.Value, visit)
		return &copyNode
	}
	return node
}

func modifyExpressionChildren(node Expression, visit Modifier) Expression {
	switch n := node.(type) {
	case *DynamicExpression:
		out:=*n
		out.Value=modifyExpression(n.Value,visit)
		return &out
	case *SpecializedExpression:
		out:=*n
		out.Value=modifyExpression(n.Value,visit)
		return &out
	case *PrefixExpression:
		copyNode := *n
		copyNode.Right = modifyExpression(n.Right, visit)
		return &copyNode
	case *InfixExpression:
		copyNode := *n
		copyNode.Left = modifyExpression(n.Left, visit)
		copyNode.Right = modifyExpression(n.Right, visit)
		return &copyNode
	case *IfExpression:
		copyNode := *n
		copyNode.Condition = modifyExpression(n.Condition, visit)
		copyNode.Consequence = modifyBlock(n.Consequence, visit)
		copyNode.Alternative = modifyBlock(n.Alternative, visit)
		return &copyNode
	case *CallExpression:
		copyNode := *n
		copyNode.Function = modifyExpression(n.Function, visit)
		copyNode.Arguments = modifyNodes(n.Arguments, visit)
		return &copyNode
	case *MacroExpansion:
		return modifyExpansion(n, visit)
	case *PropagateExpression:
		return modifyPropagation(n, visit)
	default:
		return modifyAccessChildren(node, visit)
	}
}

func modifyAccessChildren(node Expression, visit Modifier) Expression {
	switch n := node.(type) {
	case *SliceExpression:
		copyNode := *n
		copyNode.Left = modifyExpression(n.Left, visit)
		copyNode.Start = modifyExpression(n.Start, visit)
		copyNode.Stop = modifyExpression(n.Stop, visit)
		if cols := n.Columns; cols != nil {
			copyNode.Columns = &SliceRange{Start: modifyExpression(cols.Start, visit), Stop: modifyExpression(cols.Stop, visit)}
		}
		return &copyNode
	case *IndexExpression:
		copyNode := *n
		copyNode.Left = modifyExpression(n.Left, visit)
		copyNode.Index = modifyExpression(n.Index, visit)
		if n.AdditionalIndices != nil {
			copyNode.AdditionalIndices = modifyNodes(n.AdditionalIndices, visit)
		}
		if n.TypeArguments != nil {
			copyNode.TypeArguments = modifyNodes(n.TypeArguments, visit)
		}
		return &copyNode
	case *RecordLiteral:
		return modifyRecord(n, visit)
	case *EnumLiteral:
		return modifyEnumLiteral(n, visit)
	case *FieldExpression:
		return modifyField(n, visit)
	default:
		return modifyLiteralChildren(node, visit)
	}
}

func modifyLiteralChildren(node Expression, visit Modifier) Expression {
	switch n := node.(type) {
	case *FunctionLiteral:
		copyNode := *n
		if n.TypeParameters != nil {
			copyNode.TypeParameters = modifyNodes(n.TypeParameters, visit)
		}
		copyNode.Parameters = copyIdentifiers(n.Parameters, visit)
		copyNode.LocalCaptures = slices.Clone(n.LocalCaptures)
		copyNode.ReturnType = modifyType(n.ReturnType, visit)
		copyNode.Contract = modifyContract(n.Contract, visit)
		copyNode.Body = modifyBlock(n.Body, visit)
		return &copyNode
	case *MacroLiteral:
		copyNode := *n
		copyNode.Parameters = copyIdentifiers(n.Parameters, visit)
		copyNode.Body = modifyBlock(n.Body, visit)
		return &copyNode
	case *ArrayLiteral:
		copyNode := *n
		copyNode.Elements = modifyNodes(n.Elements, visit)
		return &copyNode
	case *MatrixLiteral:
		copyNode := *n
		copyNode.Elements = modifyNodes(n.Elements, visit)
		return &copyNode
	case *TupleLiteral:
		return modifyTuple(n, visit)
	case *HashMapLiteral:
		return modifyHashLiteral(n,visit)
	}
	return copyLiteral(node, visit)
}

func copyLiteral(node Expression, visit Modifier) Expression {
	switch n := node.(type) {
	case *Identifier:
		return copyIdentifier(n, visit)
	case *IntegerLiteral:
		return copyValue(n)
	case *WideIntegerLiteral:
		return copyValue(n)
	case *FloatLiteral:
		return copyValue(n)
	case *FixedLiteral:
		return copyValue(n)
	case *UnitLiteral:
		return copyValue(n)
	case *Boolean:
		return copyValue(n)
	case *StringLiteral:
		return copyValue(n)
	}
	return node
}

func modifyExpansion(node *MacroExpansion, visit Modifier) *MacroExpansion {
	copyNode := *node
	copyNode.Body = modifyBlock(node.Body, visit)
	if node.Call != nil {
		copyNode.Call = copyTree(node.Call).(*CallExpression)
	}
	return &copyNode
}

func copyTree(node Node) Node {
	return copyChildren(node, copyTree)
}

func copyValue[T any](node *T) *T {
	if node == nil {
		return nil
	}
	copyNode := *node
	return &copyNode
}

func copyIdentifiers(nodes []*Identifier, visit Modifier) []*Identifier {
	if nodes == nil {
		return nil
	}
	copied := make([]*Identifier, len(nodes))
	for i, node := range nodes {
		copied[i] = copyIdentifier(node, visit)
	}
	return copied
}

func modifyNodes[T Node](nodes []T, visit Modifier) []T {
	rewritten := make([]T, len(nodes))
	for i, node := range nodes {
		if Node(node) != nil {
			rewritten[i] = visit(node).(T)
		}
	}
	return rewritten
}

func modifyExpression(node Expression, visit Modifier) Expression {
	if node == nil {
		return nil
	}
	return visit(node).(Expression)
}

func modifyContract(node *Contract, visit Modifier) *Contract {
	if node == nil {
		return nil
	}
	return visit(node).(*Contract)
}

func modifyBlock(node *BlockStatement, visit Modifier) *BlockStatement {
	if node == nil {
		return nil
	}
	return visit(node).(*BlockStatement)
}

func modifyTuple(node *TupleLiteral, visit Modifier) *TupleLiteral {
	copyNode := *node
	copyNode.Elements = modifyNodes(node.Elements, visit)
	return &copyNode
}

func modifyHashLiteral(n *HashMapLiteral,visit Modifier)*HashMapLiteral{
	copyNode:=*n
	if n.Pairs==nil{return &copyNode}
	copyNode.Pairs=make([]HashLiteralPair,len(n.Pairs))
	for i,pair:=range n.Pairs{copyNode.Pairs[i]=HashLiteralPair{Key:modifyExpression(pair.Key,visit),Value:modifyExpression(pair.Value,visit)}}
	return &copyNode
}
