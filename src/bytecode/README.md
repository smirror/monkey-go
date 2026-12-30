# Checked bytecode version 1

The checked VM is available through a Go API, the file CLI and the REPL.
It compiles a successful result from `engine.AnalyzeTypes` and never
falls back to interpreter execution. The compiler consumes the expanded
AST, resolved binding IDs, checked literal types and operator table; it
does not duplicate name resolution or static checking.

```go
checked := engine.AnalyzeTypes("sample.mk", "let x = 40; x + 2")
program, diagnostics := compiler.Compile(checked)
if len(diagnostics) == 0 {
    result := vm.Run(program)
    // result.Value or result.Diagnostics
}
```

Version 1 encodes each instruction as one opcode byte plus a little-endian
uint32 operand. Jump targets are absolute instruction indices. Ordinary
branches are forward; `JumpBack` is strictly backward. The source map has one span per instruction. The constant pool
stores scalar literals; root bindings use independent slots selected
from resolved binding IDs. Loop-local and iteration bindings use distinct
slots within the root or a function frame. A declaration or assignment leaves its value
on the stack, and earlier statement values are popped. Halt returns the
last value (or no value for empty input). Return exits with the top value,
abandoning pending expression operands. Pools, source maps and version
metadata are in-memory Go structures; there is no persisted bytecode
file or loader ABI yet. Version 1 is independent of LLVM IR. The optional
[LLVM experiment](../jit/README.md) lowers a limited subset of the same
validated image. See [VM acceptance and measurements](../conformance/baselines/2026-12-16.md)
for the conformance scope and costs.

Each inlined macro has a call-site frame and a half-open instruction
range in `Program.MacroSites`. Ranges are nested or disjoint, in source
emission order with parents before children. A diagnostic walks the
matching ranges inside out at the failing instruction and at each caller.
Creating a closure inside a macro does not attach that call site to later
invocations. Appending a REPL submission preserves all prior ranges.

Supported: scalar literals, checked numeric literal fitting, root let
and direct assignment, unary/binary arithmetic and comparison,
integer complement (Complement), bitwise and checked shifts (Binary), short
circuit, if/else, top-level return, arrays, tuples, hash map literals and indexing. Arithmetic,
equality and index semantics reuse the existing value-level operations.
Hash map pairs are evaluated in source order, key before value. `CheckHashKey`
checks the top value without consuming it; `HashMap n` consumes `2*n` values
in key/value order and constructs a fresh map using the runtime hash identity.
Repeated keys retain the last value. The pair count is bounded by half the stack
limit. Hash map entries/keys/values and collection len/get are supported by a
closed table of intrinsic operations. Mixed updates are described below.
`Tuple n` consumes `n` positional operands in source order and constructs a
fresh tuple, distinct from Array. The operand must be between 1 and MaxStack;
`()` is Unit (not an empty tuple). Indexing reuses the runtime positional
lookup, including negative and missing indices. Tuples support len and get. Module export tuples use the checked namespace layout.
`RecordNew` consumes field initializers in source order, then places them in
checked nominal layout order. `RecordField` verifies the nominal layout and
reads a named field. A bounded record plan table stores concrete descriptors
and field names, also used by struct destructuring plans. Struct declarations
produce Unit. Field-only assignment paths use RecordCapture and RecordCommit: the former
captures the original immutable parents and old leaf before RHS effects; the
latter rebuilds parents, updates the root slot (or its capture cell), and
returns the assigned leaf.
`Destructure p` checks an in-memory preorder pattern plan against the top
value without consuming it. Plans contain tuple arities, nominal struct field selections, Unit checks,
wildcards and frame-local binding slots. All checks finish before any slot
is replaced; each successful binding is fresh, including loop captures.
Plans and slot operands are validated and bounded. Tuple let and Array/range
for-in patterns use this same operation, with the iterable evaluated once.
`while` and `for-in` over arrays, lazy ranges and Iterator plans use checked loop identities.
`LoopEnter`/`ForEnter` save the operand-stack depth, `LoopReset` unwinds
pending operands and nested loops for break/continue, and `LoopLeave`
releases the target marker. `ForNext` writes the next iteration binding and
pushes a Bool. `range` uses the same value-level constructor as the
interpreter. Direct identifier compound assignment reads the old slot
before evaluating the RHS.
Monomorphic functions are first-class compiled closures, including nested
functions, recursive declarations and captured mutable bindings. Function
code regions are emitted in a deferred queue, with independent invocation
slots and stacks. Capture cells are created on demand; each declaration
or iteration creates a fresh binding, while assignment updates its
current cell. A recursive declaration reserves its own cell before making
the closure. By-name arguments compile to independent zero-argument
thunks, capturing the caller's binding cells without evaluating the
expression. Loading a deferred parameter evaluates its thunk afresh.
Call-value dispatch validates arity and parameter modes. The existing
static Call opcode is restricted to eager capture-free functions.
MakeTemplate captures the original lexical cells of each generic function.
Specialize selects a precompiled region for a concrete checked signature.
BindOwner fixes the owner of a partially applied associated function.
For aliases, higher-rank parameters, returned functions and nested templates,
ResolveGeneric chooses a precompiled instance using the runtime closure's
template and the checked use-site signature. The compiler links matching
quantified signatures in either declaration order. REPL submissions can add
dispatch entries while preserving previous targets. The shared type expansion
limit bounds indirect growth (4,096 descriptor nodes and depth 128).
NumericParser captures the checked primitive or independent numeric target.
The capability-free
prelude operations (scalar conversions, type, range and Option/Result
constructors) reuse the same runtime builtin objects as the interpreter.
Where static checking accepts a concrete callable value, the VM can load
and invoke it. Entered user calls retain source call-site names and spans;
errors append frames innermost first, without synthetic thunk frames.
Direct print and args calls use explicit VM session options. Function
and template descriptors contain the checked, annotation-erased display
text for Inspect and print. The VM retains no AST for execution.
Tests compare results and runtime diagnostics with typed interpreter
execution. Bytecode validation checks version, instruction boundaries,
operands, jump targets, slots and constants; execution checks stack limits,
uninitialized slots and Boolean control operands.

