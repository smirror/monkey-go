# Dense Matrix and Tensor

> Array and Matrix are the canonical rank-one and rank-two Tensor types.
> The typed interpreter supports fixed ranks, dynamic rank, shape inference
> and explicit rank narrowing. Backend support is described below.

## Tensor-first type family (design target)

The following decisions (Q1–Q13) are accepted for the migration in #465.
They specify the target language; the current implementation is described below.

### Types and rank (Q1 A, Q2 A, Q3 B, Q4 A)

```text
Tensor[T, 1] == Array[T] == [T]
Tensor[T, 2] == Matrix[T] == [T;]
Tensor[T, 3]             // fixed rank three
Tensor[T, 0]             // rank zero, one scalar element
Tensor[T]                // runtime rank
```

Array and Matrix denote the same types as their fixed-rank Tensor
specializations; they are not independent nominal wrappers. Rank is the
number of axes, not their lengths. Shape remains runtime metadata.
The second type argument is a Tensor-specific nonnegative integer literal.
Do not introduce rank parameters, rank arithmetic or general const generics
in this migration. The implementation must bound and validate rank literals.

Keep the existing array and semicolon matrix value literals:

```text
let a: [i64] = [1, 2, 3]
let m: [i64;] = [1, 2; 3, 4]
let jagged: [[i64]] = [[1, 2], [3]]
let t: Tensor[i64, 3] = Tensor.zeros[i64]([2, 3, 4])
let dynamic: Tensor[i64] = m
```

Rank-one Array uses `[T]`; rank-two Matrix uses `[T;]` as collection
shorthand. The semicolon in the type annotation marks rank two, not a
fixed axis length, and corresponds to the existing matrix value literal.
Both forms normalize to their canonical fixed-rank Tensor types.
`Matrix[T]` and `Tensor[T, 2]` remain valid equivalent spellings.
No `[T; N]` type annotation or higher-rank shorthand is introduced;
use `Tensor[T, N]` for other fixed ranks. A rank-one
tensor of rank-one values can be ragged; it is not a rectangular rank-two
tensor. No implicit flattening or rectangularization.

Fixed rank widens implicitly to runtime rank with the same element type,
without changing the value, shape or storage semantics. Runtime rank
narrows only through an explicit checked conversion (Option, None on failure).
A union context may widen to one uniquely matching alternative; an already
assignable alternative takes precedence. Mixed unions requiring per-member
representation changes are not implicitly converted. Distinct fixed ranks
cannot be assigned to each other. Widening preserves the element type.
Use `Tensor.narrow[Tensor[i64,2]](t)` to check for a matrix.

### Choosing a union member

An `ok([1, 2])` binding has no error payload to distinguish the two
Result alternatives below. Select the intended error type before assigning
to the union. Assigning `raw` directly to `choice` is ambiguous.

```monkey
let raw = ok([1, 2]);
let selected: Result[Tensor[i64], String] = raw;
let choice: Result[Tensor[i64], String] | Result[Tensor[i64], Bool] = selected;
selected.isOk()
```

### Common API (Q5 A, Q6 A, Q7 C, Q8 B)

| Operation | Target contract |
| --- | --- |
| shape() | Array[i64], for every rank; replaces Matrix's tuple result |
| rank() | i64, number of axes |
| size() | i64, total logical element count (rank zero: 1) |
| len() | rank-one sequence length only |
| get(...) | Option[T]; individual integer coordinates or one coordinate Array[i64] |
| transpose(axes) | explicit full axis permutation; rank preserved |
| transpose() | shorthand only for statically rank-two values |

Individual coordinates must match a known rank; statically apparent
arity mismatches are rejected. With runtime rank or a coordinate array
whose length is not statically known, check coordinate count at runtime.
Out-of-bounds or runtime rank mismatch returns None. Direct subscripts
retain the existing value-or-None read contract and mutable-root update
contract; negative indices and the existing nested-array indexing rules
are preserved. Rank-zero lookup uses an empty coordinate array.

