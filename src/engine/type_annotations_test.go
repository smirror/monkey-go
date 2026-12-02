package engine

import "testing"

func TestCheckAcceptsTypeSyntaxWithoutExecuting(t *testing.T) {
	if reports := Check("typed.mk", "let x: Array[i64] = missing; fn(a: i64) -> i64 { a }"); len(reports) != 0 {
		t.Fatalf("syntax check evaluated or resolved an annotation: %+v", reports)
	}
}
