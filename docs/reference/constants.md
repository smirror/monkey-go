# Compile-time constants

```monkey
const LIMIT = 6 * 7;
const SCALE: f64 = 2;
const TABLE: Array<f64> = [SCALE, 3];
const GRID = [1, 2; 3, 4];

let mut copy = TABLE;
copy[0] = 42; // TABLE remains [2.0, 3.0]

let calculate = fn() -> i64 {
    const local = LIMIT + 1;
    local
};
```

Const and let use the same lexical namespace and immutable binding
contract. Shadowing is allowed; references resolve by lexical identity,
not spelling. Both top-level and local const declarations are supported.
No const mut or const destructuring. A declaration yields its value, as
with let. A type annotation is optional but the type must be closed when
the initializer is checked.

The allowed subset is scalar literals (including fixed-width numeric and
contextually fitted independent scalar types),
earlier constants (including statically qualified local and imported associated constants), checked unary and binary arithmetic/comparison,
integer bit operations and checked shifts, short-circuit logical operators, single-expression if/else branches,
and Array, Tuple and Matrix literals of constant values. Pure macro
expansions with one expression are accepted after expansion. Statically
resolved type-name conversions to/from independent values are accepted
when the payload belongs to the constant subset.
Other calls (including methods, primitive-only conversions and tagged
constructors), assignments,
loops, general blocks, function/record/hash construction, indexing
and other expressions are not supported in constant expressions. Both
selected and skipped branches are validated for purity; only the selected
branch is evaluated. Forward and self references are rejected by name
resolution; even immutable let bindings are not constant dependencies.

Constant evaluation uses the same checked numeric operators and contextual
literal fitting as normal execution. Integer overflow, division by zero
and nonfinite float results become located type-stage diagnostics.
There is a per-initializer limit of 4096 expression nodes (including
expanded references), nesting depth 128, 64 KiB per string and 1 MiB of
total evaluated string bytes. These limits apply to constant initializers, not general source code.

Analysis-only sessions retain constants after successful checking.
Typed REPL sessions retain only declarations reached during execution,
including when a later expression fails.
Invalid constant expressions reject the entire submission before output
or mutable changes occur. Unchecked interpretation rejects const
declarations rather than evaluating them as ordinary let.

Constant expressions do not support general compile-time function calls.

Narrow numeric constants preserve their checked width, including
binary32 rounding at each operation and narrow integer overflow checks.
Primitive-only conversion calls remain outside the constant expression
subset. Defined construction and immediate-base unwrapping preserve
nominal identity and checked width. No user function or method executes
at compile time. For example:

```monkey
type Count = u8;
const A: Count = 20;
const B = Count(22);
const Total = A + B;
const Raw = u8(Total); // 42
```

Constants may contain defined values in the existing Array,
Tuple and Matrix subset, including wrappers over those constant aggregates. String limits also apply to concatenation of
String-based defined constants.

## Associated constant references

A previously declared local associated constant is usable inside another
constant initializer, through its nominal type, a transparent alias or an
explicit generic family application when the constant is independent of its
owner's parameters. Resolution and type checking still use the ordinary
member rules; only an already folded snapshot is read. Runtime fields, associated functions and forward dependencies are not admitted.
An immutable eager module binding may qualify previously folded public
associated constants, including re-exports and explicit nominal aliases.
The compiler reads a fresh checked snapshot, not a runtime module value.
The same module initialization and declaration-order rules still apply. Both selected and skipped branches are validated, and
expanded references count towards the same resource limits.

```monkey
struct Limits { value: i64 }
impl Limits {
    const BASE: i64 = 40;
    const TOTAL = Limits.BASE + 2;
}
const ANSWER = Limits.TOTAL; // 42
```
### Generic owners

`impl Box` inherits the parameters of `struct Box<T>`. For example,
`const EMPTY:Array<T>=[]` is well typed for every `T`. The compiler folds
one immutable value and specializes its type at each qualified reference.
`const xs=Box<i64>.EMPTY` has type `Array<i64>`. An alias of a concrete
application or an imported family follows the same rule.
`Box.EMPTY` lacks a type argument, and `const BAD:T=1` fails because
the literal cannot inhabit every possible `T`. Neither a function call
nor a runtime type test becomes a permitted initializer.
