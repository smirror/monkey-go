package engine

import "testing"

func TestCheckedHashLiteralOrder(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let mut n=0; let key=fn()->i64{n=n*10+1;1}; let val=fn()->i64{n=n*10+2;n}; let h={key():val(),key():val()}; (n,h[1])", "(1212, 1212)")
	executeTypedWant(t, s, "let h={\"b\":1,\"a\":2,\"b\":3}; (h.keys(),h.values())", "([a, b], [2, 3])")
	executeTypedWant(t, s, "let h={if(true){let x=1;x}else{0}:x+1,2:x+2}; (h[1],h[2],x)", "(2, 3, 1)")
}
