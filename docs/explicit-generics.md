# Explicit generic and quantified callable types

The front-end accepts `fn[T, U](x: T, y: U) -> T { x }` and a quantified
callable type `fn[T](T) -> T`. Type parameters belong to the lexical type
namespace and are rigid while checking the definition. The parameters and
result of explicit generic literals are still annotated: annotation omission
and constraint inference are on hold for a grammar discussion.

```monkey
let identity = fn[T](x: T) -> T { x };
identity(42);
identity[String]("text");

let repeat = fn[T](x: T, n: i64) -> T {
    if (n == 0) { x } else { repeat[T](x, n - 1) }
};
repeat[String]("text", 3);
```

Explicit calls use the declared parameter order. Nested and union arguments
are accepted. The parser retains the value-index alternative when possible.
A known callable binding selects type arguments during name resolution;
ordinary value indexing is unchanged. Inferred-only schemes do not have a
source-declared type argument order. Polymorphic recursion is not introduced.

## Higher-rank values

```monkey
let use = fn(f: fn[T](T) -> T) -> Array[i64 | String] {
    [f(1), f("text")]
};
use(identity);

let make = fn() -> fn[T](T) -> T {
    fn[U](x: U) -> U { x }
};
let f = make();
f(1);
f("text");
```

Quantified callable types may occur inside parameter and result types and
collection descriptors. Type identity is alpha-equivalent; lazy argument
modes are part of identity. At each call, only the outer quantifier is
instantiated, with fresh variables. Substitution is capture avoiding.
A monomorphic callable cannot satisfy a universally quantified parameter.
Explicit generic literals are first-class values, and safe immutable
function aliases retain proven polymorphism. Mutable function declarations
are not automatically generalized; an explicit quantified annotation can
represent a mutable cell holding a universally typed callable.

This is an annotation-directed higher-rank implementation, not automatic
higher-rank/impredicative inference. Where the context demands a monomorphic
callable, a proven quantified value can be instantiated. General subsumption
between different quantified signatures, arbitrary higher-order inference,
operator constraints and annotation omission remain separate work.
Typed execution erases checked annotations and uses the existing closure
representation. The unchecked interpreter rejects generic declarations.
