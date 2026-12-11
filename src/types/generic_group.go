package types

import (
	"fmt"
	"slices"
)

// GenericNominalGroup reserves the identities of consecutive generic
// declarations before resolving any payload. Do not publish or inspect
// layouts until Seal succeeds; validation never unfolds a growing cycle.
type GenericNominalGroup struct{
	order []*Nominal
	defined map[*Nominal]bool
	sealed bool
}

func(g *GenericNominalGroup) Reserve(name string,kind Kind,params []*Type)(*Nominal,error){
	if g.sealed{return nil,fmt.Errorf("generic nominal group already sealed")}
	if _,err:=nominalParameters(name,params);err!=nil{return nil,err}
	var id ID
	switch kind{
	case Struct:id=ID(fmt.Sprintf("struct#%d:%s",nextStruct.Add(1),name))
	case Enum:id=ID(fmt.Sprintf("enum#%d:%s",nextEnum.Add(1),name))
	default:return nil,fmt.Errorf("generic nominal group requires struct or enum")
	}
	n:=&Nominal{id:id,kind:kind,name:name,parameters:slices.Clone(params)}
	if g.defined==nil{g.defined=make(map[*Nominal]bool)}
	g.defined[n]=false
	g.order=append(g.order,n)
	return n,nil
}

func(g *GenericNominalGroup) canDefine(n *Nominal,kind Kind)bool{
	defined,owned:=g.defined[n]
	return !g.sealed&&owned&&!defined&&n.kind==kind
}
func(g *GenericNominalGroup) DefineStruct(n *Nominal,fields []Field)error{
	if !g.canDefine(n,Struct){return fmt.Errorf("invalid or repeated generic struct definition")}
	// Reuse validation of the existing host constructor. Only the reserved
	// family receives the validated layout; the temporary ID is discarded.
	checked,err:=NewGenericStruct(n.name,n.parameters,fields)
	if err!=nil{return err}
	n.fields=checked.fields
	g.defined[n]=true
	return nil
}
func(g *GenericNominalGroup) DefineEnum(n *Nominal,variants []Variant)error{
	if !g.canDefine(n,Enum){return fmt.Errorf("invalid or repeated generic enum definition")}
	checked,err:=NewGenericEnum(n.name,n.parameters,variants)
	if err!=nil{return err}
	n.variants=checked.variants
	g.defined[n]=true
	return nil
}

type genericEdge struct{target *Nominal;args []*Type}
type genericEdges map[*Nominal][]genericEdge

func(g *GenericNominalGroup) Seal()error{
	if g.sealed{return fmt.Errorf("generic nominal group already sealed")}
	g.sealed=true
	for _,n:=range g.order{
		if !g.defined[n]{return fmt.Errorf("incomplete generic definition %s",n.name)}
	}
	edges:=make(genericEdges)
	for _,n:=range g.order{
		seen:=make(map[ID]bool)
		for _,field:=range n.fields{g.collectEdges(n,field.Type,seen,edges)}
		for _,variant:=range n.variants{
			for _,payload:=range variant.Payload{g.collectEdges(n,payload,seen,edges)}
		}
	}
	var recursive []*Nominal
	for _,n:=range g.order{
		isRecursive:=false
		for _,edge:=range edges[n]{
			if !reachableFamily(edge.target,n,edges,make(map[*Nominal]bool)){continue}
			isRecursive=true
			// For this slice permit regular cycles only. Intra-cycle
			// arguments must be the current declaration's binders, in
			// order. No concrete/partial/permuted recursive specialization
			// is silently unfolded. Acyclic applications remain unrestricted.
			if !slices.EqualFunc(edge.args,n.parameters,Equal){
				return fmt.Errorf("recursive generic nominal types must preserve the current type arguments: %s -> %s",n.name,edge.target.name)
			}
		}
		if isRecursive{recursive=append(recursive,n)}
	}
	for _,n:=range g.order{n.ready=true}
	roots:=make([]*Type,len(recursive))
	for i,n:=range recursive{roots[i]=n.instantiate(n.parameters)}
	return validateFiniteRecursive(roots,true)
}

// Walk only written type expressions and their arguments, not layouts.
// The family dependency graph is finite even for Node[Array[T]].
func(g *GenericNominalGroup) collectEdges(source *Nominal,t *Type,seen map[ID]bool,edges genericEdges){
	if t==nil||seen[t.ID()]{return}
	seen[t.ID()]=true
	if _,local:=g.defined[t.nominal];local{
		edges[source]=append(edges[source],genericEdge{t.nominal,t.args})
	}
	for _,a:=range t.args{g.collectEdges(source,a,seen,edges)}
	for _,p:=range t.params{g.collectEdges(source,p.Type,seen,edges)}
}
func reachableFamily(from,to *Nominal,edges genericEdges,seen map[*Nominal]bool)bool{
	if from==to{return true}
	if seen[from]{return false}
	seen[from]=true
	for _,e:=range edges[from]{if reachableFamily(e.target,to,edges,seen){return true}}
	return false
}
