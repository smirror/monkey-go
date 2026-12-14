# Named struct patterns

```monkey
struct Point { x:i64, y:i64 }
let p = Point{x:20,y:22}
let Point{x,y} = p
match p { Point{x:0,y:n} => n, Point{x,y} => x+y }
```

Field order is independent of declaration order. Omitted fields are
wildcards. Shorthand fields bind the same name; explicit field patterns
can rename bindings, match literals, or nest tuple, tag and struct patterns.
The exact nominal type is required, including generic type arguments.
Duplicate field names and binders are errors. Let destructuring accepts
only irrefutable patterns; runtime installation is atomic. Match guards
do not cover unmatched regions. The SMT subset supports named fields of closed supported nominal layouts,
including nested patterns, union alternatives and immutable destructuring.
Mutable destructuring, shared-state effects/control transfers in guards, recursive layouts and unsupported
field types remain explicit verification boundaries.

An irrefutable struct binding may also be used in for-in:

```monkey
struct Point { x: i64, y: i64 }
let mut total = 0
for Point { x, y } in [Point { x: 20, y: 22 }] {
    total += x + y
}
total // 42
```

The pattern's nominal type and fields are checked against the element type.
Each iteration binds fresh leaves; `for mut Point { x, y }` permits local
updates without modifying the original record. The same nested and wildcard
patterns as let are supported. Refutable patterns are rejected.

## Execution engines

The checked VM supports concrete nominal record construction, field reads,
structural equality and irrefutable struct patterns in let and Array for-in.
Initializers keep source evaluation order; storage uses checked layout order.
Generic records use the concrete checked layout. Field-only updates (including nested and compound updates) preserve value
semantics and evaluate the RHS after capturing the old path. Indexed/mixed
updates, user-defined methods, match expressions, module values and native JIT are not supported by
this VM subset.
