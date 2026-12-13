package builtin

import "monkey-go/src/object"

func matrixGet(matrix *object.Matrix, coords []object.Object) object.Object {
	return sequenceGet(coords, 2, func(indices []int64) (object.Object, bool) {
		return matrix.At(indices[0], indices[1])
	})
}

// MatrixShape returns the logical axis lengths of any sequence as a fresh Array.
func MatrixShape(args ...object.Object) object.Object {
	return unary("shape", args, func(value object.Object) object.Object {
		switch v := value.(type) {
		case *object.Array:
			return shapeArray([]int{v.Len()})
		case *object.Matrix:
			rows, columns := v.Shape()
			return shapeArray([]int{rows, columns})
		case *object.Tensor:
			return shapeArray(v.Shape())
		default:
			return runtimeError("shape requires Array, Matrix or Tensor")
		}
	})
}

func MatrixToNestedArray(args ...object.Object) object.Object {
	return matrixUnary("to_nested_array", args, func(matrix *object.Matrix) object.Object {
		return matrix.ToArray()
	})
}

func matrixUnary(name string, args []object.Object, apply func(*object.Matrix) object.Object) object.Object {
	return unary(name, args, func(value object.Object) object.Object {
		matrix, ok := value.(*object.Matrix)
		if !ok {
			return runtimeError("%s requires MATRIX", name)
		}
		return apply(matrix)
	})
}

// Explicit conversion is fallible: a ragged array is still a
// valid Array, so shape mismatch is a recoverable error, not a diagnostic.
func ArrayToMatrix(args ...object.Object) object.Object {
	return arrayUnary("to_matrix", args, arrayToMatrix)
}

func arrayToMatrix(array *object.Array) object.Object {
	columns := -1
	var elements []object.Object
	it := array.Iterator()
	for value, present := it.Next(); present; value, present = it.Next() {
		row, ok := value.(*object.Array)
		if !ok {
			return runtimeError("to_matrix requires an array of arrays")
		}
		if columns < 0 {
			columns = row.Len()
		}
		if row.Len() != columns {
			return Err(&object.String{Value: "matrix requires rectangular rows"})
		}
		for i := 0; i < row.Len(); i++ {
			item, _ := row.At(int64(i))
			elements = append(elements, item)
		}
	}
	if columns < 0 {columns=0}
	matrix, ok := object.NewMatrix(array.Len(), columns, elements)
	if !ok {
		return runtimeError("matrix requires ordinary non-null elements")
	}
	return Ok(matrix)
}
