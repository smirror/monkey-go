# Compile-time constants (#263)

```monkey
const LIMIT = 6 * 7;
const SCALE: f64 = 2;
const TABLE: Array[f64] = [SCALE, 3];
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

The allowed subset is scalar (i64, f64, Bool, String, Unit) literals,
earlier constants, checked unary and binary arithmetic/comparison,
short-circuit logical operators, single-expression if/else branches,
and Array, Tuple and Matrix literals of constant values. Pure macro
expansions with one expression are accepted after expansion. Calls
(including methods, conversions and tagged constructors), assignments,
loops, general blocks, function/Ref/record/hash construction, indexing
and other expressions are not supported in this initial slice. Both
selected and skipped branches are validated for purity; only the selected
branch is evaluated. Forward and self references are rejected by name
resolution; even immutable let bindings are not constant dependencies.

Constant evaluation uses the same checked numeric operators and contextual
literal fitting as normal execution. Integer overflow, division by zero
and nonfinite float results become located type-stage diagnostics.
There is a per-initializer limit of 4096 expression nodes (including
expanded references), nesting depth 128, 64 KiB per string and 1 MiB of
total evaluated string bytes. These conservative initial limits prevent
unbounded expansion and allocation; they do not claim to bound the
general language parser or type checker.

Analysis stores private folded literal trees by binding ID. Backends get
copies and materialize values; no runtime object is used as a compile-time
dependency. Analysis-only sessions retain constants after a successful
submission. Typed execution retains only visible executed declarations
using normal REPL reconciliation, including partial runtime failure.
Invalid constant expressions reject the entire submission before output
or mutable changes occur. Unchecked interpretation rejects const
declarations rather than evaluating them as ordinary let.

The interpreter and the existing compiler's supported literal/array
subset consume folded initializers. There are no new VM instructions
or general compile-time function execution in this change.

Narrow numeric constants preserve their checked width, including
binary32 rounding at each operation and narrow integer overflow checks.
Explicit conversion calls remain outside the constant expression subset.