```text
m.shape()            // [2, 2], not (2, 2)
m.rank()             // 2
m.size()             // 4
a.len()              // 3
m.get(0, 1)          // Some(2)
m.get([0, 1])        // Some(2)
m.transpose()        // rank two
m.transpose([1, 0])  // same operation
```

The same operations apply to the corresponding Tensor spelling.
Dynamic-rank values require explicit transpose axes unless narrowed to
rank two. An invalid permutation is a diagnostic.

### Rank inference and transformations (Q9 B, Q10 B)

Infer the static result rank from the number of elements in a shape
array literal, even when individual axis lengths are runtime values.
A general shape expression without known length yields runtime rank;
do not guess a rank from data flow. Extracting a shape literal to a
variable can therefore lose static rank information.

```text
Tensor.zeros[i64]([3])        // Array[i64]
Tensor.zeros[i64]([2, 3])     // Matrix[i64]
Tensor.zeros[i64]([2, 3, 4])  // Tensor[i64, 3]
a.reshape([1, 3])            // Result[Matrix[i64], String]
m.broadcastTo([3, 2, 2])     // Result[Tensor[i64, 3], String]
```

For reshape and broadcastTo, the same rank inference rule applies to
the successful payload. A nonliteral shape without statically known
length produces Result[Tensor[T], String]. Preserve existing checks
for shape products, negative dimensions, allocation limits and
broadcast compatibility. Map, transpose, sliceAxis and element
updates preserve rank, while an axis reduction removes one axis.
Known input rank yields known output rank where guaranteed; unknown
input rank remains unknown unless output rank is independently known.
Rank-zero and distinct zero-sized shapes retain their existing meaning.

### Conversion and rank-specific operations (Q11 B, Q12 A, Q13 A)

Eliminate conversions that only change an alias spelling; retain
semantically meaningful rectangularization, nested-array conversion,
flattening and explicit checked rank narrowing. Only shape-changing conversions and checked rank narrowing are exposed.
`flatten()` returns rank one in logical row-major order (without recursively
flattening nested element values). `toArray()` is the explicit
rank-two-to-nested-Array conversion. `toMatrix()` retains fallible rectangularization. Use a dynamic Tensor
type annotation to erase fixed rank; `toTensor()` is not part of the
intrinsic API. `toArray()` is the only nested-array conversion name.

Rank-one sequence operations (len, push, rest, filter, sort, iter and
ordinary for-in iteration) remain rank-one operations. Multidimensional
row-wise or flat iteration is not implicit. Map remains shape-preserving
for every rank. Ordinary arrays still support nonnumeric, union, nominal,
callable and optional elements.

Expose elementwise numeric operations and reductions across ranks for
supported element types; matmul retains rank and shape requirements.
Do not introduce implicit broadcasting, scalar or width coercion,
or overloaded arithmetic operators. Preserve existing explicit
broadcasting operations and Result/diagnostic distinctions. The
exact all-elements reduction overload (for example sum()) and final
conversion method names require an API-level migration review;
axis-based reductions retain the rank-removal contract. Batch/vector
products follow the explicit shape rules below.

### Implementation and acceptance

The type descriptor, substitution, nominal arguments, unions, aliases,
module export and REPL must preserve rank identity. The runtime may keep
specialized packed, chunked, boxed or dense storage; sharing shape/stride/
offset semantics does not require identical physical layout for every rank.
Preserve rank-one Array operations and the existing Matrix/Tensor numerical
operations. Preserve supported VM/SMT subsets, and diagnose unsupported
ranks rather than silently changing semantics. Add tests for equivalent
type spellings (including `[T;]` and nested shorthand), rejected
`[T; N]` annotations, static and dynamic rank boundaries, literal-shape rank
inference, coordinate arities, empty shapes, rank-zero, alias-independent
methods, value updates and conversions. Compare existing array/storage
and dense workloads for allocations, retained memory and runtime.
No performance improvement is assumed before measurement.

The design choices are settled; the implementation and acceptance tests
are staged. The current APIs are documented below.

