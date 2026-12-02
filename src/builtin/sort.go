package builtin

import (
	"monkey-go/src/object"
	"slices"
)

// lessFunc returns whether left must precede right and can terminate sorting
// with the callback's original error.
type lessFunc func(left, right object.Object) (bool, *object.Error)

func Sort(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) < 1 || len(args) > 2 {
		return runtimeError("wrong number of arguments to `sort`. got=%d, want=1..2", len(args))
	}
	array, ok := args[0].(*object.Array)
	if !ok {
		return runtimeError("argument 1 to `sort` must be ARRAY, got %s", args[0].Type())
	}
	less, err := sortComparator(resolve, array.Elements, args[1:])
	if err != nil {
		return err
	}
	values := slices.Clone(array.Elements)
	if err := mergeSort(values, make([]object.Object, len(values)), less); err != nil {
		return err
	}
	return &object.Array{Elements: values}
}

func sortComparator(resolve ResolveCallback, values []object.Object, args []object.Object) (lessFunc, *object.Error) {
	if len(args) == 0 {
		return defaultComparator(values)
	}
	call, err := resolve(args[0], 2)
	if err != nil {
		return nil, err
	}
	return func(left, right object.Object) (bool, *object.Error) {
		return predicateResult("sort", call(left, right))
	}, nil
}

func defaultComparator(values []object.Object) (lessFunc, *object.Error) {
	if len(values) == 0 {
		return numericLess, nil
	}
	if _, ok := values[0].(*object.String); ok {
		return stringComparator(values)
	}
	return numericComparator(values)
}

func stringComparator(values []object.Object) (lessFunc, *object.Error) {
	for _, value := range values {
		if _, ok := value.(*object.String); !ok {
			return nil, runtimeError("sort requires all strings or all numbers without a comparator")
		}
	}
	return stringLess, nil
}

func numericComparator(values []object.Object) (lessFunc, *object.Error) {
	for _, value := range values {
		if err := sortableNumber(value); err != nil {
			return nil, err
		}
	}
	return numericLess, nil
}

func sortableNumber(value object.Object) *object.Error {
	switch number := value.(type) {
	case *object.Integer:
		return nil
	case *object.Float:
		if !isFinite(number.Value) {
			return runtimeError("non-finite float value")
		}
		return nil
	default:
		return runtimeError("sort requires all strings or all numbers without a comparator")
	}
}

func numericLess(left, right object.Object) (bool, *object.Error) {
	return object.CompareNumbers(left, right) < 0, nil
}

func stringLess(left, right object.Object) (bool, *object.Error) {
	return left.(*object.String).Value < right.(*object.String).Value, nil
}

// Stable merge sort uses O(n) workspace and O(log n) recursion. Unlike a
// standard sort callback that cannot return errors, it stops immediately.
func mergeSort(values, work []object.Object, less lessFunc) *object.Error {
	if len(values) < 2 {
		return nil
	}
	mid := len(values) / 2
	if err := mergeSort(values[:mid], work[:mid], less); err != nil {
		return err
	}
	if err := mergeSort(values[mid:], work[mid:], less); err != nil {
		return err
	}
	if err := mergeRuns(values[:mid], values[mid:], work, less); err != nil {
		return err
	}
	copy(values, work)
	return nil
}

func mergeRuns(left, right, out []object.Object, less lessFunc) *object.Error {
	for len(left) > 0 && len(right) > 0 {
		takeRight, err := less(right[0], left[0])
		if err != nil {
			return err
		}
		if takeRight {
			out[0], right = right[0], right[1:]
		} else {
			out[0], left = left[0], left[1:]
		}
		out = out[1:]
	}
	copy(out, left)
	copy(out, right)
	return nil
}
