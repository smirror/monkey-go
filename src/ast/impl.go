package ast

import (
	"monkey-go/src/token"
	"strings"
)

// ImplStatement explicitly registers a contract. Binding is an unspellable
// completion marker for reconciling partially executed typed submissions.
type ImplStatement struct {
	SourceLocation
	Token token.Token
	Receiver *TypeExpression
	ReceiverParameters []*TypeExpression
	Contract *TypeExpression
	Binding *Identifier
	Methods []*MethodStatement
}

func (n *ImplStatement) statementNode() {}
func (n *ImplStatement) TokenLiteral() string { return n.Token.Literal }
func (n *ImplStatement) String() string {
	items := make([]string, len(n.Methods))
	for i, method := range n.Methods {
		items[i] = method.Name.Literal + strings.TrimPrefix(method.Function.String(), "fn")
	}
	prefix:="impl"
	if len(n.ReceiverParameters)>0{prefix+="["+typeStrings(n.ReceiverParameters,", ")+"]"}
	return prefix+" " + n.Receiver.String() + ": " + n.Contract.String() + " {" + strings.Join(items, "; ") + "}"
}

func modifyImpl(n *ImplStatement, visit Modifier) *ImplStatement {
	out := *n
	out.Receiver = modifyType(n.Receiver, visit)
	out.ReceiverParameters=modifyNodes(n.ReceiverParameters,visit)
	out.Contract = modifyType(n.Contract, visit)
	out.Binding = copyIdentifier(n.Binding, visit)
	out.Methods = modifyNodes(n.Methods, visit)
	return &out
}
