package typecheck_test

import "testing"

func TestDestructureStaticTypes(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"let (x,y)=(1,true); x", "i64"},
		{"let (x,y)=(1,true); y", "Bool"},
		{"let ((x,),_,())=((1,),true,()); x", "i64"},
		{"let (x,y):Tuple[f64,Array[i64]]=(42,[]); x", "f64"},
		{"let (x,y):Tuple[f64,Array[i64]]=(42,[]); y", "Array[i64]"},
		{"let t:Tuple[Option[i64],Bool]=(none(),true); let (x,_)=t; x", "Option[i64]"},
		{"let t:Tuple[i64,Bool]|Tuple[String,Bool]=(1,true); let (x,y)=t; x", "Union[String,i64]"},
		{"let mut (x,y)=(1,2); x+=y; x", "i64"},
		{"let (f,_)=(fn[T](x:T)->T{x},true); f[i64](42)", "i64"},
		{"let mut (f,_)=(fn[T](x:T)->T{x},true); f(1); f(2)", "i64"},
		{"let f=fn[T](t:Tuple[T,Bool])->T {let (x,_)=t; x}; f((42,true))", "i64"},
		{"let f=fn()->i64{let (x,y)=if (true){return 42;} else {(1,2)}; 0}; f()", "i64"},
	} {
		t.Run(tc.source, func(t *testing.T) { checkType(t, tc.source, tc.want) })
	}
}

func TestDestructureStaticRejections(t *testing.T) {
	for _, tc := range []struct{ source, message string }{
		{"let (x,y)=(1,);", "tuple destructuring requires"},
		{"let (x,y)=[1,2];", "tuple destructuring requires"},
		{"let ((x,y),z)=((1,),2);", "tuple destructuring requires"},
		{"let (x,())=(1,true);", "cannot assign Bool to Unit"},
		{"let t:Tuple[i64]|Tuple[i64,i64]=(1,); let (x,)=t;", "tuple destructuring requires"},
		{"let (x,y)=(1,true); x=2", "immutable binding"},
		{"let mut (x,y)=(1,true); x=false", "cannot assign Bool to i64"},
		{"let mut (f,_)=(fn[T](x:T)->T{x},true); f(1); f(\"text\")", "cannot assign String to i64"},
		{"let (x,y):Tuple[i64,String]=(1,true);", "cannot assign Bool to String"},
	} {
		t.Run(tc.source, func(t *testing.T) { reject(t, tc.source, tc.message) })
	}
}


func TestDestructureInvalidInitializer(t *testing.T) {
	reject(t, "let (x,y)=1+true;", "operator + is not defined")
}

func TestDestructureNeverInitializer(t *testing.T) {
	checkType(t, "let f=fn()->i64{let (x,y)=if (true){return 42;} else {return 1;}; 0}; f()", "i64")
}