A source-located compile diagnostic stops the submission before any effects
if an operation cannot be lowered or a bytecode limit is exceeded. The CLI
defaults to the interpreter. Select checked execution with `run --engine=vm`
or `repl --engine=vm`.

Only function blocks with direct `defer` statements emit `OpDeferEnter`
and `OpDeferLeave`. `OpDefer` prefixes one `CallValue`, `Print` or
`CollectionMember` after operand evaluation. Registration consumes those
operands and produces Unit. Leaving a scope runs its registrations in
reverse order without replacing the block result. Loop transfers leave
all exited scopes before `LoopReset`; frame exits unwind remaining scopes.
Validation rejects jumps into a prefixed invocation, missing scopes and
control-flow joins with inconsistent active scopes.

Propagate implements postfix `?` within a checked function. Some and Ok
replace the top operand with their payload. None and Err return the tag
unchanged and discard the current function's other operands and loops.
Validation rejects this instruction at the root and in deferred arguments.

Checked const declarations use their folded initializers in the existing
literal pool and array/tuple/matrix lowering. No constant evaluator runs
in the VM. Matrix takes the row and column counts in the high and low
16 bits of its operand. Their product must be in 1..MaxStack. The VM
consumes that many values in row-major order.

Non-default integer widths, f32 and closed defined scalar types use exact
checked literal descriptors. Convert references a validated in-memory
type-target table and reuses the checked conversion implementation.
A defined type wraps any supported closed base, including composite values
and typed closures. Unwrapping removes exactly one layer. The VM preserves
the captured cells, closure identity, nominal hash keys and immutable
storage of the wrapped value. Function signatures carry the checked type
through specialization. Type declarations produce Unit at runtime.

The file CLI supplies its stream, arguments and grants through
`vmrepl.NewSessionWithModules`. Go hosts can run a compiled program
with `vm.RunWithOptions`. The plain Go API `vm.Run` grants no output and supplies
an empty argument list. Print consumes its eager operands in source order,
produces Unit, and reports writer failures. Arguments returns a fresh Array.
The BuiltinValue allowlist excludes capabilities. Dedicated instructions
use host grants for files, modules and input.

CollectionMember uses a closed table of operations and operand counts.
`Iterator.unfold` consumes a seed and a compiled callback without a receiver.
String `iter()` advances by UTF-8 decoding units, preserving invalid bytes.
For a union, each alternative must support the same checked operation.
Iterator iter/map/filter/take/collect and HashMap entries/keys/values reuse
value-level implementations. Lazy transformations call compiled closures
only on demand, retaining lexical cells and fresh cursors on replay.
Array map/filter/sort and Result andThen/orElse use the shared builtin
callback adapter. Array first/last/rest/reverse and String operations use
the same value functions as the interpreter. The internal slice entry
consumes receiver, start and stop, in that order. Omitted endpoints become
zero and the largest i64, clipped to element or code-point length.
The matrixSlice entry consumes the Matrix and two start/stop pairs in axis
order. SliceGuard after a lookup skips all bound evaluations and the slice
instruction on absence, leaving None on the stack.
Callback frames
share the VM call-depth bound and preserve already evaluated by-name inputs.
No AST evaluator fallback is used.

Local user methods and concrete interface-constrained generic calls use
ordinary compiled closures and checked signatures. Method declarations
reserve lexical cells before creating their closures. Generic methods share
the existing specialization cache. A constrained call uses the checked
conformance witness and the original root method slot; it never performs
runtime name lookup.

