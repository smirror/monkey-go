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
	if left.Kind() == Defined || right.Kind() == Defined {
		return definedBinary(operator, left, right)
	}
	switch operator {
	case "==", "!=":
		return equalityOperation(left, right), nil
	case "&&", "||":
		return Operation{Bool, ShortCircuit}, nil
	default:
		return valueOperation(operator, left, right)
	}
}

func equalityOperation(left, right *Type) Operation {
	if RuntimeNumeric(left) && RuntimeNumeric(right) {
		return Operation{Bool, ExactNumericComparison}
	}
	return Operation{Bool, Direct}
}

func valueOperation(operator string, left, right *Type) (Operation, error) {
	if RuntimeNumeric(left) && RuntimeNumeric(right) {
		return numericBinary(operator, left, right)
	}
	if operator == "+" && stringPair(left, right) {
		return Operation{Text, Direct}, nil
	}
	return unsupportedOperator(operator, left, right)
}

func stringPair(left, right *Type) bool {
	return Equal(left, Text) && Equal(right, Text)
}

func runtimeOperand(t *Type) bool {
	return t.Kind() != Never && availableDescriptor(t)
}

// Never may appear inside a descriptor (for example fn()->Never) even
// though it is not an operand value. Unsupported widths are not available.
func availableDescriptor(t *Type) bool {
	switch t.Kind() {
	case Invalid, Variable:
		return false
	case Quantified:
		return availableQuantified(t, nil)
	case Integer, Float:
		return RuntimeNumeric(t)
	default:
		return !t.anyChild(func(child *Type) bool {
			return !availableDescriptor(child)
		})
	}
}

func numericBinary(operator string, left, right *Type) (Operation, error) {
	switch operator {
	case "<", "<=", ">", ">=":
		return Operation{Bool, ExactNumericComparison}, nil
	case "%", "&", "|", "^", "<<", ">>":
		if left.Kind() == Integer && Equal(left, right) {
			return Operation{left, Direct}, nil
		}
	case "+", "-", "*", "/":
		if Equal(left, right) {
			return Operation{left, Direct}, nil
		}
		// Retain the established default-width mixed arithmetic rule.
		// Every other mixed width requires an explicit conversion.
		if !FixedNumeric(left) && !FixedNumeric(right) {
			return arithmetic(left, right), nil
		}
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
	if operand.Kind() == Defined {
		if operator == "-" || operator == "~" {
			op, err := Unary(operator, operand.DefinedBase())
			if err == nil {
				op.Result = operand
			}
			return op, err
		}
		return Operation{}, fmt.Errorf("operator %s is not defined for %s", operator, operand)
	}
	if runtimeOperand(operand) {
		switch operator {
		case "!":
			return Operation{Bool, Direct}, nil
		case "~":
			if operand.Kind() == Integer {
				return Operation{operand, Direct}, nil
			}
		case "-":
			if RuntimeNumeric(operand) && (operand.Kind() == Float || operand.Signed()) {
				return Operation{operand, Direct}, nil
			}
		}
	}
	return Operation{}, fmt.Errorf("operator %s is not defined for %s", operator, operand)
}

// ScalarConversionTarget recognizes the supported explicit conversion targets.
func ScalarConversionTarget(t *Type) bool {
	return primitiveScalarTarget(ScalarBase(t))
}

// ConversionTarget also admits a closed base as the destination of an
// explicit unwrapping. ExplicitConversion still rejects base-to-base
// aggregate casts, even when the descriptors are equal.
func ConversionTarget(t *Type) bool {
	return ScalarConversionTarget(t) || supportedDefinedBase(t)
}

func primitiveScalarTarget(t *Type) bool {
	if RuntimeNumeric(t) {
		return true
	}
	return Equal(t, Text) || Equal(t, Bool)
}

// ExplicitConversion describes the existing int/float/string conversions.
// Parsing, checked range/finite validation and rounding remain runtime
// operations; the type rule does not promise a particular value succeeds.
func ExplicitConversion(from, to *Type) bool {
	if !runtimeOperand(from) {
		return false
	}
	if from.Kind() == Defined || to.Kind() == Defined {
		return definedConversion(from, to)
	}
	// Bool is an explicit identity/unwrapping target, not a truthiness conversion.
	if Equal(to, Bool) {
		return Equal(from, Bool)
	}
	if !RuntimeNumeric(to) && !Equal(to, Text) {
		return false
	}
	return RuntimeNumeric(from) || Equal(from, Text) || Equal(from, Bool)
}

func definedConversion(from, to *Type) bool {
	if Equal(from, to) {
		return true
	}
	if Equal(from.DefinedBase(), to) {
		return true
	}
	return to.Kind() == Defined && Assignable(from, to.DefinedBase())
}
