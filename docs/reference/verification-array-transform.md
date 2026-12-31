# Verifying Array.map and Array.filter

The [SMT verifier](verification.md) checks the typed Array operations described
in [Collection functions](standard-library.md#collection-functions). Use a
Boolean claim with `--prove` to check both safety and the result:

```monkey
fn examples() {
    let a = [3, 1, 2];
    a.map(fn(x) { x * 2 }) == [6, 2, 4] &&
    a.filter(fn(x) { x > 1 }) == [3, 2] &&
    a == [3, 1, 2]
}
fn conversions() {
    ["10", "20"].map(int) == [10, 20] &&
    [1, 2].map(float) == [1.0, 2.0] &&
    [1, 2].map(string) == ["1", "2"]
}
fn paths() {
    ["src/main.mk", "src/test.txt", "docs/main.mk"].filter(fn(path) {
        path.startsWith("src/") && path.endsWith(".mk") && path.contains("main")
    }) == ["src/main.mk"]
}
fn positive(n: i64) { n > 0 }
fn subset(a: Array<i64>) {
    let b = a.filter(positive);
    b.len() <= a.len() && b.first().unwrapOr(1) > 0
}
fn wrongOrder() { [3, 1, 2].filter(positive) == [1, 2, 3] }
fn unsafe(a: Array<i64>) { a.map(fn(x) { x * 2 }).len() == a.len() }
```

Save this as `arrays.mk` and run `monkey verify --function subset --prove arrays.mk`.
`examples`, `conversions`, `paths` and `subset` should verify. `wrongOrder`
is false: filter keeps input order. `unsafe` can overflow, even though map
preserves length on success. For example, `[9223372036854775807]` fails.
An invalid conversion such as `["10", "bad"].map(int)` also fails safety.

## Callbacks

- Use a checked function literal (including explicit parameter and result
  types), a named top-level function, or an immutable local function declared
  before use in the same ordinary block. A generic top-level function needs
  a concrete checked specialization. Immutable parameters and local values
  can be captured. Each call has its own locals and return boundary. Even a
  `lazy` callback parameter receives an already evaluated element.
- Filter requires a Bool. Map can change the element type, including to Unit
  or an Option. A returned `None` is a stored value, not an omitted element.
- The prelude conversions `int`, `float` and `string` use the checked input
  type. An explicit binding like `let read: fn(String) -> i64 = int` also
  works. Numeric and Bool conversions retain the ordinary range and rounding
  checks. Decimal integer parsing accepts an optional sign and one or more
  ASCII digits in i64 range. Integer and Bool formatting are supported.
  String-to-float parsing needs known text; float-to-string formatting is
  unsupported. These callback rules do not extend direct conversion calls.
- `map` accepts [opaque callback parameters](verification-opaque.md) only
  when the verifier can prove the callback is never invoked. `filter` still
  requires a known callback. Computed callbacks, mutable captures, I/O and
  unsupported bodies are diagnostics, including on empty input. The verifier
  does not guess a function body from an identity token. This support is for
  Arrays, not Iterator or Stream pipelines, Option/Result combinators or sort.
  Matrix and Tensor map retain their [known-shape rules](verification.md#operations-with-known-shapes).

## Order, safety and symbolic length

The receiver is evaluated once. The output uses its snapshot and never
updates the source. For a known length the verifier expands every element
in order, subject to its expression budget. Filter concatenates singleton
or empty sequences; equal values at different positions stay distinct.

For a symbolic length `n`, map specifies length `n` and the mapped value at
**every** input index. Filter uses a count `rank(i)` of matches strictly
before `i`. Starting at zero, the count increases by one on a match and
stays unchanged otherwise. A match copies the original element into output
slot `rank(i)`. The final length is `rank(n)`. The singleton case is written
directly to help Z3 find counterexamples. No input prefix or loop bound is
assumed. Both operations can be chained.

A successful call requires a safe receiver and safe invocations at all
in-bounds indices, even for rejected elements or a discarded result. No
invocations are needed for an empty array. With no external effects, this
checks absence of a first fault without modeling any partial output. SMT
does not report which callback fault occurred first; the interpreter and VM
stop at the first diagnostic. Output equations are guarded by safety, which
is a proof obligation, not an assumption.

A callback over a symbolic-length input cannot itself start another
symbolic-length transform or emit an element-dependent global SMT definition
(such as reversing an array-valued element). Quantifiers and recursive decimal
conversions may lead to `unknown` or timeout. Neither is a proof.
