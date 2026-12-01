# Explicit generic function declarations (#257)

The front-end parses `fn[T, U](x: T, y: U) -> T { x }`. A type parameter
list is nonempty, contains distinct identifier names, and has its own
source-located AST. Macro expansion copies type names, not value substitutions.
Constraint syntax and explicit type arguments at call sites are not included.
