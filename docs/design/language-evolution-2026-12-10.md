---
title: Agreed language evolution (2026-12-10)
description: Accepted design decisions, migration boundaries and staged implementation plan.
---

# Agreed language evolution — 2026-12-10

Status: **accepted target design**, recorded from the Q1–Q25 discussion
and the follow-up compatibility decisions. This is not a claim of
implementation. The [language reference](../reference/index.md) describes
what the current interpreter actually supports. Issue #188 tracks delivery;
each issue and PR must include concrete source examples, tests, remaining
limitations and migration notes. No silent interpreter fallback.

## Decision register

| Question | Accepted decision | Delivery / boundary |
| --- | --- | --- |
| Q1 | Static typing is the eventual default; retain unchecked mode during migration. | #376 |
| Q2 | Infer a uniquely determined type from context; diagnose ambiguity, do not silently become dynamic. | #360, #376 |
| Q3 | Transparent `alias Name = Type`; distinct nominal `type Name = Base`. | #365, migrate old aliases first |
| Q4 | Recursive and mutually recursive nominal types, including forward references; reject uninhabitable finite-value cycles in the initial design. | #366 |
| Q5 | Ordinary data has value semantics. Internal sharing and copy-on-write are permitted. | #260, #272 |
| Q6 | Ref[T] is the sole explicit shared-reference type for now; GC handles memory. | #262 |
| Q7 | No separate fixed-length Array type. Length is a runtime property. | #272 |
| Q8 A | Python-style half-open slices, negative indices, clamped bounds, independent values. | #368 |
| Q9 A | Tag/payload semantics fixed; memory representation, niche encoding and unboxing are implementation choices. | #272 |
| Q10 B | Monomorphization is the default generic execution strategy. | #367 |
| Q11 A | Receiver binders separate from method-specific binders. | #367 |
| Q12 A | mut self changes a local value only; explicit return and reassignment. | #268 |
| Q13 A | Resolve members and eager/by-name mode by actual receiver type; reject same-type collisions. | #362 |
| Q14 A | Explicit dyn Interface for dynamic dispatch. | #371 |
| Q15 A | Recoverable external input, I/O and parsing failures use Result; absence uses Option; type misuse and arithmetic faults are diagnostics. | #359 |
| Q16 A | Destination-type parse, e.g. i64.parse("42"), across numeric widths. | #359, #375 |
| Q17 B | Match guards and Struct patterns; preserve exhaustiveness and irrefutable let. | #369 |
| Q18 A | Return, failure propagation and failed guards never roll back completed effects. | #270, #369 |
| Q19 A | HashMap literal evaluation in written order; canonical key-order enumeration. | #370 |
| Q20 A | Eager operations by default, explicit lazy Iterator. | #372 |
| Q21 A → C | Basic collection API first; comprehensive standard library is the low-priority long-term target. | #374 |
| Q22 C | Tensor, arbitrary rank and broadcasting as target; stage Matrix and shared storage first. | #363, #373 |
| Q22-b A | Zero-sized Matrix dimensions permitted; preserve shape. | #373 |
| Q23 A | String length, indices and slices use Unicode code points; explicit byte conversion. | #368, #374 |
| Q24 A | Same observable semantics across Interpreter and VM; unsupported operations produce diagnostics. | #213–#216 |
| Q25 A | Practical language first, optional contracts and verification; do not restrict all code to an SMT subset. | #188 verification track |

## Type identity and recursion

The final spelling is:

```monkey
alias Integer = i64
type UserId = i64
type OrderId = i64
let a = UserId(1)
let b = UserId(2)
a + b // UserId(3)
a + 1 // UserId(2), contextual literal fitting
```

An alias has exactly the target's identity. A defined type has its own
nominal identity, may define its own methods and inherits the base's
applicable basic operations, not its user-defined methods. Value-producing
operations preserve the defined type; predicates return Bool. Explicit
conversions between a defined type and its base are allowed. Nonliteral
implicit assignment/conversion, mixed-type arithmetic and direct cross-type
equality between base/defined types or distinct defined types are rejected.
This does not change the established cross-width comparison of primitive
numbers. Contextual literals must fit the underlying type exactly.
HashMap identity must distinguish distinct nominal keys even when base
values are equal. Specify the operation table and conversion boundaries as
part of #365, rather than inheriting every method mechanically.

