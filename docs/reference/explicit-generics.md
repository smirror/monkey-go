# Explicit generic and quantified callable types

```monkey
fn identity[T](x: T) -> T { x }
identity[i64](42);
identity("text");

fn repeat[T](x: T, n: i64) -> T {
    if n == 0 { x } else { repeat[T](x, n - 1) }
}
repeat[String]("text", 3);
```

Explicit type parameters are rigid inside their definitions and fresh at
each use. Same-instantiation recursion is supported; polymorphic recursion
is not. The declared type parameter order is used for explicit calls.
Type-only bracket syntax requires a generic function, while ambiguous
brackets use known callable bindings to distinguish type arguments from
ordinary value indexing.

In `id[i64 | None](x)`, a generic function `id` takes a union type.
For an array `fs`, `fs[i | j](40)` uses the bitwise OR of `i` and `j`
as the index. In unchecked execution, this works like `(fs[i | j])(40)`.
The same rule applies to nested coordinates such as `fs[keys[i,j]](40)`.

Checked array lookups may yield `None`. Handle that case before calling
the selected function. For example, this expression yields 42.

```text
let fs = [fn(x: i64) { x + 1 }, fn(x: i64) { x + 2 }]
let i = 0
let j = 1
match fs[i | j] { None => 0, f => f(40) }
```

## Higher-rank callable types

```monkey
fn identity[T](x: T) -> T { x }
fn use(f: fn[T](T) -> T) -> String {
    f(42);
    f("text")
}
use(identity);

fn make() -> fn[T](T) -> T {
    fn[U](x: U) -> U { x }
}
let f = make();
f(1);
f[String]("text");
```

A quantified callable type can occur inside a parameter, result or
collection type. Equivalent binder renamings are the same type. Proven
polymorphism survives immutable aliases and explicitly typed higher-order
boundaries; a monomorphic callable cannot satisfy a universally quantified
parameter. Explicit generic literals can be passed or returned as values.
Mutable cells do not implicitly generalize, but an explicit quantified
annotation can retain proven polymorphism. Callable result annotations propagate through calls and immutable aliases,
including explicitly instantiated calls. Consequently a returned quantified
function can be called with square-bracket type arguments without repeating
its annotation. If the callable shape is unknown during name resolution,
provide a callable annotation; ordinary indexing keeps its meaning.

Explicit generic definitions may omit parameter or result annotations when
the checked body and explicit annotations determine those types without
unresolved inference variables. Inference may use the declared type
parameters, including enclosing rigid parameters, but does not introduce
additional type parameters or infer a signature from later calls. For example:

```monkey
fn identity[T](x) -> T { x }
fn wrap[T](x: T) { Option.Some(x) }
fn apply[T](f: fn(T) -> T, x) { f(x) }
identity(42); // 42
wrap("text"); // Some(text)
```

Use a parameter annotation when the parameter remains undetermined
(e.g. `fn identity[T](x) { x }` gives no relationship between x and T).
Use a result annotation when inference cannot determine the result,
including ambiguous recursive results and empty collections without a known
element type. Postfix `?` still requires a known Option or Result return type.
Higher-rank and impredicative inference are not automatic. Different quantified signatures require
alpha-equivalence rather than general subsumption. See
[higher-rank types](higher-rank-types.md) and [typed execution](typed-execution.md).

## Explicit interface bounds

Use `fn read[T: Reader](x: T) -> i64` to require a named nominal interface.
The bound is part of the quantified function type. Type arguments may be
inferred or explicit; explicit implementations are checked at instantiation,
including through specialization, callbacks and higher-rank values.
Automatic inference of method constraints is not supported. See
[interface constraints](interface-constraints.md).

Use named type parameters for all interface bounds, including independent
arguments such as `fn compare[A: Reader, B: Reader](a: A, b: B)`.
The old anonymous parameter spelling is not accepted.

A member containing an explicitly generic callable, such as a module export,
can also be specialized with `lib.identity[i64](42)`. Member brackets keep
the type and value-coordinate candidates separate until the receiver has
been checked. The discarded candidate cannot add lexical captures or
produce diagnostics. See [typed modules](typed-modules.md).

## Checked specialization

The typed interpreter generates and caches a specialized executable body
from the checked callable signature, preserving the original closure's
captured cells and identity. This covers explicit and inferred generic
calls, higher-rank arguments, monomorphic callable annotations, callbacks,
and concrete nominal allocation/pattern layouts. Type arguments are not
inferred from runtime payload values. Specializations are session-local
and per closure, with a limit of 1024 distinct signatures per closure.
Same-instantiation recursive calls reuse the cached body; changing the
current explicit type arguments in a recursive call remains a static error.
The VM creates a template with the same lexical captures and precompiles
concrete instances. Calls through higher-rank parameters, returned closures,
mutable quantified cells and imported aliases use the original template
and the checked signature. A REPL submission can add new signatures for
existing functions and new templates for existing calls. A failed
compilation leaves the previous dispatch table intact. Both execution
engines reject excessive type expansion at the same 4,096-node or depth-128
limit used for transparent aliases. Payloads can remain boxed.

```monkey
fn id[T](x:T)->T { x }
fn use(f:fn[U](U)->U)->(i64,Bool) { (f(42), f(true)) }
use(id)
```

[Verification](verification.md#concrete-generic-calls) distinguishes
direct concrete instantiations from calls through unknown function values.