Matrix remains rank two. Tensor[T] has runtime rank and shape.
Fixed-rank annotations `Tensor[T,N]` support ranks 0 through 64; the rank
is an integer literal, not a generic parameter. Rank 1 and 2 still denote
Array and Matrix. The explicit checked conversion
`Tensor.narrow[Tensor[i64,3]](t)` returns `Option[Tensor[i64,3]]` for a
runtime-rank `Tensor[i64]`, with None on rank mismatch. Rank 1 and 2
narrowing produces the existing Array/Matrix runtime representation.
`map`, `transpose` and `sliceAxis` preserve fixed rank. A literal shape
in `zeros`, `reshape` and `broadcastTo` determines the result rank;
a nonliteral shape produces dynamic rank.
`shape()` returns `Array[i64]` for Array, Matrix and Tensor. For example,
`[1, 2].shape()` is `[2]`, `[1, 2;].shape()` is `[1, 2]`, and a rank-zero
Tensor has shape `[]`. Matrix no longer returns a tuple. Axis lengths are
fresh values; updating the returned shape does not change the receiver.
Both use an immutable buffer with shape, stride and offset metadata.
Matrix transpose shares storage; updates copy logical order. Empty Matrix
dimensions are valid (0,3 and 3,0 are distinct). Nested empty arrays
convert to Matrix with zero columns; an empty outer array is 0x0.

```monkey
let m = [1,2,3;4,5,6]
let t:Tensor[i64] = m.transpose()
t.shape() // [3, 2]
t.get([1,-1]) // Some(5)
t.reshape([6]) // Result[Array[i64],String]
```

