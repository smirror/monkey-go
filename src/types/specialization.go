package types

import "fmt"

// BindSpecialization recovers the template's own binder IDs from a
// checked concrete callable signature. Never infer from runtime values;
// the caller's type includes information absent from empty/tagged values.
func BindSpecialization(poly,instance *Type)(map[ID]*Type,error){
	if poly.Kind()!=Quantified||instance.Kind()!=Function||!Concrete(instance){
		return nil,fmt.Errorf("generic call requires a checked concrete instantiation")
	}
	body:=poly.args[0]
	var solver Solver
	if err:=solver.Unify(body,instance);err!=nil{
		return nil,fmt.Errorf("generic signature specialization: %w",err)
	}
	replacements:=make(map[ID]*Type,len(poly.bound))
	for _,v:=range poly.bound{
		t:=solver.Resolve(v)
		if !Concrete(t){return nil,fmt.Errorf("unresolved generic type argument")}
		replacements[v.ID()]=t
	}
	if !Equal(Substitute(body,replacements),instance){
		return nil,fmt.Errorf("generic specialization does not reproduce checked signature")
	}
	return replacements,nil
}
