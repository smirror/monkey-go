package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"unicode"
)

// Scan original bytes from the left. A match consumes the full separator;
// otherwise copy one byte. Both branches shorten s without relying on
// seq.indexof over byte sequences (incomplete in Z3 4.13). Splitting emits
// the pending field even when empty. Empty patterns use UTF-8 units instead.
const textSearchFunctions = `(define-fun-rec splitFields ((s (Seq (_ BitVec 8))) (sep (Seq (_ BitVec 8))) (field (Seq (_ BitVec 8)))) (Seq (Seq (_ BitVec 8)))
 (ite (= (seq.len sep) 0) (utf8Units s)
  (ite (= (seq.len s) 0) (seq.unit field)
   (ite (seq.prefixof sep s)
    (seq.++ (seq.unit field) (splitFields (seq.extract s (seq.len sep) (seq.len s)) sep (as seq.empty (Seq (_ BitVec 8)))))
    (splitFields (seq.extract s 1 (seq.len s)) sep (seq.++ field (seq.extract s 0 1)))))))
(define-fun-rec replaceText ((s (Seq (_ BitVec 8))) (old (Seq (_ BitVec 8))) (by (Seq (_ BitVec 8)))) (Seq (_ BitVec 8))
 (ite (= (seq.len old) 0)
  (ite (= (seq.len s) 0) by
   (let ((w (utf8Width s)))
    (seq.++ by (seq.extract s 0 w) (replaceText (seq.extract s w (seq.len s)) old by))))
  (ite (= (seq.len s) 0) s
   (let ((hit (seq.prefixof old s)))
    (seq.++ (ite hit by (seq.extract s 0 1))
            (replaceText (seq.extract s (ite hit (seq.len old) 1) (seq.len s)) old by))))))
`

func (e *encoder) symbolicText(n *ast.CallExpression, name string, r term, args []term) (string, error) {
	e.declareTextFunctions()
	switch name {
	case "split":
		return app("splitFields", r.value, args[0].value, app("as seq.empty", textSort)), nil
	case "replace":
		return app("replaceText", r.value, args[0].value, args[1].value), nil
	case "trim":
		if err := e.declareTrim(); err != nil {
			return "", unsupported(n, err.Error())
		}
		return app("trimText", r.value, "true"), nil
	default:
		return "", unsupported(n, "unsupported collection method "+name+" on symbolic text")
	}
}

// TrimSpace uses Go's Unicode White_Space property. Compare original byte
// units, leaving malformed bytes intact. Keep an interior space iff there
// is non-space text on both sides of it.
func (e *encoder) declareTrim() error {
	if e.trimFunction {
		return nil
	}
	var matches []string
	for _, space := range whiteSpaceRunes() {
		unit, err := e.message(string(space))
		if err != nil {
			return err
		}
		matches = append(matches, app("=", "u", unit))
	}
	fmt.Fprintf(&e.out, "(define-fun whiteSpace ((u %s)) Bool %s)\n", textSort, any(matches...))
	e.out.WriteString(`(define-fun-rec trimText ((s (Seq (_ BitVec 8))) (leading Bool)) (Seq (_ BitVec 8))
 (ite (= (seq.len s) 0) s
  (let ((w (utf8Width s)))
   (let ((u (seq.extract s 0 w)) (rest (seq.extract s w (- (seq.len s) w))))
    (let ((space (whiteSpace u)))
     (let ((tail (trimText rest (and leading space))))
      (ite (and space (or leading (= (seq.len tail) 0))) tail (seq.++ u tail))))))))
`)
	e.trimFunction = true
	return nil
}

func whiteSpaceRunes() []rune {
	var spaces []rune
	add := func(lo, hi, stride rune) {
		for c := lo; c <= hi; c += stride {
			spaces = append(spaces, c)
		}
	}
	for _, r := range unicode.White_Space.R16 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride))
	}
	for _, r := range unicode.White_Space.R32 {
		add(rune(r.Lo), rune(r.Hi), rune(r.Stride))
	}
	return spaces
}
