package typecheck_test

import "testing"

func TestTypeAliases(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"alias Id=i64; let x:Id=42; x", "i64"},
		{"alias Id=i64; alias Entry=Tuple[Id,String]; let e:Entry=(42,\"x\"); e", "Tuple[i64,String]"},
		{"alias Num=f64; let x:Num=42; x", "f64"},
		{"alias Id=i64; let Id=\"text\"; let x:Id=42; x", "i64"},
		{"alias Id=i64; let f=fn[T](x:T)->T{x}; f[Id](42)", "i64"},
		{"alias F=fn[T](T)->T; let f:F=fn[U](x:U)->U{x}; f[i64](42); f[String](\"x\")", "String"},
		{"alias F=fn[T](lazy T)->T; alias Pair=Tuple[F,Bool]; let (f,_):Pair=(fn[U](lazy x:U)->U{x},true); f[i64](42)", "i64"},
		{"alias X=Option[i64]; alias Y=X; let x:Y=none(); x", "Option[i64]"},
		{"alias X=i64; type(42)", "String"},
		{"alias X=i64;", "Unit"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestTypeAliasErrors(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"alias A=A;", "unknown or unsupported type"},
		{"alias A=B; alias B=i64;", "unknown or unsupported type"},
		{"alias A=i64; alias A=String;", "duplicate or reserved type name"},
		{"alias Array=i64;", "duplicate or reserved type name"},
		{"alias A=i64; let x:A[String]=1;", "takes no type arguments"},
		{"alias A=i64; let x:A=\"bad\";", "cannot assign String to i64"},
		{"alias T=i64; let f=fn[T](x:T)->T{x};", "invalid or reserved type parameter name"},
		{"if (true) { alias A=i64; }", "type declarations must be direct top-level statements"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
