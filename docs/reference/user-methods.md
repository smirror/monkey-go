# User-defined methods

```monkey
type Point = struct { x: i64, y: i64 }

method Point.sum(self) {
    self.x + self.y
}

method Point.move(mut self, dx: i64, dy: i64) -> Point {
    self.x += dx;
    self.y += dy;
    self
}

let p = new Point { x: 1, y: 2 };
let q = p.move(3, 4);
p.sum(); // 3
q.sum(); // 10
```

A direct top-level declaration `method Type.name(self, ...)` attaches
an operation to a previously declared nominal Struct or Enum. It reuses
the callable header and body. The old qualified `fn` syntax is accepted for compatibility.
The first parameter must be `self` or `mut self`, with its type
inferred from the qualifier. Other parameters and the return value use
ordinary annotation/inference rules; the resulting signature must be
closed at declaration time. Method arguments are eager. Generic methods and associated functions
are not supported.

The method belongs to the nominal declaration, not its spelling:
type aliases share the method set. Duplicate declarations and a method
name colliding with a field of the same type are diagnostics. Different
nominal types can have methods with the same name. Builtin operations
on other receiver types remain unchanged. Method declarations are ordered:
earlier methods and explicitly typed recursion can be used in a body;
forward references and mutual recursion across declarations are not supported.

Only instance calls expose methods: `p.sum()`, not `sum(p)` or
`Point.sum(p)`. A method is not a first-class bound function. The receiver is evaluated once before the eager arguments. A method captures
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

A declaration evaluates to Unit. A failed static check installs no methods.
In the typed REPL, a method becomes available when execution reaches its
declaration. Methods require typed execution.

Nominal user methods can satisfy [explicit interface constraints](interface-constraints.md)
when registered in an `impl Type: Interface { ... }` block, using
`name(self, ...) { ... }` without the redundant method keyword. A method can also
be defined directly inside the block, with types supplied by its contract. A generic body may call
the methods required by its declared interface bound. The same method
call and value-receiver semantics apply.

Concrete generic applications may be receivers, for example
`method Box[i64].get(self) { self.value }`. Different applications have
separate method sets; a generic receiver declaration is not yet supported.
