package typecheck_test

import(
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"testing"
)

func TestPublicImportedConstantTyping(t *testing.T){
	s:=associatedModuleSession()
	checkAssociatedType(t,s,`let lib=import("lib.mk");const n=lib.P.N+2;n`,"i64")
	checkAssociatedType(t,s,`const n=lib.Flip[Bool,i64].N;n`,"i64")
	checkAssociatedType(t,s,`alias Q=lib.P;const n=Q.N;n`,"i64")
	checkAssociatedType(t,s,`alias Local[T]=lib.Flip[i64,T];const n=Local[Bool].N;n`,"i64")
	checkAssociatedType(t,s,`let other=import("other.mk");const n=other.Fixed[Bool].N+other.Q.N;n`,"i64")
}

func TestPublicImportedConstantRejections(t *testing.T){
	s:=associatedModuleSession()
	checkAssociatedType(t,s,`let lib=import("lib.mk");()`,"Unit")
	rejectAssociatedType(t,s,`const n=lib.P.missing`,"previously declared associated constants")
	rejectAssociatedType(t,s,`const n=lib.Hidden.N`,"previously declared associated constants")
	rejectAssociatedType(t,s,`const n=lib.Flip[Bool,i64].of`,"previously declared associated constants")
	rejectAssociatedType(t,s,`let mut m=lib;const n=m.P.N`,"previously declared associated constants")
	rejectAssociatedType(t,s,`const n=lib.Flip[Bool].N`,"invalid type arguments")
}

func TestAssociatedConstantSnapshotCopy(t *testing.T){
	result:=engine.AnalyzeTypes("snapshot.mk",`struct P{x:i64};impl P{const A=42;read()->i64{42}};()`)
	if len(result.Diagnostics)!=0{t.Fatal(result.Diagnostics)}
	entry,ok:=result.Next.ExportedType("P")
	if !ok{t.Fatal("missing type")}
	id:=entry.Closed.NominalIdentity()
	first:=result.Next.AssociatedConstantSnapshot(id,"A").(*ast.IntegerLiteral)
	first.Value=0
	second:=result.Next.AssociatedConstantSnapshot(id,"A").(*ast.IntegerLiteral)
	if second.Value!=42{t.Fatal("shared constant snapshot")}
	if result.Next.AssociatedConstantSnapshot(id,"read")!=nil{t.Fatal("callable exported as constant")}
}
