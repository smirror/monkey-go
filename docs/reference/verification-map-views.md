# Verifying ordered HashMap views

The [verifier](verification.md#hashmap-values) supports `len()`, `keys()`,
`values()` and `entries()` for integer and String keys on literals and
**direct map parameters of any finite size**. The keys and values need
not be constants. Bool maps use both possible keys, even for parameters.

```monkey
fn first(m: HashMap<String, i64>) {
    m.len() == 0 || m.get(m.keys().first().unwrapOr("")) == m.values().first()
}

fn ordered() {
    let m = {10: 0, 2: 5, -3: 8, 2: 9}
    m.len() == 3 && m.entries() == [(-3, 8), (2, 9), (10, 0)]
}

fn override(a: String, b: String) {
    let m = {a: 1}.merge({b: 2})
    if a == b { m.values() == [2] } else { m.len() == 2 }
}
```

As in [runtime enumeration](hashmap-order.md), integers sort by exact
mathematical value, including wide integers. Strings sort by unsigned bytes,
with a proper prefix first. A single defined key type retains its identity.
Values follow their keys, not insertion order or payload order.

## How the verifier covers all entries

### Literal candidates

A literal supplies a finite list of candidate keys, including the empty
list for `{}`. Indexed writes add candidates; `remove` cannot add one.
A merge or conditional choice takes the union of both candidate lists.
Aliases and old snapshots retain their own map values. Mutable locals and
loops still require the verifier's explicit loop bound.

The verifier orders the candidates, skips adjacent equal keys, and reads
the final map at each remaining key. It omits absent entries but counts a
stored `None`. This preserves the last write and right-biased merge even if
symbolic keys coincide. An overwritten or removed expression must still be
safe when evaluated.

### Map parameters

A typed map input is finite even when the verifier cannot list its keys.
On the first projection the verifier introduces a symbolic sequence of keys.
Starting with the full map, it checks each key is present, checks strict
order against the next key and removes the current key. At the end the
remaining map must be empty. This rules out repetitions, extra keys and
omissions without guessing a maximum length. The check recurses once per
key, not up to the source program's loop or recursion bound.

`len()` reads the sequence length. `values()` and `entries()` have that
same length and copy each payload from the original map at the corresponding
key. Exact aliases share the sequence. Writes, removals, merges and choices
between tracked maps preserve finiteness but get their own projections.
Ordinary lookups alone do not introduce a sequence.

## Limits

Maps extracted from other values, such as record fields and optional
payloads, do not inherit this guarantee. The verifier rejects projections
on them or on a choice or merge with such a map. It does not assume
finiteness for arbitrary SMT arrays on unevaluated paths.

The literal comparison network can require quadratically many comparisons. The
normal expansion limit rejects oversized queries rather than truncating
the list. Known String keys can be sorted directly; symbolic byte comparisons
run to a mismatch or the end of a string, without a fixed byte limit.
Proofs over symbolic views can require induction or reasoning about nested
sequences. For example, Z3 may return `unknown` on a search for a map with
`m.keys() == ["z", "é"]` even when it can check the order for a given map.
Solver timeouts and `unknown` are not proofs.
