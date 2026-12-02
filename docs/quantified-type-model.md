# Quantified callable descriptors (#257)

A quantified callable stores an ordered list of bound type variables and a
callable body. Its structural identity is alpha-canonical: binder spelling
does not affect type identity, but free variables, parameter positions and
lazy evaluation modes do. This is an internal representation, not yet
source syntax for higher-rank annotations.

Free-variable collection excludes lexical binders. Instantiation replaces
only the outermost quantifier with fresh inference variables. Simultaneous
substitution avoids capture, and the solver never specializes a bound
variable using a substitution from outside its quantifier. Unification
of different quantified signatures remains conservative (alpha-equivalence
only). Mutable collection invariance remains unchanged.

This foundation does not implement decisions 4 or 5, general
higher-rank subsumption, or implicit impredicative inference. The next
checker slice can use quantified values at explicitly typed boundaries.
