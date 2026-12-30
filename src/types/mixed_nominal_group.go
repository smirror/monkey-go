package types

import "slices"

// SealNominalGroups checks the written dependency graph before expanding
// any generic layout. A growing parameter cycle cannot reach materializeLayout.
func SealNominalGroups(closed *NominalGroup, generic *GenericNominalGroup) error {
	if err := closed.sealReservations(); err != nil {
		return err
	}
	if err := generic.sealReservations(); err != nil {
		return err
	}
	edges := buildNominalEdges(closed, generic)
	recursive, err := recursiveFamilies(generic.order, edges)
	if err != nil {
		return err
	}
	for _, n := range generic.order {
		n.ready = true
	}
	roots := slices.Clone(closed.order)
	for _, n := range recursive {
		roots = append(roots, n.instantiate(n.parameters))
	}
	return validateFiniteRecursive(roots, len(recursive) != 0)
}

func recursiveFamilies(families []*Nominal, edges nominalEdges) ([]*Nominal, error) {
	byID := make(map[ID]*Nominal, len(families))
	for _, n := range families {
		byID[n.ID()] = n
	}
	flow := make(parameterFlows)
	var recursive []*Nominal
	for _, n := range families {
		cyclic, err := collectRecursiveFlows(n, byID, edges, flow)
		if err != nil {
			return nil, err
		}
		if cyclic {
			recursive = append(recursive, n)
		}
	}
	if err := flow.validate(); err != nil {
		return nil, err
	}
	return recursive, nil
}

func collectRecursiveFlows(n *Nominal, families map[ID]*Nominal, edges nominalEdges, flow parameterFlows) (bool, error) {
	cyclic := false
	for _, edge := range edges[n.ID()] {
		if !reachableNominal(edge.target, n.ID(), edges, make(map[ID]bool)) {
			continue
		}
		cyclic = true
		// A closed declaration resets the binder context. Only generic
		// applications carry parameter dependencies along a cycle.
		if target := families[edge.target]; target != nil {
			if err := flow.addApplication(n, target, edge.args); err != nil {
				return false, err
			}
		}
	}
	return cyclic, nil
}
