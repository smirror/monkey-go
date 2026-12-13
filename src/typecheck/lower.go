package typecheck

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
)

// LowerInterpreter creates an executable copy only from a successful
// check. It erases annotation syntax, materializes contextual numeric
// literal fitting, and preserves declaration
// identities and spans. The checked AST and its compiler side tables remain
// unchanged. Runtime values still use the interpreter's existing objects.
func LowerInterpreter(result *Result) (*ast.Program, error) {
	if !canLower(result) {
		return nil, fmt.Errorf("interpreter lowering requires a successful type check")
	}
	lower := interpreterLowering{result: result}
	program := ast.Rewrite(result.Analysis.Program, lower.node).(*ast.Program)
	return program, nil
}

func canLower(result *Result) bool {
	if result == nil || result.Next == nil {
		return false
	}
	if len(result.Diagnostics) != 0 || result.Analysis == nil {
		return false
	}
	return result.Analysis.Program != nil
}

type interpreterLowering struct {
	result *Result
	skipSpecialization ast.Node
	skipDynamic ast.Node
}

func (l interpreterLowering) node(node ast.Node) (ast.Node, bool) {
	if expr,ok:=node.(ast.Expression);ok && node!=l.skipDynamic {
		if packed,exists:=l.result.dynamicCoercions[expr];exists {
			inner:=l
			inner.skipDynamic=node
			value:=ast.Rewrite(node,inner.node).(ast.Expression)
			out:=&ast.DynamicExpression{Value:value,Target:packed.target}
			ast.SetSpan(out,node.Span())
			return out,false
		}
	}
	if expr,ok:=node.(ast.Expression);ok && node!=l.skipSpecialization {
		if sig:=l.result.specializedValues[expr];sig!=nil {
			inner:=l
			inner.skipSpecialization=node
			value:=ast.Rewrite(node,inner.node).(ast.Expression)
			out:=&ast.SpecializedExpression{Value:value,Signature:sig}
			ast.SetSpan(out,node.Span())
			return out,false
		}
	}
	switch n := node.(type) {
	case *ast.LetStatement:
		if n.Constant {
			return l.constantDeclaration(n), false
		}
		out := *n
		name := *n.Name
		name.Annotation = nil
		out.Name = &name
		out.ResolvedBinding = uint64(l.result.Analysis.Declarations[n.Name])
		out.AssociatedLayout=l.result.Analysis.Types[n.AssociatedType]
		return &out, true
	case *ast.DestructureStatement:
		return l.destructure(n), true
	case *ast.TypeAliasStatement:
		return erasedTypeDeclaration(n.Token, n.Span()), false
	case *ast.StructStatement:
		return erasedTypeDeclaration(n.Token, n.Span()), false
	case *ast.EnumStatement:
		return erasedTypeDeclaration(n.Token, n.Span()), false
	case *ast.InterfaceStatement:
		return erasedTypeDeclaration(n.Token,n.Span()),false
	case *ast.ImplStatement:
		return l.impl(n), false
	case *ast.MethodStatement:
		out := *n
		out.ResolvedBinding = uint64(l.result.Analysis.Declarations[n.Binding])
		out.ReceiverLayout=l.result.Analysis.Types[n.Receiver]
		return &out, true
	default:
		return l.valueNode(node)
	}
}

