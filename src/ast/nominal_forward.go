package ast

// NominalGroupDeclaration is meaningful only inside a range returned by
// NominalForwardGroup. Alias-only ranges retain sequential resolution.
func NominalGroupDeclaration(s Statement) bool {
	switch n:=s.(type){
	case *StructStatement,*EnumStatement:return true
	case *TypeAliasStatement:return n.Token.Literal=="alias"&&n.Target!=nil
	default:return false
	}
}

// A forward group contains at least one nominal declaration and ends at
// its last nominal, alias or eligible literal import declaration. Other
// declarations affecting the type/member environment remain barriers.
func NominalForwardGroup(nodes []Statement,start int)(int,[]Statement){
	if start<0||start>=len(nodes)||!NominalGroupDeclaration(nodes[start]){return start,nil}
	end:=start
	var decls []Statement
	nominal:=false
	for i:=start;i<len(nodes);i++{
		s:=nodes[i]
		switch n:=s.(type){
		case *StructStatement,*EnumStatement:
			nominal=true
			decls=append(decls,s);end=i+1
		case *TypeAliasStatement:
			if !NominalGroupDeclaration(s){return finishForwardGroup(start,end,decls,nominal)}
			decls=append(decls,s);end=i+1
		case *InterfaceStatement,*MethodStatement,*ImplStatement:
			return finishForwardGroup(start,end,decls,nominal)
		case *LetStatement:
			if n.AssociatedType!=nil{return finishForwardGroup(start,end,decls,nominal)}
			if call,ok:=n.Value.(*CallExpression);ok{
				if id,ok:=call.Function.(*Identifier);ok&&id.Value=="import"{
					if !ForwardImport(n){return finishForwardGroup(start,end,decls,nominal)}
					end=i+1
				}
			}
		}
	}
	return finishForwardGroup(start,end,decls,nominal)
}

// ForwardImport is a syntactic candidate only; semantic analysis must
// confirm the actual builtin binding. The value is still evaluated in order.
func ForwardImport(n *LetStatement)bool{
	if n.Mutable||n.Constant||n.Name.Annotation!=nil||n.AssociatedType!=nil{return false}
	call,ok:=n.Value.(*CallExpression);if !ok||len(call.Arguments)!=1{return false}
	name,ok:=call.Function.(*Identifier);if !ok||name.Value!="import"{return false}
	_,ok=call.Arguments[0].(*StringLiteral)
	return ok
}

func finishForwardGroup(start,end int,decls []Statement,nominal bool)(int,[]Statement){
	if !nominal{return start,nil}
	return end,decls
}

// OrderForwardAliases expands transparent dependencies before nominal fields
// are resolved. Only alias-to-alias edges participate: a reserved nominal
// identity terminates alias expansion, including through recursive fields.
// Source order breaks ties; a cycle is rejected, not replaced by a recursive
// structural type. A qualified name never denotes a local alias.
func OrderForwardAliases(nodes []Statement)([]*TypeAliasStatement,*TypeAliasStatement){
	aliases:=make(map[string]*TypeAliasStatement)
	var source []*TypeAliasStatement
	for _,stmt:=range nodes{
		if a,ok:=stmt.(*TypeAliasStatement);ok{
			aliases[a.Name.Literal]=a
			source=append(source,a)
		}
	}
	state:=make(map[string]uint8)
	var ordered []*TypeAliasStatement
	var visit func(*TypeAliasStatement)*TypeAliasStatement
	visit=func(a *TypeAliasStatement)*TypeAliasStatement{
		name:=a.Name.Literal
		if state[name]==1{return a}
		if state[name]==2{return nil}
		state[name]=1
		for _,dep:=range aliasDependencies(a.Target,aliases){
			if cycle:=visit(dep);cycle!=nil{return cycle}
		}
		state[name]=2
		ordered=append(ordered,a)
		return nil
	}
	for _,a:=range source{if cycle:=visit(a);cycle!=nil{return nil,cycle}}
	return ordered,nil
}

func aliasDependencies(t *TypeExpression,aliases map[string]*TypeAliasStatement)[]*TypeAliasStatement{
	var out []*TypeAliasStatement
	var walk func(*TypeExpression)
	walk=func(n *TypeExpression){
		if n==nil{return}
		if n.Form==NamedType&&n.Qualifier.Literal==""{
			if dep:=aliases[n.Token.Literal];dep!=nil{out=append(out,dep)}
		}
		for _,arg:=range n.Arguments{walk(arg)}
		for _,param:=range n.Parameters{walk(param.Type)}
		walk(n.Result)
	}
	walk(t)
	return out
}
