package types

type nominalEdge struct {
	target ID
	args   []*Type
}
type nominalEdges map[ID][]nominalEdge

// Include all written type arguments even when a previous generic
// declaration might not use them. This conservative dependency graph
// also includes dependencies through nested applications and function types.
func buildNominalEdges(closed *NominalGroup, generic *GenericNominalGroup) nominalEdges {
	edges := make(nominalEdges)
	for _, t := range closed.order {
		edges[t.ID()] = nil
	}
	for _, n := range generic.order {
		edges[n.ID()] = nil
	}
	for _, t := range closed.order {
		edges.collectDeclaration(t.ID(), t.fields, t.variants)
	}
	for _, n := range generic.order {
		edges.collectDeclaration(n.ID(), n.fields, n.variants)
	}
	return edges
}

func (edges nominalEdges) collectDeclaration(source ID, fields []Field, variants []Variant) {
	seen := make(map[ID]bool)
	for _, f := range fields {
		edges.collect(source, f.Type, seen)
	}
	for _, v := range variants {
		for _, p := range v.Payload {
			edges.collect(source, p, seen)
		}
	}
}
func (edges nominalEdges) collect(source ID, t *Type, seen map[ID]bool) {
	if t == nil || seen[t.ID()] {
		return
	}
	seen[t.ID()] = true
	target := t.NominalIdentity()
	if _, local := edges[target]; local {
		edges[source] = append(edges[source], nominalEdge{target, t.args})
	}
	for _, a := range t.args {
		edges.collect(source, a, seen)
	}
	for _, p := range t.params {
		edges.collect(source, p.Type, seen)
	}
}

func reachableNominal(from, to ID, edges nominalEdges, seen map[ID]bool) bool {
	if from == to {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, e := range edges[from] {
		if reachableNominal(e.target, to, edges, seen) {
			return true
		}
	}
	return false
}
