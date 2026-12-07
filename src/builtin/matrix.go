package builtin

import "monkey-go/src/object"

func matrixGet(matrix *object.Matrix, coords []object.Object) object.Object {
	if len(coords) != 2 {
		return runtimeError("get(Matrix, row, column) requires exactly two coordinates")
	}
	row, rok := coords[0].(*object.Integer)
	column, cok := coords[1].(*object.Integer)
	if !rok || !cok {
		return runtimeError("matrix indices must be INTEGER")
	}
	value, present := matrix.At(row.Value, column.Value)
	if !present {
		return &object.Option{}
	}
	return presentElement(value)
}

func MatrixShape(args ...object.Object) object.Object {
	return matrixUnary("shape", args, func(matrix *object.Matrix) object.Object {
		rows, columns := matrix.Shape()
		return &object.Tuple{Elements: []object.Object{
			&object.Integer{Value: int64(rows)}, &object.Integer{Value: int64(columns)},
		}}
	})
}

func MatrixToArray(args ...object.Object) object.Object {
	return matrixUnary("to_array", args, func(matrix *object.Matrix) object.Object {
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

// Explicit conversion is fallible: a ragged or empty array is still a
// valid Array, so shape mismatch is a recoverable error, not a diagnostic.
func ArrayToMatrix(args ...object.Object) object.Object {
	return arrayUnary("to_matrix", args, arrayToMatrix)
}

func arrayToMatrix(array *object.Array) object.Object {
	columns := 0
	var elements []object.Object
	it := array.Iterator()
	for value, present := it.Next(); present; value, present = it.Next() {
		row, ok := value.(*object.Array)
		if !ok {
			return runtimeError("to_matrix requires an array of arrays")
		}
		if columns == 0 {
			columns = row.Len()
		}
		if columns == 0 || row.Len() != columns {
			return Err(&object.String{Value: "matrix requires nonempty rectangular rows"})
		}
		for i := 0; i < row.Len(); i++ {
			item, _ := row.At(int64(i))
			elements = append(elements, item)
		}
	}
	if array.Len() == 0 {
		return Err(&object.String{Value: "matrix requires nonempty rectangular rows"})
	}
	matrix, ok := object.NewMatrix(array.Len(), columns, elements)
	if !ok {
		return runtimeError("matrix requires ordinary non-null elements")
	}
	return Ok(matrix)
}
