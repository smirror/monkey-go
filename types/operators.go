package types

import "fmt"

type Evaluation uint8

const (
	Direct Evaluation = iota
	PromoteLeftToFloat
	PromoteRightToFloat
	ExactNumericComparison
	ShortCircuit
)

type Operation struct {
	Result     *Type
	Evaluation Evaluation
}

// Binary describes currently supported operators, independently of execution.
// Mixed arithmetic may round; comparisons must not round an integer to f64.
func Binary(operator string, left, right *Type) (Operation, error) {
	if !runtimeOperand(left) || !runtimeOperand(right) {
		return Operation{}, fmt.Errorf("unresolved or unsupported operand type")
	}
	switch operator {
	case "==", "!=":
		if RuntimeNumeric(left) && RuntimeNumeric(right) {
			return Operation{Bool, ExactNumericComparison}, nil
		}
		return Operation{Bool, Direct}, nil
	case "&&", "||":
		return Operation{Bool, ShortCircuit}, nil
	}
	if RuntimeNumeric(left) && RuntimeNumeric(right) {
		return numericBinary(operator, left, right)
	}
	if operator == "+" && Equal(left, Text) && Equal(right, Text) {
		return Operation{Text, Direct}, nil
	}
	return unsupportedOperator(operator, left, right)
}

func runtimeOperand(t *Type) bool {
	if !Concrete(t) {
		return false
	}
	switch t.Kind() {
	case Never:
		return false
	case Integer, Float:
		return RuntimeNumeric(t)
	}
	// The runtime surface of composite constructors is a later checker
	// decision. Reject unsupported numeric widths anywhere in a descriptor.
	for _, arg := range t.args {
		if !runtimeOperand(arg) {
			return false
		}
	}
	for _, param := range t.params {
		if !runtimeOperand(param.Type) {
			return false
		}
	}
	return true
}

func numericBinary(operator string, left, right *Type) (Operation, error) {
	switch operator {
	case "<", "<=", ">", ">=":
		return Operation{Bool, ExactNumericComparison}, nil
	case "%":
		if Equal(left, I64) && Equal(right, I64) {
			return Operation{I64, Direct}, nil
		}
	case "+", "-", "*", "/":
		return arithmetic(left, right), nil
	}
	return unsupportedOperator(operator, left, right)
}

func arithmetic(left, right *Type) Operation {
	if Equal(left, I64) && Equal(right, I64) {
		return Operation{I64, Direct}
	}
	if Equal(left, I64) {
		return Operation{F64, PromoteLeftToFloat}
	}
	if Equal(right, I64) {
		return Operation{F64, PromoteRightToFloat}
	}
	return Operation{F64, Direct}
}

func unsupportedOperator(operator string, left, right *Type) (Operation, error) {
	return Operation{}, fmt.Errorf("operator %s is not defined for %s and %s", operator, left, right)
}

func Unary(operator string, operand *Type) (Operation, error) {
	if runtimeOperand(operand) {
		switch operator {
		case "!":
			return Operation{Bool, Direct}, nil
		case "-":
			if RuntimeNumeric(operand) {
				return Operation{operand, Direct}, nil
			}
		}
	}
	return Operation{}, fmt.Errorf("operator %s is not defined for %s", operator, operand)
}

// ExplicitConversion describes the existing int/float/string conversions.
// Parsing, checked range/finite validation and rounding remain runtime
// operations; the type rule does not promise a particular value succeeds.
func ExplicitConversion(from, to *Type) bool {
	if !runtimeOperand(from) {
		return false
	}
	if !(RuntimeNumeric(to) || Equal(to, Text)) {
		return false
	}
	return RuntimeNumeric(from) || Equal(from, Text) || Equal(from, Bool)
}
