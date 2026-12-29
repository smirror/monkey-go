package evaluator

import (
	"monkey-go/src/ast"
	"testing"
)

func TestModuleImportWithoutSessionGrant(t *testing.T) {
	checkOperatorError(t, "import lib", "module loading is disabled")
	checkOperatorError(t, `let math = import("std:math")`, ast.ImportMigration)
	checkOperatorError(t, `let loader = import; loader("lib.mk")`, ast.ImportMigration)
	testIntegerObject(t, evalOperatorInput(t, "let import = fn(x) { x }; import(42)"), 42)
}
