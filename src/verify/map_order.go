package verify

import (
	"fmt"
	"monkey-go/src/types"
	"slices"
	"strings"
)

func (e *encoder) orderedMapKeys(r term) ([]string, error) {
	key := types.ScalarBase(r.typ.Arguments()[0])
	if key.Kind() == types.Boolean {
		return []string{"false", "true"}, nil
	}
	support := e.mapSupports[r.value]
	if support == nil {
		return nil, fmt.Errorf("no known finite HashMap support")
	}
	e.budget -= len(support.keys)
	if e.budget < 0 {
		return nil, fmt.Errorf("map projection expansion limit exceeded")
	}
	if support.ordered == nil {
		keys := slices.Clone(support.keys)
		if err := e.sortMapKeys(key, keys); err != nil {
			return nil, err
		}
		support.ordered = keys
	}
	return support.ordered, nil
}

// Go's string comparison is the runtime's unsigned byte order, not a
// comparison of decoded runes, normalized strings or hash digests.
func (e *encoder) sortKnownStrings(keys []string) bool {
	for _, k := range keys {
		if _, known := e.knownText[k]; !known {
			return false
		}
	}
	slices.SortFunc(keys, func(a, b string) int {
		return strings.Compare(e.knownText[a], e.knownText[b])
	})
	return true
}

// Insertion network over the entire support. Each compare/exchange is a
// permutation for every valuation. Exceeding the budget rejects the query.
func (e *encoder) sortMapKeys(key *types.Type, keys []string) error {
	if key.Kind() == types.String && e.sortKnownStrings(keys) {
		return nil
	}
	for i := range keys {
		for j := i; j > 0; j-- {
			if err := e.charge(); err != nil {
				return err
			}
			keys[j-1], keys[j] = e.orderedPair(key, keys[j-1], keys[j])
		}
	}
	return nil
}

func (e *encoder) orderedPair(key *types.Type, a, b string) (string, string) {
	ordered := app("<=", a, b)
	if key.Kind() == types.String {
		ordered = e.define("Bool", any(app("=", a, b), e.mapBytesOrdered(a, b)))
	}
	sort := e.sort(key)
	return e.define(sort, app("ite", ordered, a, b)), e.define(sort, app("ite", ordered, b, a))
}

// Compare bytes until a mismatch or either end. The remaining common
// range strictly shrinks on every recursive call. Do not put a bound on
// the length of a symbolic String or decode it into Unicode scalars.
func (e *encoder) mapBytesOrdered(a, b string) string {
	if !e.mapOrderDeclared {
		e.out.WriteString(`(define-fun-rec mapByteLE ((a (Seq (_ BitVec 8))) (b (Seq (_ BitVec 8))) (i Int)) Bool
 (ite (>= i (seq.len a)) true
  (ite (>= i (seq.len b)) false
   (let ((x (seq.nth a i)) (y (seq.nth b i)))
    (ite (= x y) (mapByteLE a b (+ i 1)) (bvult x y))))))
`)
		e.mapOrderDeclared = true
	}
	return app("mapByteLE", a, b, "0")
}
