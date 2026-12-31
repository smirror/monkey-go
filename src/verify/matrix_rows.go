package verify

import (
	"fmt"
	"monkey-go/src/types"
)

// arrayToMatrix returns an Err for ragged rows, not a verification fault.
// Evaluate the receiver once; an earlier fault remains observable on Err.
func (e *encoder) matrixFromRows(rows term, result *types.Type) (term, error) {
	message, err := e.message("matrix requires rectangular rows")
	if err != nil {
		return term{}, err
	}
	height := app("seq.len", rows.value)
	first := app("seq.nth", rows.value, "0")
	width := e.define("Int", app("ite", app("=", height, "0"), "0", app("seq.len", first)))
	rectangular, flat := e.rowPrefixes(rows, height, width)
	matrix := e.layouts[result.Arguments()[0].ID()].construct(0, []string{height, width, flat})
	l := e.layouts[result.ID()]
	value := app("ite", rectangular, l.construct(0, []string{matrix}), l.construct(1, []string{message}))
	fits := inRange(app("*", height, width), types.I64)
	return e.result(result, value, all(rows.safe, app("=>", rectangular, fits))), nil
}

// Both recurrences consume exactly the first n rows. The row width is
// fixed by the first row, including width zero. No finite prefix is assumed.
func (e *encoder) rowPrefixes(rows term, height, width string) (string, string) {
	e.next++
	ok, data := fmt.Sprintf("rect%d", e.next), fmt.Sprintf("rowData%d", e.next)
	sort := e.sort(rows.typ.Arguments()[0])
	index := app("-", "n", "1")
	row := app("seq.nth", rows.value, index)
	valid := all(app("=", app("seq.len", row), width), app(ok, index))
	join := app("seq.++", app(data, index), row)
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((n Int)) Bool (ite (<= n 0) true %s))\n", ok, valid)
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((n Int)) %s (ite (<= n 0) (as seq.empty %s) %s))\n", data, sort, sort, join)
	return app(ok, height), app(data, height)
}
