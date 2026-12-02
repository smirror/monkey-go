package evaluator

import (
	"fmt"
	"monkey-go/src/object"
	"testing"

	"pgregory.net/rapid"
)

func TestMacroHygieneAlphaRenamingProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		callerName := rapid.SampledFrom([]string{"temp", "value", "item"}).Draw(t, "caller name")
		callerValue := rapid.Int64Range(-100, 100).Draw(t, "caller value")
		privateValue := rapid.Int64Range(-100, 100).Draw(t, "private value")
		// One spelling collides with the caller; the other cannot. Both must
		// satisfy an independent value oracle and preserve the caller's slot.
		for _, localName := range []string{callerName, "renamed" + callerName} {
			source := fmt.Sprintf(`let mut %s = %d;
let add = macro(argument) {
let %s = %d; let reader = fn() { %s; }; argument + reader();
};
let first = add(%s);
%s = %s + 1;
first + add(%s);`, callerName, callerValue, localName, privateValue, localName,
				callerName, callerName, callerName, callerName)
			program := parseMacroProperty(t, source)
			macros := object.NewEnvironment()
			DefineMacros(program, macros)
			expanded, err := ExpandMacros(program, macros)
			if err != nil {
				t.Fatalf("expand generated hygienic program: %v\n%s", err, source)
			}
			env := object.NewEnvironment()
			checkMacroPropertyValue(t, Eval(expanded, env), 2*callerValue+2*privateValue+1)
			caller, _ := env.Get(callerName)
			checkMacroPropertyValue(t, caller, callerValue+1)
		}
	})
}
