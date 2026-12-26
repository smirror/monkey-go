# Named types and aliases

```monkey
alias UserId = i64;
alias Entry = Tuple<UserId, String>;
alias Identity = fn<T>(T) -> T;
let id: UserId = 42;
let entry: Entry = (id, "text");
let f: Identity = fn<U>(x: U) -> U { x };
f<UserId>(entry[0]);
```

`alias Name = Type` declares a transparent type alias. It preserves the
target's identity and accepts closed types, including callable and nominal
types, or an explicitly parameterized transparent alias. `type Name = Base` instead declares an independent nominal type.
Both keywords are contextual; ordinary value bindings and `type(value)`
retain their existing meaning.

**Migration:** older code used `type Name = Type` to declare an alias.
Replace that spelling with `alias Name = Type` to preserve the original
identity and behavior. Do not change a transparent alias into a nominal
type by accident.

Only direct top-level declarations are supported, with no redefinition,
reserved-type collisions, or recursive transparent alias dependencies. Forward aliases are allowed within nominal declaration groups. A
generic parameter cannot shadow an already declared type name. Invalid targets are diagnosed during checking.
No runtime bindings are installed. A declaration yields Unit when
executed after checked lowering. Like macros, type names commit with a
successful whole submission before runtime evaluation, so a later
runtime error does not roll them back; a failed check commits nothing.
Unchecked execution rejects type declarations.


## Collection and Option type shorthand

```monkey
let numbers: [i64] = [1, 2, 3]
let matrix: [i64;] = [1, 2; 3, 4]
let users: {String: i64} = {"alice": 42}
let point: (i64, i64) = (10, 20)
let name: String? = none()
alias Groups = {String: [i64?]}
fn lookup<T>(value: T?) -> T? { value }
```

The short forms are exactly the existing Array, Matrix, HashMap, Tuple and
Option types. `[T;]` is `Matrix<T>`, distinct from `[[T]]`; `[T; N]` is not
supported. Long spellings remain accepted and are used in canonical diagnostics
and AST rendering. In type positions, `(T)` is grouping, `(T,)` is a
one-element tuple, `()` is Unit, and `T??` is `Option<Option<T>>`.
`(A | B)?` applies Option to the union; `A? | B` is a union of Option&lt;A>
and B. `fn()->T?` returns Option&lt;T>, whereas `(fn()->T)?` is an Option
of a function. The postfix question mark in an executable expression still
propagates Option/Result failure. Array indexing and HashMap semantics,
generic binders, and all type checking rules are unchanged.

## Fixed-rank Tensor spelling

`Tensor<T, N>` accepts integer literal ranks from 0 through 64.
Ranks 1 and 2 are equivalent to `Array<T>` and `Matrix<T>` respectively.
An annotation of type `Tensor<T>` can erase the fixed rank.
See [dense tensors](dense-tensor.md) for rank checks and shape inference.

## Independent types

```monkey
type UserId = i64
type OrderId = i64
alias Id = UserId
let a: UserId = 1
let b = Id(2)
a + b // UserId(3)
a + 1 // UserId(2)
a == 1 // true (the literal fits UserId)
i64(a) // 1
```

Each `type` declaration creates a distinct closed identity. Supported bases
are implemented primitive integer and float types, String, Bool, aliases of
these, and previously declared independent types. Closed aggregate, tagged,
union, nominal, callable, Range, Iterator and dynamic interface bases
are also supported. Unit, None, Never, open types and module namespace
values cannot be direct bases. An alias preserves the target identity.

The basic arithmetic and ordering operations follow the base's checked
rules; results retain the defined type, and comparisons yield Bool.
Numeric, String and Bool literals may fit the appropriate scalar base in a
contextual defined-type position. String-based types support concatenation
and equality. Bool-based types support equality; explicitly unwrap to Bool
for conditions, logical operators and negation. No truthiness conversion
from arbitrary values to Bool is introduced.
Nonliteral values require explicit conversion to/from the immediate base;
other widths and multiple nominal layers require separate explicit steps.
For example:

```monkey
type Email = String;
type VerifiedEmail = Email;
let e: VerifiedEmail = "user@example.org";
String(Email(e)); // user@example.org
```

A computed String cannot be passed directly to VerifiedEmail without first
constructing Email. A contextual literal can fit every scalar layer.
Direct comparison/arithmetic of different defined types or defined and
primitive operands is rejected. A contextually fitted literal is not a
primitive operand. Ordinary aggregate equality still uses structural
comparison and distinct identities compare unequal inside aggregates.

