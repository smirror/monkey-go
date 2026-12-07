package types

import "testing"

func TestInterfaceIdentityAndQuantification(t *testing.T) {
	read:=callable(t,nil,I64)
	scale:=callable(t,[]Parameter{{Type:I64}},I64)
	a,err:=NewInterface("A",[]Requirement{{Name:"read",Signature:read},{Name:"scale",Signature:scale}})
	if err!=nil {t.Fatal(err)}
	b,err:=NewInterface("B",[]Requirement{{Name:"scale",Signature:scale},{Name:"read",Signature:read}})
	if err!=nil || a.ID()==b.ID() {t.Fatal("nominal interface identity",err)}
	small,_:=NewInterface("Small",[]Requirement{{Name:"read",Signature:read}})
	if !a.Includes(a) || a.Includes(small) || small.Includes(a) || a.Includes(b) || (*Interface)(nil).Includes(a) {t.Fatal("contract inclusion")}
	copy:=a.Methods();copy[0].Name="wrong"
	if _,ok:=a.Method("read");!ok {t.Fatal("contract was mutated")}
	var solver Solver
	x:=solver.NewConstrainedRigidVariable("X",a)
	y:=solver.NewConstrainedRigidVariable("Y",b)
	z:=solver.NewConstrainedRigidVariable("Z",small)
	p,_:=Quantify([]*Type{x},callable(t,[]Parameter{{Type:x}},I64))
	q,_:=Quantify([]*Type{y},callable(t,[]Parameter{{Type:y}},I64))
	r,_:=Quantify([]*Type{z},callable(t,[]Parameter{{Type:z}},I64))
	if Equal(p,q)||Equal(p,r)||!Concrete(p) {t.Fatal("quantified constraints lost identity")}
	body,bindings:=InstantiateWithBindings(p)
	fresh:=bindings[x.ID()]
	if fresh.ID()==x.ID() || fresh.Constraint()!=a || !Equal(body.Parameters()[0].Type,fresh) {t.Fatal("instantiation dropped contract")}
	for _,invalid:=range [][]Requirement{nil,{{Name:"a",Signature:I64}},{{Name:"a",Signature:read},{Name:"a",Signature:read}},{{Name:"a",Signature:callable(t,[]Parameter{{Type:I64,ByName:true}},I64)}}} {
		if _,err:=NewInterface("Bad",invalid);err==nil {t.Fatal("accepted invalid interface")}
	}
}
