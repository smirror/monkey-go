# Typed modules

Checked code uses the existing `import(path)` builtin and the existing final
export map syntax. Each module's exports have separate static types.

```monkey
// math.mk
const OFFSET = 40

fn add(x: i64) -> i64 {
    OFFSET + x
}

fn identity[T](x: T) { x }

{"add": add, "identity": identity, "name": "math"}
```

```monkey
// main.mk
let math = import("math.mk")
print(math.add(2))           // 42
print(math.identity("text")) // text
print(math.name)             // math
```

```sh
./monkey check --types --module-root . main.mk
./monkey run --types --module-root . main.mk
./monkey repl --types --module-root .
```

## Export and import contract

- A checked module ends with a literal export map (possibly empty). Keys
  must be unique string literals containing valid identifier names. Export
  values can be different types, including inferred or explicitly generic
  functions, constants, closures, Ref cells, and already constructed records.
  Only the explicitly named entries are exposed. The final map in this
  context is lowered to a closed immutable namespace, not a homogeneous
  HashMap. Export expressions are evaluated once in source order.
- An import must call the resolved builtin with exactly one string literal
  path. A shadowing user function named import is an ordinary function.
  Paths are relative to the defining source's logical location, never the
  diagnostic filename or process working directory. The existing rooted
  module-source capability, UTF-8 and size checks, and depth bound apply.
- Use dot access for fields and calls. Missing/private fields and wrong
  argument types are static errors. Namespace fields cannot be assigned,
  even through a mutable alias. A copied ordinary export has its existing
  value semantics; an exported Ref explicitly retains shared identity.
- Return inside functions is supported; an early return from module
  initialization is rejected. Module-local macro and lexical definitions
  are isolated. The same name in another module is not the same declaration.
  Public type-name imports, cross-module method/impl registration, and
  cross-module macro exports are not part of this first typed module slice.

## Checking and initialization

Checking recursively reads and analyzes all literal dependencies (including
imports in function bodies or untaken branches) without running user code.
Dependency cycles are errors. Diagnostics preserve the dependency source
and import call chain. A failed check discards newly staged dependency
plans and does not execute any part of the entry program.

A successful submission pins each normalized dependency's checked source
and namespace identity for that session. The interpreter initializes the
exact checked executable on first runtime import, with the same explicit
host capabilities as the entry program. Successful initialization happens
once per logical path. A failed initialization is not cached as a value;
it may be retried using the pinned checked executable. Files edited after
a successful check are not silently re-read; start a new session for a
new source snapshot. No unchecked fallback or reload is provided.

Analysis-only Go hosts can supply `engine.NewTypeSessionWithModules(options)`,
which has no runtime environment and cannot execute module initialization.
The default ungranted analysis API still rejects typed imports.

Unchecked modules continue to return ordinary HashMaps and use
`lib["member"]` access, preserving the existing dynamic-mode behavior.
Compiler/VM support for modules is a later backend task.
