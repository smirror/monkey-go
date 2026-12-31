package types

import (
	"fmt"
	"slices"
)

type parameterEdge struct {
	target                     ID
	growing                    bool
	sourceFamily, targetFamily string
}
type parameterFlows map[ID][]parameterEdge

// A direct parameter use carries an existing type unchanged. A compound
// use is conservatively growing, even if a normalizing constructor could
// make this particular substitution idempotent. Closed arguments carry
// no dependencies. In a finite flow graph, a growing edge can be repeated
// indefinitely only if it lies on a parameter cycle. Otherwise the maximum
// number of nested constructor additions along a path is bounded.
func (f parameterFlows) addApplication(source, target *Nominal, args []*Type) error {
	for i, arg := range args {
		if err := f.addArgument(source, target, target.parameters[i], arg); err != nil {
			return err
		}
	}
	return nil
}
func (f parameterFlows) addArgument(source, target *Nominal, dest, arg *Type) error {
	for id, variable := range FreeVariables(arg) {
		if !slices.ContainsFunc(source.parameters, func(p *Type) bool { return Equal(p, variable) }) {
			return fmt.Errorf("recursive generic nominal types require closed arguments or current parameters: %s -> %s", source.name, target.name)
		}
		f[id] = append(f[id], parameterEdge{
			target: dest.ID(), growing: arg.Kind() != Variable,
			sourceFamily: source.name, targetFamily: target.name,
		})
	}
	return nil
}

func (f parameterFlows) validate() error {
	for source, edges := range f {
		for _, edge := range edges {
			if edge.growing && f.reachable(edge.target, source, make(map[ID]bool)) {
				return fmt.Errorf("recursive generic nominal types contain a growing type argument cycle: %s -> %s", edge.sourceFamily, edge.targetFamily)
			}
		}
	}
	return nil
}
func (f parameterFlows) reachable(from, to ID, seen map[ID]bool) bool {
	if from == to {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, edge := range f[from] {
		if f.reachable(edge.target, to, seen) {
			return true
		}
	}
	return false
}