Migration: earlier releases used type for transparent aliases. The alias
spelling was added first (#377). The numeric defined-type implementation
now changes type to create a distinct identity; old transparent aliases
must use alias. Other defined bases and remaining integration work are
explicitly tracked in #365. See the current reference for implemented
operations and restrictions.

```monkey
enum List { Nil, Cons(i64, List) }
struct Tree { value: i64, children: Array[Tree] }
struct Node { value: i64, next: Option[Node] }
```

Allow recursion by internally boxing recursive edges when necessary.
Finite storage layout and finite-value inhabitance are distinct.
A mandatory recursive product with no finite construction is rejected
initially. Empty collections, None and terminal variants permit finite
values. Ref is for explicitly shared state; internal pointers do not
make a value a Ref. The initial implementation rejects specialization
growth such as Node[Array[T]] in Node[T] or polymorphic recursion generating
unbounded distinct instantiations. Distinguish a temporary implementation
limit from an intrinsically invalid program.

## Generics and dispatch

```monkey
struct Box[T] { value: T }
fn wrap[T](x: T) -> Box[T] { new Box[T] { value: x } }
method[T] Box[T].map[U](self, f: fn(T) -> U) -> Box[U] {
    new Box[U] { value: f(self.value) }
}
```

Use concrete specializations as the default. The interpreter may generate
and cache them on demand; the compiler may generate them ahead of time.
Equivalent generated code may be shared; implementation optimization must
not merge different type identities. Receiver T is inferred from Box[T];
explicit method type arguments name U, not T. Generic impl and open nominal
construction share this machinery. The actual receiver type decides the
call signature; unrelated method declarations cannot alter eager/by-name
evaluation. No automatic write-back of mut self.

```monkey
fn read[T: Reader](x: T) -> i64 { x.read() }
// A dyn Reader argument specializes read at the dyn Reader type itself.
let readers: Array[dyn Reader] = [...]
```

The dyn type carries concrete value/dispatch information. It is explicit
dynamic dispatch within a statically typed language, not dynamic typing.
Concrete calls should not require a dynamic dispatch table. Exact
conversion, conformance and interface object-safety rules are delivery
details of #371.

## Values, references and collection layout

Data assignment and updates preserve independent values, including
slices, records and nested collections. Ref identity is intentionally
shared; aggregate copying does not duplicate its target. Closures may
share captured mutable binding cells, including after copying a closure;
this is the accepted exception to the ordinary data-value rule. Ref
remains the only explicit shared-reference type. No implicit ownership,
borrow, lifetime or pointer arithmetic syntax.

```monkey
let mut a = [1, 2, 3, 4]
let b = a[1:3]
a[1] = 99
b // [2, 3]
```

Slice ranges are half-open, allow negative positions, clamp endpoints and
produce empty results when start >= end. Initial scope excludes step
selectors and slice assignment. Representation is not a source-language
ABI: contiguous primitive storage, boxed values, immutable chunks,
copy-on-write, shared buffers and internal offset/stride views may coexist.
Measure whole-workload time, allocation, retention, and host materialization
before selecting defaults. Option.Some(Option.None) and Option.None
remain distinct regardless of niche encoding. No separate fixed-length
array type is planned.

## Failure and deterministic evaluation

```monkey
i64.parse("42")   // Ok(42)
i64.parse("bad")  // Err("invalid_syntax")
u128.parse("18446744073709551616")
f32.parse("1.25")
```

Return Result for recoverable parsing; preserve the existing diagnostic
semantics of int/float and explicit conversions. Use the destination type
as the single parse API, not per-width String method aliases. Parsing
syntax and rounding must agree with existing conversion semantics.
Arithmetic overflow and zero division remain runtime diagnostics.
Completed writes, I/O and other effects are not rolled back by return,
postfix ?, callback failure or a false match guard.

```monkey
match value {
    Option.Some(n) if n > 0 => n,
    Option.Some(_) => 0,
    Option.None => -1,
}
let Point { x, y } = point
```

A matched guard executes once, must be Bool, and false continues to the
next arm with completed effects preserved. A guarded arm generally does
not establish exhaustiveness. Struct patterns are nominal; let patterns
must be irrefutable.

```monkey
let h = {"b": 1, "a": 2, "b": 3}
h.keys()   // [a, b]
h.values() // [2, 3]
```

Evaluate pairs key then value, in source order; later equal keys replace
earlier ones. This is a change from today's unspecified literal order.
Enumerate in a deterministic canonical total order, keeping keys/values/
entries aligned. Key equality, hashing and order are separate contracts.
Hash collisions must not merge unequal keys. Primitive integers compare
mathematically across widths; distinct defined types retain their identity.
Do not admit a new key kind until its total ordering is specified.

## Iteration and multidimensional values

```monkey
let mut calls = 0;
let it = [1, 2, 3].iter().map(fn(x) { calls += 1; x * 2 });
let first = it.collect();
let second = it.collect();
(first == second, calls) // (true, 6)
```

Existing map/filter remain eager. An Iterator is a reusable lazy
computation description; each traversal executes its callbacks again,
with captured environments retaining their existing closure semantics.
Assignment does not share a mutable cursor. A future one-shot Stream for
external I/O is a separate abstraction. Broad standard APIs are an
eventual goal, not a prerequisite for type/VM work.

Array[T], Matrix[T] and Tensor[T] are distinct types. Array is rank-one
and may contain ragged nested arrays; Matrix guarantees rank two; Tensor
supports runtime shape of arbitrary rank. Share internal storage and
stride machinery where it preserves value semantics. Shapes (0,3) and
(3,0) differ despite containing no elements. Rank-zero Tensor has one
scalar element. No requirement for type-level dimensions.

```monkey
let t = Tensor.zeros[i64]([2, 3, 4])
t.shape()
t[0, 1, 2]
t.reshape([6, 4])
t.transpose([2, 0, 1])
t.map(fn(x) { x * 2 })
```

These examples illustrate target capabilities, not finalized constructor
or axis syntax. Start with shape-preserving map and zero dimensions, then
common storage and axis operations, then broadcast and advanced numerical
operations. Map/valid transpose/slice return values directly; reshape,
matmul and broadcastTo return Result for incompatible shapes. Indexing
preserves the current absence convention (raw T | None and get Option).
Define invalid axes, negative dimensions and shape-product overflow
explicitly in #373. Do not conflate those with scalar arithmetic failures.
String indexing is by Unicode code point (existing decoding-unit behavior
on valid Unicode); bytes require an explicit conversion. No implicit
normalization or grapheme indexing.

## Delivery order and acceptance

- P0: correctness regressions and receiver resolution (#362), contextual
  alias migration/defined types (#365), recursive types (#366), generic
  specialization (#367). Preserve simple type-inferred programs.
- P1: type-member parse (#359/#375), context-typed conversion callbacks
  (#360), Matrix.map (#363), slices (#368), patterns (#369), deterministic
  HashMap (#370), typed-default migration (#376), VM and measured storage
  improvements (#213–#216, #272–#273).
- P2: dyn dispatch (#371), Iterator/Stream (#372), common Matrix/Tensor
  representation and basic rank/shape operations (#373).
- P3: broadcasting, advanced numerical operations and comprehensive
  standard APIs (#373/#374). JIT/AOT/FFI remain separately evidence-driven.
- SMT expands in parallel. An unsupported operation, timeout or unknown is
  not a proof. Never constrain all ordinary programs to the verifier's
  current subset.

Every implementation slice includes executable source examples,
positive/negative checks, interpreter and supported-engine parity,
migration documentation if behavior changes, and CI results. Distinguish
accepted semantics, current implementation restrictions and optimization
choices. A spec decision is not a completed feature.
