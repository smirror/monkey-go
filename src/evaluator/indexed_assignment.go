package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

type indexedTarget struct {
	binding object.Binding
	slots []updateSlot
	old object.Object
}

func evalIndexedAssignment(node *ast.InfixExpression, path ast.AssignmentPath, env *object.Environment) object.Object {
	target, failure := captureIndexedTarget(path, node.Operator == token.ASSIGN, env)
	if failure != nil {
		return failure
	}
	value := eval(node.Right, env)
	if isEvaluationExit(value) {
		return value
	}
	if node.Operator != token.ASSIGN {
		value = evalInfixExpression(compoundOperators[node.Operator], target.old, value)
		if isEvaluationExit(value) {
			return value
		}
	}
	if !validUpdateValue(value) {
		return newError("indexed update requires a non-null value")
	}
	target.install(value)
	return value
}

func captureIndexedTarget(path ast.AssignmentPath, insert bool, env *object.Environment) (indexedTarget,object.Object) {
	binding, failure := resolveAssignment(path.Root,env)
	if failure != nil {
		return indexedTarget{},failure
	}
	current := forceBinding(binding.Value())
	if isEvaluationExit(current) {
		return indexedTarget{},current
	}
	target := indexedTarget{binding:binding}
	for i, step := range path.Indices {
		if matrix, ok := current.(*object.Matrix); ok {
			slot, failure := captureMatrixSlot(matrix, path.Indices[i:], env)
			if failure != nil {
				return indexedTarget{}, failure
			}
			target.slots = append(target.slots, slot)
			target.old = slot.old
			return target, nil
		}
		slot, failure := captureUpdateSlot(current,step,insert && i==len(path.Indices)-1,env)
		if failure != nil {
			return indexedTarget{},failure
		}
		target.slots = append(target.slots,slot)
		current = slot.old
	}
	target.old = current
	return target,nil
}

func captureUpdateSlot(parent object.Object,step ast.Expression,insert bool,env *object.Environment)(updateSlot,object.Object){
	index := eval(step,env)
	if isEvaluationExit(index) {
		return updateSlot{},index
	}
	slot,failure:= indexedSlot(parent,index,insert)
	if failure!=nil {
		return slot,withErrorSpan(failure,step.Span())
	}
	return slot,nil
}

func (t indexedTarget) install(value object.Object) {
	for i:=len(t.slots)-1;i>=0;i-- {
		value = t.slots[i].replace(value)
	}
	t.binding.Set(value)
}
