# Verifying Array.sort

The [SMT verifier](verification.md) models the stable, nonmutating sort in
[Collection functions](standard-library.md#collection-functions). Save this
as `order.mk` and run `./monkey verify --function example --prove order.mk`:

```monkey
fn desc(x:i64, y:i64) { x > y }
fn example() {
    let a = [3, 1, 2];
    a.sort() == [1, 2, 3] && a.sort(desc) == [3, 2, 1] && a == [3, 1, 2]
}
```

Default sort compares integers and finite floats by their exact represented
values, including mixed numeric arrays. Strings compare by unsigned UTF-8
bytes, without normalization. Keys are used only to compare: the output
copies the original elements, preserving numeric tags and signed zeros.

## Known length

For a literal or another array whose length the encoder knows, elements
can still be symbolic. The verifier expands the entire [runtime merge
sort](../../src/builtin/sort.go). Each merge compares the right head to
the left head and takes the left on a tie. Once a run is empty, copying
the rest requires no callback. For example:

```monkey
fn stable() {
    let a = [(2, "b"), (1, "x"), (2, "a")];
    a.sort(fn(x,y) { x.get(0).unwrapOr(0) < y.get(0).unwrapOr(0) }) ==
        [(1, "x"), (2, "b"), (2, "a")]
}
```

Comparators can be function literals or immutable top-level functions in
this unit, with a monomorphic signature and immutable eager parameters.
The verifier checks the body at the comparisons the algorithm makes. It
neither assumes nor proves that a user predicate defines a strict weak
order. Providing one is the caller's responsibility.

Receiver evaluation must be safe. A failing comparison makes the sort
unsafe even if only its length is read: `[3,1,2].sort(fn(x,y){x/0<y}).len()`
fails verification. Empty and singleton arrays make no comparisons.
Unsupported operations such as I/O or reads of captured locals in an
expanded body produce diagnostics, not assumptions. Exceeding the expansion
budget rejects the query rather than verifying a prefix.

## Symbolic length

```monkey
fn ordered(a:Array<i64>) {
    let b = a.sort(fn(x,y) { x > y });
    b.len() == a.len() && b.first().unwrapOr(0) >= b.last().unwrapOr(0)
}
```

There is no input length bound beyond the array type. The verifier accepts
`sort()`, a single direct `<` or `>` between the two parameters of the
same primitive numeric type (either operand order), or a single `false`
(all ties). An explicit final `return` is allowed. Other bodies, including
arithmetic that could fail, are unsupported at symbolic length. A contract
on the input length does not itself select the known-length encoding.

For these total orders the verifier specifies the whole output. It has the
input length, and each output slot copies an in-bounds source slot. For
every pair of increasing output indices the keys must increase in the
chosen order, or tie with increasing source indices. This excludes repeated
source slots; equal lengths then ensure none were dropped. A stable
permutation exists for every input, so these constraints on fresh symbols
cannot rule out an input. All ties, empty inputs and singletons keep the
original sequence of values.

Quantifiers and recursive byte comparison can make some queries expensive.
A solver timeout or `unknown` is not a proof.
