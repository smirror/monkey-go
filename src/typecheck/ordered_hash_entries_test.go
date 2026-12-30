package typecheck_test

import "testing"

func TestOrderedHashEntriesType(t *testing.T) {
	checkType(t, `{"b":1,"a":2}.entries()`, "Array<Tuple<String,i64>>")
	reject(t, "[1].entries()", "requires HashMap")
}
