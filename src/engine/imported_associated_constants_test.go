package engine

import (
	"monkey-go/src/object"
	"strings"
	"testing"
)

func TestImportedAssociatedConstantSnapshots(t *testing.T) {
	files := memoryModules{
		"lib.mk":   `type Count u8; struct P{x:i64}; impl P { const A=40; const TABLE=[1,2]; const EXACT:Count=42; const WIDE:u128=18446744073709551616; read()->i64{42} }; struct Box<T>{value:T}; impl Box { const B=2; }; {"P":P,"Count":Count,"Wrap":Box}`,
		"other.mk": `import lib as lib; struct Q{x:i64}; impl Q { const TOTAL=lib.P.A+lib.Wrap<Bool>.B; }; {"Q":Q}`,
	}
	s := NewSession(Options{Typed: true, Modules: ModuleOptions{Source: files}})
	executeTypedWant(t, s, `import lib as lib; const answer=lib.P.A+lib.Wrap<i64>.B;answer`, "42")
	executeTypedWant(t, s, `let otherLib=lib; const x=otherLib.P.A+2;x`, "42")
	executeTypedWant(t, s, `const table=lib.P.TABLE;table`, "[1, 2]")
	executeTypedWant(t, s, `const exact=lib.P.EXACT;u8(exact)`, "42")
	executeTypedWant(t, s, `const wide=lib.P.WIDE;wide`, "18446744073709551616")
	executeTypedWant(t, s, `import other as other; const z=lib.P.A+lib.Wrap<Bool>.B; const q=other.Q.TOTAL; (z,q)`, "(42, 42)")
	r := executeTypedWant(t, s, `lib.P.A`, "40")
	r.Value.(*object.Integer).Value = 99
	executeTypedWant(t, s, `const snapshot=lib.P.A+2;snapshot`, "42")
	typedFailureWant(t, s, `const bad=lib.P.read`, "previously declared associated constants")
	typedFailureWant(t, s, `const bad=if true{42}else{lib.P.read()}`, "not allowed in a constant expression")
	typedFailureWant(t, s, `let mut mutable=lib; const bad=mutable.P.A`, "previously declared associated constants")
}

func TestImportedAssociatedConstantAnalysisOnly(t *testing.T) {
	files := memoryModules{"lib.mk": `struct P{x:i64}; impl P{const A=42;}; 1/0; {"P":P}`}
	options := ModuleOptions{Source: files}
	analysis := NewTypeSessionWithModules(options)
	if r := analysis.Analyze("entry.mk", `import lib as lib; const x=lib.P.A;x`); len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	s := NewSession(Options{Typed: true, Modules: options})
	result := s.Execute("typed.mk", `import lib as lib; const x=lib.P.A;x`)
	if len(result.Diagnostics) != 1 || result.Value != nil {
		t.Fatal(result)
	}
	d := result.Diagnostics[0]
	if !strings.Contains(d.Message, "division by zero") {
		t.Fatal(d)
	}
	if d.Span.Source == nil || !strings.HasSuffix(d.Span.Source.Name, "lib.mk") {
		t.Fatal("module initializer diagnostic lost its source", d)
	}
	typedFailureWant(t, s, `x`, "identifier not found")
}
