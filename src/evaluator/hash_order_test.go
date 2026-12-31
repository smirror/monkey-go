package evaluator

import "testing"

func TestHashLiteralSourceOrder(t *testing.T) {
	for _, source := range []string{
		"let mut n=0; let key=fn(){n=n*10+1;1}; let value=fn(){n=n*10+2;42}; let h={key():value(),key():value()}; n==1212 && h[1]==42",
		"{\"b\":1,\"a\":2,\"b\":3}[\"b\"]==3",
		"let h={if(true){let x=1;x}else{0}:x+1,2:x+2}; h[1]==2 && h[2]==3",
	} {
		t.Run(source, func(t *testing.T) { testBooleanObject(t, evalOperatorInput(t, source), true) })
	}
}
