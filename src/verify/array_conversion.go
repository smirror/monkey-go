package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func (e *encoder) convertArrayItem(n ast.Expression, v term, t *types.Type) (term, error) {
	if types.Equal(v.typ, t) || types.Equal(v.typ.DefinedBase(), t) {
		return term{v.value, v.safe, t}, nil
	}
	if t.Kind() == types.String {
		return e.formatArrayItem(n, v)
	}
	if v.typ.Kind() != types.String {
		return e.numericValue(n, t, v)
	}
	return e.parseArrayItem(n, v, t)
}

func (e *encoder) parseArrayItem(n ast.Expression, v term, t *types.Type) (term, error) {
	text, ok := e.knownText[v.value]
	if !ok {
		if types.Equal(t, types.I64) {
			return e.parseArrayInteger(v), nil
		}
		return term{}, unsupported(n, "symbolic String to Float conversion in Array.map")
	}
	parsed := builtin.ConvertScalar(t, &object.String{Value: text})
	if _, failed := parsed.(*object.Error); failed {
		return term{cutoffValue(t), "false", t}, nil
	}
	value, ok := parsedNumber(parsed)
	if !ok {
		return term{}, unsupported(n, "invalid numeric Array conversion")
	}
	return term{value, v.safe, t}, nil
}

func (e *encoder) formatArrayItem(n ast.Expression, v term) (term, error) {
	if v.typ.Kind() == types.Integer {
		e.declareArrayDecimal()
		return e.result(types.Text, app("arrayIntegerText", v.value), v.safe), nil
	}
	if v.typ.Kind() != types.Boolean {
		return term{}, unsupported(n, "floating-point formatting in Array.map")
	}
	yes, err := e.message("true")
	if err != nil {
		return term{}, err
	}
	no, err := e.message("false")
	if err != nil {
		return term{}, err
	}
	return e.result(types.Text, app("ite", v.value, yes, no), v.safe), nil
}

// Match ParseInt(s,10,64): one optional sign followed by at least one
// ASCII digit. Magnitudes are mathematical integers, so MinInt64 and
// arbitrarily many leading zeroes do not require special cases.
func (e *encoder) parseArrayInteger(v term) term {
	e.declareArrayDecimal()
	first := app("seq.nth", v.value, "0")
	negative := app("=", first, "#x2d")
	offset := app("ite", app("or", negative, app("=", first, "#x2b")), "1", "0")
	length := app("seq.len", v.value)
	magnitude := e.define("Int", app("arrayMagnitude", v.value, offset, length))
	value := e.define("Int", app("ite", negative, app("-", magnitude), magnitude))
	safe := all(v.safe, app("<", offset, length), app(">=", magnitude, "0"), inRange(value, types.I64))
	return e.result(types.I64, value, safe)
}

// Magnitude consumes one byte per step and uses -1 for invalid syntax.
// Formatting divides a nonnegative magnitude by ten until one digit remains.
func (e *encoder) declareArrayDecimal() {
	if e.arrayDecimal {
		return
	}
	e.arrayDecimal = true
	e.out.WriteString(`(define-fun-rec arrayMagnitude ((s (Seq (_ BitVec 8))) (start Int) (end Int)) Int
 (ite (<= end start) 0
  (let ((prev (arrayMagnitude s start (- end 1))) (d (bv2int (seq.nth s (- end 1)))))
   (ite (and (>= prev 0) (<= 48 d) (<= d 57)) (+ (* prev 10) (- d 48)) (- 1)))))
(define-fun-rec arrayDigits ((n Int)) (Seq (_ BitVec 8))
 (let ((last (seq.unit ((_ int2bv 8) (+ 48 (mod n 10))))))
  (ite (< n 10) last (seq.++ (arrayDigits (div n 10)) last))))
(define-fun arrayIntegerText ((n Int)) (Seq (_ BitVec 8))
 (ite (< n 0) (seq.++ (seq.unit #x2d) (arrayDigits (- n))) (arrayDigits n)))
`)
}