func (l interpreterLowering) valueNode(node ast.Node) (ast.Node, bool) {
	switch n := node.(type) {
	case *ast.FunctionLiteral:
		out:=eraseFunctionAnnotations(n)
		out.CheckedSignature=l.result.functionTemplates[n]
		if out.CheckedSignature==nil {out.CheckedSignature=l.result.Analysis.Types[n]}
		return out, true
	case *ast.RecordLiteral:
		return l.recordLiteral(n), true
	case *ast.TupleLiteral:
		if n.ModuleExports {return l.moduleExportTuple(n),true}
	case *ast.FieldExpression:
		if id:=l.result.associatedValues[n];id!=0{return l.associatedIdentifier(n,id),false}
		if owner:=l.result.importedAssociated[n];owner!=nil{out:=*n;out.AssociatedLayout=owner;return &out,false}
		if target:=l.result.numericParseValues[n];target!=nil{
			out:=*n
			out.NumericParseTarget=target
			return &out,false
		}
		if l.result.Analysis.TypeMembers[n] {
			if tag:=ast.TaggedConstructor(n); tag!="" {
				out:=&ast.CallExpression{Token:n.Token,Function:ast.Modify(n,func(node ast.Node) ast.Node{return node}).(ast.Expression),BuiltinTarget:tag}
				ast.SetSpan(out,n.Span())
				return out,false
			}
			return l.enumMember(n, nil, n.Span()), true
		}
	case *ast.CallExpression:
		if field,ok:=n.Function.(*ast.FieldExpression);ok && l.result.associatedValues[field]!=0{
			out:=*n
			out.Function=l.associatedIdentifier(field,l.result.associatedValues[field])
			out.CheckedSignature=l.result.callSignatures[n]
			out.Arguments=make([]ast.Expression,len(n.Arguments))
			for i,arg:=range n.Arguments{out.Arguments[i]=ast.Rewrite(arg,l.node).(ast.Expression)}
			return &out,false
		}
		if field,ok:=n.Function.(*ast.FieldExpression);ok&&l.result.importedAssociated[field]!=nil{
			out:=*n
			out.Function=ast.Rewrite(field,l.node).(ast.Expression)
			out.CheckedSignature=l.result.callSignatures[n]
			out.Arguments=make([]ast.Expression,len(n.Arguments))
			for i,arg:=range n.Arguments{out.Arguments[i]=ast.Rewrite(arg,l.node).(ast.Expression)}
			return &out,false
		}
		if index,ok:=n.Function.(*ast.IndexExpression);ok&&l.result.Analysis.TypeApplications[index]{
			if field,ok:=index.Left.(*ast.FieldExpression);ok&&(l.result.associatedValues[field]!=0||l.result.importedAssociated[field]!=nil){
				out:=*n;out.Function=ast.Rewrite(field,l.node).(ast.Expression);out.CheckedSignature=l.result.callSignatures[n]
				out.Arguments=make([]ast.Expression,len(n.Arguments))
				for i,arg:=range n.Arguments{out.Arguments[i]=ast.Rewrite(arg,l.node).(ast.Expression)}
				return &out,false
			}
		}
		if target:=l.result.tensorZerosTargets[n];target!=nil{return l.lowerTensorZeros(n,target),false}
		if target:=l.result.numericParseTargets[n];target!=nil{
			out:=*n
			out.NumericParseTarget=target
			// A type qualifier is not a value expression. Only lower the
			// arguments, just as for the existing tagged constructors.
			out.Function=ast.Modify(n.Function,func(node ast.Node)ast.Node{return node}).(ast.Expression)
			out.Arguments=make([]ast.Expression,len(n.Arguments))
			for i,arg:=range n.Arguments{out.Arguments[i]=ast.Rewrite(arg,l.node).(ast.Expression)}
			return &out,false
		}
		if l.result.Analysis.TypeCalls[n] {
			out:=*n
			out.ConversionTarget=l.result.Analysis.Types[n.Function]
			return &out,true
		}
		if field, ok := n.Function.(*ast.FieldExpression); ok && l.result.Analysis.TypeMembers[field] {
			if tag:=ast.TaggedConstructor(field); tag!="" {
				out:=*n
				out.BuiltinTarget=tag
				out.Function=ast.Modify(field,func(node ast.Node) ast.Node{return node}).(ast.Expression)
				out.Arguments=make([]ast.Expression,len(n.Arguments))
				for i,arg:=range n.Arguments {out.Arguments[i]=ast.Rewrite(arg,l.node).(ast.Expression)}
				return &out,false
			}
			return l.enumMember(field, n.Arguments, n.Span()), true
		}
		if l.result.Analysis.ConstraintCalls[n]!=nil || l.result.Analysis.ImportedMethodCalls[n].Receiver!=nil {
			out:=*n
			out.ConstrainedMethod=true
			out.CheckedSignature=l.result.callSignatures[n]
			return &out,true
		}
		if id := l.result.Analysis.MethodCalls[n]; id != 0 {
			out := *n
			out.ResolvedMethod = l.result.Analysis.Bindings[id].Symbol.Name
			out.CheckedSignature=l.result.callSignatures[n]
			return &out, true
		}
		out:=*n
		out.CheckedSignature=l.result.callSignatures[n]
		return &out,true
	case *ast.Pattern:
		if n.Kind==ast.StructPattern {
			out:=*n
			out.StructLayout=l.result.Analysis.Types[n.StructType]
			return &out,true
		}
		if n.Kind == ast.EnumPattern {
			out := *n
			out.EnumLayout = l.result.Analysis.Types[n.EnumType]
			return &out, true
		}
	case *ast.PropagateExpression:
		return checkedPropagation(n), true
	case *ast.IndexExpression:
		if l.result.Analysis.TypeApplications[n] {
			return n.Left, true
		}
	}
	if expr,ok:=node.(ast.Expression);ok {
		typ:=l.result.Analysis.Types[node]
		if packed,ok:=l.result.dynamicCoercions[expr];ok {typ=packed.source}
		if fitsDefinedLiteral(expr,typ){
			return lowerDefinedLiteral(expr,typ),false
		}
		if literal:=literalfit.Materialize(expr,typ);literal!=nil {
			return literal,false
		}
	}
	return node, true
}

func eraseFunctionAnnotations(node *ast.FunctionLiteral) *ast.FunctionLiteral {
	out := *node
	out.ReturnType = nil
	out.TypeParameters = nil
	out.Parameters = make([]*ast.Identifier, len(node.Parameters))
	for i, param := range node.Parameters {
		copy := *param
		copy.Annotation = nil
		out.Parameters[i] = &copy
	}
	return &out
}
