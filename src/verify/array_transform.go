package verify

import "strconv"

// A known shape is an exact length, not an unfolding bound. Keep each
// original element for filter, including duplicates and nested tags.
func (e *encoder) expandArrayCallback(cb arrayCallback, r term, count int) (term, error) {
	if err := e.reserveTensor(count); err != nil {
		return term{}, err
	}
	if count == 0 {
		return e.emptyArrayCallback(cb, r)
	}
	parts := make([]string, count)
	safety := []string{r.safe}
	for i := range count {
		item := e.transformItem(r, i)
		v, err := cb.invoke(e, item)
		if err != nil {
			return term{}, err
		}
		safety = append(safety, v.safe)
		parts[i] = app("seq.unit", v.value)
		if cb.filter {
			parts[i] = app("ite", v.value, app("seq.unit", item.value), app("as seq.empty", e.sort(cb.result)))
		}
	}
	out := e.result(cb.result, sequenceUnits(e.sort(cb.result), parts), all(safety...))
	if !cb.filter {
		e.sameShape(out, r)
	}
	return out, nil
}

func (e *encoder) transformItem(r term, i int) term {
	if items, ok := e.arrayItems[r.value]; ok {
		return items[i]
	}
	return term{app("seq.nth", r.value, strconv.Itoa(i)), "true", r.typ.Arguments()[0]}
}

func (e *encoder) emptyArrayCallback(cb arrayCallback, r term) (term, error) {
	// Still translate user bodies to reject unsupported syntax. No callback
	// is executed, so only the receiver contributes safety obligations.
	item := r.typ.Arguments()[0]
	if !cb.conversion {
		if _, err := cb.invoke(e, term{e.placeholder(item), "true", item}); err != nil {
			return term{}, err
		}
	}
	out := e.result(cb.result, app("as seq.empty", e.sort(cb.result)), r.safe)
	return e.sameShape(out, r), nil
}
