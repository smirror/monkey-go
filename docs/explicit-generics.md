# Explicit generic and quantified callable types

```monkey
let identity = fn[T](x: T) -> T { x };
identity[i64](42);
identity("text");

let repeat = fn[T](x: T, n: i64) -> T {
    if (n == 0) { x } else { repeat[T](x, n - 1) }
};
repeat[String]("text", 3);
```

Explicit type parameters are rigid inside their definitions and fresh at
each use. Same-instantiation recursion is supported; polymorphic recursion
is not. The declared type parameter order is used for explicit calls.
Type-only bracket syntax requires a generic function, while ambiguous
brackets use known callable bindings to distinguish type arguments from
ordinary value indexing.

## Higher-rank callable types

```monkey
let use = fn(f: fn[T](T) -> T) -> String {
    f(42);
    f("text")
};
use(identity);

let make = fn() -> fn[T](T) -> T {
    fn[U](x: U) -> U { x }
};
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

Explicit generic definitions still require parameter and result annotations.
Constraint inference and broader annotation omission (decisions 4/5) remain
provisional. This slice is annotation-directed, not automatic higher-rank
or impredicative inference. Different quantified signatures require
alpha-equivalence rather than general subsumption. See
[higher-rank types](higher-rank-types.md) and [typed execution](typed-execution.md).

Named structural interface bounds are available as `fn[T: Reader](x:T)->i64`.
The bound is part of quantified type identity. Type arguments may be inferred
or explicit; required methods are checked at instantiation, including through
specialization, callbacks and higher-rank values. Automatic inference of the
required method set from an unconstrained body remains deferred. See
[interface constraints](interface-constraints.md).
