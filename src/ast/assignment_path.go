package ast

import "slices"

// AssignmentPath describes a mutable root and its ordered coordinates.
// It is shared by lexical resolution, type checking and interpretation.
type AssignmentPath struct {
	Root    *Identifier
	Indices []Expression
}

func AssignmentPathOf(expr Expression) AssignmentPath {
	var path AssignmentPath
	for expr != nil {
		switch node := expr.(type) {
		case *Identifier:
			path.Root = node
			slices.Reverse(path.Indices)
			return path
		case *IndexExpression:
			indices := node.Indices()
			if len(indices) == 0 {
				return AssignmentPath{}
			}
			for i := len(indices) - 1; i >= 0; i-- {
				path.Indices = append(path.Indices, indices[i])
			}
			expr = node.Left
		case *MacroExpansion:
			expr = assignmentExpansion(node)
		default:
			return AssignmentPath{}
		}
	}
	return AssignmentPath{}
}

func assignmentExpansion(node *MacroExpansion) Expression {
	if node.Body == nil || len(node.Body.Statements) != 1 {
		return nil
	}
	stmt, ok := node.Body.Statements[0].(*ExpressionStatement)
	if !ok {
		return nil
	}
	return stmt.Expression
}
