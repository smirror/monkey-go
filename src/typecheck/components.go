package typecheck

// components visits Tarjan components in dependency-first order. A vertex
// points to the vertices it needs, not to its users.
func components(edges [][]int, visit func([]int)) {
	index := make([]int, len(edges))
	low := make([]int, len(edges))
	active := make([]bool, len(edges))
	var stack []int
	var next int
	var walk func(int)
	walk = func(v int) {
		next++
		index[v], low[v], active[v] = next, next, true
		start := len(stack)
		stack = append(stack, v)
		for _, w := range edges[v] {
			if index[w] == 0 {
				walk(w)
				low[v] = min(low[v], low[w])
			} else if active[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] == index[v] {
			for _, w := range stack[start:] {
				active[w] = false
			}
			visit(stack[start:])
			stack = stack[:start]
		}
	}
	for v := range edges {
		if index[v] == 0 {
			walk(v)
		}
	}
}
