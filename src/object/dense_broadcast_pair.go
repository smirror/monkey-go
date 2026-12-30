package object

// CommonBroadcastShape aligns trailing axes. It distinguishes 0 from 1:
// a singleton expands to zero, but zero cannot expand to a larger axis.
func CommonBroadcastShape(left, right []int) ([]int, bool) {
	rank := max(len(left), len(right))
	shape := make([]int, rank)
	for i := range rank {
		a, b := trailingDimension(left, rank, i), trailingDimension(right, rank, i)
		n, ok := broadcastDimension(a, b)
		if !ok {
			return nil, false
		}
		shape[i] = n
	}
	return shape, true
}
func trailingDimension(shape []int, rank, i int) int {
	j := i - (rank - len(shape))
	if j < 0 {
		return 1
	}
	return shape[j]
}
func broadcastDimension(a, b int) (int, bool) {
	if a < 0 || b < 0 {
		return 0, false
	}
	switch {
	case a == b:
		return a, true
	case a == 1:
		return b, true
	case b == 1:
		return a, true
	default:
		return 0, false
	}
}
