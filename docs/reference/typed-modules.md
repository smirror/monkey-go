# Typed modules

Use `export` before a top-level declaration to publish its name. The
existing final export map is also supported. Both forms work with import
statements. Each export has its own static type.

```monkey
// math.mk
const OFFSET = 40

export fn add(x: i64) -> i64 {
    OFFSET + x
}

export fn identity<T>(x: T) { x }
export const name = "math"
```

```monkey
// main.mk
import math
print(math.add(2))           // 42
print(math.identity("text")) // text
print(math.identity<u8>(42)) // 42
print(math.name)             // math
```

```sh
./monkey check --types --module-root . main.mk
./monkey run --types --module-root . main.mk
./monkey run --engine=vm --module-root . main.mk
./monkey repl --types --module-root .
./monkey repl --engine=vm --module-root .
```

## Inspecting a project

```sh
./monkey check --modules --module-root . main.mk
```

`--modules` implies `--types`. It reports the entry and every checked
dependency, including embedded modules, on standard output. A failed
check reports diagnostics on standard error and produces no list. No
initializer runs and the checker has no program I/O grants. Without a
module root the checker can still inspect embedded imports. Entry names
are relative to the module root or use the basename when there is no root.

- Each `entry` or `module` line names a source and gives the SHA-256 of
  the bytes analyzed, including comments and line endings. Modules appear
  once, dependencies before importers.
- Indented `import` lines list direct dependencies by normalized logical
  path, sorted and deduplicated per source. A repeated import, an import
  inside a function or one introduced by macro expansion uses the same
  resolution rules as a checked run. Calling a user-defined
  function named `import` is not itself a dependency.
- Indented `export` lines describe the public names in source order,
  including type-only entries. For example the math module above exports
  `add: fn(i64)->i64`, `identity: fn<T>(T)->T` and `name: String`. A
  parenthesized type after a public type name describes its target. This
  is a signature index. It omits initializer values and member bodies.

### Local dependencies and reproducibility

For a small project, keep dependencies in the same reviewed tree. For
example, `app/bill.mk` can import `../vendor/unit-v1/scale.mk` and
`../vendor/unit-v2/scale.mk` using different immutable names. The distinct
paths select the versions. Loading the same normalized path twice shares
one namespace. The directory name alone does not authenticate the code.

Use the entry and explicit import paths as the manifest. For each entry,
review a report and commit it alongside the pinned Monkey version.
Generate another file on a clean checkout and compare the two in CI.

```sh
./monkey check --modules --module-root . app/main.mk > current.modules &&
    diff -u app.modules current.modules
```

Keep the approved `app.modules` separate from generated output. A change
to a private implementation or an embedded source also changes the hash.
Repeat the check for test entries with their own dependencies. Only the
reachable sources are covered. Keep the tree unchanged between checking
and running. This comparison does not verify the executable or lock files
at runtime. The CLI never installs dependencies or reads a manifest
implicitly. A separate package file and lock resolver would be useful
if independent projects need version selection, aliases shared across
roots or distribution. There is no registry or network lookup.

## Import statements

```monkey
// utils.mk
export const n = 9.0
```

```monkey
// main.mk
import std.math as math
import std.bytes as bytes
import utils
from std.math import sqrt
from std.math import sqrt as squareRoot

print(math.sqrt(utils.n), sqrt(utils.n), squareRoot(utils.n))
print(bytes.readU32BE(bytes.u32BE(42)))
```

`import a.b` loads `a/b.mk` and binds it as `b`. The last path
component names the module unless `as` supplies another name. Embedded
modules such as `std.math` (`"std:math"`) require checked execution.

For an exact path, write `import "../foo.mk" as foo;` (alias required).
`from` binds one exported value, optionally renamed with `as`, as in
`from "../foo.mk" import value as x`. It accepts
neither lists nor wildcards. To use an exported type, import the module
and qualify the type name, for example `geo.Point`.

## Export and import contract

- Choose one form per module. Mark named top-level declarations with
  `export`, or use a final literal export map. Mixing them or exporting
  the same name twice is an error. Do not redeclare a name after exporting
  it: a later private declaration cannot replace its public binding.
- `export fn`, `export const` and `export let` publish values. For example,
  `export let plus = add` publishes `plus` without publishing a private
  `add`. Use `export let sum = math.add` to re-export an imported value.
  An exported function is checked in its defining module, not from its
  callers. For ambiguous arithmetic, give the operands types, for example
  `export fn add(x: i64, y: i64) { x + y }`.
  Initializers run once, in source order; loading the namespace reads the
  final bindings rather than running their initializers again. Macros and
  destructuring declarations cannot be marked `export`.
- `export struct`, `export enum`, `export interface` and
  `export type` publish types in checked modules. For example,
  `export struct Point { x: i64 }` publishes `Point`. Methods and implementations
  follow the exported type; they do not take an `export` prefix.
