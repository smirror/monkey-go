package object

import (
	"fmt"
	"strings"
)

// Matrix is a distinct rank-two value over the shared dense layout.
type Matrix struct{ storage denseStorage }

func NewMatrix(rows, columns int, elements []Object) (*Matrix, bool) {
	storage, ok := newDense([]int{rows, columns}, elements)
	if !ok {
		return nil, false
	}
	return &Matrix{storage}, true
}

func validMatrixValue(value Object) bool {
	return value != nil && value.Type() != NULL_OBJ && value.Type() != ERROR_OBJ
}
func (m *Matrix) Type() ObjectType { return MATRIX_OBJ }
func (m *Matrix) Shape() (int, int) {
	if len(m.storage.shape) != 2 {
		return 0, 0
	}
	return m.storage.shape[0], m.storage.shape[1]
}
func (m *Matrix) At(row, column int64) (Object, bool) { return m.storage.at(row, column) }
func (m *Matrix) With(row, column int64, value Object) (*Matrix, bool) {
	s, ok := m.storage.with(value, row, column)
	if !ok {
		return nil, false
	}
	return &Matrix{s}, true
}
func (m *Matrix) Transpose() *Matrix {
	rows, cols := m.Shape()
	s := m.storage
	s.shape = []int{cols, rows}
	if len(s.strides) == 2 {
		s.strides = []int{s.strides[1], s.strides[0]}
	}
	return &Matrix{s}
}
func (m *Matrix) ToTensor() *Tensor { return &Tensor{m.storage} }
func (m *Matrix) ToArray() *Array {
	r, c := m.Shape()
	rows := make([]Object, r)
	for i := range rows {
		items := make([]Object, c)
		for j := range items {
			items[j], _ = m.At(int64(i), int64(j))
		}
		rows[i] = &Array{Elements: items}
	}
	return &Array{Elements: rows}
}
func (m *Matrix) Inspect() string {
	if len(m.storage.shape) != 2 {
		return "[invalid matrix]"
	}
	r, c := m.Shape()
	if r == 0 || c == 0 {
		return fmt.Sprintf("Matrix(%d, %d)", r, c)
	}
	rows := make([]string, r)
	for i := range rows {
		items := make([]string, c)
		for j := range items {
			v, _ := m.At(int64(i), int64(j))
			items[j] = v.Inspect()
		}
		rows[i] = strings.Join(items, ", ")
	}
	text := strings.Join(rows, "; ")
	if r == 1 {
		text += ";"
	}
	return "[" + text + "]"
}
func (c *valueComparison) matrices(a, b *Matrix) (bool, error) { return c.dense(a.storage, b.storage) }

func (m *Matrix) SliceAxis(axis, start, stop int64) (*Matrix, bool) {
	s, ok := m.storage.sliceAxis(axis, start, stop)
	if !ok {
		return nil, false
	}
	return &Matrix{s}, true
}
