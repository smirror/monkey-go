# Explicit interface constraints

```monkey
interface Reader {
    read(self) -> i64
}

fn read<T: Reader>(value: T) {
    value.read()
}

struct Number { value: i64 }

impl Number: Reader {
    read(self) {
        self.value
    }
}

enum Signal { Empty, Value(i64) }

impl Signal: Reader {
    read(self) {
        match self {
            Signal.Empty => 0,
            Signal.Value(n) => n,
        }
    }
}

read(Number { value: 42 }); // 42
read<Signal>(Signal.Value(21)); // 21
```

## Contract and syntax

A top-level interface declares one or more method signatures or names a
[composition](#named-composition) of existing interfaces. Separate entries
with commas, even across lines. A trailing comma is optional after the last
method signature. A composition lists interface names without a trailing comma.

```monkey
interface Pair {
    left(self) -> i64,
    right(self) -> i64
}
```

To migrate older declarations, replace each `;` between signatures with
`,`; replace a trailing `;` with an optional trailing comma or remove it.
An optional statement terminator after the closing `}` is still valid.

Signatures contain an explicit self receiver, named typed parameters and a
result type without a body; for example `scale(self, n: i64) -> i64`. Requirements have closed, exact, eager callable
signatures. Method declarations are nominal: two interfaces that declare
the same signatures are distinct contracts.

A Struct, Enum or defined type implements an interface only after a matching top-level
`impl Type: Interface { ... }` declaration. The implementation block contains
method definitions whose receiver is the declared type. Parameter and result
annotations may be omitted when supplied by the interface signature.
An implementation may reuse already declared instance methods with exact
matching signatures, so `impl Type: Interface {}` can explicitly register
a complete existing method set. All requirements must be fulfilled;
extra method declarations in the block and duplicate implementations are
errors. A type has one instance
method per name; multiple contracts may reuse it but cannot install competing
definitions. A matching method alone never implies conformance.

A standalone method uses `method Type.name(self, ...)`. Inside `interface`
and `impl`, the enclosing declaration supplies its owner, so no method keyword
is necessary. In an `impl` block, `fn read(self)` is also accepted for
`read(self)`. The interface signature itself still starts with `read`.
An [inherent block](member-access.md#choosing-a-receiver) such as
`impl Type { ... }` or `impl<T: Reader> Box<T> { ... }` defines members
without registering a contract.

## Named composition

Give a frequently used combination a name instead of repeating `Reader + Adder`:

```monkey
interface Reader { read(self) -> i64 }
interface Adder { add(self, n: i64) -> i64 }
interface ReadAdder { Reader, Adder }

struct Cell { value: i64 }
impl Cell: ReadAdder {
    read(self) { self.value }
    add(self, n) { self.value + n }
}

fn plusTwo<T: ReadAdder>(x: T) { x.add(2) }
let cell: dyn ReadAdder = Cell { value: 40 }
plusTwo(cell) // 42
cell.read()   // 40
```

`T: ReadAdder` means `T: Reader + Adder`, and `dyn ReadAdder` is the same
value type as `dyn (Reader + Adder)`. The name adds no new conformance
requirement. If `Cell` already implements `Reader` and `Adder` separately,
use it directly. Alternatively, the single `impl` above registers **both**
contracts. Do not register either component twice.

List previously declared interfaces, including other compositions and
qualified names such as `lib.Reader`. Order and repeated references to
the same nominal interface do not matter. Distinct components must not
share a method name, even with identical signatures. To add a method,
declare a separate interface for it and include that interface by name;
a composition cannot mix names and method signatures.

## Generic checking

A quantified parameter may name one or more previously declared interfaces:
`fn read<T: Reader>(value: T)` or `fn transfer<T: Reader + Writer>(value: T)`.
A conjunction requires explicit conformance to every named contract. Bound
order and repetitions do not change quantified identity. Methods from all
bounds are available, but conflicting signatures for one name are rejected. The ordinary [generic signature inference](explicit-generics.md)
rules apply. Call-site type arguments are inferred or given explicitly.

```monkey
interface Reader { read(self) -> i64 }
fn double<T: Reader>(value: T) { value.read() * 2 }
fn compare<A: Reader, B: Reader>(a: A, b: B) { a.read() == b.read() }
fn same<T: Reader>(a: T, b: T) { a.read() == b.read() }
```

Declare separate named parameters when the argument types may differ.
`compare` accepts independently chosen implementing types; `same` requires
a single common type. Explicit type arguments follow the declaration order,
and omitted type arguments are inferred. Use `fn<T: Reader>(T) -> i64`
for a quantified callable annotation. The former anonymous bound spelling
`x: impl Reader` is rejected; migrate to an explicit named binder.
For a [dynamic value](dynamic-interface.md#multiple-contracts), use `dyn Reader`
or `dyn (Reader + Writer)`. Dynamic intersections reject any same-named
method across different interfaces, even when the signatures match. Register
both contracts separately or with a [grouped impl](#named-composition).

Generic bodies are checked using
rigid variables, with only the methods guaranteed by the declared bound.
A rigid parameter with a different interface bound cannot satisfy the
requirement merely because its method set is identical or larger.

Bounds participate in alpha-canonical quantified type identity.
Instantiation and specialization resolve each obligation to a concrete
registered implementation or the same enclosing rigid contract.
The implementation must be visible at the instantiation site; subsequent
declarations cannot retroactively satisfy earlier calls.

## Explicit implementations on builtins

An empty implementation can register a closed built-in type against an
interface declared in the same source unit. The compiler checks every
requirement against the following operations, including the exact return type.
There are no parameters after `self`.

| Receiver | Available requirements |
| --- | --- |
| String | `len(self) -> i64`, `iter(self) -> Iterator<String>` |
| Array&lt;T> | `len(self) -> i64`, `iter(self) -> Iterator<T>` |
| Range | `iter(self) -> Iterator<i64>` |
| HashMap&lt;K, V>, Tuple | `len(self) -> i64` |

```monkey
interface Rows { iter(self) -> Iterator<i64> }
impl [i64]: Rows {}
impl Range: Rows {}

fn firstTwo<T: Rows>(source: T) {
    source.iter().take(2).collect()
}

let runtime: dyn Rows = range(4);
(firstTwo([3, 4, 5]), firstTwo(runtime)) // ([3, 4], [0, 1])
```

`impl [i64]: Rows {}` and `impl Array<i64>: Rows {}` register the same
receiver. A second declaration is an error. This registration does not cover `Array<String>`. A defined type
retains its own identity. A built-in impl cannot add a method, replace one
or bind receiver type parameters. Use a named type for custom behavior.

The module declaring the interface owns the registration. Exporting the
interface carries its built-in implementations through a direct, immutable
root import. Exporting a composition carries those implementations for its
components. A local composition cannot grant ownership of an imported
interface: built-in registration requires all components to be local.
An importer can implement the imported interface on its own nominal types.
Identically shaped interfaces retain distinct identities.

## Choosing a contract

The closed result of `Rows.iter` fixes the element type for generic and
dynamic calls. When the element type varies, pass an `Iterator<T>`
directly. The [iterator factory](iterator.md) lets a user-defined collection
provide one with a normal method.

A two-argument comparison can use the same type parameter for both
arguments of a comparator. For a named type the second argument can also
appear explicitly in the contract.

```monkey
type Score i64
interface Rank { less(self, other: Score) -> Bool }
impl Score: Rank {
    less(self, other) { i64(self) < i64(other) }
}
let scores = [Score(3), Score(1)]
scores.sort(fn(a, b) { a.less(b) }) // [Score(1), Score(3)]
```

This keeps the method signature callable after packing a dynamic value.
An operand of type `Self` would require proof that both hidden types match.
Use multiple bounds for independent requirements. Shared algorithms can
live in ordinary generic functions without an inheritance or default-method
lookup order. Method-local type parameters would require an open set of
specializations at a dynamic call site. All interface requirements remain
closed and eager.

## Execution and limitations

Use `Reader` as a constraint and [`dyn Reader`](dynamic-interface.md) as a value type. Calls invoke
the checked nominal method or the explicitly registered intrinsic.
The receiver and eager arguments are evaluated once in order. Methods
retain lexical captures and value semantics. In a typed REPL, an
implementation is registered only when execution reaches the entire block.

Typed execution (`--types`) is required. Automatic constraint inference,
interface inheritance, generic interfaces, generic requirements, associated
types, default methods and user-defined operators remain unsupported. The checked VM supports local and imported
witnesses and dynamic dispatch. A [typed module](typed-modules.md)
activates exported implementations through a direct root import.

A concrete application can implement a contract, for example
`impl Box<i64>: Reader { read(self) { self.value } }`.
This does not register an implementation for other type arguments.

Public interface contracts can be exported by a checked module and used as
`impl Type: lib.Reader` or `fn f<T: lib.Reader>(x: T)`. See [typed modules](typed-modules.md) for
activation, ownership, and initialization rules.

## Family-wide explicit implementations

```monkey
interface Reader { read(self) -> i64 }
struct Box<T> { value: T }
impl Box: Reader {
    read(self) { 42 }
}
let box = Box { value: "text" }
box.read() // 42
```

A family-wide implementation must satisfy every requirement
for every receiver application satisfying its declared receiver bounds. Receiver parameters can appear under nominal or structural constructors.
A repeated parameter such as `Pair<T,T>` requires the same static type at
both positions. `Pair<i64,Bool>` is disjoint from that pattern, while
`Pair<i64,U>` overlaps at `U=i64`. The checker tests for a finite common
instance and rejects overlaps without choosing a priority. Bounds alone
do not make two patterns disjoint. It may reuse a previously declared
family-wide method if its specialized bound signature exactly matches
the closed interface requirement. Overlapping concrete/family-wide impls
are rejected. Conditional implementations such as `impl<T:Reader>` are supported.
Generic interface requirements remain unsupported. Disjoint partial
receiver implementations may coexist. Exporting the
family makes checked methods and explicit conformance available to
direct typed imports; runtime calls use the original module closure.

### Conditional implementations

```monkey
interface Reader { read(self) -> i64 }
struct Number { value: i64 }
impl Number: Reader { read(self) { self.value } }

struct Box<T> { value: T }
impl<T: Reader> Box<T>: Reader {
    read(self) { self.value.read() }
}

fn read<R: Reader>(x: R) -> i64 { x.read() }
read(Box { value: Number { value: 42 } }) // 42
// read(Box { value: true }) is a type error.
```

A conditional receiver conformance is not evidence that every
application implements the interface. The checker substitutes the actual
type arguments into the receiver bounds and proves each premise using
the explicit impls visible at the call site, recursively for nested
applications. A rigid parameter needs its declared interface bound.
Methods with receiver bounds use the same checks. An impl that reuses a
method must prove the method's receiver premises from its own bounds or
earlier concrete conformance. A later declaration cannot retroactively
justify an earlier call. Module metadata preserves the receiver bounds.
No runtime fallback or structural interface matching is introduced.

Multiple named bounds are supported on function and receiver binders,
including qualified module contracts. Templates of the same method or
contract can coexist when a known constructor or closed type differs
at a corresponding position, including inside nested arguments. Potentially intersecting patterns are rejected,
even if their bounds might be mutually exclusive. There is no specificity
ordering or fallback.

For an unconditional family implementation, `impl Box: Reader { ... }`
inherits `Box`'s declaration parameters. It is equivalent to the explicit
`impl<T> Box<T>: Reader` spelling. Conditional and concrete receiver
implementations retain their existing forms. Standalone `method`
declarations remain the primary syntax for type-specific instance methods.
