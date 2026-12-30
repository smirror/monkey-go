package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

type scalarModuleSource map[string]string

func (m scalarModuleSource) ReadText(name string) (string, fileio.Failure) {
	if s, ok := m[name]; ok {
		return s, ""
	}
	return "", fileio.NotFound
}
func newScalarTypeSession() *engine.TypeSession {
	return engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: scalarModuleSource{
		"lib.mk": `type Id u8;type Byte u8;struct Point{x:i64};fn f(lazy x:i64){42};{"Id":Id,"Byte":Byte,"Point":Point,"f":f}`,
	}})
}
func TestQualifiedScalarTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`lib.Id(42)`, "Id"},
		{`lib.Byte(255)`, "Byte"},
		{`lib.Id.parse("42")`, "Result<Id,String>"},
		{`lib.f(1/0)`, "i64"},
		{`fn make(n:u8)->lib.Id{lib.Id(n)};make(42)`, "Id"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			r := newScalarTypeSession().Analyze("main.mk", `import lib;`+tc.source)
			if len(r.Diagnostics) != 0 || r.Next == nil || typecheck.Display(r.Type) != tc.want {
				t.Fatalf("type=%s diagnostics=%+v", typecheck.Display(r.Type), r.Diagnostics)
			}
			if _, err := typecheck.LowerInterpreter(r); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestQualifiedScalarTypeBoundaries(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`lib.Point(1)`, "not a scalar conversion target"},
		{`let mut m=lib;m.Id(1)`, "immutable eager module binding"},
		{`(if true {lib} else {lib}).Id(1)`, "immutable eager module binding"},
		{`lib.Id()`, "wrong number of arguments"},
		{`lib.Id(256)`, "out of range"},
		{`lib.Id`, "unknown field"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			r := newScalarTypeSession().Analyze("main.mk", `import lib;`+tc.source)
			if r.Next != nil {
				t.Fatal("invalid source accepted")
			}
			for _, d := range r.Diagnostics {
				if strings.Contains(d.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected %q, got %+v", tc.want, r.Diagnostics)
		})
	}
}

func TestQualifiedDefinedConstantTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{`const a=lib.Id(42);const b=u8(a);b`, "u8"},
		{`const a:lib.Id=20;const b=lib.Id(22);const c=a+b;c`, "Id"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			r := newScalarTypeSession().Analyze("main.mk", `import lib;`+tc.source)
			if r.Next == nil || typecheck.Display(r.Type) != tc.want {
				t.Fatalf("type=%s diagnostics=%+v", typecheck.Display(r.Type), r.Diagnostics)
			}
		})
	}
}
func TestQualifiedConstantRejectsNonTypeCalls(t *testing.T) {
	for _, source := range []string{
		`const a=lib.f(1)`,
		`let mut m=lib;const a=m.Id(42)`,
		`const a=(if true {lib} else {lib}).Id(42)`,
		`const a=lib.f(lib.Byte(42))`,
	} {
		t.Run(source, func(t *testing.T) {
			r := newScalarTypeSession().Analyze("main.mk", `import lib;`+source)
			if r.Next != nil {
				t.Fatal("nonconstant call accepted")
			}
			for _, d := range r.Diagnostics {
				if strings.Contains(d.Message, "not allowed in a constant expression") {
					return
				}
			}
			t.Fatal(r.Diagnostics)
		})
	}
}

func TestQualifiedCompositeConversionTypes(t *testing.T) {
	s := engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: scalarModuleSource{
		"base.mk": `type List Array<i64>;{"List":List}`,
	}})
	r := s.Analyze("main.mk", `import base as lib;let a=lib.List([1,2]);underlying(a)`)
	if r.Next == nil || typecheck.Display(r.Type) != "Array<i64>" {
		t.Fatal(r.Diagnostics, typecheck.Display(r.Type))
	}
}
