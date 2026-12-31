# Verifying ordered HashMap views

The [verifier](verification.md#hashmap-values) supports `len()`, `keys()`,
`values()` and `entries()` for integer and String keys when it can track
**every possible key** of the map. The keys and values need not be
constants. Bool maps still use both possible keys, even for map parameters.

```monkey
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

## Limits

An arbitrary integer- or String-keyed map parameter has no tracked list.
Removing or writing a key, merging in a literal, or stating a contract does
not supply one. The verifier rejects projections when it loses this
information, including at a join with an unknown map. It does not bound
input maps, inspect only a prefix, or change the domain of ordinary lookups.

The comparison network can require quadratically many comparisons. The
normal expansion limit rejects oversized queries rather than truncating
the list. Known String keys can be sorted directly; symbolic byte comparisons
run to a mismatch or the end of a string, without a fixed byte limit.
Solver timeouts and `unknown` are not proofs.
