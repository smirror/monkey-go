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

## Module and Ref boundaries

```monkey
// lib exports the Reader interface and a concrete Number that implements it.
let lib = import("lib.mk");
let cell: Ref[dyn lib.Reader] = ref(lib.make());
let snapshot = cell.read();
snapshot.read()
```

The exported contract retains its original nominal identity. Importing
an identically named interface from another module does not establish
conformance. Ref construction and writes use the declared payload context:
a concrete value is packed only after checking its explicit implementation.
A Ref of a concrete type cannot be implicitly converted to Ref[dyn I].
Reading a cell returns a value snapshot; aliasing the cell itself shares
writes as usual.

## Object safety

The initial contract model supports only closed, eager method signatures
with the first, untyped receiver `self`. A declared method-specific type
parameter, by-name parameter, or an unresolved type in a parameter/result
is rejected. There is no implicit Self type in result or parameter syntax.
The interface name alone is a constraint, not a value type. Generic receiver
implementations remain eligible when their instantiated bound signature
exactly matches the contract and all receiver constraints are discharged.
A dyn value exposes only that nominal contract; neither field access nor
unrelated concrete methods are added to its public surface. Runtime
dispatch also checks the resolved receiver signature before invoking it.
There is no structural interface conversion or implicit downcast.
