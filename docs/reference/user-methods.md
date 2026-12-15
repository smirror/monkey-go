# User-defined methods

```monkey
struct Point { x: i64, y: i64 }

method Point.sum(self) {
    self.x + self.y
}

method Point.move(mut self, dx: i64, dy: i64) -> Point {
    self.x += dx;
    self.y += dy;
    self
}

let p = Point { x: 1, y: 2 };
let q = p.move(3, 4);
p.sum(); // 3
q.sum(); // 10
```

A direct top-level declaration `method Type.name(self, ...)` attaches
an operation to a previously declared nominal Struct, Enum or defined numeric type. It reuses
the callable header and body.
The first parameter must be `self` or `mut self`, with its type
inferred from the qualifier. Other parameters and the return value use
ordinary annotation/inference rules; the resulting signature must be
closed at declaration time for non-generic methods. Method arguments are eager.
Standalone `method` is the primary declaration syntax for type-specific
instance methods; it is not deprecated. The existing inherent `impl Type { ... }`
block also permits instance methods and associated functions; see [member access](member-access.md#inherent-implementations).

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
cells. Callable record fields use their own checked signature, including lazy
parameters, even when another receiver type has an eager method of the
same name or the field is named like an intrinsic.

`self` is an immutable value binding by default. `mut self` permits
the existing non-destructive field/subscript assignments on its local
binding. It does not modify the caller's binding, even when the caller
uses let mut. Return the updated value and assign it explicitly:

```monkey
struct Point { x: i64, y: i64 }
method Point.move(mut self, dx: i64, dy: i64) -> Point {
    self.x += dx;
    self.y += dy;
    self
}
let mut p = Point { x: 1, y: 2 };
p = p.move(3, 4);
```

A closure stored in a field retains its captured bindings when the receiver
is copied. See [shared state](ref-types.md) for an example.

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
separate method sets when no overlapping family-wide method exists.

## Generic methods and receivers

```monkey
struct Box[T] { value: T }

method[T] Box[T].get(self) -> T { self.value }
method[T] Box[T].map[U](self, f: fn(T) -> U) -> Box[U] {
    Box[U] { value: f(self.value) }
}

let b = Box { value: 42 }
b.get() // 42
b.map(fn(x) { string(x) }).value // text value "42"
b.map[String](fn(x) { string(x) }).value // "42"
```

The receiver binders precede the receiver; only the method-local binders
appear in explicit call type arguments. Both sets are checked as rigid
types, then specialized using the checked receiver and callable signature.
Generic methods on a closed receiver use only the method-local list.
Receiver templates can bind distinct parameters, including inside supported
nested nominal and structural constructors, and fix other arguments, e.g. `method[T] Pair[String,T].get(self)->T { self.second }`.
Binders may occur in a different argument order or inside a nested type,
for example `method[T] Box[Array[T]].count(self)->i64 { self.value.len() }`.
Each declared binder must occur in the receiver. Repeated occurrences
require the same type, as in `Pair[T,T]`. Open union and callable
patterns remain unsupported. Multiple templates of the same member may coexist when a receiver argument
position fixes different closed types or distinct constructors. Any potentially intersecting patterns
are rejected, including when their bounds differ. No specificity precedence
or runtime fallback is used. Receiver and method-local parameters may use the existing interface
constraints. A receiver-bound method is callable only when its premises
are proven by the visible explicit impls.
`mut self` still modifies only its local value. Recursive calls must
preserve the current type arguments. Methods remain eager and are not
first-class bound values.

The same template can be exported by a typed module exporting the nominal
family. Module imports retain the existing explicit activation and
coherence rules. The interpreter caches concrete bodies on the original
method closure. The VM precompiles concrete instances from the checked
receiver and method arguments. See [SMT verification](verification.md#checked-methods-and-modules)
for the subset of calls with statically determined implementations.
