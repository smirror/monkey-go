package types

import (
	"fmt"
	"slices"
	"strconv"
)

// A natural is a separate sort of generic argument. Keeping variables in
// the existing solver preserves rigidity, occurs checks and substitution;
// decimal literal IDs are disjoint from all value type IDs.
func (t *Type) IsNatural() bool {
	return t.Kind() == Natural || t.Kind() == Variable && t.naturalVariable
}

func NaturalLiteral(n int64) *Type {
	if n < 0 {
		return nil
	}
	return &Type{kind: Natural, naturalValue: n, id: ID(strconv.FormatInt(n, 10))}
}

func (s *Solver) NewRigidNatural(name string) *Type {
	v := s.NewRigidVariable(name)
	v.naturalVariable = true
	return v
}

// FreshArgument preserves the sort even when the parameter is phantom.
func FreshArgument(param *Type) *Type {
	v := FreshVariable()
	v.naturalVariable = param.IsNatural()
	return v
}

// Shapes belong to the nominal declaration, not the field's sequence
// type. Projecting a field therefore still yields an ordinary sequence.
type shapeAxis struct {
	parameter int // -1 for a literal
	literal   *Type
}

// DefineShapedStruct validates the correspondence once, before publishing
// the family. Store parameter positions so every specialized application
// reads the same axes directly from its own nominal arguments.
func (g *GenericNominalGroup) DefineShapedStruct(n *Nominal, fields []Field, shapes map[int][]*Type) error {
	if !g.canDefine(n, Struct) {
		return fmt.Errorf("invalid or repeated generic struct definition")
	}
	bound, err := n.bindFieldShapes(fields, shapes)
	if err != nil {
		return err
	}
	if err := g.DefineStruct(n, fields); err != nil {
		return err
	}
	n.shapes = bound
	return nil
}

func (n *Nominal) bindFieldShapes(fields []Field, shapes map[int][]*Type) (map[int][]shapeAxis, error) {
	bound := make(map[int][]shapeAxis, len(shapes))
	for i, field := range fields {
		axes, specified := shapes[i]
		if err := validateFieldRank(field, len(axes), specified); err != nil {
			return nil, err
		}
		if !specified {
			continue
		}
		shape, err := n.bindAxes(field.Name, axes)
		if err != nil {
			return nil, err
		}
		bound[i] = shape
	}
	if len(bound) != len(shapes) {
		return nil, fmt.Errorf("invalid field index in shape declaration")
	}
	return bound, nil
}

func validateFieldRank(field Field, count int, specified bool) error {
	rank, fixed := field.Type.SequenceRank()
	if specified {
		if fixed && count == rank {
			return nil
		}
	} else if !fixed && field.Type.Kind() != Tensor {
		return nil // non-sequence fields have no shape
	}
	return fmt.Errorf("field %s requires a fixed-rank sequence and one shape dimension per axis", field.Name)
}

func (n *Nominal) bindAxes(name string, axes []*Type) ([]shapeAxis, error) {
	bound := make([]shapeAxis, len(axes))
	for i, axis := range axes {
		if axis.Kind() == Natural {
			bound[i] = shapeAxis{parameter: -1, literal: axis}
			continue
		}
		pos := slices.Index(n.parameters, axis)
		if pos < 0 || !axis.IsNatural() {
			return nil, fmt.Errorf("invalid natural dimension for field %s", name)
		}
		bound[i] = shapeAxis{parameter: pos}
	}
	return bound, nil
}

// FieldShape returns the expected axes of a concrete record field. nil
// means unconstrained; a non-nil empty slice represents a rank-zero scalar.
func (t *Type) FieldShape(index int) []int64 {
	if t.Kind() != Struct || t.nominal == nil {
		return nil
	}
	axes, ok := t.nominal.shapes[index]
	if !ok {
		return nil
	}
	shape := make([]int64, len(axes))
	for i, axis := range axes {
		n := axis.literal
		if axis.parameter >= 0 {
			n = t.args[axis.parameter]
		}
		if n.Kind() != Natural {
			return nil // open template, not a runtime record layout
		}
		shape[i] = n.naturalValue
	}
	return shape
}
