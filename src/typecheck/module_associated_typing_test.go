package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/fileio"
	"monkey-go/src/typecheck"
	"strings"
	"testing"
)

type associatedModuleSources map[string]string

func (s associatedModuleSources) ReadText(name string) (string, fileio.Failure) {
	if text, ok := s[name]; ok {
		return text, ""
	}
	return "", fileio.Failure("not found")
}

func associatedModuleSession() *engine.TypeSession {
	return engine.NewTypeSessionWithModules(engine.ModuleOptions{Source: associatedModuleSources{
		"lib.mk":   `struct Pair<A,B>{a:A,b:B};impl Pair{of(a:A,b:B)->Pair<A,B>{Pair<A,B>{a:a,b:b}} const N=42;};struct P{x:i64};impl P{const N=40;};{"Pair":Pair,"P":P}`,
		"other.mk": `import lib;struct Q{x:i64};impl Q{const N=lib.P.N;};{"Q":Q}`,
	}})
}

func checkAssociatedType(t *testing.T, s *engine.TypeSession, source, want string) {
	t.Helper()
	result := s.Analyze("member.mk", source)
	if len(result.Diagnostics) != 0 {
		t.Fatal(source, result.Diagnostics)
	}
	if typecheck.Display(result.Type) != want {
		t.Fatal(source, typecheck.Display(result.Type), want)
	}
}

func rejectAssociatedType(t *testing.T, s *engine.TypeSession, source, want string) {
	t.Helper()
	result := s.Analyze("member.mk", source)
	for _, d := range result.Diagnostics {
		if strings.Contains(d.Message, want) {
			return
		}
	}
	t.Fatal(source, result.Diagnostics)
}

func TestModuleAssociatedTyping(t *testing.T) {
	s := associatedModuleSession()
	checkAssociatedType(t, s, `import lib;lib.Pair<i64,Bool>.of(42,true).a`, "i64")
	checkAssociatedType(t, s, `lib.P.N`, "i64")
	checkAssociatedType(t, s, `lib.Pair<Bool,i64>.of(true,42).b`, "i64")
	checkAssociatedType(t, s, `import other;lib.Pair<Bool,i64>.N`, "i64")
	checkAssociatedType(t, s, `other.Q.N`, "i64")
	rejectAssociatedType(t, s, `lib.Pair<Bool>.of(42,true)`, "invalid type arguments")
	rejectAssociatedType(t, s, `lib.Pair<i64,Bool>.missing`, "")
}
