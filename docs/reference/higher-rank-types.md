# Higher-rank polymorphism

Use explicit quantified callable types in parameter or result annotations.
For example `fn(f: fn[T](T)->T)->String { f(1); f("text") }` requires f to
work at every permitted type, not merely one type inferred from a caller.
A verified explicit or implicitly generalized identity function satisfies
that requirement; an i64-only function does not.

Quantified types use lexical type parameters. Renaming a bound type
parameter does not change the type. Each call independently instantiates
its type parameters. Polymorphic callables can be passed to annotated
higher-order functions, returned, and bound to immutable aliases.

Generic literals require explicit parameter annotations. A result annotation
is optional when the body determines its type.
Higher-rank boundaries require explicit quantified annotations. Mutable
bindings are not implicitly generalized. Quantified signatures must be
alpha-equivalent; general higher-rank subsumption is not supported.

See [explicit generics](explicit-generics.md) for complete examples.

A quantified parameter may have a named nominal interface bound,
for example `fn[T: Reader](T) -> i64`. Alpha-equivalence includes the
declared interface identity. Instantiation and specialization validate all
bounds. See [interface constraints](interface-constraints.md).
