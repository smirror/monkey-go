package ast

import (
	"monkey-go/src/token"
	"strings"
)

// ImplStatement either registers a contract or groups inherent members.
// Contract implementations use Binding as their execution completion marker.
// Inherent members are normalized before checked lexical analysis.
type ImplStatement struct {
	SourceLocation
	Token              token.Token
	Receiver           *TypeExpression
	ReceiverParameters []*TypeExpression
	Contract           *TypeExpression
	Binding            *Identifier
	Methods            []*MethodStatement
	Members            []Statement // inherent declarations only; Contract is nil
}

func (n *ImplStatement) statementNode()       {}
func (n *ImplStatement) TokenLiteral() string { return n.Token.Literal }
func (n *ImplStatement) String() string {
	prefix := "impl"
	if len(n.ReceiverParameters) > 0 {
		prefix += "<" + typeStrings(n.ReceiverParameters, ", ") + ">"
	}
	if n.Contract == nil {
		items := make([]string, 0, len(n.Members))
		for _, member := range n.Members {
			switch m := member.(type) {
			case *LetStatement:
				items = append(items, associatedMemberString(m))
			case *MethodStatement:
				items = append(items, implCallableString(m.Name.Literal, m.Function))
			}
		}
		return prefix + " " + n.Receiver.String() + " {" + strings.Join(items, " ") + "}"
	}
	items := make([]string, len(n.Methods))
	for i, method := range n.Methods {
		items[i] = implCallableString(method.Name.Literal, method.Function)
	}
	return prefix + " " + n.Receiver.String() + ": " + n.Contract.String() + " {" + strings.Join(items, "; ") + "}"
}

func modifyImpl(n *ImplStatement, visit Modifier) *ImplStatement {
	out := *n
	out.Receiver = modifyType(n.Receiver, visit)
	out.ReceiverParameters = modifyNodes(n.ReceiverParameters, visit)
	if n.Contract == nil {
		out.Members = modifyNodes(n.Members, visit)
		return &out
	}
	out.Contract = modifyType(n.Contract, visit)
	out.Binding = copyIdentifier(n.Binding, visit)
	out.Methods = modifyNodes(n.Methods, visit)
	return &out
}

func implCallableString(name string, fn *FunctionLiteral) string {
	if len(fn.TypeParameters) != 0 {
		name += "<" + typeStrings(fn.TypeParameters, ", ") + ">"
	}
	params := make([]string, len(fn.Parameters))
	for i, p := range fn.Parameters {
		params[i] = p.ParameterString()
	}
	return name + "(" + strings.Join(params, ", ") + ")" + annotationString(" -> ", fn.ReturnType) + " {" + fn.Body.String() + "}"
}

func associatedMemberString(n *LetStatement) string {
	name := n.AssociatedName.Literal
	if n.Constant {
		return "const " + name + annotationString(": ", n.Name.Annotation) + " = " + n.Value.String() + ";"
	}
	return implCallableString(name, n.Value.(*FunctionLiteral))
}
