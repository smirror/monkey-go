# M4 language decisions (2026-12-02)

Confirmed decisions:
1. Bool-only static conditions and logical operators.
2. Implicit numeric fitting for exactly representable literals only; no implicit conversion of variables. Existing mixed arithmetic is separate.
3. Explicit type arguments use `f[T](x)`, resolved against value indexing.
6. Higher-rank polymorphism is the target; preserve value restriction and safe quantification.
7. Narrow stable immutable and uncaptured mutable locals; invalidate on writes and effects.
8. Pattern matching for Option/Result payloads, without implicit unwrapping.
9. Stage the transition to static checking, initially opt-in, eventually static by default; no silent fallback.
10. Retain executed REPL state after a runtime error, reconciling lexical and type state with actual execution.

Provisional preferences (C/C), on hold pending grammar discussion:
4. Constraint inference and how constraints are represented in signatures.
5. Broader type inference and permitted annotation omissions.

Do not treat 4 or 5 as finalized. Retain the conservative existing checker
until the grammar decisions are resolved. Other confirmed changes may
land independently. This PR implements 1 and 2 in the checker; the remaining
items are tracked by #201 and #255–#259.
