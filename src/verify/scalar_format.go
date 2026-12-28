package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/literalfit"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strconv"
	"strings"
)

// The checker has validated the literal spec and selected the intrinsic,
// not a user method. Preserve the receiver's safety even for a constant text.
func (e *encoder) scalarFormat(n *ast.CallExpression, receiver, spec term) (term, error) {
	pattern, known := e.knownText[spec.value]
	if !known {
		return term{}, unsupported(n, "expected a checked format literal")
	}
	safe := all(receiver.safe, spec.safe)
	switch receiver.typ.Kind() {
	case types.String:
		return e.formatText(receiver, pattern, safe)
	case types.Boolean:
		return e.formatBool(receiver, safe)
	case types.Integer:
		return e.formatInteger(receiver, pattern, safe)
	case types.Float:
		literal := formattedFloat(e.callField(n).Left, receiver.typ)
		if literal != nil {
			return e.knownFormat(literal, pattern, safe)
		}
	}
	return term{}, unsupported(n, "unsupported symbolic scalar format")
}

func formattedFloat(expr ast.Expression, t *types.Type) object.Object {
	if v, ok := expr.(*ast.FloatLiteral); ok && types.Equal(t, types.F64) {
		return &object.Float{Value: v.Value}
	}
	if v, ok := literalfit.Materialize(expr, t).(*ast.FixedLiteral); ok && types.Equal(t, types.F32) {
		return &object.Float32{Value: v.Float}
	}
	return nil
}

func (e *encoder) knownFormat(v object.Object, pattern, safe string) (term, error) {
	text, ok := builtin.Format(v, &object.String{Value: pattern}).(*object.String)
	if !ok {
		return term{}, fmt.Errorf("invalid checked format")
	}
	out, err := e.textLiteral(&ast.StringLiteral{Value: text.Value}, types.Text)
	out.safe = safe
	return out, err
}

func (e *encoder) formatText(r term, pattern, safe string) (term, error) {
	if text, ok := e.knownText[r.value]; ok {
		return e.knownFormat(&object.String{Value: text}, pattern, safe)
	}
	if pattern == "" || pattern == "s" {
		return term{r.value, safe, types.Text}, nil
	}
	width, _ := strconv.Atoi(strings.TrimSuffix(pattern, "s"))
	units := app("seq.len", e.textUnits(r.value))
	return e.paddedFormat(term{r.value, safe, types.Text}, width, units, ' ')
}

func (e *encoder) formatBool(r term, safe string) (term, error) {
	yes, err := e.message("true")
	if err != nil {
		return term{}, err
	}
	no, err := e.message("false")
	if err != nil {
		return term{}, err
	}
	return e.result(types.Text, app("ite", r.value, yes, no), safe), nil
}

func (e *encoder) paddedFormat(text term, width int, length string, fill byte) (term, error) {
	if width == 0 {
		return text, nil
	}
	padding, err := e.message(strings.Repeat(string(fill), width))
	if err != nil {
		return term{}, err
	}
	// seq.extract yields the empty sequence for non-positive counts.
	pad := app("seq.extract", padding, "0", app("-", strconv.Itoa(width), length))
	return e.result(types.Text, app("seq.++", pad, text.value), text.safe), nil
}

type integerFormat struct {
	base, width int
	upper, zero bool
}

func integerPattern(spec string) integerFormat {
	if spec == "" {
		return integerFormat{base: 10}
	}
	verb := spec[len(spec)-1]
	width, _ := strconv.Atoi(spec[:len(spec)-1])
	base := map[byte]int{'b': 2, 'o': 8, 'd': 10, 'x': 16, 'X': 16}[verb]
	return integerFormat{base: base, width: width, upper: verb == 'X', zero: spec[0] == '0'}
}

// Use mathematical magnitudes (including |minInt|) and a strictly decreasing
// quotient. Digits are ASCII, so their byte length is their display width.
func (e *encoder) formatInteger(r term, spec, safe string) (term, error) {
	format := integerPattern(spec)
	negative := app("<", r.value, "0")
	magnitude := app("ite", negative, app("-", r.value), r.value)
	digits := e.formatDigits(format, magnitude)
	sign := app("ite", negative, "(seq.unit #x2d)", app("as seq.empty", textSort))
	length := app("+", app("seq.len", sign), app("seq.len", digits))
	if format.zero {
		out, err := e.paddedFormat(term{digits, safe, types.Text}, format.width, length, '0')
		if err != nil {
			return term{}, err
		}
		return e.result(types.Text, app("seq.++", sign, out.value), safe), nil
	}
	text := e.result(types.Text, app("seq.++", sign, digits), safe)
	return e.paddedFormat(text, format.width, length, ' ')
}

func (e *encoder) formatDigits(f integerFormat, x string) string {
	e.next++
	name := fmt.Sprintf("digits%d", e.next)
	offset := int('a') - 10
	if f.upper {
		offset = int('A') - 10
	}
	fmt.Fprintf(&e.out, `(define-fun-rec %[1]s ((m Int)) %[2]s
 (let ((d (mod m %[3]d)))
  (let ((last (seq.unit ((_ int2bv 8) (+ d (ite (< d 10) 48 %[4]d))))))
   (ite (< m %[3]d) last (seq.++ (%[1]s (div m %[3]d)) last)))))
`, name, textSort, f.base, offset)
	return e.define(textSort, app(name, x))
}
