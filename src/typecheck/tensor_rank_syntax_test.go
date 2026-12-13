package typecheck_test

import "testing"

func TestSourceFixedTensorTypes(t *testing.T) {
	for _,tc:=range []struct{source,want string}{
		{"fn f(x:Tensor[i64,3])->Tensor[i64,3]{x}; f","fn(Tensor[i64,3])->Tensor[i64,3]"},
		{"alias Volume[T]=Tensor[T,3]; fn f(x:Volume[i64]){x}; f","fn(Tensor[i64,3])->Tensor[i64,3]"},
		{"fn f(x:Tensor[i64,3]){x.map(fn(a){string(a)})}; f","fn(Tensor[i64,3])->Tensor[String,3]"},
		{"Tensor.narrow[Tensor[i64,2]]([42;].toTensor())","Option[Matrix[i64]]"},
		{"Tensor.narrow[Tensor[i64,3]](Tensor.zeros[i64]([2,1,1]))","Option[Tensor[i64,3]]"},
	} {t.Run(tc.source,func(t *testing.T){checkType(t,tc.source,tc.want)})}
}

func TestFixedTensorCannotForgeRank(t *testing.T) {
	reject(t,"let a:Tensor[i64,3]=Tensor.zeros[i64]([2,2]); a","cannot assign")
	reject(t,"fn f(x:Tensor[i64,3])->Tensor[i64,4]{x}","cannot assign")
	reject(t,"Tensor.narrow[Tensor[Bool,3]](Tensor.zeros[i64]([1,1,1]))","cannot assign")
	reject(t,"Tensor.narrow[Tensor[i64]](Tensor.zeros[i64]([1]))","fixed-rank")
	reject(t,"struct Node{child:Tensor[Node,0]}","finite value")
}
