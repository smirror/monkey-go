package object

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"monkey-go/src/types"
	"strconv"
	"strings"
)

type ObjectType string

const (
	INTEGER_OBJ      = "INTEGER"
	FLOAT_OBJ        = "FLOAT"
	BOOLEAN_OBJ      = "BOOLEAN"
	UNIT_OBJ         = "UNIT"
	NULL_OBJ         = "NULL" // Deprecated host compatibility only.
	OPTION_OBJ       = "OPTION"
	RESULT_OBJ       = "RESULT"
	RETURN_VALUE_OBJ = "RETURN_VALUE"
	ERROR_OBJ        = "ERROR"
	FUNCTION_OBJ     = "FUNCTION"
	MACRO_OBJ        = "MACRO"
	STRING_OBJ       = "STRING"
	BUILTIN_OBJ      = "BUILTIN"
	ARRAY_OBJ        = "ARRAY"
	MATRIX_OBJ       = "MATRIX"
	TUPLE_OBJ        = "TUPLE"
	RECORD_OBJ       = "RECORD"
	ENUM_OBJ         = "ENUM"
	DEFINED_OBJ      = "DEFINED"
	RANGE_OBJ        = "RANGE"
	HASHMAP_OBJ      = "HASHMAP"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type BuiltinFunction func(args ...Object) Object

type Integer struct {
	Value int64
}

func (i *Integer) Type() ObjectType { return INTEGER_OBJ }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }
func (i *Integer) HashKey() HashKey {
	return HashKey{Type: i.Type(), Value: uint64(i.Value)}
}

// Float is a binary64 value. The language evaluator only produces finite values.
// Floats intentionally do not implement Hashable.
type Float struct {
	Value float64
}

func (f *Float) Type() ObjectType { return FLOAT_OBJ }

func (f *Float) Inspect() string {
	result := strconv.FormatFloat(f.Value, 'g', -1, 64)
	// Preserve the float type when a finite integral value is printed.
	switch result {
	case "NaN", "+Inf", "-Inf":
		return result
	}
	if strings.ContainsAny(result, ".eE") {
		return result
	}
	return result + ".0"
}

type Boolean struct {
	Value bool
}

func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }
func (b *Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }
func (b *Boolean) HashKey() HashKey {
	var value uint64
	if b.Value {
		value = 1
	} else {
		value = 0
	}

	return HashKey{Type: b.Type(), Value: value}
}

// Null is retained only for compatibility with legacy Go hosts. Monkey source
// evaluation no longer constructs it; use Unit for a result with no payload.
type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "null" }

type ReturnValue struct {
	Value Object
}

func (rv *ReturnValue) Type() ObjectType { return RETURN_VALUE_OBJ }
func (rv *ReturnValue) Inspect() string  { return rv.Value.Inspect() }

type Error struct {
	Kind    diagnostic.Kind
	Message string
	Span    token.Span
	Stack   []diagnostic.Frame
	// Additional reports are failures encountered while unwinding this error.
	Additional []diagnostic.Diagnostic
}

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }

func (e *Error) Diagnostic() diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Kind: e.Kind, Message: e.Message, Span: e.Span,
		Stack: append([]diagnostic.Frame(nil), e.Stack...),
	}
}

// CombineDeferredErrors keeps the first failure primary. A cleanup can itself
// unwind other cleanups, so keep all of its reports in execution order.
func CombineDeferredErrors(primary, secondary *Error) *Error {
	if primary == nil {
		return secondary
	}
	if secondary == nil {
		return primary
	}
	out := *primary
	out.Additional = append(out.Additional, secondary.Diagnostic())
	out.Additional = append(out.Additional, secondary.Additional...)
	return &out
}

// Diagnostics returns the fault followed by all subsequent cleanup failures.
func (e *Error) Diagnostics() []diagnostic.Diagnostic {
	return append([]diagnostic.Diagnostic{e.Diagnostic()}, e.Additional...)
}

type Function struct {
	Parameters      []*ast.Identifier
	Body            *ast.BlockStatement
	Env             *Environment
	Signature       *types.Type
	Specializations map[types.ID]*Function // per closure, immutable specialized bodies
	GenericOrigin   *Function              // identity of the originating closure
}

func (f *Function) Type() ObjectType { return FUNCTION_OBJ }
func (f *Function) Inspect() string {
	return ast.FunctionDisplay(f.Parameters, f.Body)
}

// Macro holds a syntax template; its body is substituted, never evaluated
// during expansion. Definitions are top-level, so free identifiers resolve in
// the runtime session's root environment, independently of caller locals.
type Macro struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
}

func (m *Macro) Type() ObjectType { return MACRO_OBJ }
func (m *Macro) Inspect() string {
	return "macro(" + fmt.Sprint(len(m.Parameters)) + " parameters) {" + m.Body.String() + "}"
}

type String struct {
	Value string
}

func (s *String) Type() ObjectType { return STRING_OBJ }
func (s *String) Inspect() string  { return s.Value }
func (s *String) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(s.Value))

	return HashKey{Type: s.Type(), Value: h.Sum64(), Text: s.Value}
}

type Builtin struct {
	Fn BuiltinFunction
	// TraceCall adds the source call site to diagnostics from builtins that
	// execute another source unit, such as module loading.
	TraceCall bool
}

func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (b *Builtin) Inspect() string  { return "builtin function" }

type Array struct {
	// Elements is retained for boxed Go-host compatibility. Runtime consumers
	// should use Len, At, CopyElements, Push, With and Tail instead.
	Elements []Object
	// storage is non-nil only for explicit experimental arrays.
	storage arrayStorage
	mode    ArrayStorageMode
	edits   uint8 // saturating count along an adaptive value's update lineage
}

func (ao *Array) Type() ObjectType { return ARRAY_OBJ }
func (ao *Array) Inspect() string {
	var out bytes.Buffer

	var elements []string
	for i := 0; i < ao.Len(); i++ {
		e, _ := ao.At(int64(i))
		elements = append(elements, e.Inspect())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}

type HashKey struct {
	Type     ObjectType
	Value    uint64
	WideHigh uint64 // high magnitude word outside the signed i64 range
	WideTag  uint8  // 0: legacy key, 1: positive wide integer, 2: negative wide integer
	Nominal  string // independent defined scalar identity; empty for primitive keys
	Text     string // exact string identity, not just its FNV digest
}

type Hashable interface {
	HashKey() HashKey
}

type HashPair struct {
	Key   Object
	Value Object
}

type HashMap struct {
	Pairs map[HashKey]HashPair
}

func (h *HashMap) Type() ObjectType { return HASHMAP_OBJ }
func (h *HashMap) Inspect() string {
	var out bytes.Buffer

	var pairs []string
	for _, pair := range h.Pairs {
		pairs = append(pairs, fmt.Sprintf("%s: %s",
			pair.Key.Inspect(), pair.Value.Inspect()))
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}
