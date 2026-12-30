package verify

// Keep the original bytes of each UTF-8 decoding unit. The special second
// byte ranges exclude overlong encodings, surrogates and values > U+10FFFF.
// Truncated or invalid input consumes exactly one byte, as in Go's utf8
// decoder. Each recursive call removes a nonempty prefix of the sequence.
func (e *encoder) textUnits(value string) string {
	e.declareTextFunctions()
	// Expose the one-byte case before recursion. Every single byte (even
	// invalid UTF-8) is one unit. Z3 4.13 can then construct a nonempty
	// witness without unfolding the recursive sequence definition.
	one := app("=", app("seq.len", value), "1")
	return app("ite", one, app("seq.unit", value), app("utf8Units", value))
}

func (e *encoder) declareTextFunctions() {
	if e.textFunctions {
		return
	}
	e.textFunctions = true
	e.out.WriteString(`(define-fun between8 ((x (_ BitVec 8)) (lo (_ BitVec 8)) (hi (_ BitVec 8))) Bool
 (and (bvule lo x) (bvule x hi)))
(define-fun utf8Width ((s (Seq (_ BitVec 8)))) Int
 (let ((n (seq.len s)) (a (seq.nth s 0)) (b (seq.nth s 1)) (c (seq.nth s 2)) (d (seq.nth s 3)))
  (ite (and (>= n 2) (between8 a #xc2 #xdf) (between8 b #x80 #xbf)) 2
  (ite (and (>= n 3) (between8 a #xe0 #xef)
            (between8 b (ite (= a #xe0) #xa0 #x80) (ite (= a #xed) #x9f #xbf))
            (between8 c #x80 #xbf)) 3
  (ite (and (>= n 4) (between8 a #xf0 #xf4)
            (between8 b (ite (= a #xf0) #x90 #x80) (ite (= a #xf4) #x8f #xbf))
            (between8 c #x80 #xbf) (between8 d #x80 #xbf)) 4 1)))))
(define-fun-rec utf8Units ((s (Seq (_ BitVec 8)))) (Seq (Seq (_ BitVec 8)))
 (ite (= (seq.len s) 0) (as seq.empty (Seq (Seq (_ BitVec 8))))
  (let ((w (utf8Width s)))
   (seq.++ (seq.unit (seq.extract s 0 w)) (utf8Units (seq.extract s w (- (seq.len s) w)))))))
(define-fun-rec joinRunes ((s (Seq (Seq (_ BitVec 8))))) (Seq (_ BitVec 8))
 (ite (= (seq.len s) 0) (as seq.empty (Seq (_ BitVec 8)))
  (let ((u (seq.nth s 0)))
   (seq.++ (ite (and (= (seq.len u) 1) (bvuge (seq.nth u 0) #x80))
                (seq.++ (seq.unit #xef) (seq.unit #xbf) (seq.unit #xbd)) u)
           (joinRunes (seq.extract s 1 (- (seq.len s) 1)))))))
`)
	e.out.WriteString(textSearchFunctions)
}
