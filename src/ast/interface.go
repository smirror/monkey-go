package ast

import (
	"monkey-go/src/token"
	"strconv"
	"strings"
)

type InterfaceMethod struct {
	Name      token.Token
	Signature *TypeExpression
}

// InterfaceStatement declares either a nominal method set or a name for
// the conjunction of existing interfaces. A composition adds no methods.
type InterfaceStatement struct {
	SourceLocation
	Token    token.Token
	Name     token.Token
	Methods  []InterfaceMethod
	Embedded []*TypeExpression
}

func (n *InterfaceStatement) statementNode()       {}
func (n *InterfaceStatement) TokenLiteral() string { return n.Token.Literal }
func (n *InterfaceStatement) String() string {
	items := make([]string, 0, len(n.Embedded)+len(n.Methods))
	for _, part := range n.Embedded {
		items = append(items, part.String())
	}
	for _, m := range n.Methods {
		params := []string{"self"}
		for j, param := range m.Signature.Parameters {
			name := "p" + strconv.Itoa(j+1)
			if param.ByName {
				name = "lazy " + name
			}
			params = append(params, name+": "+param.Type.String())
		}
		items = append(items, m.Name.Literal+"("+strings.Join(params, ", ")+") -> "+m.Signature.Result.String())
	}
	return "interface " + n.Name.Literal + " {" + strings.Join(items, ", ") + "}"
}

func modifyInterface(n *InterfaceStatement, visit Modifier) *InterfaceStatement {
	out := *n
	if n.Embedded != nil {
		out.Embedded = modifyNodes(n.Embedded, visit)
	}
	out.Methods = make([]InterfaceMethod, len(n.Methods))
	for i, m := range n.Methods {
		out.Methods[i] = InterfaceMethod{Name: m.Name, Signature: modifyType(m.Signature, visit)}
	}
	return &out
}
