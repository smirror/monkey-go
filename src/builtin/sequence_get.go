package builtin

import "monkey-go/src/object"

// Get accepts either positional coordinates or one coordinate array.
// A missing coordinate or an out-of-range coordinate is absence, not an error.
// Arguments have already been evaluated in source order by the evaluator.
func sequenceGet(args []object.Object, rank int, at func([]int64) (object.Object, bool)) object.Object {
	coords, ok := sequenceCoordinates(args)
	if !ok {
		return runtimeError("sequence coordinates must be INTEGER or an array of integers")
	}
	if len(coords) != rank {
		return &object.Option{}
	}
	value, present := at(coords)
	if !present {
		return &object.Option{}
	}
	return presentElement(value)
}

func sequenceCoordinates(args []object.Object) ([]int64, bool) {
	if len(args) == 1 {
		if _, ok := args[0].(*object.Array); ok {
			return integerCoordinates(args[0])
		}
	}
	coords := make([]int64, len(args))
	for i, arg := range args {
		value, ok := arg.(*object.Integer)
		if !ok {
			return nil, false
		}
		coords[i] = value.Value
	}
	return coords, true
}
