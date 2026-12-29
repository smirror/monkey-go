# Language consistency: decisions and evidence for [#609](https://github.com/smirror/monkey-go/issues/609)

Snapshot: `664cfcb` on `main`, issue body updated 2026-12-27 01:34 UTC,
no comments. Links to proposals below are **not** claims of integration.
The final section of #609 asks for current dependencies, not completion of
every project on the roadmap. This is a review record, not a second grammar.

## 1. Specification and library compatibility

- **1A, merged [#610](https://github.com/smirror/monkey-go/pull/610).**
  [Language specification](../reference/language-spec.md): type arguments,
  Tensor ranks and function binders use `<...>`. Use `Array<T>` and
  `Matrix<T>` in types; keep brackets for value literals and indexing. The contextual-word table covers `export`,
  `requires`, `ensures`, `quote` and `unquote`. `std:` selects embedded
  modules only; relative `.mk` imports require a module root, not a file I/O
  grant. See [typed modules](../reference/typed-modules.md) and
  [migration](../reference/typed-execution.md) for declaration exports vs a
  final map (never both), and [failure propagation](../reference/failure-propagation.md)
  for `readFile`; `read_file` remains valid.
- **1B, merged #610 plus this follow-up.** Compared `check --modules` on
  `21e1b81` (before #610), `664cfcb` and the proposed library by importing
  bytes, csv, fs, host, json, math, option, regex, result, search, seq,
  test and time under distinct local names. Compare each module's ordered
  `export` lines, not source hashes. All 48 names and signatures matched,
  including five type exports. Only `std:bytes` had changed order in #610.
  Moving the three pure builtin bindings ahead of the U32 helpers restores
  the original order; all 13 ordered lists now match. No module needs to
  retain the final map. A rename needs an explicit binding, not a blind
  `export` prefix. `TestBytesExportOrder` guards inspection order;
  `TestStandardReexportsAndInitializationOrder` uses both export forms,
  aliases and repeated imports. The typed interpreter and VM each observe
  a single `before`, `after` trace, preserve time/JSON nominal identity and
  call the re-exported byte encoder. Source locations naturally differ.

## 2. Language and API choices

### 2.1. Lists — merged #610

[#568](https://github.com/smirror/monkey-go/issues/568) item ③ requires
separators **between** entries. A final comma does not create another entry.
The formatter must preserve the AST and a second pass must be identical.

| Context | Accepted | Rejected or distinct |
|---|---|---|
| Array | `[]`, `[1,]`, `[1, 2,]` | `[,]`, `[1,,2]`, newline alone between elements |
| Matrix | `[1,2;3,4,]`, `[1,2;]` | `[1,;2]`, `[1,2,;]`; `;` separates rows |
| Tuple | `(x,)` is a singleton | `(x)` groups, `()` is Unit |
| Parameters / calls | `fn f(x,) { x }`, `f(42, /* comment */` then a newline and `)` | `f(,)`, `f(1,,)` |
| Generic lists | `fn<T,>(x:T){x}`, `Box<A,B,>` | No empty type argument |
| Interface | `interface R { f(self)->i64, }` | `;` is not a separator; interface composition still has no trailing comma |

Existing map, struct, tuple, enum and match trailing commas remain valid.
See `src/parser/trailing_comma_test.go`, `src/formatter/list_boundaries_test.go`
and `src/conformance/separators_test.go`.

### 2.2. Receivers — merged #610 plus the response example here

Keep the free functions for passing around or qualifying operations.
For a single input, use `Option.map/andThen/orElse`, `Result.map/mapErr`
(or its existing chains) and `Iterator.fold/find/any/all` directly.
`src/engine/stdlib/response_test.mk` now calls `fields.iter().find(...)`.
`TestCheckedOptionResultAndIteratorTerminals` compares inferred results,
callback errors and short-circuit counts against the `std:` forms: for
example `any(x == 2)` on `0..9` examines only three elements. No intermediate
array or second traversal is needed.

### 2.3. Members — existing [#611](https://github.com/smirror/monkey-go/pull/611)

`method Box<i64>.get(self)` names a single receiver. #611 groups methods
under the same explicit receiver rules, keeps bare `impl Box` for shared
associated bindings and reserves `: Reader` for conformance. Callables in
an `impl` start with their name; a folded declaration needs `const`. Per #584,
`get(self: Pt)` still means `Pt.get(p)` with a warning. Rename the argument
and uses to preserve callers; remove its annotation only to switch to `p.get()`.
Do not implement a second dispatch mechanism here.

### 2.4. Generic calls and dynamic constraints

- **Proposed [#612](https://github.com/smirror/monkey-go/pull/612).** Keep
  `id <i64>(42)` a comparison with an adjacency hint on failed lookup.
  Declarations and type positions have no competing comparison. Format both
  forms without changing the parse. A complete adjacent call suffix on a
  computed callable permits `(make())<String>("a")` or a definite tuple
  index. A single chained ordering would compare a Bool, but a comma can
  instead separate **two valid comparisons** in an array or argument list.
  Preserve `[one()<x,y>(0)]` as two entries. To disambiguate multiple
  type arguments on a computed result, write `make()<A,B,>(...)` or bind
  the result to `f` and use `f<A,B>(...)`. An incomplete suffix such as
  `make()<x` stays a comparison. Array
  and map lookups may be absent; handle `None` rather than bypassing safety.
- **Merged [#608](https://github.com/smirror/monkey-go/pull/608), `3387d9e`.**
  `T: Reader + Writer` can share compatible requirements. `dyn (Reader + Writer)`
  needs explicit conformance to both and rejects duplicate method names even
  for identical signatures. `TestDynamicIntersectionTypes` and the checked
  dynamic tests cover construction, rejection and dispatch.

### 2.5. Indexing and slicing

**Merged [#589](https://github.com/smirror/monkey-go/pull/589), `fb63f23`.**
`a[i][j]` and `a[i,j]` share read/update paths. Missing rows yield `None`
and skip bounds. `m[0:2,1:3]` clips each axis independently, preserving empty
Matrix shapes. Negative endpoints count from the end. Bracket slices have
value semantics; storage can share immutable ranges, whereas String slices
materialize code points. `sliceAxis(axis,start,stop)` selects one contiguous
axis, including on higher-rank tensors. See the [slice rules](../reference/language-spec.md#array-string-and-matrix-value-slices).

**Decision needed, diagnostic in #612.** `range(start,stop,step)` iterates
indices; it does not define clipping. A second colon is still rejected.
Before adopting strides the language maintainers need to choose omitted
negative-step bounds (notably omitted stop vs explicit `-1`), zero-step
failure, per-axis shape and materialization policy. #589 explicitly excluded
steps; do not silently pick semantics from a different language.

### 2.6. Strings — proposed [#613](https://github.com/smirror/monkey-go/pull/613)

The previously unused backtick delimiter leaves identifiers untouched and
keeps regex backslashes and JSON quotes literal. The next backtick ends the
text. In quotes, `\xHH` emits one byte, `\u{...}` one valid scalar; invalid
scalars fail lexing. Interpolation consumes only source braces, not decoded
ones. See #613's lexer, formatter, standard-module and checked-pair tests.

### 2.7. Types, execution and contracts

- **Use existing short qualifiers.** [#601](https://github.com/smirror/monkey-go/pull/601)
  removed type aliases. `let m=other_mod` keeps the namespace and the
  identity of `m.SomeType`; `type New m.SomeType` does not. Lexical shadowing
  is explicit, no individual names are injected. Do not restore `alias`.
  Selective import would require a separate maintainer decision on duplicate
  local names, type/value namespaces and re-export policy. The suggested
  safe rule is to reject duplicate selected names and require explicit local
  renaming, not silently replace a binding.
- **Mode matrix and tests here.** See [migration](../reference/typed-execution.md#migrating-a-program)
  and `src/conformance/execution_modes_test.go` for all seven differences.
  [#376](https://github.com/smirror/monkey-go/issues/376) is closed, not an
  authorization to switch defaults. Keep explicit checked flags until the
  release owner schedules the breaking release and announces the unchecked path.
- **Proposed [#614](https://github.com/smirror/monkey-go/pull/614).** Inline
  contracts observe Array/Tuple length directly. No user-method dispatch,
  String decoding or map cardinality assumption. Arbitrary calls require
  a transitive purity/termination policy and verifier support; use separately
  selected predicates with supported bodies today. Z3 checked positive and
  negative examples. No ordinary program requires Z3.

## 3. Tracking and prerequisites

- **[#586](https://github.com/smirror/monkey-go/pull/586), merged `21e1b81`.**
  The old four-line observation and the later eight-line Codecov comment
  are not a current branch inventory. Compared the new-line ranges of
  `git diff -U0 21e1b81^1 21e1b81 -- src/typecheck/recursive_exits.go` with
  uncovered blocks from `go test -count=1 -coverprofile=... ./src/typecheck`.
  Before these tests: annotated destructuring (156), block/default statements
  (164, 172), extra coordinates (314), non-returning slice receiver and
  skipped bounds (353–356), missing row (359). After: no uncovered block
  intersects added lines. Direct source tests include self/mutual recursion;
  internal tests isolate recovery and already-known `None`. This is not
  a claim of full-file coverage or a CodeScene score. CodeScene passed on
  #586 independently.
- **#568 ⑬:** dynamic constraints as above. Keep `name: ident`, `value: expr`
  ([#575](https://github.com/smirror/monkey-go/pull/575), `58a36a5`) and plain
  expression parameters. Do not introduce `$name`.
- **[#525](https://github.com/smirror/monkey-go/issues/525):** #582 → #581 →
  #583 integrated at `76238df`. [Combined benchmarks and closure assessment](runtime-integration.md).
  Recommend closure after review, not an automatic close.

Remaining trackers are open at the snapshot. The table follows
[#600](https://github.com/smirror/monkey-go/issues/600) and
[#188](https://github.com/smirror/monkey-go/issues/188); independent means
no ordering prerequisite in #609, not that the feature has shipped.

| Priority | Tracker and next boundary |
|---|---|
| P0 | [#591](https://github.com/smirror/monkey-go/issues/591) named holes: remote `feat/591-typed-holes` at `69a1eb8`, not on main. Review shared expected types, scope, locations, postfix `?`, fmt, execution/proof refusal. Then [#592](https://github.com/smirror/monkey-go/issues/592) isolated candidate enumeration and editor replacement, then [#593](https://github.com/smirror/monkey-go/issues/593) contract/Z3 filtering, counterexamples and explicit unknown/inconsistent cases. |
| P0 independent | [#602](https://github.com/smirror/monkey-go/issues/602) construction/update boundaries and [#603](https://github.com/smirror/monkey-go/issues/603) typed HIR reuse across checking, execution and proof. |
| P1 | [#594](https://github.com/smirror/monkey-go/issues/594) refinements reuse #593. [#595](https://github.com/smirror/monkey-go/issues/595) static dimensions and [#596](https://github.com/smirror/monkey-go/issues/596) totality can start independently. |
| P1 | [#604](https://github.com/smirror/monkey-go/issues/604) typed reflection and derive; [#605](https://github.com/smirror/monkey-go/issues/605) measure immutable byte views before deciding adoption. |
| P2 | [#597](https://github.com/smirror/monkey-go/issues/597) affine consumption before [#599](https://github.com/smirror/monkey-go/issues/599) linear all-path checks. [#606](https://github.com/smirror/monkey-go/issues/606) compare memoization with by-name/Iterator semantics. [#607](https://github.com/smirror/monkey-go/issues/607) Monkey code generation follows #604. |
| P3 | [#598](https://github.com/smirror/monkey-go/issues/598) isolated dependent-type experiment after #595 and #596; adoption is separate. |
| Cross-cutting | Default migration above. Track nested propagation, nonlocal control flow and invariant proofs in #188. [Bounded unfolding](../reference/verification.md) is not induction; unsupported paths must not count as proofs. |
