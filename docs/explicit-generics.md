# Explicit generic function declarations (#257)

The front-end parses `fn[T, U](x: T, y: U) -> T { x }`. A type parameter
list is nonempty, contains distinct identifier names, and has its own
source-located AST. Macro expansion copies type names, not value substitutions.
Constraint syntax remains provisional; explicit type argument calls use
square brackets as described below.

## Checked declarations

The first checked subset requires a direct immutable let with parameter and
result annotations:

```monkey
let identity = fn[T](x: T) -> T { x };
identity(42);
identity("text");

let repeat = fn[T](x: T, n: i64) -> T {
    if (n == 0) { x } else { repeat(x, n - 1) }
};
repeat("text", 3);

let empty = fn[T]() -> Array[T] { [] };
let values: Array[i64] = empty();
```

Type names are lexically scoped, distinct from value names, and may be
shadowed by a nested explicit declaration with a fresh identity. Builtin
type names cannot be declared as type parameters. Every parameter must
occur in the function signature; a result-only parameter can be inferred
from an expected result type. Macro expansion preserves the declared names
and source spans without substituting value arguments into type syntax.

Explicit type parameters are rigid while checking the definition: a
generic function must be valid for every instantiation, not just the first
call. An inner ordinary function cannot generalize an enclosing explicit
type parameter. Constraints may not specialize an enclosing inferred
binding to an inner rigid parameter (skolem escape). Raw declaration
types are not first-class polymorphic values outside their declaration
scope; reads instantiate the binding normally. A named recursive call uses the same provisional signature
and type parameters (monomorphic recursion). After checking, the declared
variables are recorded as the binding's scheme; each use instantiates them
fresh. Type variables are displayed by source name inside the definition,
but their internal IDs remain distinct.

Unconstrained arithmetic on a type parameter is rejected. Operator
constraint inference and broader annotation omission are provisional
decisions 4/5, on hold for grammar discussion. Polymorphic recursion, first-class quantified function values and mutable
generic bindings are separate implementation stages. Existing implicit inference is unchanged. The unchecked
interpreter rejects explicit generic declarations; typed execution is available through
#259.


## Explicit type argument calls

`identity[i64](42)`, `repeat[String]("text", 3)`, and `empty[i64]()` use the
declaration's type parameter order. Nested constructors, unions, and callable
types may be arguments. Named known function bindings select type application
during lexical resolution; other valid value indices retain their meaning.
The parser preserves both alternatives when a bracketed operand can be
parsed as a type or an ordinary expression. A type-only bracket requires an
explicit generic declaration. Inferred-only generic signatures have no
source-declared type parameter order. A recursive call may explicitly pass
its current type parameters but may not change the instantiation.