```monkey
type UserId = i64
type OrderId = i64
method UserId.next(self) -> UserId { self + 1 }
let h = {1: "integer", UserId(1): "user", OrderId(1): "order"}
h.len() // 3
h[UserId(1)] // user
```

User-defined methods belong to the declared nominal identity, not to the
base. Integer-, String- and Bool-based defined keys preserve nominal
identity, including chained types. Within each primitive kind, primitive
keys precede defined keys, then declaration identity and exact underlying
value determine canonical ordering. Defined floating-point keys are not hashable. `type(value)`
reports DEFINED; display includes the name and base value. This boxed
representation is an implementation choice, not a public ABI.

Typed execution is required. Defined values are supported in the
[constant expression subset](constants.md) when their payload belongs to
that subset. The VM shares the same conversion and equality rules for its
supported values. See [verification](verification.md) for the precise SMT
subset. A module may export the type and callers may use
`lib.UserId(42)` or a local alias to name it; ordinary method
export/activation rules apply. Numeric defined types also support the
recoverable `T.parse(text)` member, including chained numeric bases.

### Composite and callable bases

```monkey
alias Raw = Array<i64>;
type Scores = Raw;
let scores = Scores([10, 20]);
let mut copy = Raw(scores);
copy[0] = 99;
Raw(scores); // [10, 20]

alias Handler = fn(i64) -> i64;
type Job = Handler;
let job = Job(fn(x) { x + 1 });
Handler(job)(41); // 42
```

A named composite or callable is an opaque nominal wrapper, not a
subtype of its base. Use an explicit type-name conversion to construct
or unwrap it. Name structural bases with a transparent alias when a
conversion target is needed. Wrap values assignable to the immediate
base (including ordinary Option/Result and union widening); unwrapping
returns exactly the immediate base. Array and HashMap remain invariant.
No base-to-base aggregate cast, implicit unwrap, automatic inheritance of
base methods, or direct field/index/call syntax on a wrapped base is
introduced. An independent type may declare its own methods and impls.

Matching Array, Matrix, Tuple, HashMap, record and function literal syntax
inside the explicit constructor receives the immediate base as context.
An aggregate or function value outside that constructor is not implicitly
wrapped. Structural equality of two values of the same defined type
compares their payloads under existing equality rules. Closures retain their identity. Aggregate and union wrappers are not hashable,
even if a particular union payload is hashable. Conversion does not copy
the base buffer or closure. Updates to an unwrapped collection preserve the
original snapshot. An unwrapped closure still shares its captured bindings.

## Nominal structs

```monkey
struct Point { x: f64, y: f64 }
let p = Point { y: 2, x: 1 };
p.x;
alias Position = Point;
let q: Position = Point { x: 1.0, y: 2.0 };
p == q;
```

A struct declaration creates a nominal identity and an ordered field layout.
Two separately declared structs with identical field types are not assignable
to each other and compare unequal. A type alias preserves the original
identity. Fields may use previously declared types and declared generic parameters.
Empty structs, nested fields and explicit callable field types are supported.
Non-generic recursive and forward-referenced structs are supported within
a nominal declaration group (see below). Structural record subtyping is not supported;
see [user-defined methods](user-methods.md) for methods. Direct top-level declarations only.

The `new` record-construction prefix is no longer accepted. `new` remains
an ordinary identifier and `struct` is contextual. The control-header rule
below avoids ambiguity with if/match/loop bodies. Initializers must name each declared
field exactly once. They evaluate in written order but values are stored
in declaration order. A field access has the declared type, not an
optional lookup; missing fields are static errors. Unchecked construction
is rejected. Record values compare structurally within the same nominal
type, are not hash keys, and have no direct in-place mutation API. type reports
RECORD.

A callable-valued field can be called normally; when lexical resolution
needs to know its evaluation mode or explicit type arguments, bind it with
an explicit callable annotation.

## Recursive nominal types

Top-level struct, enum and transparent alias declarations form a forward
group when the group contains at least one nominal declaration. Identities
are reserved before aliases and field/variant types are resolved. Complex
closed aliases can reference other aliases and later nominal identities;
alias dependencies are resolved in dependency order, and alias-only cycles
are rejected. A group may use types from previously imported modules, and
a module may export a nominal type defined through such a group.
Independent type declarations, interfaces, methods and impls delimit
groups. A direct immutable unannotated literal import may occur inside
a nominal group. Its checked namespace descriptor is available to type
declarations before runtime initialization. A missing type qualifier in a
group declaration may resolve to a unique later direct import in that group.
Already visible lexical bindings take precedence; ambiguous later imports
are rejected. Value bindings and interface conformance activation are never
hoisted, and ordinary statements execute in written order. Alias-only
declaration sequences retain sequential rules. Cyclic module imports and
mutually recursive layouts across independently checked modules remain
unsupported.

