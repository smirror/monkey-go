# Higher-rank polymorphism

Use explicit quantified callable types in parameter or result annotations.
For example `fn(f: fn[T](T)->T)->String { f(1); f("text") }` requires f to
work at every permitted type, not merely one type inferred from a caller.
A verified explicit or implicitly generalized identity function satisfies
that requirement; an i64-only function does not.

Quantifiers are lexical, alpha-canonical type descriptors. Each use
instantiates the outermost quantifier with fresh inference variables.
Capture-avoiding substitution preserves nested binders and free outer
variables. Explicit generic definitions use rigid variables; a type variable
cannot escape into an enclosing monomorphic binding. Proven polymorphism
survives immutable aliases, return values and typed higher-order parameters.

The current slice deliberately requires explicit quantified annotations at
higher-rank boundaries and explicit parameter/result annotations on generic
literals. It does not settle the owner's pending decisions about constraint
inference or annotation omission. Different quantified signatures currently
require alpha-equivalence, not a general higher-rank subsumption algorithm.
No implicit generalization of mutable cells or arbitrary effectful expressions.

A quantified parameter may have a named structural interface bound.
Alpha-equivalence includes the required method set. Instantiation and
specialization validate all bounds rather than erasing them. See
[interface constraints](interface-constraints.md).
