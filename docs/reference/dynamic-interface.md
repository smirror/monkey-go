# Dynamic interface values

```monkey
interface Reader { read(self) -> i64 }
struct Number { value:i64 }
impl Number:Reader { read(self) { self.value } }
let r: dyn Reader = new Number {value:42}
r.read() // 42
fn read[T:Reader](x:T)->i64 { x.read() }
read(r) // 42, specialized at dyn Reader
```

Only an explicit dynamic type context packs a nominal value. Each packing
requires a visible explicit implementation and all its receiver constraints.
An already-built container is not implicitly converted to a container of
dynamic values. The package retains the actual nominal value, interface
identity, and the checked method contract. Only that contract's methods are
accessible; known concrete receivers keep the existing direct call path.
Assignment, argument passing, annotated collection literals and Ref payloads
follow ordinary value semantics. Equality of packages uses the same contract
and structural equality of their nominal payloads. A dynamic package cannot
be downcast implicitly. Interfaces currently have closed eager method
signatures; no generic/self-returning interface methods or vtable layout ABI
are introduced. VM/SMT dynamic dispatch is not implemented in this slice.
