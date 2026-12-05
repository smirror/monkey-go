package object

import (
	"monkey-go/src/sequence"
	"slices"
	"strings"
)

// Matrix owns a rectangular, nonempty row-major slice of ordinary values.
// Shape cannot be changed by an element update. The slice is never exposed.
type Matrix struct {
	rows, columns int
	elements []Object
}

func NewMatrix(rows, columns int, elements []Object) (*Matrix, bool) {
	if rows <= 0 || columns <= 0 || len(elements)%columns != 0 || len(elements)/columns != rows {
		return nil, false
	}
	for _, value := range elements {
		if !validMatrixValue(value) {
			return nil, false
		}
	}
	return &Matrix{rows: rows, columns: columns, elements: slices.Clone(elements)}, true
}

func validMatrixValue(value Object) bool {
	return value != nil && value.Type() != NULL_OBJ && value.Type() != ERROR_OBJ
}

func (m *Matrix) Type() ObjectType { return MATRIX_OBJ }

func (m *Matrix) Shape() (int, int) { return m.rows, m.columns }

func (m *Matrix) offset(row, column int64) (int, bool) {
	r, present := sequence.Position(m.rows, row)
	if !present {
		return 0, false
	}
	c, present := sequence.Position(m.columns, column)
	if !present {
		return 0, false
	}
	return r*m.columns + c, true
}

func (m *Matrix) At(row, column int64) (Object, bool) {
	offset, present := m.offset(row, column)
	if !present {
		return nil, false
	}
	return m.elements[offset], true
}

// With returns a new matrix, sharing only the unchanged element values.
func (m *Matrix) With(row, column int64, value Object) (*Matrix, bool) {
	offset, present := m.offset(row, column)
	if !present || !validMatrixValue(value) {
		return nil, false
	}
	elements := slices.Clone(m.elements)
	elements[offset] = value
	return &Matrix{rows: m.rows, columns: m.columns, elements: elements}, true
}

func (m *Matrix) ToArray() *Array {
	rows := make([]Object, m.rows)
	for r := range rows {
		start := r * m.columns
		rows[r] = &Array{Elements: slices.Clone(m.elements[start:start+m.columns])}
	}
	return &Array{Elements: rows}
}

func (m *Matrix) Inspect() string {
	if m.rows == 0 || m.columns == 0 {
		return "[invalid matrix]"
	}
	rows := make([]string, m.rows)
	for r := range rows {
		items := make([]string, m.columns)
		for c := range items {
			items[c] = m.elements[r*m.columns+c].Inspect()
		}
		rows[r] = strings.Join(items, ", ")
	}
	text := strings.Join(rows, "; ")
	if m.rows == 1 {
		text += ";"
	}
	return "[" + text + "]"
}

func (c *valueComparison) matrices(left, right *Matrix) (bool, error) {
	if left.rows != right.rows || left.columns != right.columns {
		return false, nil
	}
	return c.sequences(left.elements, right.elements)
}
