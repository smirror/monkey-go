# Named struct patterns

```monkey
struct Point { x:i64, y:i64 }
let p = new Point{x:20,y:22}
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