Reshape preserves row-major logical order, sharing contiguous storage
and materializing noncontiguous views. Negative dimensions and overflow
are rejected. Rank zero has one element, accessed with get([]).
Wrong-rank and out-of-range lookups return None; negative coordinates
count from the end. No implicit broadcasting or coercion is introduced.
`Tensor.zeros[T](shape)` constructs a zero-filled Tensor for an explicit
concrete primitive numeric type. Invalid dimensions or size overflow are
diagnostics; this constructor currently limits allocation to 1,048,576
logical elements. Direct coordinate reads return the value or None;
rank mismatch and missing coordinates stop evaluation. Mutable bindings
support indexed updates with snapshot semantics. Rank zero uses get([]).
The checked VM supports the same constructors, rank conversions, view
operations, compiled map callbacks, numeric methods and coordinate paths,
including in imported modules and across REPL submissions. Higher-rank
values use zeros or reshape. [SMT verification](verification.md#array-matrix-tensor-option-and-direct-indexing)
covers fixed and dynamic rank, metadata, checked rank conversion, zeros,
reshape, coordinate reads and bounded snapshot updates. When shapes are
known, it also models permutations, slices, explicit broadcasting,
literal map callbacks, axis reductions and numeric products within the
verification expansion budget.
Immutable Array backing can be shared by dense Tensor views;
public host boxed slots are copied at the boundary.

## Axis operations and explicit broadcasting

```monkey
let t:Tensor[i64] = [1, 2, 3; 4, 5, 6];
t.rank() // 2
t.transpose([1, 0]).shape() // [3, 2]
t.sliceAxis(1, 1, 3) // Tensor(shape=[2 2], values=[2, 3, 5, 6])
t.map(fn(x) { x * 2 }) // Tensor(shape=[2 3], values=[2, 4, 6, 8, 10, 12])

let row:Tensor[i64] = [1, 2, 3;];
row.broadcastTo([2, 3]) // Ok([1, 2, 3; 1, 2, 3])
```

Matrix.transpose() retains its no-argument rank-two contract. All three
sequence kinds also accept an explicit full axis permutation; Array accepts
[0] or [-1] and preserves its value. Dynamic Tensor requires explicit axes.
Tensor.transpose(axes) requires a complete permutation, including negative
axes counted from the end. A duplicate or out-of-range axis is a diagnostic.
Matrix and Tensor both support sliceAxis(axis,start,stop), a value operation
that preserves rank and clips signed half-open bounds. Invalid axes are
diagnostics. Empty slices retain shape without retaining the backing buffer.
Small slices (fewer than half the base's logical element slots) copy their
selected values. Larger slices and permutations share immutable storage.

broadcastTo(shape) is explicit and returns Result of the inferred sequence type.
Align trailing dimensions; new leading axes behave as singleton axes.
Each source dimension must match or be 1. Singleton dimensions may expand
to zero; a zero dimension cannot expand to a positive dimension. Rank zero
can broadcast to any valid shape. Invalid dimension, incompatible shape,
overflow and the 1,048,576 logical-element limit return Err. Broadcasting
uses zero strides and does not duplicate backing slots. Element writes
materialize an independent logical snapshot, so updating one broadcast
coordinate does not change another coordinate or the original value.
Tensor.map evaluates every logical element in row-major order (including
broadcast repetitions) and preserves shape; callbacks are not fused or
silently evaluated once per backing slot.

## Numeric operations

```monkey
let t:Tensor[i64] = [1, 2, 3; 4, 5, 6];
t.sum(0) // Tensor(shape=[3], values=[5, 7, 9])
t.min(-1) // Ok(Tensor(shape=[2], values=[1, 4]))
t.max(1); // Ok(Tensor(shape=[2], values=[3, 6]))
[1, 2; 3, 4].matmul([5, 6; 7, 8]) // Ok([19, 22; 43, 50])
let row = [10, 20, 30;].broadcastTo([2, 3])
match row { Ok(x) => t.add(x), Err(e) => err(e) } // Ok(Tensor(shape=[2 3], values=[11, 22, 33, 14, 25, 36]))
```

Array, Matrix and Tensor reductions remove one axis. A known rank yields
the canonical fixed-rank result; a dynamic rank yields dynamic Tensor.
Sum uses a zero of the concrete element type, including empty lanes.
Min/max return Result: Err when an empty lane would need an extremum;
if there are no output lanes, the result is an empty Tensor. Invalid
axes or oversized reduction outputs are diagnostics. Accumulate in
increasing logical axis order; no reassociation or implicit widening.

Matmul contracts the last axis on the left with the penultimate axis
on the right (the only axis for a right vector). All batch axes must
match exactly. Use broadcastTo explicitly to repeat a matrix over batches.
An unequal batch or inner shape, an oversized output or a dynamic scalar
operand returns Err. A known rank-zero operand is a type error.

| Left | Right | Shape inside Ok |
| --- | --- | --- |
| [k] | [k] | [] (rank-zero Tensor) |
| [m,k] | [k] | [m] (Array) |
| [k] | [k,n] | [n] (Array) |
| [...batch,m,k] | [...batch,k,n] | [...batch,m,n] |

A dynamic operand gives a dynamic Tensor result. A known output rank of
two gives a Matrix. Dot products follow increasing inner-axis order.
A zero inner dimension produces typed zero. A zero output dimension
preserves the entire empty shape.

```monkey
[1, 2].matmul([3, 4]); // Ok(Tensor(shape=[], values=[11]))
[1, 2; 3, 4].matmul([5, 6]) // Ok([17, 39])
let a = Tensor.zeros[i64]([2, 3, 4])
let b = Tensor.zeros[i64]([2, 4, 5])
a.matmul(b).isOk() // true
```

Array, Matrix and Tensor add/sub/mul/div perform elementwise arithmetic
on equal shapes. To broadcast, call broadcastTo explicitly before arithmetic.
A shape mismatch or output size limit returns Err. There is no implicit
broadcast, scalar conversion, numeric-width coercion or overloaded operator.
All operations require the same concrete primitive numeric type;
scalar arithmetic failures (including overflow/division by zero) remain
diagnostics rather than Err. Compatibility mode infers numeric type from
the first available element (i64 if all operands are empty). The typed
interpreter carries the checked descriptor for empty numeric inputs.
