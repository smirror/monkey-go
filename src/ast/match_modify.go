package ast

import "slices"

func modifyPattern(node *Pattern, visit Modifier) *Pattern {
	out := *node
	out.Name = copyIdentifier(node.Name, visit)
	out.Literal = modifyExpression(node.Literal, visit)
	out.EnumType = modifyType(node.EnumType, visit)
	out.StructType = modifyType(node.StructType,visit)
	out.FieldNames = slices.Clone(node.FieldNames)
	if node.Elements != nil {
		out.Elements = modifyNodes(node.Elements, visit)
	}
	if node.Payload != nil {
		out.Payload = visit(node.Payload).(*Pattern)
	}
	return &out
}

func modifyMatch(node *MatchExpression, visit Modifier) *MatchExpression {
	out := *node
	out.Subject = modifyExpression(node.Subject, visit)
	out.Arms = make([]MatchArm, len(node.Arms))
	for i, arm := range node.Arms {
		out.Arms[i] = MatchArm{Pattern: visit(arm.Pattern).(*Pattern), Guard: modifyExpression(arm.Guard, visit), Body: modifyBlock(arm.Body, visit)}
	}
	return &out
}
