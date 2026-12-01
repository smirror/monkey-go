# Static type model (design baseline, #252)

This is the shared descriptor foundation of the implemented static checker
and opt-in typed interpreter. See [type checking](type-checking.md) and
[typed execution](typed-execution.md) for the supported boundaries.

## Model
The independent `types` package represents immutable structural descriptors.
Type IDs encode constructor structure and argument identity. Internal IDs retain
an angle-bracket encoding (for example Array<i64>); source annotations use
square brackets (Array[i64]). The encoding is not source syntax. Equality is
structural (alpha-equivalent for quantified types), not pointer identity or
`object.Object.Type()`. Built-in integer
and float types use Rust-style names; unannotated literals default to i64 and
f64 unless contextual literal inference provides another supported width.
Only i64/f64 have existing numeric runtime representations; descriptors for
other widths do not enable their use (#267). Bool, String, Unit, None, Never
and Range have distinct descriptors. Never denotes unreachable/no normal
return; it is not Unit, None, or a runtime object. Invalid input and unresolved
inference variables are not dynamic types. Runtime `type()` still reports
the current uppercase object tag. No source syntax or tag is changed here.

Array[T], HashMap[K,V], Option[T], Result[T,E], nonempty Tuple, Ref[T],
function signatures (including by-name evaluation mode), and normalized
unions are representable. Tuple/Ref runtime semantics, nominal declarations
and recursive named types are subsequent work. None is the absent tag and
may widen to Option[T]; direct indexing has the T | None contract; get has
Option[T]. Quantified callable descriptors support explicit higher-rank
annotations; instantiation uses fresh variables and capture-avoiding
substitution.
A present Some(None) or Some(Unit) is not absence. Function parameter
mutability is local, not a signature component.

## Inference and constraints
Use local/bidirectional inference: expected type flows into literals,
initializers, arguments and branches; expression types flow back out.
Equality constraints use type variables with unique identities, structural
unification, substitution, occurs check and transactional failure. Unification
does not solve overloads, subtyping or arbitrary union constraints. It does
not silently default unresolved variables to Any. Normalized unions flatten,
deduplicate, remove Never and sort structurally. Unordered union-variable
matching is deferred; use explicit annotations or checker constraints where
necessary. Assignability is separate: identical concrete types, Never as
bottom, union membership/widening, None to Option[T], and payload widening
for immutable tagged values. Array, HashMap and Ref remain invariant.
Numeric assignment permits only exact contextual integer-literal fitting to
f64, not implicit conversion of variables. Proven function polymorphism uses
value restriction and rigid explicit variables, including higher-rank
annotations. Flow-sensitive narrowing excludes unsafe captured/deferred cells.
Constraint inference and broader annotation omission remain provisional;
record/enum identity and typed imports are subsequent issues. Never and unsupported numeric widths must not acquire runtime values
merely because a descriptor exists.

## Operator contracts
The initial operator table reflects current runtime rules. Integer arithmetic
is checked; f64 operations must produce finite values. Arithmetic between
i64 and f64 promotes the i64 operand (may round); mixed comparisons instead
compare represented values exactly. Remainder is integer-only. String
addition concatenates; ordered string comparison is not currently defined.
Equality is allowed across ordinary concrete types and uses the shared runtime equality contract, including structural arrays
and maps after #260. Logical operators and ! use existing truthiness in
compatibility mode, but typed mode requires Bool; &&/|| short circuit. Union arithmetic needs narrowing or a future all-members
rule; it cannot assume the successful variant. The operator query reports
result and required evaluation mode, not calculated values.

Explicit int/float/string conversion is distinct from assignment and numeric
arithmetic promotion. The current scalar source/target table is retained;
parsing, range checks, rounding, overflow and finite-value checks still
occur at runtime. Unsupported widths are rejected by the operator and
conversion queries until #267. No implicit transitive conversion graph.

## Integration
The parser consumes descriptor names for type syntax; the semantic pass
provides stable lexical/loop IDs, and the checker emits source-positioned
diagnostics and checked types. Typed execution lowers the checked AST to the
existing interpreter representation. Compiler/VM should consume checked types
and operation modes, not infer types independently. Resolved structural IDs
can be serialized; unresolved variable IDs are session/process-local and
must not appear in exported signatures. A full HM algorithm, Any fallback,
nominal type registration and new runtime layouts are not delivered here.
