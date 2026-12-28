# Dynamic interface values

```monkey
interface Reader { read(self) -> i64 }
struct Number { value:i64 }
impl Number:Reader { read(self) { self.value } }
let r: dyn Reader = Number {value:42}
r.read() // 42
fn read<T:Reader>(x:T)->i64 { x.read() }
read(r) // 42, specialized at dyn Reader
```

An explicit dynamic type context can pack a nominal value or an
[explicitly registered builtin](interface-constraints.md#explicit-implementations-on-builtins). Each packing
requires a visible explicit implementation and all its receiver constraints.
An already-built container is not implicitly converted to a container of
dynamic values. The package retains the concrete value, its type, interface
identity, and the checked method contract. Only that contract's methods are
accessible; known concrete receivers keep the existing direct call path.
Assignment, argument passing, and annotated collection literals
follow ordinary value semantics. Equality of packages requires the same contract,
the same concrete type and equal payloads. Empty arrays of different
element types remain distinct. A dynamic package cannot
be downcast implicitly. Interfaces currently have closed eager method
signatures; no generic/self-returning interface methods or vtable layout ABI
are introduced. The checked VM dispatches through compiled method
witnesses, including those imported from modules. Built-in implementations
use the registered intrinsic directly. The [verifier](verification.md#checked-methods-and-modules)
can analyze internal dynamic choices with known nominal implementations. It
supports [open external inputs](verification-opaque.md) for copying and
equality, but a reachable call on an unknown implementation fails verification.

## Multiple contracts

Use `dyn (Reader + Adder)` when a value must support both interfaces at
runtime. A [named composition](interface-constraints.md#named-composition)
lets you write the same type as `dyn ReadAdder`.

```monkey
interface Reader { read(self) -> i64 }
interface Adder { add(self, n: i64) -> i64 }
interface ReadAdder { Reader, Adder }
struct Cell { value: i64 }
impl Cell: Reader { read(self) { self.value } }
impl Cell: Adder { add(self, n) { self.value + n } }
let cell: dyn ReadAdder = Cell { value: 40 }
cell.add(2)  // 42
cell.read()   // 40
```

Separate `impl` blocks suffice; a grouped `impl Cell: ReadAdder` can
replace both. Calls dispatch to the component declaring the method. Distinct components
must not declare the same method name, **even with identical signatures**.
This is an error at the composition declaration or anonymous dynamic annotation.
Generic bounds still allow identical requirements. Order and repetitions
of the same nominal interface do not change the dynamic type. A value
packed for both contracts can satisfy a generic bound requiring either.
Use `dyn lib.ReadAdder` or `dyn (lib.Reader + lib.Adder)` for imported contracts.

## Module and value boundaries

```monkey
// lib.mk
interface Reader { read(self) -> i64 }
struct Number { value:i64 }
impl Number:Reader { read(self) { self.value } }
fn make() { Number { value:42 } }
{"Reader":Reader, "Number":Number, "make":make}
```

```monkey
// main.mk
let lib = import("lib.mk");
let mut current: dyn lib.Reader = lib.make();
let snapshot = current;
snapshot.read()
```

The exported contract retains its original nominal identity. Importing
an identically named interface from another module does not establish
conformance. Assignment to a declared dynamic interface context packs a concrete value
only after checking its explicit implementation. Reassignment does not change
previously copied values. Existing containers remain invariant.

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
