package semantic

import (
	"maps"
	"monkey-go/src/ast"
)

// Lexical resolution needs only callable argument modes and tuple shape,
// not full static types. The checker separately validates every alias.
type annotationShape struct {
	callable signature
	tuple []annotationShape
}

func (r *resolver) recordAliasShape(node *ast.TypeAliasStatement) {
	name := node.Name.Literal
	if len(node.TypeParameters) == 0 {
		r.state.typeShapes[name] = r.annotationShape(node.Target)
		return
	}
	r.state.typeShapes[name] = annotationShape{}
	r.state.genericAliasShapes[name] = node
}

func (r *resolver) annotationShape(node *ast.TypeExpression) annotationShape {
	budget := 4096
	return r.annotationShapeWithin(node, nil, &budget, 0)
}

// Resolve alias arguments before entering the alias's own binder scope.
// The budget protects lexical analysis even for invalid, cyclic source;
// no unchecked expansion can overflow the Go stack.
func (r *resolver) annotationShapeWithin(node *ast.TypeExpression, scope map[string]annotationShape, budget *int, depth int) annotationShape {
	*budget--
	if *budget < 0 || depth > 128 { return annotationShape{} }
	node = ungroupAnnotation(node)
	if node == nil { return annotationShape{} }
	switch node.Form {
	case ast.FunctionType:
		local := scope
		if len(node.TypeParameters) != 0 {
			local = maps.Clone(scope)
			if local == nil { local = make(map[string]annotationShape) }
			for _,p := range node.TypeParameters { local[p.Token.Literal] = annotationShape{} }
		}
		modes := make([]ArgumentMode, len(node.Parameters))
		for i,p := range node.Parameters { if p.ByName { modes[i] = ByName } }
		sig := signature{known:true, modes:modes}
		if result := r.annotationShapeWithin(node.Result,local,budget,depth+1).callable; result.known { sig.result = &result }
		return annotationShape{callable:sig}
	case ast.NamedType:
		if node.Qualifier.Literal != "" { return annotationShape{} }
		name := node.Token.Literal
		if shape,ok := scope[name]; ok { return shape }
		if alias := r.state.genericAliasShapes[name]; alias != nil {
			if len(node.Arguments) != len(alias.TypeParameters) { return annotationShape{} }
			local := make(map[string]annotationShape,len(alias.TypeParameters))
			for i,param := range alias.TypeParameters {
				local[param.Token.Literal] = r.annotationShapeWithin(node.Arguments[i],scope,budget,depth+1)
			}
			return r.annotationShapeWithin(alias.Target,local,budget,depth+1)
		}
		if len(node.Arguments) == 0 { return r.state.typeShapes[name] }
		if name == "Tuple" {
			fields := make([]annotationShape,len(node.Arguments))
			for i,field := range node.Arguments { fields[i] = r.annotationShapeWithin(field,scope,budget,depth+1) }
			return annotationShape{tuple:fields}
		}
	}
	return annotationShape{}
}
