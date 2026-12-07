# User-defined methods (#268)

```monkey
struct Point { x: i64, y: i64 }

fn Point.sum(self) {
    self.x + self.y
}

fn Point.move(mut self, dx: i64, dy: i64) -> Point {
    self.x += dx;
    self.y += dy;
    self
}

let p = new Point { x: 1, y: 2 };
let q = p.move(3, 4);
p.sum(); // 3
q.sum(); // 10
```

A direct top-level declaration `fn Type.method(self, ...)` attaches
an operation to a previously declared nominal Struct or Enum. It reuses
the callable header and body; there is no impl block or class syntax.
The first parameter must be `self` or `mut self`, with its type
inferred from the qualifier. Other parameters and the return value use
ordinary annotation/inference rules; the resulting signature must be
closed at declaration time. Method arguments are eager in this initial
slice. Generic methods and associated functions are deferred.

The method belongs to the nominal declaration, not its spelling:
type aliases share the method set. Duplicate declarations and a method
name colliding with a field of the same type are diagnostics. Different
nominal types can have methods with the same name. Builtin operations
on other receiver types remain unchanged. Method declarations are ordered:
earlier methods and explicitly typed recursion can be used in a body;
forward references and mutual recursion across declarations are deferred.

Only instance calls expose methods: `p.sum()`, not `sum(p)` or
`Point.sum(p)`. A method is not a first-class bound function. The
semantic resolver retains visible method closure candidates and the
type checker chooses the exact binding by receiver identity. A user
method is lowered to a call of an unspellable private lexical closure,
with the receiver evaluated once before the eager arguments. It captures
ordinary lexical bindings at declaration time, including shared mutable
cells. Callable record fields retain their existing semantics; if a
field has lazy parameters and shares a visible eager method name, read
it into a binding before calling it, as for intrinsic method names.

`self` is an immutable value binding by default. `mut self` permits
the existing non-destructive field/subscript assignments on its local
binding. It does not modify the caller's binding, even when the caller
uses let mut. Return the updated value and assign it explicitly:

```monkey
let mut p = new Point { x: 1, y: 2 };
p = p.move(3, 4);
```

Explicit Ref values inside the receiver retain their shared identity;
calling write() on such a Ref is an intentional shared effect, not an
implicit receiver update. No automatic reference receiver, write-back,
inheritance, overload search or new ownership model is introduced.

A declaration evaluates to Unit and installs the private closure only
when execution reaches it. Static-check failure commits nothing; typed
REPL reconciliation removes unexecuted method bindings after a runtime
failure. Methods are not yet available in unchecked execution or VM.
The checked semantic IR preserves selected method binding IDs for a
future compiler. No VM instructions are added.

Nominal user methods can satisfy [structural interface constraints](interface-constraints.md)
without an explicit implementation declaration. Concrete calls retain their
existing resolved binding; a generic body may use a statically checked
constraint call dispatched through the executed nominal method registry.
