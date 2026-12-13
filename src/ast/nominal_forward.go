package ast

// NominalGroupDeclaration is meaningful only inside a range returned by
// NominalForwardGroup. Aliases outside that range retain sequential resolution.
func NominalGroupDeclaration(s Statement) bool {
	switch s.(type){
	case *StructStatement,*EnumStatement:return true
	case *TypeAliasStatement:return simpleForwardAlias(s)
	default:return false
	}
}

func simpleForwardAlias(s Statement)bool{
	a,ok:=s.(*TypeAliasStatement)
	return ok && a.Token.Literal=="alias" && a.Target!=nil && a.Target.Form==NamedType &&
		a.Target.Qualifier.Literal=="" && len(a.Target.Arguments)==0
}

// Reserve only a span beginning with a nominal declaration and ending with
// another nominal declaration (or itself). Do not cross declarations that
// affect type resolution or a possible direct module import.
func NominalForwardGroup(nodes []Statement,start int)(int,[]Statement){
	if start<0||start>=len(nodes){return start,nil}
	switch nodes[start].(type){case *StructStatement,*EnumStatement:default:return start,nil}
	end:=start+1
	decls:=[]Statement{nodes[start]}
	committed:=len(decls)
	for i:=start+1;i<len(nodes);i++{
		s:=nodes[i]
		switch s.(type){
		case *StructStatement,*EnumStatement:
			decls=append(decls,s);end=i+1;committed=len(decls)
		case *TypeAliasStatement:
			if !simpleForwardAlias(s){return end,decls[:committed]}
			decls=append(decls,s)
		case *InterfaceStatement,*MethodStatement,*ImplStatement:
			return end,decls[:committed]
		case *LetStatement:
			n:=s.(*LetStatement)
			if call,ok:=n.Value.(*CallExpression);ok{
				if id,ok:=call.Function.(*Identifier);ok&&id.Value=="import"{return end,decls[:committed]}
			}
		}
	}
	return end,decls[:committed]
}
