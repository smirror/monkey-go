package evaluator

import(
	"monkey-go/src/object"
	"monkey-go/src/types"
	"monkey-go/src/builtin"
)

func evalDenseReduction(op string,t *object.Tensor,axisValue object.Object,checked *types.Type)object.Object{
	axis,ok:=axisValue.(*object.Integer)
	if !ok{return newError("reduction axis must be i64")}
	lanes,ok:=t.Reduction(axis.Value,maxTensorZeroElements)
	if !ok{return newError("invalid reduction axis or output size")}
	element:=denseNumericElement(checked,t)
	if !types.RuntimeNumeric(element){return newError("reduction requires primitive numeric elements")}
	return finishDenseReduction(op,lanes,element)
}

func finishDenseReduction(op string,lanes *object.AxisReduction,element *types.Type)object.Object{
	if op!="dense_sum"&&hasEmptyLane(lanes){return denseFailure("empty reduction axis")}
	values:=make([]object.Object,lanes.Len())
	for i:=range values{
		value:=reduceLane(op,lanes,i,element)
		if isEvaluationExit(value){return value}
		values[i]=value
	}
	out:=denseOutput(lanes.Shape(),values)
	if op=="dense_sum"||isEvaluationExit(out){return out}
	return builtin.Ok(out)
}

func reduceLane(op string, lanes *object.AxisReduction, lane int, element *types.Type) object.Object {
	if op == "dense_sum" && element == types.I64 {
		var sum int64
		for j := 0; j < lanes.Width(); j++ {
			value, _ := lanes.At(lane, j)
			n, ok := value.(*object.Integer)
			if !ok {
				return newError("dense operands require the same primitive numeric type")
			}
			next, ok := checkedAdd(sum, n.Value)
			if !ok {
				return integerOverflow("+", sum, n.Value)
			}
			sum = next
		}
		return &object.Integer{Value: sum}
	}
	var acc object.Object
	if op == "dense_sum" {
		acc = numericZero(element)
	}
	for j := 0; j < lanes.Width(); j++ {
		value, _ := lanes.At(lane, j)
		if !validDenseNumber(value, element) {
			return newError("dense operands require the same primitive numeric type")
		}
		acc = reduceValue(op, acc, value)
		if isEvaluationExit(acc) {
			return acc
		}
	}
	return acc
}

func reduceValue(op string,acc,value object.Object)object.Object{
	if acc==nil{return value}
	switch op{
	case "dense_sum":return evalInfixExpression("+",acc,value)
	case "dense_min":
		if object.CompareNumbers(value,acc)<0{return value}
	case "dense_max":
		if object.CompareNumbers(value,acc)>0{return value}
	}
	return acc
}

func hasEmptyLane(lanes *object.AxisReduction)bool{return lanes.Width()==0&&lanes.Len()!=0}
