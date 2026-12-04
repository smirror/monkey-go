package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/sequence"
)

func evalMatrixLiteral(node *ast.MatrixLiteral, env *object.Environment) object.Object {
	if !node.ValidShape() {
		return newError("invalid rectangular matrix shape")
	}
	elements := evalExpressions(node.Elements, env)
	if len(elements) == 1 && isEvaluationExit(elements[0]) {
		return elements[0]
	}
	matrix, ok := object.NewMatrix(node.Rows, node.Columns, elements)
	if !ok {
		return newError("matrix requires ordinary non-null elements")
	}
	return matrix
}

// The first coordinate is checked before evaluating the second, preserving
// the same left-to-right missing-path semantics as nested Array subscripts.
func evalMatrixSubscript(matrix *object.Matrix, coords []ast.Expression, env *object.Environment) object.Object {
	if len(coords) != 2 {
		return newError("matrix subscript requires exactly two coordinates")
	}
	row, column, present, failure := matrixCoordinates(matrix, coords, env)
	if failure != nil {
		return failure
	}
	if !present {
		return &object.Option{}
	}
	value, _ := matrix.At(row, column)
	return value
}

func matrixCoordinates(matrix *object.Matrix, coords []ast.Expression, env *object.Environment) (int64, int64, bool, object.Object) {
	rows, columns := matrix.Shape()
	row, present, failure := matrixCoordinate(coords[0], rows, env)
	if failure != nil || !present {
		return 0, 0, false, failure
	}
	column, present, failure := matrixCoordinate(coords[1], columns, env)
	return row, column, present, failure
}

func matrixCoordinate(expr ast.Expression, length int, env *object.Environment) (int64, bool, object.Object) {
	value := eval(expr, env)
	if isEvaluationExit(value) {
		return 0, false, value
	}
	index, ok := value.(*object.Integer)
	if !ok {
		return 0, false, withErrorSpan(newError("matrix index must be INTEGER, got %s", value.Type()), expr.Span())
	}
	position, present := sequence.Position(length, index.Value)
	return int64(position), present, nil
}

func captureMatrixSlot(matrix *object.Matrix, coords []ast.Expression, env *object.Environment) (updateSlot, object.Object) {
	if len(coords) != 2 {
		return updateSlot{}, newError("matrix subscript requires exactly two coordinates")
	}
	row, column, present, failure := matrixCoordinates(matrix, coords, env)
	if failure != nil {
		return updateSlot{}, failure
	}
	if !present {
		return updateSlot{}, newError("matrix update index out of range")
	}
	old, _ := matrix.At(row, column)
	return updateSlot{old: old, replace: func(value object.Object) object.Object {
		updated, _ := matrix.With(row, column, value)
		return updated
	}}, nil
}
