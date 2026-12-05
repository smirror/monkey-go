package ast

import "slices"

// AssignmentPath describes a mutable root and ordered storage accesses.
// Steps retain each bracket's coordinate group and each named field, so
// a Matrix consumes exactly two coordinates within its own bracket.
// Steps are IndexExpression or FieldExpression nodes, not ordinary reads.
type AssignmentPath struct {
	Root  *Identifier
	Steps []Expression
}

func AssignmentPathOf(expr Expression) AssignmentPath {
	var path AssignmentPath
	for expr != nil {
		switch node := expr.(type) {
		case *Identifier:
			path.Root = node
			slices.Reverse(path.Steps)
			return path
		case *IndexExpression:
			if len(node.Indices()) == 0 {
				return AssignmentPath{}
			}
			path.Steps = append(path.Steps, node)
			expr = node.Left
		case *FieldExpression:
			path.Steps = append(path.Steps, node)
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
