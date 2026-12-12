package sequence

// SliceBounds clips signed endpoints to [0,length] and returns a half-open
// interval. Adding length only to negative bounds cannot overflow, even
// when the endpoint is MinInt64. Reversed ranges are empty.
func SliceBounds(length int, start, stop int64) (int, int) {
	lo := sliceEndpoint(length, start)
	hi := sliceEndpoint(length, stop)
	return lo, max(lo, hi)
}

func sliceEndpoint(length int, bound int64) int {
	if bound < 0 {
		bound += int64(length)
	}
	return int(max(0, min(int64(length), bound)))
}
