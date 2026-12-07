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
  Public type names may be exported explicitly as described below.
  Importing a module's method/impl registrations, interface contracts and
  macro definitions is not yet supported.


## Public type names

A bare declared type in the final export map publishes its type name,
without creating a runtime value. Concrete structs, enums, transparent
aliases and generic nominal families can be exported. The export key
is the public name, which may differ from the declaration name.

```monkey
// geometry.mk
struct Point { x: i64, y: i64 }
struct Box[T] { value: T }
enum Event { Idle, Move(Point) }
type Count = i64

fn sum(p: Point) { p.x + p.y }
{"Point": Point, "Box": Box, "Event": Event, "Count": Count, "sum": sum}
```

```monkey
// main.mk
let geo = import("geometry.mk")
let p: geo.Point = new geo.Point { x: 20, y: 22 }
let boxed: geo.Box[u8] = new geo.Box { value: 42 }
type Position = geo.Point

let event = geo.Event.Move(p)
match event {
    geo.Event.Idle => 0,
    geo.Event.Move(v) => geo.sum(v),
} // 42
```

Type qualification resolves an immutable eager binding whose checked type
is a module namespace, in lexical declaration order. A type name is never
a first-class value: reading `geo.Point` as a value is an error, and a
type-only export is absent from the runtime namespace. If both a type and
a value have the same bare export identifier, the module must disambiguate
by renaming one. Type annotations and record constructors can refer to
qualified generic families and infer construction arguments as usual.
Qualified enum patterns use the same type syntax. Enum construction can
infer a generic layout with `geo.Choice.Value(x)`; explicit concrete
specializations can be named using `type Choice = geo.Choice[u8]` and
then constructed with `Choice.Value(x)`. Direct bracketed module-qualified
enum member expressions are not supported yet.

Re-exporting a closed imported type via a local alias preserves its
identity. Loading the same normalized module path again does not create
new nominal types, even across REPL submissions. Different modules that
declare identically shaped records or enums still have distinct identities.
Only listed type names are public; private names cannot be used in
qualified annotations. Existing local method declarations can use a
qualified receiver, but a dependency's method and impl registrations
do not automatically become visible to the importer.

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
