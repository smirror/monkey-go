package ast

import (
	"monkey-go/src/token"
	"strconv"
	"strings"
)

// InterfaceStatement describes method requirements, not a runtime value type.
type InterfaceMethod struct {
	Name token.Token
	Signature *TypeExpression
}

type InterfaceStatement struct {
	SourceLocation
	Token token.Token
	Name token.Token
	Methods []InterfaceMethod
}

func (n *InterfaceStatement) statementNode() {}
func (n *InterfaceStatement) TokenLiteral() string {return n.Token.Literal}
func (n *InterfaceStatement) String() string {
	items:=make([]string,len(n.Methods))
	for i,m:=range n.Methods {
		params:=[]string{"self"}
		for j,param:=range m.Signature.Parameters {
			name:="p"+strconv.Itoa(j+1)
			if param.ByName { name="lazy "+name }
			params=append(params,name+": "+param.Type.String())
		}
		items[i]=m.Name.Literal+"("+strings.Join(params,", ")+") -> "+m.Signature.Result.String()
	}
	return "interface "+n.Name.Literal+" {"+strings.Join(items,"; ")+"}"
}

func modifyInterface(n *InterfaceStatement,visit Modifier) *InterfaceStatement {
	out:=*n
	out.Methods=make([]InterfaceMethod,len(n.Methods))
	for i,m:=range n.Methods {
		out.Methods[i]=InterfaceMethod{Name:m.Name,Signature:modifyType(m.Signature,visit)}
	}
	return &out
}
