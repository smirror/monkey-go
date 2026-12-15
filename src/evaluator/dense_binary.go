package evaluator

import(
	"monkey-go/src/object"
	"monkey-go/src/types"
	"slices"
)

func evalDenseBinary(op string,left denseOperand,rightValue object.Object,checked *types.Type)object.Object{
	right,ok:=denseValue(rightValue)
	if !ok{return newError("dense operands require matching collection kinds")}
	element:=denseNumericElement(checked,left.tensor,right.tensor)
	if !types.RuntimeNumeric(element){return newError("dense arithmetic requires primitive numeric elements")}
	if op=="dense_matmul"{return denseMatmul(left,right,element)}
	return denseZip(op,left.tensor,right.tensor,element)
}
func denseZip(op string,left,right *object.Tensor,element *types.Type)object.Object{
	shape:=left.Shape()
	if !slices.Equal(shape,right.Shape()){return denseFailure("elementwise arithmetic requires equal shapes; use broadcastTo explicitly")}
	if left.Len()>maxTensorZeroElements{return denseFailure("elementwise output size limit")}
	values:=make([]object.Object,left.Len())
	operator:=denseOperator(op)
	for i:=range values{
		x,_:=left.FlatAt(i);y,_:=right.FlatAt(i)
		out:=checkedDenseScalar(operator,x,y,element)
		if isEvaluationExit(out){return out}
		values[i]=out
	}
	out:=denseOutput(shape,values)
	if isEvaluationExit(out){return out}
	return denseResult(out.(*object.Tensor),false)
}
func denseOperator(op string)string{
	switch op{
	case "dense_add":return "+"
	case "dense_sub":return "-"
	case "dense_mul":return "*"
	default:return "/"
	}
}
func checkedDenseScalar(op string,a,b object.Object,element *types.Type)object.Object{
	if !validDenseNumber(a,element)||!validDenseNumber(b,element){
		return newError("dense operands require the same primitive numeric type")
	}
	return evalInfixExpression(op,a,b)
}

type matmulPlan struct{left,right *object.Tensor;rows,inner,columns int}
func planMatmul(left,right *object.Tensor)(matmulPlan,bool){
	a,b:=left.Shape(),right.Shape()
	if len(a)!=2||len(b)!=2{return matmulPlan{},false}
	if a[1]!=b[0]{return matmulPlan{},false}
	return matmulPlan{left:left,right:right,rows:a[0],inner:a[1],columns:b[1]},true
}
func denseMatmul(left,right denseOperand,element *types.Type)object.Object{
	p,ok:=planMatmul(left.tensor,right.tensor)
	if !ok{return denseFailure("matmul requires compatible rank-two shapes")}
	shape:=[]int{p.rows,p.columns}
	size,ok:=object.DenseElementCount(shape)
	if !ok||size>maxTensorZeroElements{return denseFailure("matmul output size or overflow")}
	values:=make([]object.Object,size)
	for i:=range values{
		v:=p.dot(i/p.columns,i%p.columns,element)
		if isEvaluationExit(v){return v}
		values[i]=v
	}
	out:=denseOutput(shape,values)
	if isEvaluationExit(out){return out}
	return denseResult(out.(*object.Tensor),left.matrix)
}
func (p matmulPlan) dot(row, column int, element *types.Type) object.Object {
	if element == types.I64 {
		return p.dotI64(row, column)
	}
	acc := numericZero(element)
	for k := 0; k < p.inner; k++ {
		a, _ := p.left.At(int64(row), int64(k))
		b, _ := p.right.At(int64(k), int64(column))
		product := checkedDenseScalar("*", a, b, element)
		if isEvaluationExit(product) {
			return product
		}
		acc = evalInfixExpression("+", acc, product)
		if isEvaluationExit(acc) {
			return acc
		}
	}
	return acc
}

func (p matmulPlan) dotI64(row, column int) object.Object {
	var sum int64
	for k := 0; k < p.inner; k++ {
		a, _ := p.left.At(int64(row), int64(k))
		b, _ := p.right.At(int64(k), int64(column))
		x, xok := a.(*object.Integer)
		y, yok := b.(*object.Integer)
		if !xok || !yok {
			return newError("dense operands require the same primitive numeric type")
		}
		product, ok := checkedMultiply(x.Value, y.Value)
		if !ok {
			return integerOverflow("*", x.Value, y.Value)
		}
		next, ok := checkedAdd(sum, product)
		if !ok {
			return integerOverflow("+", sum, product)
		}
		sum = next
	}
	return &object.Integer{Value: sum}
}