EnumNew uses a validated nominal variant descriptor and preserves payload
evaluation order. MatchPattern consumes a subject and pure literal operands,
then tests a bounded preorder plan. Tuple/record/binding steps share the
destructuring machinery; enum identity, Option/Result tags and scalar
literal equality extend it. A successful pattern installs fresh binding
slots only after the complete match. Guards are evaluated in source order
only for successful patterns; the subject is evaluated once. MatchFail is
a defensive runtime diagnostic for invalid non-exhaustive bytecode.

The VM REPL compiles each accepted submission onto an append-only in-memory
program image. Previous instruction indices, function and specialization
IDs, capture cells and root slots remain stable. Only the new entry point
executes; earlier output and side effects are never replayed. Analysis and
compile failures do not commit. Runtime failure retains executed root cells
and reconciles visible bindings, while type/macro declaration rules follow
the shared checked session.

For an explicitly registered built-in type, DynamicPack takes only the
payload. Its plan retains the checked type even for an empty Array.
DynamicResolve loads the corresponding len or iter operation.

For a nominal type, DynamicPack uses the checked source and target contract
plus one compiled method closure per required member. DynamicResolve selects an
installed witness by nominal layout and contract identity, then supplies
the original receiver and compiled closure to CallValue. Registration is
local to the VM session and survives incremental REPL compilation. There
is no interpreter method lookup or structural name fallback. Imported
witnesses use the compiled module's method slots.

Mixed assignment paths use UpdateBegin, UpdateField, UpdateIndex and
UpdateCommit. Each subscript is evaluated and checked before the next
coordinate or RHS, then the captured immutable containers are rebuilt
inside-out. Final HashMap insertion is allowed for plain assignment only;
compound assignments require an existing key. Array updates use the same
value-only primitive as the interpreter, with no AST execution. UpdateDense
captures a fixed or dynamic dense parent. IndexAdvance validates one
coordinate at a time and appends the immutable replacement to the same
snapshot before running the RHS.

Multi-coordinate reads use IndexStart, forward IndexGuard branches and
IndexAdvance. A failed lookup or dynamic rank mismatch skips unused
coordinates and yields None. A final lookup preserves stored Option values.
Sequence selects a checked constructor, rank conversion, reshape, explicit
broadcast or numeric operation in the low byte and a TypeTargets index
in the remaining bits. Empty numeric sequences retain their element type.
CollectionMember covers metadata, views and compiled map callbacks. Its
high 16 bits can override the default arity for get, transpose and sort.

Input supports direct checked input() and input(prompt) calls using the
existing value-only line reader. The VM receives an optional Stdin grant;
nil returns Err(input_unavailable). CLI and REPL share one buffered line
stream with source/program input, preserving EOF, CRLF, UTF-8 and prompt
failure semantics. Module grants are independent.

Checked module snapshots are linked into separate root initialization regions
in the same validated bytecode image. ModuleImport is tied to a checked
namespace identity; no runtime filesystem path is evaluated. Initialization
is lazy, cached only after ModuleFinish, and shares the caller's output/input
grants and call-depth limit. Distinct source units have independent binding
IDs and globally unique root slot addresses. Exported values, closures,
named generic templates, imported method witnesses and associated members
are resolved from the checked descriptors. Failed initialization clears its
unfinished slots; completed dependency modules remain cached. REPL sessions
reconcile actual initialized namespace identities and preserve earlier
closures without executing module initialization twice. The CLI supports
explicit --module-root for run and repl; general file I/O remains separate.

### Host callbacks

The zero-operand HostCallI64 instruction consumes a String and an i64,
then pushes a Result. The machine uses the current session's dispatcher.
No host function pointers enter the constant pool, value builtin table
or module source. See [the grant contract](../../docs/reference/standard-library.md#host-callbacks).

### File capabilities

Direct calls to `read_file(path)` and `write_file(path, text)` emit ReadFile
and WriteFile. They consume one and two stack values respectively, take no
instruction operand, and return the same Result as the interpreter. The embedded
`std:fs` wrappers use ReadBytes and WriteBytes with the same arities and
no operand. These operations are excluded from the value builtin table. Bytecode
contains no filesystem grant. RunWithOptions and NewSession use the host's
`vm.Options.Files` for the lifetime of that execution or session.

`monkey run --engine=vm --fs-root data main.mk` grants reads under data.
Adding `--fs-write` enables writes under that same root. Without a grant
all four operations return `Err(permission_denied)`. A module root only allows
source resolution. CLI REPL sessions do not grant general file access.
InputStream is a zero-operand instruction that captures the current input
grant without reading. CollectionMember dispatches lazy stream transforms,
next, collect, use and close. The scoped callback runs on the same VM.
Returning a diagnostic still releases the input lease. See [one-shot streams](../../docs/design/stream-boundary.md).
