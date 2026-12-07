# Quantified callable descriptors

A quantified callable stores an ordered list of bound type variables and a
callable body. Its structural identity is alpha-canonical: binder spelling
does not affect type identity, but free variables, parameter positions and
lazy evaluation modes do. This is the internal representation of [quantified callable types](../../docs/reference/higher-rank-types.md).

Free-variable collection excludes lexical binders. Instantiation replaces
only the outermost quantifier with fresh inference variables. Simultaneous
substitution avoids capture, and the solver never specializes a bound
variable using a substitution from outside its quantifier. Unification
of different quantified signatures remains conservative (alpha-equivalence
only). Mutable collection invariance remains unchanged.

General higher-rank subsumption and implicit impredicative inference are not supported.

Generic nominal applications store their immutable declaration family and
invariant arguments. Reapplying a family during substitution or unification
preserves nominal identity and substitutes field/variant types; it must not
allocate a fresh declaration identity. Runtime allocation requires a closed
application until the interpreter has reified type argument support.
