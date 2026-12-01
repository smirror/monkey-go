# Static type model (design baseline, #252)

This is the static descriptor foundation. The independent [static checker](static-checker.md)
implements an incremental subset; the interpreter does not yet execute checked types.
The normative runtime language specification remains unchanged until #259.

## Model
The independent `types` package represents immutable structural descriptors.
Type IDs encode constructor structure and argument identity. Internal IDs retain
an angle-bracket encoding (for example Array<i64>); source annotations use
square brackets (Array[i64]). The encoding is not source syntax. Equality is
structural, not pointer identity or `object.Object.Type()`. Built-in integer
and float types use Rust-style names; unannotated literals default to i64 and
f64 unless contextual literal inference provides another supported width.
Only i64/f64 have existing numeric runtime representations; descriptors for
other widths do not enable their use (#267). Bool, String, Unit, None, Never
and Range have distinct descriptors. Never denotes unreachable/no normal
return; it is not Unit, None, or a runtime object. Invalid input and unresolved
inference variables are not dynamic types. Runtime `type()` still reports
the current uppercase object tag. The runtime tag is unchanged; #253 adds source annotation syntax.

Array[T], HashMap[K,V], Option[T], Result[T,E], nonempty Tuple, Ref[T],
function signatures (including by-name evaluation mode), and normalized
unions are representable. Array, HashMap, Option and Result are available in the independent checker;
Tuple, Ref, nominal user declarations and recursive named types are subsequent work. None is the absent tag and may widen to Option[T];
direct indexing has the T | None contract; get has Option[T].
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
bottom, union membership/widening, and None to Option[T]. Containers and
Ref are invariant initially. Numeric assignment does not perform implicit
conversion; the checker can fit integer literals exactly to an expected f64.
The first checker slice generalizes only direct immutable top-level function
declarations; each call has a fresh solver instantiation with rigid caller
variables. Wider generalization,
generic recursion, overload constraints, control-flow narrowing, record/enum
identity and typed imports are subsequent work. Never and unsupported numeric widths must not acquire runtime values
merely because a descriptor exists.

## Operator contracts
The initial operator table reflects current runtime rules. Integer arithmetic
is checked; f64 operations must produce finite values. Arithmetic between
i64 and f64 promotes the i64 operand (may round); mixed comparisons instead
compare represented values exactly. Remainder is integer-only. String
addition concatenates; ordered string comparison is not currently defined.
Equality is allowed across ordinary concrete types and uses the shared runtime equality contract, including structural arrays
and maps after #260. The dynamic operator table retains truthiness; the independent
static checker requires Bool for conditions and logical operators; &&/|| short circuit. Union arithmetic needs narrowing or a future all-members
rule; it cannot assume the successful variant. The operator query reports
result and required evaluation mode, not calculated values.

Explicit int/float/string conversion is distinct from assignment and numeric
arithmetic promotion. The current scalar source/target table is retained;
parsing, range checks, rounding, overflow and finite-value checks still
occur at runtime. Unsupported widths are rejected by the operator and
conversion queries until #267. No implicit transitive conversion graph.

## Integration
#253 adds type syntax, #254 provides stable lexical/loop IDs, and the independent
checker emits source-positioned diagnostics and type/operation side tables.
#256–#259 complete inference and integrate typed execution. Compiler/VM should consume checked types
and operation modes, not infer types independently. Resolved structural IDs
can be serialized; unresolved variable IDs are session/process-local and
must not appear in exported signatures. A full HM algorithm, Any fallback,
nominal type registration and new runtime layouts are not delivered here.
