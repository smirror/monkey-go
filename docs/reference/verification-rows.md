# Verifying conversion of rows to a matrix

`toMatrix()` checks the entire input, not just the first pair of rows.
The verifier uses two recurrences over successively shorter prefixes: one
checks every length against the first row and one appends elements in row
order. The empty outer array gives a 0 by 0 matrix; `[[], []]` has two
rows and zero columns. A ragged input returns `Err("matrix requires
rectangular rows")`. It does not mask a fault in an element expression.

```monkey
fn rectangular(a: Array<i64>, b: Array<i64>) {
    a.len() > 4611686018427387903 ||
        [a, b].toMatrix().isOk() == (a.len() == b.len())
}
fn wrong() { [[1, 2], [3]].toMatrix().isOk() }
```

Run `go run . verify --function rectangular --prove rows.mk` and repeat
with `wrong`. The width guard is part of the example, not a restriction
inserted by the solver. On a rectangular input the product of height and
width must fit in the runtime's signed 64-bit size. Without the guard,
two individually valid abstract rows could overflow the product. On a
ragged input the product is not used to create a matrix. This model does
not prove that the host can allocate an arbitrarily large surviving
matrix. Z3 can also return `unknown` on unrestricted sequence recurrences.

`MONKEY_REQUIRE_Z3=1 go test -count=1 ./src/verify -run 'Test(MatrixFromRows|SymbolicMatrixRows)'`
checks the payload, row order, empty axes, symbolic widths, failure
propagation and interpreter/VM agreement. See [Matrix](matrix-types.md)
for the runtime rules.
