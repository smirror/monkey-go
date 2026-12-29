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
an operation to a previously declared Struct, Enum or defined type. It reuses
the callable header and body.
The first parameter must be `self` or `mut self`, with its type
inferred from the qualifier. Other parameters and the return value use
ordinary annotation/inference rules; the resulting signature must be
closed at declaration time for non-generic methods. Method arguments are eager.
Standalone `method` is the primary declaration syntax for type-specific
instance methods; it is not deprecated. The existing inherent `impl Type { ... }`
block also permits instance methods and associated functions; see [member access](member-access.md#inherent-implementations).

The method belongs to the nominal declaration, not its spelling:
independent types have their own method sets. Duplicate declarations and a method
name colliding with a field of the same type are diagnostics. Different
nominal types can have methods with the same name. Builtin operations
on other receiver types remain unchanged. Method declarations are ordered:
earlier methods and explicitly typed recursion can be used in a body;
forward references and mutual recursion across declarations are not supported.

Use `p.sum()` to call a method directly or `p.sum` to bind it to the current
value of `p`. Neither spelling creates a free function `sum(p)` or an
associated function `Point.sum(p)`. A direct call evaluates the receiver
once before the eager arguments. A method captures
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
`method Box<i64>.get(self) { self.value }`. Different applications have
separate method sets when no overlapping family-wide method exists.

## Bound method values

```monkey
struct Offset { n: i64 }
method Offset.add(self, x: i64) { self.n + x }

let mut offset = Offset { n: 40 };
let add = offset.add;
offset.n = 0;
([1, 2].map(add), [1, 2].map(offset.add)) // ([41, 42], [1, 2])
```

Selecting a method evaluates the receiver once and creates a fresh
closure. The function type omits `self`. Here `add` has type
`fn(i64)->i64`. Its arguments are evaluated once, left to right, at each
call. Assigning the closure to another binding preserves its identity.
Evaluating `offset.add` again creates a distinct closure, even when
the receiver has not changed.

Each call starts with the captured value, including for `mut self`.
Updating the original binding or changing a local copy of `self` has no
effect on later calls. Closures inside the receiver and lexical cells
captured by the method keep their usual sharing rules. An explicit
`fn(x) { offset.add(x) }` reads the current `offset` at each call.

Typed execution also supports methods declared by a generic constraint or
a [dynamic interface](dynamic-interface.md). The selected contract limits
which methods are visible. Plain [intrinsics](intrinsic-methods.md) such
as `xs.len()` still require a call. A callable field is read as stored,
including its original identity and any by-name parameter modes.

## Generic methods and receivers

```monkey
struct Box<T> { value: T }

method<T> Box<T>.get(self) -> T { self.value }
method<T> Box<T>.map<U>(self, f: fn(T) -> U) -> Box<U> {
    Box<U> { value: f(self.value) }
}

let b = Box { value: 42 }
b.get() // 42
b.map(fn(x) { string(x) }).value // text value "42"
b.map<String>(fn(x) { string(x) }).value // "42"
```

The receiver binders precede the receiver; only the method-local binders
appear in explicit call type arguments. Both sets are checked as rigid
types, then specialized using the checked receiver and callable signature.
Generic methods on a closed receiver use only the method-local list.
Receiver templates can bind distinct parameters, including inside supported
nested nominal and structural constructors, and fix other arguments, e.g. `method<T> Pair<String,T>.get(self)->T { self.second }`.
Binders may occur in a different argument order or inside a nested type,
for example `method<T> Box<Array<T>>.count(self)->i64 { self.value.len() }`.
Each declared binder must occur in the receiver. Repeated occurrences
require the same type, as in `Pair<T,T>`. Open union and callable
patterns remain unsupported. Multiple templates of the same member may coexist when a receiver argument
position fixes different closed types or distinct constructors. Any potentially intersecting patterns
are rejected, including when their bounds differ. No specificity precedence
or runtime fallback is used. Receiver and method-local parameters may use the existing interface
constraints. A receiver-bound method is callable only when its premises
are proven by the visible explicit impls.
`mut self` still modifies only its local value. Recursive calls must
preserve the current type arguments. Call a recursive generic method
directly inside its own definition.

Binding a method fixes the receiver's type arguments. Its own type
parameters remain available on an immutable binding, just as for an
[associated function](member-access.md). Each call can infer them or
supply them explicitly. A monomorphic function annotation selects one
specialization. The usual [rules for mutable bindings](higher-rank-types.md)
apply.

```monkey
struct Box<T> { value: T }
method<T> Box<T>.pair<U>(self, x: U) -> Tuple<T, U> { (self.value, x) }
let pair = Box { value: 42 }.pair;
(pair(true), pair<String>("ok")) // ((42, true), (42, ok))
```

The same template can be exported by a typed module exporting the nominal
family. Module imports retain the existing explicit activation and
coherence rules. The interpreter caches concrete bodies on the original
method closure. The VM precompiles concrete instances from the checked
receiver and method arguments. See [SMT verification](verification.md#checked-methods-and-modules)
for the subset of calls with statically determined implementations.