```monkey
struct Root { child: Option<Branch<i64>> }
struct Branch<T> { value: T, parent: Option<Root> }
let root = Root {
    child: some(Branch { value: 42, parent: none() })
}
```

A closed declaration can refer to a fixed generic instantiation. A
generic declaration may refer back to a closed declaration without
carrying its binders along that edge. Type arguments can be rearranged,
duplicated, replaced with fixed types, or transformed along a path that
does not feed the transformed argument back into itself. The checker
rejects growing parameter cycles before layout expansion.

```monkey
enum List { Nil, Cons(i64, List) }

fn sum(xs: List) -> i64 {
    match xs {
        List.Nil => 0,
        List.Cons(x, tail) => x + sum(tail),
    }
}

sum(List.Cons(20, List.Cons(22, List.Nil))) // 42
```

A recursive aggregate has value semantics.
The runtime already represents records and enum payloads as boxed values,
so it need not expose a pointer or Box type. Constructors only store finite
values. The checker computes a least fixed point of finite-value
constructibility across the group: a struct needs every field, an enum
needs at least one constructible variant, and a tuple needs every position.
None, an empty Array/HashMap and a terminal variant can terminate recursion.
Empty Matrix and Tensor shapes can also terminate recursion.

```monkey
struct Tree { value: i64, children: Array<Tree> }
struct A { b: B }
struct B { a: Option<A> }

let leaf = Tree { value: 42, children: [] }
let x = A { b: B { a: none() } }
```

A mandatory recursive cycle without a finite construction is a static
error, including `struct Bad { next: Bad }`, mutual mandatory products,
and `enum Bad { Again(Bad) }`. Rejected groups do not publish partial
types into a typed REPL session.

