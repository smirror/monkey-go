package ast

func copyIdentifier(node *Identifier, visit Modifier) *Identifier {
	if node == nil {
		return nil
	}
	copied := *node
	copied.Annotation = modifyType(node.Annotation, visit)
	return &copied
}

func modifyType(node *TypeExpression, visit Modifier) *TypeExpression {
	if node == nil {
		return nil
	}
	return visit(node).(*TypeExpression)
}

func modifyTypeChildren(node *TypeExpression, visit Modifier) *TypeExpression {
	copied := *node
	if node.TypeParameters != nil {
		copied.TypeParameters = modifyNodes(node.TypeParameters, visit)
	}
	if node.Arguments != nil {
		copied.Arguments = modifyNodes(node.Arguments, visit)
	}
	if node.Parameters != nil {
		copied.Parameters = make([]TypeParameter, len(node.Parameters))
		for i, param := range node.Parameters {
			copied.Parameters[i] = TypeParameter{Type: modifyType(param.Type, visit), ByName: param.ByName}
		}
	}
	copied.Result = modifyType(node.Result, visit)
	copied.Constraint = modifyType(node.Constraint, visit)
	return &copied
}
