# Named types and aliases

```monkey
alias UserId = i64;
alias Entry = Tuple[UserId, String];
alias Identity = fn[T](T) -> T;
let id: UserId = 42;
let entry: Entry = (id, "text");
let f: Identity = fn[U](x: U) -> U { x };
f[UserId](entry[0]);
```

`alias Name = Type` declares a transparent type alias. The old spelling
`type Name = Type` still means an alias in this transitional implementation;
**migrate existing alias declarations to `alias` now.** The agreed target
assigns `type Name = Base` a distinct nominal identity, but that semantic
cutover is not implemented yet (issue #365). Do not use the legacy spelling
to express a distinct type. A type alias is exactly its
target type, not a new nominal type. `struct Name`, `enum Name` and
`interface Name` define distinct nominal declarations or contracts. Aliases
are non-generic declarations of closed types; a target may include
existing quantified callable types and structural constructors. Earlier
aliases are visible in later annotations and explicit type arguments.
Names occupy a separate type namespace from runtime values. The
contextual keyword alias does not reserve the value name alias; the legacy
contextual keyword type does not replace the type(value) builtin.

Only direct top-level declarations are supported, with no redefinition,
reserved-type collisions, or forward/recursive alias dependencies. A
generic parameter cannot shadow an already declared type name. Invalid targets are diagnosed during checking.
No runtime bindings are installed. A declaration yields Unit when
executed after checked lowering. Like macros, type names commit with a
successful whole submission before runtime evaluation, so a later
runtime error does not roll them back; a failed check commits nothing.
Unchecked execution rejects type declarations.

## Nominal structs

```monkey
struct Point { x: f64, y: f64 }
let p = new Point { y: 2, x: 1 };
p.x;
alias Position = Point;
let q: Position = new Point { x: 1.0, y: 2.0 };
p == q;
```

A struct declaration creates a nominal identity and an ordered field layout.
Two separately declared structs with identical field types are not assignable
to each other and compare unequal. A type alias preserves the original
identity. Fields may use previously declared types and declared generic parameters.
Empty structs, nested fields and explicit callable field types are supported.
Recursive and forward-referenced structs and structural record subtyping are not supported;
see [user-defined methods](user-methods.md) for methods. Direct top-level declarations only.

The explicit new prefix avoids ambiguity with if/match/loop bodies; new and
struct are contextual identifiers. Initializers must name each declared
field exactly once. They evaluate in written order but values are stored
in declaration order. A field access has the declared type, not an
optional lookup; missing fields are static errors. Unchecked construction
is rejected. Record values compare structurally within the same nominal
type, are not hash keys, and have no direct in-place mutation API. type reports
RECORD.

A callable-valued field can be called normally; when lexical resolution
needs to know its evaluation mode or explicit type arguments, bind it with
an explicit callable annotation.

## Generic nominal types

```monkey
struct Box[T] { value: T }
struct Pair[A, B] { first: A, second: B }

let a = new Box[i64] { value: 42 };
let b = new Box { value: "text" };
let c: Box[u8] = new Box { value: 255 };

fn get[T](box: Box[T]) {
    box.value
}

get(a); // 42
get(b); // text
```

Generic Struct and Enum declarations have an immutable declaration identity.
Every argument participates in the applied type's identity, even when unused.
Applications are invariant; `Box[i64]` and `Box[u8]` are distinct types.
Type annotations require all type arguments. Constructors can infer arguments
from initializers/payloads or an expected application of the same declaration.
If inference cannot determine the concrete runtime layout, an annotation is
required. A closed type alias preserves the application identity.

Generic functions can consume values of `Box[T]`, including reading and
updating their fields under the ordinary value rules. Constructing an open
nominal application inside an erased generic function is not supported yet:
the runtime needs concrete nominal identity. Concrete specializations may
have methods and explicit interface implementations. Generic receiver
declarations, bounded nominal parameters and recursive types are not supported.

## Field updates

```monkey
struct Point { x: i64, y: i64 }
let a = new Point { x: 1, y: 2 };
let mut b = a;
b.x += 41;
a.x; // 1
b.x; // 42
```

A field assignment requires a mutable root binding. Field and index steps
may be mixed; e.g. `items[0].position.x = 42` and `p.values[0] += 1`.
The declared field type is invariant. Only the changed path is rebuilt;
the original record and existing aliases remain unchanged. No new fields,
implicit Ref dereference, mutation of a temporary receiver or implicit
row assignment are introduced. See [value updates](value-updates.md).

## Nominal enums

Closed nominal enums share the type namespace and declaration-order rules
with structs. Type aliases preserve enum identity and may qualify variants.
See [enum types](enum-types.md) for construction and pattern matching.

A type name may qualify an available type member with a dot. Type names
are not first-class values, and an expression such as `E.A` is ambiguous
if E is both a visible value and a type name. A pattern such as `E.A`
has a type qualifier, since value-member access is not a pattern.
See [member access](member-access.md).

## Module-qualified types

A typed module may export a concrete type or generic nominal family. Use
`lib.Point`, `lib.Box[i64]` in annotations, and `new lib.Point { ... }` in
construction. A local alias `alias Point = lib.Point` preserves nominal
identity. See [typed modules](typed-modules.md) for visibility and the
static-only export contract.
