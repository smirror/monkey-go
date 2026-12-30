// Package types describes static Monkey types independently of object.Object.
// Published types are immutable; IDs describe structural or nominal identity.
// A NominalGroup builds private recursive layouts before publishing them.
package types

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

type Kind uint8

const (
	Invalid Kind = iota
	Integer
	Float
	Boolean
	String
	Unit
	None
	Never
	Range
	Variable
	Array
	HashMap
	Option
	Result
	Tuple
	Function
	Union
	Quantified
	Struct
	Matrix
	Enum
	Defined
	Iterator
	Dynamic
	Tensor
	Stream
	Natural // closed nonnegative argument, never a value type
)

type ID string

// Parameter records evaluation strategy. Parameter mutability is a local
// binding property, not a property of the callable type.
type Parameter struct {
	Type   *Type
	ByName bool
}

type Type struct {
	kind            Kind
	id              ID
	bits            int
	signed          bool
	fixedTensorRank bool // zero-value is the dynamic Tensor descriptor
	naturalVariable bool // variable ranges over naturals, not value types
	tensorRank      int
	args            []*Type
	params          []Parameter
	naturalValue    int64      // canonical payload of a Natural
	variableName    string     // source label for an explicitly declared type variable
	constraint      *Interface // immutable method requirement on a quantified variable
	bound           []*Type    // universally quantified variables
	ownerArity      int        // explicit inherited binders not recoverable from the callable type
	structName      string
	moduleNamespace bool                    // internal closed module export layout, not a source type name
	moduleMembers   ModuleMembers           // immutable checked public signatures and impls
	moduleTypes     map[string]ExportedType // static-only namespace exports; never runtime fields
	nominal         *Nominal
	layoutOnce      sync.Once // generic layout materialized one level at a time
	fields          []Field
	variants        []Variant
	definedBase     *Type
	definedOrder    uint64
}

func (t *Type) Kind() Kind {
	if t == nil {
		return Invalid
	}
	return t.kind
}

func (t *Type) ID() ID {
	if t == nil {
		return ""
	}
	return t.id
}

func (t *Type) String() string {
	if t == nil {
		return "<invalid>"
	}
	return string(t.id)
}

// VariableName is a display label only; structural identity remains ID.
func (t *Type) VariableName() string {
	if t.Kind() != Variable {
		return ""
	}
	return t.variableName
}

func (t *Type) Arguments() []*Type      { return slices.Clone(t.args) }
func (t *Type) Parameters() []Parameter { return slices.Clone(t.params) }

// BoundVariables returns a copy of the ordered quantified binders.
func (t *Type) BoundVariables() []*Type { return slices.Clone(t.bound) }

// NumericWidth returns zero for nonnumeric types.
func (t *Type) NumericWidth() int { return t.bits }

// Signed reports the signedness of integer types.
func (t *Type) Signed() bool { return t.kind == Integer && t.signed }

func primitive(kind Kind, name string) *Type {
	return &Type{kind: kind, id: ID(name)}
}

// Primitive descriptors may be shared safely: Type fields are private.
var (
	I64       = &Type{kind: Integer, id: "i64", bits: 64, signed: true}
	F64       = &Type{kind: Float, id: "f64", bits: 64}
	I8        = &Type{kind: Integer, id: "i8", bits: 8, signed: true}
	I16       = &Type{kind: Integer, id: "i16", bits: 16, signed: true}
	I32       = &Type{kind: Integer, id: "i32", bits: 32, signed: true}
	I128      = &Type{kind: Integer, id: "i128", bits: 128, signed: true}
	U8        = &Type{kind: Integer, id: "u8", bits: 8}
	U16       = &Type{kind: Integer, id: "u16", bits: 16}
	U32       = &Type{kind: Integer, id: "u32", bits: 32}
	U64       = &Type{kind: Integer, id: "u64", bits: 64}
	U128      = &Type{kind: Integer, id: "u128", bits: 128}
	F32       = &Type{kind: Float, id: "f32", bits: 32}
	Bool      = primitive(Boolean, "Bool")
	Text      = primitive(String, "String")
	UnitType  = primitive(Unit, "Unit")
	NoneType  = primitive(None, "None")
	NeverType = primitive(Never, "Never")
	IntRange  = primitive(Range, "Range")
)

