# Explicit generic function declarations (#257)

The front-end parses `fn[T, U](x: T, y: U) -> T { x }`. A type parameter
list is nonempty, contains distinct identifier names, and has its own
source-located AST. Macro expansion copies type names, not value substitutions.
Constraint syntax remains on hold. Declared generic parameters can be
supplied explicitly with square brackets at named call sites.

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

Explicit calls such as identity[i64](42), repeat[String]("text", 3) and
empty[i64]() use the declared parameter order. Both nested and union
type arguments are accepted. The parser retains the value-index alternative
when possible. A known immutable function binding selects type arguments
during name resolution; otherwise a valid value index keeps its meaning.
Type-only syntax with no value alternative requires a generic function.
Recursive calls may explicitly pass their current rigid parameters but
cannot change the instantiation. Inferred-only schemes do not yet have a
source-declared type parameter order.

Unconstrained arithmetic on a type parameter is rejected. Operator
constraints and partially annotated explicit declarations are on hold.
Polymorphic recursion, higher-rank generic values and mutable generic
bindings require additional type-system work. Existing implicit inference is unchanged. The unchecked
interpreter rejects explicit generic declarations; typed execution remains
#259.
