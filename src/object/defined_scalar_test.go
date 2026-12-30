package object

import (
	"math"
	"monkey-go/src/types"
	"testing"
)

func TestDefinedScalarObjectIdentity(t *testing.T) {
	a, b, raw := definedStringChainFixture(t)
	verified := b.DefinedType()
	if b.BaseValue() != a || PrimitiveScalarValue(b) != raw {
		t.Fatal("base chain lost")
	}
	if _, ok := NewDefinedValue(verified, raw); ok {
		t.Fatal("skipped layer")
	}
}

func TestDefinedScalarKeyIdentity(t *testing.T) {
	a, b, _ := definedStringChainFixture(t)
	if a.(Hashable).HashKey() == b.(Hashable).HashKey() {
		t.Fatal("nominal hash identity lost")
	}
	if b.(Hashable).HashKey().Text != "same" {
		t.Fatal("exact string identity lost")
	}
	if NumberDescriptor(a) != nil {
		t.Fatal("nominal value masquerades as numeric")
	}
}
func TestDefinedScalarValidation(t *testing.T) {
	flag, _ := types.NewDefined("Flag", types.Bool)
	value, ok := NewDefinedValue(flag, &Boolean{Value: true})
	if !ok {
		t.Fatal("Bool rejected")
	}
	if _, ok := value.(Hashable); !ok {
		t.Fatal("Bool not hashable")
	}
	if _, ok := NewDefinedValue(flag, &Integer{Value: 1}); ok {
		t.Fatal("wrong base")
	}
	if _, ok := NewDefinedValue(types.Bool, &Boolean{}); ok {
		t.Fatal("primitive target accepted")
	}
	f, _ := types.NewDefined("Amount", types.F64)
	if _, ok := NewDefinedValue(f, &Float{Value: math.Inf(1)}); ok {
		t.Fatal("nonfinite accepted")
	}
	n, _ := NewDefinedValue(f, &Float{Value: 1})
	if _, ok := n.(Hashable); ok {
		t.Fatal("float became hashable")
	}
}

func definedStringChainFixture(t *testing.T) (DefinedValue, DefinedValue, *String) {
	t.Helper()
	email, _ := types.NewDefined("Email", types.Text)
	verified, _ := types.NewDefined("Verified", email)
	raw := &String{Value: "same"}
	a, ok := NewDefinedValue(email, raw)
	if !ok {
		t.Fatal("String base rejected")
	}
	b, ok := NewDefinedValue(verified, a)
	if !ok {
		t.Fatal("chain rejected")
	}
	return a, b, raw
}
