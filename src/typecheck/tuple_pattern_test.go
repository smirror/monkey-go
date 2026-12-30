package typecheck_test

import (
	"strings"
	"testing"
)

func TestTuplePatternTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"match (1,true) { (x,y) => x }", "i64"},
		{"match (1,true) { (x,y) => y }", "Bool"},
		{"match ((1,),true) { ((x,),_) => x }", "i64"},
		{"match ((),1) { ((),x) => x }", "i64"},
		{"let t: Tuple<Bool,Option<i64>> = (true,some(1)); match t { (true,Some(v)) => v, (true,None) => 0, (false,_) => -1 }", "i64"},
		{"let t: Tuple<Bool,Bool> = (true,false); match t { (true,_) => 1, (_,true) => 2, (false,false) => 3 }", "i64"},
		{"let t: Tuple<i64,Bool> | Tuple<String,Bool> = (1,true); match t { (x,_) => x }", "Union<String,i64>"},
		{"let t: Tuple<i64> | Tuple<Bool,i64> = (1,); match t { (x,) => x, (_,x) => x }", "i64"},
		{"let t: Option<Tuple<i64,Bool>> = some((1,true)); match t { Some((v,_)) => v, None => 0 }", "i64"},
		{"match (1,2) { (1,_) => 1, (_,2) => 2, (_,_) => 3 }", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestTuplePatternCoverageRejectsMissingAndRedundantCases(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"match (true,false) { (true,_) => 1, (_,true) => 2 }", "non-exhaustive"},
		{"match (true,false) { (_,_) => 1, (true,false) => 2 }", "unreachable or incompatible"},
		{"match (true,false) { (true,_) => 1, (true,false) => 2, _ => 3 }", "unreachable or incompatible"},
		{"match (1,) { (a,b) => 1, _ => 2 }", "unreachable or incompatible"},
		{"match (1,2) { (1,_) => 1, (1.0,_) => 2, _ => 3 }", "unreachable or incompatible"},
		{"match [1,2] { (a,b) => 1, _ => 2 }", "unreachable or incompatible"},
		{"match (1,true) { (x,y) => y+1 }", "operator + is not defined"},
		{"match (1,true) { (x,_) => x }; x", "identifier not found"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}

func TestWideTupleCoverageDoesNotExpandAllBooleanCombinations(t *testing.T) {
	fields := strings.Repeat("true,", 40)
	wildcards := strings.Repeat("_,", 39)
	source := "match (" + fields + ") { (true," + wildcards + ") => 1, (false," + wildcards + ") => 0 }"
	checkType(t, source, "i64")
}
