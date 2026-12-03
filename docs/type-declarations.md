# Named types and aliases (#265)

```monkey
type UserId = i64;
type Entry = Tuple[UserId, String];
type Identity = fn[T](T) -> T;
let id: UserId = 42;
let entry: Entry = (id, "text");
let f: Identity = fn[U](x: U) -> U { x };
f[UserId](entry[0]);
```

A type alias is exactly its target type, not a new nominal type. Aliases
are non-generic declarations of closed types; a target may include
existing quantified callable types and structural constructors. Earlier
aliases are visible in later annotations and explicit type arguments.
Names occupy a separate type namespace from runtime values. The
contextual keyword type does not replace the type(value) builtin.

Only direct top-level declarations are supported, with no redefinition,
reserved-type collisions, or forward/recursive alias dependencies. A
generic parameter cannot shadow an already declared type name in this
initial scope model. Invalid targets are diagnosed during checking.
No runtime bindings are installed. A declaration yields Unit when
executed after checked lowering. Like macros, type names commit with a
successful whole submission before runtime evaluation, so a later
runtime error does not roll them back; a failed check commits nothing.
Unchecked execution rejects type declarations.

Struct/record and generic named type declarations are separate slices.
Compiler/VM integration is deliberately untouched.
