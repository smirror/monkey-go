package typecheck_test

import "testing"

func TestIteratorTypes(t *testing.T){
	checkType(t,"[1,2].iter().map(fn(x){string(x)}).filter(fn(x){x.len()>0})","Iterator[String]")
	checkType(t,"range(10).iter().take(2).collect()","Array[i64]")
	reject(t,"[1].iter().filter(fn(x){x})","cannot assign i64 to Bool")
	reject(t,"[1].collect()","collect requires Iterator")
}
