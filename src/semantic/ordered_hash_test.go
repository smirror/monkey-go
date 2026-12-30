package semantic_test

import "testing"

func TestOrderedHashBindings(t *testing.T) {
	accepted(t, "let h={if(true){let n=1;n}else{0}:n+1,2:n+2};n", nil)
	assertDiagnostic(t, "let h={1:n,2:if(true){let n=2;n}else{0}}", "identifier not found")
}
