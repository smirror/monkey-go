package typecheck_test

import "testing"

func TestEnumTypesAndPatterns(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"enum E{Idle, Value(i64)}; E.Idle", "E"},
		{"enum E{Idle, Value(i64)}; let x:E=E.Value(42); x", "E"},
		{"enum E{Idle, Value(f64)}; match E.Value(42){E.Idle=>0.0,E.Value(x)=>x}", "f64"},
		{"enum E{A,B(i64,String)}; match E.B(42,\"x\"){E.A=>0,E.B(x,y)=>x+y.len()}", "i64"},
		{"enum E{A,B(Bool,Bool)}; match E.B(true,false){E.A=>0,E.B(true,_)=>1,E.B(false,true)=>2,E.B(false,false)=>3}", "i64"},
		{"enum E{A,B(i64)}; match E.B(42){E.A=>0,E.B(x)=>x}", "i64"},
		{"enum E{A,B(i64)}; let f=fn<T>(x:T)->T{x}; f<E>(E.A)", "E"},
		{"enum E{A,B(i64)}; match some(E.B(42)){None=>0,Some(E.A)=>0,Some(E.B(x))=>x}", "i64"},
		{"enum E{A(Never),B}; match E.B{E.B=>42}", "i64"},
		{"enum E{A,B}; enum F{A}; match if (true){E.B}else{F.A}{E.A=>1,E.B=>2,F.A=>3}", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestEnumTypeRejections(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"enum E{A,A}", "duplicate or empty enum variant"},
		{"enum E{A}; struct E{x:i64}", "duplicate or reserved type name"},
		{"enum E{A(Missing)}", "unknown or unsupported type"},
		{"enum E{A(E)}", "cannot construct a finite value"},
		{"enum Array{A}", "duplicate or reserved type name"},
		{"enum E{A}; E.B", "unknown variant B"},
		{"enum E{A}; E.A(1)", "requires 0 payload values"},
		{"enum E{A(i64,String)}; E.A(1)", "requires 2 payload values"},
		{"enum E{A(i64)}; E.A(true)", "cannot assign Bool to i64"},
		{"i64.A", "qualified variant requires a declared enum"},
		{"enum E{A}; enum F{A}; let x:F=E.A", "cannot assign E to F"},
		{"enum E{A,B}; match E.A{E.A=>1}", "non-exhaustive match"},
		{"enum E{A,B}; match E.A{E.A=>1,E.A=>2,E.B=>3}", "unreachable or incompatible"},
		{"enum E{A}; enum F{A}; match E.A{F.A=>1,E.A=>2}", "unreachable or incompatible"},
		{"enum E{A}; match E.A{E.Missing=>1,_=>2}", "unknown variant Missing"},
		{"enum E{A(i64)}; match E.A(1){E.A=>0,_=>2}", "requires 1 payload values"},
		{"enum E{A(Bool,Bool)}; match E.A(false,false){E.A(true,_)=>1,E.A(_,true)=>2}", "non-exhaustive match"},
		{"enum E{A(i64)}; match E.A(1){E.A(x)=>x.len()}", "len requires"},
		{"if (true){enum E{A}}", "type declarations must be direct top-level statements"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}

func TestUnifiedMemberResolution(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"enum event{idle,pair(i64,i64)}; event.pair(1,2)", "event"},
		{"enum E{A}; let value=E.A; let E=42; let typed:E=value; match typed{E.A=>E}", "i64"},
		{"struct P{x:i64}; let p=P{x:42}; p.x", "i64"},
		{"enum E{len,sort(i64)}; E.sort(42)", "E"},
		{"enum E{A}; E.A()", "E"},
		{"enum E{A}; let E=42; E", "i64"},
		{"enum E{A}; let f=fn()->E{E.A}; let E=42; f()", "E"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
	for _, tc := range []struct{ source, want string }{
		{"enum E{A}; let E=[1]; E.len()", "ambiguous member qualifier E"},
		{"enum E{A}; let E=[1]; E.A", "ambiguous member qualifier E"},
		{"enum Name{A}; let Name=[1]; Name.A", "ambiguous member qualifier Name"},
		{"enum E{A}; let f=fn(E:Array<i64>)->i64{E.len()};", "ambiguous member qualifier E"},
		{"enum E{A}; let mut E=[1]; E.A=2", "ambiguous member qualifier E"},
		{"enum E{A}; E.A=E.A", "cannot assign to type member E.A"},
		{"enum E{A}; E", "identifier not found: E"},
		{"enum E{A}; let f=E.A; f()", "cannot call E"},
		{"enum E{A(i64)}; let f=E.A", "requires 1 payload values"},
		{"let String=[1]; String.len()", "ambiguous member qualifier String"},
		{"enum print{A}; print.A", "ambiguous member qualifier print"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.want) })
	}
}
