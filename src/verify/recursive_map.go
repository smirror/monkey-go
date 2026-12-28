package verify

import (
	"fmt"
	"monkey-go/src/types"
)

func boolMap(t *types.Type) bool {
	return t.Kind() == types.HashMap && types.ScalarBase(t.Arguments()[0]).Kind() == types.Boolean
}

// An arbitrary SMT array cannot be enumerated back into a finite datatype.
// Keep recursive non-Bool maps as Nil | Cons(key, Some(value), tail), with
// strictly increasing keys. Every finite map has such an ordering. This lets
// the ordinary field predicates compare maps (including signed-zero values)
// without making insertion order observable, even inside another sequence.
func (e *encoder) registerMapStorage(t, opt *types.Type) {
	if boolMap(t) {
		e.registerStorage(t, [][]*types.Type{{opt, opt}})
		return
	}
	e.registerStorage(t, [][]*types.Type{nil, {t.Arguments()[0], opt, t}})
}

func (e *encoder) validMapStorage(t *types.Type, l layout) (string, error) {
	opt := e.mapOption(t)
	order := e.mapKeyOrder(l, t.Arguments()[0])
	e.declareMapStorage(l, opt, order)
	valid, err := e.validFields(l, "x")
	tail := l.field(1, 2, "x")
	ordered := app("ite", l.test(0, tail), "true", app(order.less, l.field(1, 0, "x"), l.field(1, 0, tail)))
	present := opt.test(1, l.field(1, 1, "x"))
	return app("ite", l.test(0, "x"), "true", all(present, ordered, valid)), err
}

// A recursive map uses the same order in validity checks and insertion.
type keyOrdering struct{ sort, less string }

// Bytewise lexicographic order is total even for empty strings and invalid
// UTF-8. The index advances only while both sequences have another byte.
func (e *encoder) mapKeyOrder(l layout, key *types.Type) keyOrdering {
	sort := e.sort(key)
	if sort != textSort {
		return keyOrdering{sort, "<"}
	}
	fmt.Fprintf(&e.out, `(define-fun-rec lex%[1]s ((a %[2]s) (b %[2]s) (i Int)) Bool
 (ite (>= i (seq.len b)) false
  (ite (>= i (seq.len a)) true
   (let ((x (seq.nth a i)) (y (seq.nth b i)))
    (ite (= x y) (lex%[1]s a b (+ i 1)) (bvult x y))))))
(define-fun before%[1]s ((a %[2]s) (b %[2]s)) Bool (lex%[1]s a b 0))
`, l.name, sort)
	return keyOrdering{sort, "before" + l.name}
}

// All three operations recurse on a strict tail. Writing None removes the
// key. Merge folds the right map's distinct entries over the left map.
func (e *encoder) declareMapStorage(l, opt layout, order keyOrdering) {
	sort, less := order.sort, order.less
	key, entry, tail := l.field(1, 0, "m"), l.field(1, 1, "m"), l.field(1, 2, "m")
	match := app("=", "k", key)
	// Expose the singleton miss so a witness need not unfold another call.
	miss := app("ite", l.test(0, tail), opt.ctor(0), l.mapRead(tail, "k"))
	read := app("ite", l.test(0, "m"), opt.ctor(0), app("ite", match, entry, miss))
	fmt.Fprintf(&e.out, "(define-fun-rec read%s ((m %s) (k %s)) %s %s)\n", l.name, l.name, sort, opt.name, read)

	put := func(rest string) string {
		return app("ite", opt.test(0, "v"), rest, l.construct(1, []string{"k", "v", rest}))
	}
	next := l.construct(1, []string{key, entry, l.mapWrite(tail, "k", "v")})
	insert := app("ite", app(less, "k", key), put("m"), next)
	write := app("ite", l.test(0, "m"), put("m"), app("ite", match, put(tail), insert))
	fmt.Fprintf(&e.out, "(define-fun-rec write%s ((m %s) (k %s) (v %s)) %s %s)\n", l.name, l.name, sort, opt.name, l.name, write)

	merge := app("ite", l.test(0, "m"), "a", l.mapWrite(app("merge"+l.name, "a", tail), key, entry))
	fmt.Fprintf(&e.out, "(define-fun-rec merge%s ((a %s) (m %s)) %s %s)\n", l.name, l.name, l.name, l.name, merge)
}

// After exposeCollections only finite entry lists retain a recursive map
// layout. Ordinary maps and exposed Bool pairs use the usual SMT arrays.
func (l layout) mapEmpty(opt layout) string {
	if l.recursive {
		return l.ctor(0)
	}
	return app("(as const "+l.name+")", opt.ctor(0))
}

func (l layout) mapRead(m, key string) string {
	if l.recursive {
		return app("read"+l.name, m, key)
	}
	return app("select", m, key)
}

func (l layout) mapWrite(m, key, entry string) string {
	if l.recursive {
		return app("write"+l.name, m, key, entry)
	}
	return app("store", m, key, entry)
}
