package types

import (
	"fmt"
	"slices"
)

type nominalEdge struct{
	target ID
	args []*Type
}
type nominalEdges map[ID][]nominalEdge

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

// Include all written type arguments even when a previous generic
// declaration might not use them. This conservative dependency graph
// preserves the existing regular-recursion restriction.
func buildNominalEdges(closed *NominalGroup,generic *GenericNominalGroup)nominalEdges{
	edges:=make(nominalEdges)
	for _,t:=range closed.order{edges[t.ID()]=nil}
	for _,n:=range generic.order{edges[n.ID()]=nil}
	for _,t:=range closed.order{
		edges.collectDeclaration(t.ID(),t.fields,t.variants)
	}
	for _,n:=range generic.order{
		edges.collectDeclaration(n.ID(),n.fields,n.variants)
	}
	return edges
}

func(edges nominalEdges)collectDeclaration(source ID,fields []Field,variants []Variant){
	seen:=make(map[ID]bool)
	for _,f:=range fields{edges.collect(source,f.Type,seen)}
	for _,v:=range variants{
		for _,p:=range v.Payload{edges.collect(source,p,seen)}
	}
}
func(edges nominalEdges)collect(source ID,t *Type,seen map[ID]bool){
	if t==nil||seen[t.ID()]{return}
	seen[t.ID()]=true
	target:=t.NominalIdentity()
	if _,local:=edges[target];local{
		edges[source]=append(edges[source],nominalEdge{target,t.args})
	}
	for _,a:=range t.args{edges.collect(source,a,seen)}
	for _,p:=range t.params{edges.collect(source,p.Type,seen)}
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
func reachableNominal(from,to ID,edges nominalEdges,seen map[ID]bool)bool{
	if from==to{return true}
	if seen[from]{return false}
	seen[from]=true
	for _,e:=range edges[from]{if reachableNominal(e.target,to,edges,seen){return true}}
	return false
}
