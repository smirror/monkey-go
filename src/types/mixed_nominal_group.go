package types

import (
	"fmt"
	"slices"
)

// SealNominalGroups validates the union of closed and generic declaration
// reservations as a single transaction. The written dependency graph is
// finite; do not materialize any generic layout until recursive argument
// preservation has been checked across the entire graph.
func SealNominalGroups(closed *NominalGroup,generic *GenericNominalGroup)error{
	if err:=closed.sealReservations();err!=nil{return err}
	if err:=generic.sealReservations();err!=nil{return err}
	edges:=buildNominalEdges(closed,generic)
	recursive,err:=recursiveFamilies(generic.order,edges)
	if err!=nil{return err}
	for _,n:=range generic.order{n.ready=true}
	roots:=slices.Clone(closed.order)
	for _,n:=range recursive{roots=append(roots,n.instantiate(n.parameters))}
	return validateFiniteRecursive(roots,len(recursive)!=0)
}

func recursiveFamilies(families []*Nominal,edges nominalEdges)([]*Nominal,error){
	byID:=make(map[ID]*Nominal,len(families))
	for _,n:=range families{byID[n.ID()]=n}
	var recursive []*Nominal
	for _,n:=range families{
		cyclic,err:=checkRecursiveFamily(n,byID,edges)
		if err!=nil{return nil,err}
		if cyclic{recursive=append(recursive,n)}
	}
	return recursive,nil
}

func checkRecursiveFamily(n *Nominal,families map[ID]*Nominal,edges nominalEdges)(bool,error){
	cyclic:=false
	for _,edge:=range edges[n.ID()]{
		if !reachableNominal(edge.target,n.ID(),edges,make(map[ID]bool)){continue}
		cyclic=true
		// A closed declaration has no binders. Its outgoing generic
		// applications are fixed, closed instantiations. A generic edge
		// to it resets the binder context, not a growing specialization.
		target:=families[edge.target]
		if target==nil{continue}
		if !slices.EqualFunc(edge.args,n.parameters,Equal){
			return false,fmt.Errorf("recursive generic nominal types must preserve the current type arguments: %s -> %s",n.name,target.name)
		}
	}
	return cyclic,nil
}