- The alternative final export map may be empty (`{}`). Keys
  must be unique string literals containing valid identifier names. Export
  values can be different types, including inferred or explicitly generic
  functions, constants, closures, and already constructed records.
  Only the explicitly named entries are exposed. The final map in this
  context is lowered to a closed immutable namespace, not a homogeneous
  HashMap. Export expressions are evaluated once in source order.
- Import statements invoke the builtin directly, regardless of shadowing.
  A user-defined function named `import` remains callable.
  [Embedded modules](standard-library.md#embedded-monkey-modules) use fixed
  `std:` names and the same checked export, snapshot and cache rules.
  File paths are relative to the defining source's logical location, never the
  diagnostic filename or process working directory. The existing rooted
  module-source capability, UTF-8 and size checks, and depth bound apply.
- Use dot access for fields and calls. Missing/private fields and wrong
  argument types are static errors. Namespace fields cannot be assigned,
  even through a mutable alias. A copied ordinary export has its existing
  value semantics. Exported closures retain their captured bindings.
- Return inside functions is supported; an early return from module
  initialization is rejected. Module-local macro and lexical definitions
  are isolated. The same name in another module is not the same declaration.
  Public types and interface contracts may be exported explicitly as
  described below. Macro definitions are not exported.


## Public type names

Shorten the **module qualifier** without creating a new type:

```monkey
import std.time as other_mod
let m = other_mod
let zone: m.Timezone = other_mod.utc
zone.minutes
```

This is a normal lexical binding: it can shadow an earlier `m`, does not
inject any exported names into the surrounding scope, and does not reload
the module. Prefer `import std.time as m` directly when possible. By contrast,
`type Zone m.Timezone` creates a distinct type, so `let z: Zone = m.utc`
is an error. There is no selective type import or unqualified type alias.

Marking a type declaration with `export` or naming a bare declared type in
the final export map publishes its type name,
without creating a runtime value. Concrete structs, enums, independent
types, generic nominal families and interface contracts can be exported. The export key
is the public name, which may differ from the declaration name.

```monkey
// geometry.mk
struct Point { x: i64, y: i64 }
struct Box<T> { value: T }
enum Event { Idle, Move(Point) }
type Count i64

fn sum(p: Point) { p.x + p.y }
{"Point": Point, "Box": Box, "Event": Event, "Count": Count, "sum": sum}
```

```monkey
// main.mk
import geometry as geo
let p: geo.Point = geo.Point { x: 20, y: 22 }
let boxed: geo.Box<u8> = geo.Box { value: 42 }
let count: geo.Count = 42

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
infer a generic layout with `geo.Choice.Value(x)` or specify it directly
with `geo.Choice<u8>.Value(x)` and `geo.Choice<u8>.Empty`. A public
explicitly generic function also accepts `math.identity<u8>(42)`.
Qualified type arguments may themselves contain public types, for example
`math.identity<geo.Box<u8>>(boxed)`. The checker chooses type arguments
from the checked callable or exported nominal type, rather than interpreting
ordinary collection subscripts as type arguments. Only the selected
interpretation is executed.

`type Position geo.Point` creates a new identity instead of renaming the
imported type. Use `geo.Point` directly to preserve its identity. Loading the same normalized module path again does not create
new nominal types, even across REPL submissions. Different modules that
declare identically shaped records or enums still have distinct identities.
Only listed type names are public; private names cannot be used in
qualified annotations.

## Validated inputs

Give the consumer a different parameter type from the validator's input.
Keep a single-variant enum **private** and
export an [independent type](type-declarations.md#composite-and-callable-bases)
over it. This lets callers name the result without giving them a constructor
from raw data.

```monkey
// config.mk
export struct Raw { workers: i64 }
enum Seal { Checked(Raw) }
export type Validated Seal

export fn validate(raw: Raw) -> Result<Validated, String> {
    if raw.workers < 1 || raw.workers > 64 { return err("invalid_workers") }
    ok(Validated(Seal.Checked(raw)))
}

export fn batchSize(config: Validated) -> i64 {
    match underlying(config) {
        Seal.Checked(raw) => 64 / raw.workers,
    }
}
```

```monkey
// main.mk
import config
fn plan(raw: config.Raw) -> Result<i64, String> {
    let checked: config.Validated = config.validate(raw)?
    ok(config.batchSize(checked))
}
print(plan(config.Raw { workers: 4 })) // Ok(16)
print(plan(config.Raw { workers: 0 })) // Err(invalid_workers)
```

`?` propagates the error; `match` on `Ok` and `Err` works too. Neither a
`Raw` nor the whole `Result` can be passed to `batchSize`. The validator
checks the input **at runtime**. The checker enforces which values can reach
`batchSize`; it does not prove the predicate. Review every use of
`Seal.Checked` in the defining module and never export `Seal` under any name.

- `config.Validated(raw)` cannot skip a layer. Its immediate base is the
  exact private enum. `underlying(checked)` gives an existing `Seal`, not a
  `Raw`. The caller can copy or rewrap it, but cannot name its constructor
  or payload pattern. Neither layer has fields to update, even through a
  mutable binding or an array. A later edit to `raw` leaves the validated
  snapshot unchanged. Validate the edited input again.
- A namespace alias or forwarded function retains the original identity.
  `type Copy config.Validated` makes a distinct wrapper, not an alias.
  A lookalike enum in another module is a different type. Generic identity
  functions preserve the distinction, and macro expansions are checked in
  the same way as handwritten code, including across checked REPL inputs.
- Hiding a struct name alone does not prevent field updates on inferred
  copies. An exported wrapper over `Raw` would accept `Raw` directly. Even
  private scalar layers can admit contextual literals or arithmetic. None
  of these alternatives establishes validation.

Use this pattern for copyable value data, not shared mutable state, closures
that observe changes, or single-use resources. It protects construction, not
secrecy: displaying a value can reveal its contents. Both checked engines
need no second predicate check at the consumer. The unchecked interpreter
rejects these declarations and provides no such guarantee. Code accepting
untyped or deserialized input must validate it dynamically before use.

For a runnable order example that checks quantity, price and multiplication
overflow, run from the repository root:

```sh
root=examples/validated-order
./monkey run --types --module-root "$root" "$root/main.mk"
./monkey run --engine=vm --module-root "$root" "$root/main.mk"
```

## Public interfaces and methods

```monkey
// reader.mk
interface Reader { read(self) -> i64 }
fn double<T: Reader>(x: T) { x.read()*2 }
{"Reader": Reader, "double": double}
```

```monkey
// numbers.mk
import reader as api
struct Number { value: i64 }
impl Number: api.Reader {
    read(self) { self.value }
}
{"Number": Number}
```

```monkey
// main.mk
import reader as api
import numbers

let n = numbers.Number { value: 21 }
print(n.read())       // 21
print(api.double(n))  // 42
let reader: dyn api.Reader = n
print(reader.read())  // 21

struct Local { value: i64 }
impl Local: api.Reader {
    read(self) { self.value }
}
fn read<T: api.Reader>(x: T) { x.read() }
print(api.double(Local { value: 21 })) // 42
```

Use `api.Reader` as a constraint and [`dyn api.Reader`](dynamic-interface.md)
as a value type for runtime dispatch. The same
nominal contract is used by `impl Type: api.Reader` and
`T: api.Reader`. Identically shaped contracts from different modules
are distinct. A [named composition](interface-constraints.md#named-composition)
such as `interface Pair { api.Reader, api.Adder }` retains both original
contracts. An exported composition also works directly as `dyn api.Pair`
or `T: api.Pair`.

A direct top-level module binding such as `import reader as api` makes the public
methods and explicit impls of exported nominal receivers available to
subsequent checking. An import inside a function or computed namespace
expression does not create ambient conformance. An independent wrapper
does not inherit the methods or impls of its base.
Public generic families expose methods of their explicitly implemented
concrete applications. The methods of an unexported receiver are private.
Successfully initialized imports remain active across REPL submissions
and shadowing; a failed initialization does not activate them.

For [built-in receivers](interface-constraints.md#explicit-implementations-on-builtins),
an empty impl belongs to the module that declares the contract. A public
contract carries these registrations with it. They install no executable
methods in the importing module.

Dependency modules may define nominal methods and implementations only on
types they declare themselves, including concrete applications of their own
generic families. This prevents competing cross-module method definitions.
The entry program may extend types from an explicitly imported defining
module (not just a re-export), with the same duplicate-method and impl
checks as local types. The existing explicit impl rule still applies.

Runtime lexical environments stay isolated. The session shares only the
checked nominal method registry. Each module initializes its registrations
transactionally: calls during initialization can use declarations already
executed, but failed initialization cannot publish them. A successful
nested dependency remains initialized even if its importer fails.

## Checking and initialization

Checking recursively reads and analyzes all literal dependencies (including
imports in function bodies or untaken branches) without running user code.
Dependency cycles are errors. Diagnostics preserve the dependency source
and import chain. A failed check discards newly staged dependency
plans and does not execute any part of the entry program.

A successful submission pins each normalized dependency's checked source
and namespace identity for that session. The interpreter lowers the
snapshot and the VM compiles its initialization code. Both initialize
it on first runtime import with the same explicit host capabilities as
the entry program. Successful initialization happens
once per logical path. A failed initialization is not cached as a value;
it may be retried using the pinned checked executable. Files edited after
a successful check are not silently re-read; start a new session for a
new source snapshot. No unchecked fallback or reload is provided.

Analysis-only Go hosts can supply `engine.NewTypeSessionWithModules(options)`,
which has no runtime environment and cannot execute module initialization.
The default ungranted analysis API still rejects typed imports.

Unchecked local imports bind ordinary HashMaps. Use `utils["n"]` after
`import utils`, or bind `n` directly with `from utils import n`.
The VM uses the checked namespace and reports unsupported code at compilation.

An exported scalar type
can be used directly as a conversion target, for example `lib.UserId(42)`.
It must be qualified by an immutable eager module binding. A type-only
export is still not a value or a first-class function. An ordinary exported
function retains its normal call signature and argument evaluation mode.