Pattern coverage expands recursive enum domains only when a finite nested
pattern inspects them. Bindings and wildcards cover the entire remaining
domain without infinite expansion. The VM retains the checked nominal
layout. [SMT verification](verification.md#recursive-nominal-layout-boundary)
supports direct and mutual recursion through product and sum types.

## Generic nominal types

```monkey
struct Box<T> { value: T }
struct Pair<A, B> { first: A, second: B }

let a = Box<i64> { value: 42 };
let b = Box { value: "text" };
let c: Box<u8> = Box { value: 255 };

fn get<T>(box: Box<T>) {
    box.value
}

get(a); // 42
get(b); // text
```

Generic Struct and Enum declarations have an immutable declaration identity.
Every argument participates in the applied type's identity, even when unused.
Applications are invariant; `Box<i64>` and `Box<u8>` are distinct types.
Type annotations require all type arguments. Constructors can infer arguments
from initializers/payloads or an expected application of the same declaration.
If inference cannot determine the concrete runtime layout, an annotation is
required. A closed type alias preserves the application identity.

Generic functions can consume values of `Box<T>`, including reading and
updating their fields under the ordinary value rules. Generic functions can
also construct nominal applications using their type parameters. Checked
callable signatures instantiate concrete layouts before execution; no
runtime inference from payload values is needed.

```monkey
struct Box<T> { value: T }
fn wrap<T>(x: T) -> Box<T> { Box<T> { value: x } }
wrap(42).value; // 42
wrap("text").value; // text
```

Concrete and family-wide receivers may have methods and explicit interface
implementations. Generic receiver binders are separate from method binders;
[User-defined methods](user-methods.md) may specialize disjoint receiver
patterns. Bounded nominal parameters and growing recursive applications
are not supported. A non-generic recursive type can refer through an already
declared generic family.

## Field updates

```monkey
struct Point { x: i64, y: i64 }
let a = Point { x: 1, y: 2 };
let mut b = a;
b.x += 41;
a.x; // 1
b.x; // 42
```

A field assignment requires a mutable root binding. Field and index steps
may be mixed; e.g. `items[0].position.x = 42` and `p.values[0] += 1`.
The declared field type is invariant. Only the changed path is rebuilt;
the original record and existing aliases remain unchanged. No new fields,
mutation of a temporary receiver or implicit
row assignment are introduced. See [value updates](value-updates.md).

## Nominal enums

Closed nominal enums share the type namespace and declaration-order rules
with structs. Type aliases preserve enum identity and may qualify variants.
See [enum types](enum-types.md) for construction and pattern matching.

A type name may qualify an available type member with a dot. Type names
are not first-class values, and an expression such as `E.A` is ambiguous
if E is both a visible value and a type name. A pattern such as `E.A`
has a type qualifier, since value-member access is not a pattern.
See [member access](member-access.md).

## Module-qualified types

A typed module may export a concrete type or generic nominal family. Use
`lib.Point`, `lib.Box<i64>` in annotations, and `lib.Point { ... }` in
construction. A local alias `alias Point = lib.Point` preserves nominal
identity. See [typed modules](typed-modules.md) for visibility and the
static-only export contract.

## Recursive generic declarations

```monkey
enum List<T> { Nil, Cons(T, List<T>) }

fn length<T>(xs: List<T>) -> i64 {
    match xs {
        List<T>.Nil => 0,
        List<T>.Cons(_, tail) => 1 + length(tail),
    }
}

length(List.Cons(20, List.Cons(22, List<i64>.Nil))) // 2

struct Node<T> { value: T, next: Option<Node<T>> }
struct A<T> { b: B<T> }
struct B<U> { a: Option<A<U>> }
```

Generic struct and enum declarations reserve their family identities
together with closed declarations in the same group. They may refer
forward within the group and form mutually recursive families. Acyclic
generic applications keep the ordinary type argument rules. The same
forward declaration group boundaries described above apply.

```monkey
enum Alternating<X, Y> {
    End(X),
    Next(X, Alternating<Y, X>)
}
struct Fixed<T> { value: T, next: Option<Fixed<i64>> }
struct A<T> { next: Option<B<Array<T>>> }
struct B<U> { next: Option<A<i64>> }
```

The checker builds a dependency graph between type parameters. A direct
parameter use does not grow the type; a use inside another type
constructor is conservatively treated as growth. A closed argument
resets the dependency. A cycle containing a growing edge is rejected
before expanding layouts (for example, `Node<Array<T>>` on a recursive
path back to Node&lt;T>). Permutations, projections, duplication and fixed
arguments do not inherently cause growth. The check is conservative:
some normalizing constructions that would reach a fixed point are still
rejected. Finite recursive validation also has an explicit limit of
8192 distinct reachable type descriptors and 65536 bytes per type
identity to bound pathological but finite application graphs.
This changes nominal layouts, not the separate same-instantiation
restriction for recursive function and method calls.
The finite-value check treats generic parameters as inhabited abstract
types. Mandatory cycles with no finite construction are rejected, even
when hidden inside tuples or another generic family. Explicit
Never applications can still denote empty types.

Type identity contains only the family and arguments, not an infinitely
expanded structural layout. Layout substitution is lazy and cached for
each descriptor. Ordinary value semantics apply. Recursive enum coverage expands only the portions
inspected by a finite pattern. Generic functions and methods specialize
these layouts through their checked callable signatures. The same
[recursive layout boundary](verification.md#recursive-nominal-layout-boundary)
applies to non-generic and closed generic instances.

## Record literal spelling

Use `Point { x: 1, y: 2 }` for construction, with the opening brace on the
same line as the type qualifier. The type may be generic or module-qualified.
The literal uses the same field checking, nominal identity and value semantics
as the former `new Point { ... }` spelling, which is now rejected.
In an unparenthesized `if`, `while`, `for` or `match` header, braces delimit
its body. Parenthesize a record literal there (e.g. `match (Point { x: 1, y: 2 }) { ... }`),
or use it inside an already delimited argument list. Empty records follow the
same rule. A type name is still not a runtime value.

## Generic transparent aliases

```monkey
alias StringMap<T> = HashMap<String, T>;
alias ParseResult<T> = Result<T, String>;
alias Pair<A,B> = Tuple<A,B>;
let users: StringMap<i64> = {"alice": 42};
fn wrap<T>(x:T) -> Pair<T,Bool> { (x,true) }
```

A generic alias is a transparent checked type template, not a new nominal
family or runtime value. Type applications require exactly the declared
number of arguments. Parameters use the ordinary type namespace and rigid
binder rules. No new interface-bound aliases or generic independent `type`
declarations are introduced. Generic keys of HashMap still obey the existing
hashability rule. Alias expansion is bounded (4096 descriptor nodes, depth
128) before substitution; aliases cannot recursively expand themselves.
Forward alias dependencies inside nominal groups retain their existing cycle
checks. The first implementation supports local declarations and REPL,
annotations, callable type aliases, and explicit record construction/patterns.
Modules can export a generic alias or a closed application. An imported
alias uses the same explicit type arguments and expansion limits as a local
alias. Associated operations require explicit alias arguments, as in
[`Wrapped<i64>.of(42)`](member-access.md). `Wrapped.of(42)` cannot infer
the alias arguments. The compiler and verifier see expanded
existing types, with no separate runtime representation or new opcodes.