var nextVariable atomic.Uint64

// FreshVariable allocates an inference-local identity. IDs of unresolved
// variables must not appear in serialized/public type signatures.
func FreshVariable() *Type {
	return primitive(Variable, fmt.Sprintf("$%d", nextVariable.Add(1)))
}

func Equal(left, right *Type) bool {
	return left.Kind() != Invalid && right.Kind() != Invalid && left.ID() == right.ID()
}

// Numeric constructs a fixed-width descriptor, not an implemented runtime
// value. RuntimeNumeric reports whether the present evaluator supports it.
func Numeric(kind Kind, bits int, signed bool) (*Type, error) {
	switch kind {
	case Integer:
		if !slices.Contains([]int{8, 16, 32, 64, 128}, bits) {
			return nil, fmt.Errorf("unsupported integer width %d", bits)
		}
		if bits == 64 && signed {
			return I64, nil
		}
		prefix := "u"
		if signed {
			prefix = "i"
		}
		return &Type{kind: Integer, bits: bits, signed: signed, id: ID(fmt.Sprintf("%s%d", prefix, bits))}, nil
	case Float:
		return floatType(bits, signed)
	default:
		return nil, fmt.Errorf("not a numeric kind: %d", kind)
	}
}

func floatType(bits int, signed bool) (*Type, error) {
	if signed || !slices.Contains([]int{16, 32, 64}, bits) {
		return nil, fmt.Errorf("invalid float descriptor")
	}
	if bits == 64 {
		return F64, nil
	}
	return &Type{kind: Float, bits: bits, id: ID(fmt.Sprintf("f%d", bits))}, nil
}

func RuntimeNumeric(t *Type) bool {
	return Equal(t, I64) || Equal(t, F64) || FixedNumeric(t)
}

// Apply builds a structural constructor. It does not claim that the language
// currently exposes every constructor or its eventual runtime layout.
func Apply(kind Kind, args ...*Type) (*Type, error) {
	name, arity := constructor(kind)
	if name == "" || !validArity(arity, len(args)) {
		return nil, fmt.Errorf("invalid type constructor %d with %d arguments", kind, len(args))
	}
	if !validTypes(args) {
		return nil, fmt.Errorf("invalid constructor argument")
	}
	return &Type{kind: kind, id: ID(name + "<" + typeList(args) + ">"), args: slices.Clone(args)}, nil
}

func constructor(kind Kind) (string, int) {
	switch kind {
	case Array:
		return "Array", 1
	case Stream:
		return "Stream", 1
	case Iterator:
		return "Iterator", 1
	case Matrix:
		return "Matrix", 1
	case Tensor:
		return "Tensor", 1
	case HashMap:
		return "HashMap", 2
	case Option:
		return "Option", 1
	case Result:
		return "Result", 2
	case Tuple:
		return "Tuple", -1
	default:
		return "", 0
	}
}

func validArity(arity, count int) bool {
	if arity < 0 {
		return count > 0
	}
	return count == arity
}

func invalidValueType(t *Type) bool {
	return t.Kind() == Invalid || t.IsNatural()
}

func validTypes(args []*Type) bool {
	return !slices.ContainsFunc(args, invalidValueType)
}

// anyChild visits type arguments and function parameters without allocating.
func (t *Type) anyChild(test func(*Type) bool) bool {
	if slices.ContainsFunc(t.args, test) {
		return true
	}
	return slices.ContainsFunc(t.params, func(param Parameter) bool {
		return test(param.Type)
	})
}

func typeList(args []*Type) string {
	names := make([]string, len(args))
	for i, arg := range args {
		names[i] = arg.String()
	}
	return strings.Join(names, ",")
}
