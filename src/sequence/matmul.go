package sequence

import "slices"

// MaxDenseElements bounds construction, broadcasting and numeric outputs.
const MaxDenseElements = 1 << 20

// Matmul describes two row-major logical inputs. A vector contributes
// only the contracted dimension. Batch shapes must match exactly.
type Matmul struct {
	Shape                []int
	Rows, Inner, Columns int
}

func PlanMatmul(a, b []int) (Matmul, bool) {
	if len(a) == 0 || len(b) == 0 {
		return Matmul{}, false
	}
	left := a[:max(0, len(a)-2)]
	right := b[:max(0, len(b)-2)]
	inner := a[len(a)-1]
	if inner != b[len(right)] || !slices.Equal(left, right) {
		return Matmul{}, false
	}
	p := Matmul{Shape: slices.Clone(left), Rows: 1, Inner: inner, Columns: 1}
	if len(a) > 1 {
		p.Rows = a[len(a)-2]
		p.Shape = append(p.Shape, p.Rows)
	}
	if len(b) > 1 {
		p.Columns = b[len(b)-1]
		p.Shape = append(p.Shape, p.Columns)
	}
	return p, true
}

// Bases is called only for actual output elements, so neither divisor is zero.
func (p Matmul) Bases(i int) (int, int) {
	row := i / p.Columns
	batch := row / p.Rows
	return row * p.Inner, batch*p.Inner*p.Columns + i%p.Columns
}
