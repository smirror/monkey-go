package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

type pathTarget struct {
	binding object.Binding
	slots   []updateSlot
	old     object.Object
}

func evalPathAssignment(node *ast.InfixExpression, path ast.AssignmentPath, env *object.Environment) object.Object {
	target, failure := capturePathTarget(path, node.Operator == token.ASSIGN, env)
	if failure != nil {
		return failure
	}
	value := eval(node.Right, env)
	if isEvaluationExit(value) {
		return value
	}
	if node.Operator != token.ASSIGN {
		value = evalInfixExpression(token.CompoundOperator(node.Operator), target.old, value)
		if isEvaluationExit(value) {
			return value
		}
	}
	if !validUpdateValue(value) {
		return newError("indexed update requires a non-null value")
	}
	if failure := target.install(value); failure != nil {
		return failure
	}
	return value
}

func capturePathTarget(path ast.AssignmentPath, insert bool, env *object.Environment) (pathTarget, object.Object) {
	binding, failure := resolveAssignment(path.Root, env)
	if failure != nil {
		return pathTarget{}, failure
	}
	current := forceBinding(binding.Value())
	if isEvaluationExit(current) {
		return pathTarget{}, current
	}
	target := pathTarget{binding: binding, old: current}
	for i, step := range path.Steps {
		if failure := target.captureStep(step, insert && i == len(path.Steps)-1, env); failure != nil {
			return pathTarget{}, failure
		}
	}
	return target, nil
}

func (t *pathTarget) captureStep(step ast.Expression, insert bool, env *object.Environment) object.Object {
	switch access := step.(type) {
	case *ast.IndexExpression:
		return t.captureSubscript(access.Indices(), insert, env)
	case *ast.FieldExpression:
		slot, failure := captureFieldSlot(t.old, access.Name.Literal)
		if failure != nil {
			return withErrorSpan(failure, access.Name.Span)
		}
		t.appendSlot(slot)
		return nil
	default:
		return newError("invalid assignment path")
	}
}

func (t *pathTarget) captureSubscript(indices []ast.Expression, insert bool, env *object.Environment) object.Object {
	for i, step := range indices {
		if tensor, ok := t.old.(*object.Tensor); ok {
			slot, failure := captureTensorSlot(tensor, indices[i:], env)
			if failure != nil {
				return failure
			}
			t.appendSlot(slot)
			return nil
		}
		if matrix, ok := t.old.(*object.Matrix); ok {
			slot, failure := captureMatrixSlot(matrix, indices[i:], env)
			if failure != nil {
				return failure
			}
			t.appendSlot(slot)
			return nil
		}
		slot, failure := captureUpdateSlot(t.old, step, insert && i == len(indices)-1, env)
		if failure != nil {
			return failure
		}
		t.appendSlot(slot)
	}
	return nil
}

func (t *pathTarget) appendSlot(slot updateSlot) {
	t.slots = append(t.slots, slot)
	t.old = slot.old
}

func captureUpdateSlot(parent object.Object, step ast.Expression, insert bool, env *object.Environment) (updateSlot, object.Object) {
	index := eval(step, env)
	if isEvaluationExit(index) {
		return updateSlot{}, index
	}
	slot, failure := indexedSlot(parent, index, insert)
	if failure != nil {
		return slot, withErrorSpan(failure, step.Span())
	}
	return slot, nil
}

func (t pathTarget) install(value object.Object) *object.Error {
	for i := len(t.slots) - 1; i >= 0; i-- {
		value = t.slots[i].replace(value)
		if failure, ok := value.(*object.Error); ok {
			return failure
		}
	}
	t.binding.Set(value)
	return nil
}
