package typecheck_test

import (
	"monkey-go/src/engine"
	"monkey-go/src/types"
	"testing"
)

const readable = "interface Reader{read(self)->i64}; "
const pointReader = "struct P{x:i64}; impl P: Reader {read(self){self.x}}; "
const genericRead = "let read=fn<T:Reader>(x:T)->i64{x.read()}; "

func TestExplicitConstraintInference(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{readable + genericRead + pointReader + "read(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "read<P>(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "read<P>(P{x:42})", "i64"},
		{readable + genericRead + "enum E{Empty,Value(i64)}; impl E: Reader {read(self){match self{E.Empty=>0,E.Value(n)=>n}}}; read(E.Value(42))", "i64"},
		{readable + genericRead + pointReader + "let keep=fn<T:Reader>(x:T)->T{x.read();x}; keep(P{x:42})", "P"},
		{readable + genericRead + pointReader + "let alias=read; alias(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "let f:fn(P)->i64=read; f(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "let mut f=read; f(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "[P{x:42}].map(read)", "Array<i64>"},
		{readable + genericRead + pointReader + "let relay=fn<T:Reader>(x:T)->i64{read<T>(x)}; relay(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "let use=fn(f:fn<U:Reader>(U)->i64)->i64{f(P{x:42})}; use(read)", "i64"},
		{readable + genericRead + pointReader + "let f:fn<U:Reader>(U)->i64=read; f(P{x:42})", "i64"},
		{readable + genericRead + pointReader + "interface Both{read(self)->i64, scale(self, p1: i64)->i64}; impl P: Both {scale(self,n){self.x*n}}; let f=fn<T:Both>(x:T)->i64{x.read()+x.scale(2)}; f(P{x:14})", "i64"},
		{readable + genericRead + "read", "fn<T:Reader>(T)->i64"},
		{readable + pointReader + "fn<T:Reader>(x:T)->i64{x.read()}(P{x:42})", "i64"},
		{"interface Scaler{scale(self, p1: i64)->i64}; let scale=fn<T:Scaler>(x:T,n:i64)->i64{x.scale(n)}; struct P{x:i64}; impl P: Scaler {scale(self,n){self.x*n}}; scale(P{x:21},2)", "i64"},
		{readable + pointReader + "let rec=fn<T:Reader>(x:T,n:i64)->i64{if(n==0){x.read()}else{rec<T>(x,n-1)}}; rec(P{x:42},3)", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestExplicitConstraintRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"interface I{}", "requires at least one method"},
		{"interface I{read(self)->i64, read(self)->i64}", "duplicate or empty interface method"},
		{"interface I{read(self, lazy p1: i64)->i64}", "requires eager parameters"},
		{"interface I{read(self)->Missing}", "unknown or unsupported type"},
		{readable + "struct Reader{}", "duplicate or reserved type name"},
		{readable + "let x:Reader=1", "only a generic constraint"},
		{"let f=fn<T:Missing>(x:T)->T{x}", "unknown interface constraint"},
		{readable + "let f=fn<T:Reader>(x:T)->i64{x.other()}", "has no method other"},
		{readable + "let f=fn<T:Reader>(x:T)->i64{x.read(1)}", "wrong number of arguments"},
		{readable + genericRead + "read(42)", "does not satisfy interface Reader"},
		{readable + genericRead + "struct P{x:i64}; read(P{x:42})", "missing explicit impl"},
		{readable + genericRead + "struct P{x:i64}; read<P>(P{x:42}); impl P: Reader {read(self){self.x}}", "missing explicit impl"},
		{readable + genericRead + "struct P{x:i64}; method P.read(self)->String{\"x\"}; impl P: Reader {}", "expected fn()->i64"},
		{readable + genericRead + "struct P{x:i64}; method P.read(self,n:i64)->i64{n}; impl P: Reader {}", "method read has"},
		{readable + genericRead + "struct P{read:fn()->i64}; read(P{read:fn()->i64{42}})", "missing explicit impl"},
		{readable + genericRead + "let f:fn(i64)->i64=read; f(1)", "does not satisfy interface Reader"},
		{readable + genericRead + "[1].map(read)", "does not satisfy interface Reader"},
		{readable + genericRead + "let f=fn<T>(x:T)->i64{read(x)}", "cannot infer a type satisfying interface"},
		{readable + genericRead + "let f=fn<T>(x:T)->i64{read<T>(x)}", "cannot infer a type satisfying interface"},
		{readable + genericRead + "let f:fn<T>(T)->i64=read", "cannot assign"},
		{readable + genericRead + "let mut f=read; f(1)", "does not satisfy interface Reader"},
		{readable + genericRead + "let mut f=read;", "cannot infer a type satisfying interface"},
		{readable + "if(true){interface Local{read(self)->i64}}", "type declarations must be direct top-level"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestConstraintIRRetainsCheckedWitnesses(t *testing.T) {
	r := engine.AnalyzeTypes("interface.mk", readable+genericRead+pointReader+"read(P{x:42})")
	if len(r.Diagnostics) != 0 {
		t.Fatal(r.Diagnostics)
	}
	a := r.Analysis
	if len(a.ConstraintCalls) != 1 || len(a.ConstraintWitnesses) != 1 {
		t.Fatal("missing checked dispatch information")
	}
	w := a.ConstraintWitnesses[0]
	if w.Argument.Kind() != types.Struct || w.Contract.Name() != "Reader" || w.Methods["read"] == 0 || a.Bindings[w.Methods["read"]].MethodName != "read" {
		t.Fatal("missing exact nominal witness")
	}
}
