package verify

import (
	"fmt"
	"math/big"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
	"strings"
	"unicode"
)

// Go simple case conversion emits one valid rune per decoding unit, even
// for malformed input. Only len can use the original units, never get or
// a byte comparison. Record the root once so chains need no SMT induction.
func (e *encoder) unitCountSource(value string) string {
	if source, ok := e.caseSources[value]; ok {
		return source
	}
	return value
}

func (e *encoder) caseText(n *ast.CallExpression, r term, t *types.Type, upper bool) (term, error) {
	if text, known := e.knownText[r.value]; known {
		return e.constantTextMethod(n, text, nil, r.safe)
	}
	if e.caseSources == nil {
		if len(unicode.CaseRanges) > e.budget {
			return term{}, unsupported(n, "Unicode case table expansion limit exceeded")
		}
		e.declareCaseFunctions()
	}
	out := e.result(t, app("caseText", r.value, strconv.FormatBool(upper)), r.safe)
	e.caseSources[out.value] = e.unitCountSource(r.value)
	return out, nil
}

// Share one table between directions and all calls, charging each range
// before generating any of it. The budget limits the encoding, not the input.
func (e *encoder) declareCaseFunctions() {
	e.budget -= len(unicode.CaseRanges)
	e.caseSources = make(map[string]string)
	e.declareTextFunctions()
	e.out.WriteString("(define-fun caseDelta ((x Int) (upper Bool)) Int ")
	writeCaseRanges(&e.out, unicode.CaseRanges)
	e.out.WriteString(")\n")
	e.out.WriteString(textCaseFunctions)
}

// Mirror unicode.To's binary search. Unlisted code points map to themselves.
func writeCaseRanges(out *strings.Builder, ranges []unicode.CaseRange) {
	if len(ranges) == 0 {
		out.WriteByte('0')
		return
	}
	mid := len(ranges) / 2
	r := ranges[mid]
	fmt.Fprintf(out, "(ite (< x %d) ", r.Lo)
	writeCaseRanges(out, ranges[:mid])
	fmt.Fprintf(out, " (ite (> x %d) ", r.Hi)
	writeCaseRanges(out, ranges[mid+1:])
	fmt.Fprintf(out, " %s))", caseDelta(r))
}

func caseDelta(r unicode.CaseRange) string {
	if r.Delta[unicode.UpperCase] == unicode.UpperLower {
		// Alternating pairs start with uppercase at offset zero, even
		// when the first code point of the range is odd.
		return fmt.Sprintf("(- (ite upper 0 1) (mod (- x %d) 2))", r.Lo)
	}
	upper := numeral(big.NewInt(int64(r.Delta[unicode.UpperCase])))
	lower := numeral(big.NewInt(int64(r.Delta[unicode.LowerCase])))
	return app("ite", "upper", upper, lower)
}

// utf8Width validates multibyte encodings. A high byte consumed alone is
// RuneError. Re-encode after mapping: the output width can change.
// Keep the single-byte base case inside the recursion so Z3 can witness
// s.upper() != s without unfolding the entire case table.
const textCaseFunctions = `(define-fun decodeRune ((s (Seq (_ BitVec 8))) (w Int)) Int
 (let ((a (bv2int (seq.nth s 0))) (b (- (bv2int (seq.nth s 1)) 128))
       (c (- (bv2int (seq.nth s 2)) 128)) (d (- (bv2int (seq.nth s 3)) 128)))
  (ite (= w 1) (ite (< a 128) a 65533)
  (ite (= w 2) (+ (* (- a 192) 64) b)
  (ite (= w 3) (+ (* (- a 224) 4096) (* b 64) c)
               (+ (* (- a 240) 262144) (* b 4096) (* c 64) d))))))
(define-fun runeByte ((n Int)) (Seq (_ BitVec 8)) (seq.unit ((_ int2bv 8) n)))
(define-fun continuation ((n Int)) (Seq (_ BitVec 8)) (runeByte (+ 128 (mod n 64))))
(define-fun encodeRune ((x Int)) (Seq (_ BitVec 8))
 (let ((b (div x 64)) (c (div x 4096)) (d (div x 262144)))
  (ite (< x 128) (runeByte x)
  (ite (< x 2048) (seq.++ (runeByte (+ 192 b)) (continuation x))
  (ite (< x 65536) (seq.++ (runeByte (+ 224 c)) (continuation b) (continuation x))
                   (seq.++ (runeByte (+ 240 d)) (continuation c) (continuation b) (continuation x)))))))
(define-fun caseByte ((b (_ BitVec 8)) (upper Bool)) (Seq (_ BitVec 8))
 (ite (bvuge b #x80) (encodeRune 65533)
  (seq.unit (ite (ite upper (between8 b #x61 #x7a) (between8 b #x41 #x5a))
                 (bvxor b #x20) b))))
(define-fun-rec caseText ((s (Seq (_ BitVec 8))) (upper Bool)) (Seq (_ BitVec 8))
 (ite (= (seq.len s) 0) s
 (ite (= (seq.len s) 1) (caseByte (seq.nth s 0) upper)
  (let ((w (utf8Width s)))
   (let ((x (decodeRune s w)))
    (seq.++ (encodeRune (+ x (caseDelta x upper)))
            (caseText (seq.extract s w (seq.len s)) upper)))))))
`
