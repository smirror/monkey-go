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
