# Verifying lazy Iterator pipelines

[SMT verification](verification.md) can check a pure [Iterator](iterator.md)
when the verifier can see the plan and prove that the requested traversal
finishes within the expansion bound. The bound is on **source elements
examined**, not just the number of outputs. It is not an assumption about
input length.

Save these examples in `iter.mk`:

```monkey
fn matches() {
    range(1000000).iter().filter(fn(x) { x > 10 }).take(3).collect() == [11,12,13]
}

fn letters() {
    let letters = ["a", "", "日本"].iter().flatMap(fn(word) { word.iter() })
    let numbered = letters.enumerate()
    let tags = ["first", "second"].iter()
    numbered.zip(tags).collect() == [((0,"a"),"first"),((1,"日"),"second")] &&
    numbered.collect() == [(0,"a"),(1,"日"),(2,"本")]
}

fn prefix(n:i64) -> Bool requires { n >= 0 && n <= 3 } {
    range(100).iter().take(n).collect().len() == n
}

fn generated() {
    Iterator.unfold(1, fn(n) { some((n,n+1)) }).take(2).collect() == [1,2]
}
```

```sh
monkey verify --function matches --prove iter.mk
monkey verify --function letters --prove iter.mk
monkey verify --function prefix --max-loop-iterations 3 --prove iter.mk
monkey verify --function generated --max-loop-iterations 2 --prove iter.mk
```

All four should verify. `matches` needs 14 source values, not a million.
With `--max-loop-iterations 13`, it fails because a third match is still
needed. `letters` traverses the same immutable plan twice, starting at
index zero each time. Empty inner iterators emit nothing. Strings preserve
UTF-8 decoding units, even individual invalid bytes.

## What a proof covers

- Start with `xs.iter()`, `range(stop).iter()`, `range(start, stop).iter()`,
  `range(start, stop, step).iter()`, `text.iter()` or `Iterator.unfold(seed, step)`.
  Array and String inputs, range arguments and take counts can be symbolic.
  A signed range stops before the endpoint or an overflowing advance.
- Constructing the plan checks the receiver and eager arguments in source
  order, including every Array initializer, the seed, a nonzero range step
  and a nonnegative `take` count. `take(0)` cannot hide these faults.
  A traversal checks `map`, `filter`, `flatMap` and unfold callbacks only
  on demand. A rejected element still incurs the filter predicate's safety
  check. `enumerate()` counts only emitted elements.
- `collect()` and `fold(initial, combine)` require exhaustion. The initial
  value is eager; the combine callback runs left to right. `any` stops at
  the first true predicate, `all` at the first false one, and `find` returns
  the first match as `Some` or `None` on exhaustion. For example,
  `[1,0].iter().map(fn(x){1/x}).any(fn(y){y==1})` verifies. Changing
  `y==1` to `y==0` forces division by zero.
- `zip` pulls left first. `[1,0].iter().map(fn(x){1/x}).zip([2].iter())`
  fails safety when collected: the next left pull faults before the right
  side reports exhaustion. Adding `.take(1)` before `.collect()` avoids
  that pull. Conversely, if the left ends, the right is not pulled.

Each source defaults to 16 candidates. `--max-loop-iterations N` (1–32)
sets the bound per source, including each inner source of `flatMap`. The
ordinary query expansion budget also applies. The verifier checks whether
another element is still needed at the boundary. For `unfold`, a requested
end check must **safely return `None`**. A further `Some`, an error, or an
unexhausted source fails the safety obligation, even if all emitted values
so far satisfy the property. In particular `filter(...).take(1)` on an
infinite source need not terminate. Increasing the bound or proving an
input constraint can discharge a cutoff. A timeout, solver `unknown` or
unsupported translation is never a proof.

## Scope and re-entry

Use immutable local plans and eager function literals with pure expression
bodies and immutable captures. Elements can include supported scalars,
String, tuples, Arrays and tagged value data, not newly allocated identities.
An opaque Iterator parameter exposes identity, not a traversable plan.
Keep the plan construction and terminal in the checked function. Returning
an unconsumed plan, selecting a plan through a symbolic branch, `for` over
Iterator, arbitrary callback values, mutable captures and the recursive
stack-based tree walk are outside this subset. Unsupported syntax can be
rejected even when no pull would reach it. This does not change eager Array
methods or add an SMT model for integer-keyed HashMap projections.

A host `Stream` is one-shot: reads can fail, consume external state or
block. `take` does not turn those effects into a pure replayable snapshot.
Perform I/O and handle errors outside the proof, then pass a materialized
Array or String to the checked function. The proof starts at that value;
it does not establish anything about the external read.
