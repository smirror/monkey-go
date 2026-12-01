# M4 language decisions (2026-12-02)

Approved:
1. Bool-only static conditions and logical operators.
2. Implicit numeric fitting for exactly representable literals only; no implicit conversion of variables. Existing mixed arithmetic is separate.
3. Explicit type arguments use f[T](x), resolved against value indexing by binding/type analysis.
6. Higher-rank polymorphism is the target; keep value restriction and explicit evidence for quantified types rather than unsound unrestricted generalization.
7. Narrow stable immutable and uncaptured mutable locals; invalidate on assignments and conservatively at effects/loop boundaries.
8. Pattern matching for Option/Result payloads, with no implicit unwrapping.
9. Staged opt-in typed execution and analysis; ultimately static by default, no silent dynamic fallback.
10. Retain effects and executed bindings after a runtime error; reconcile persistent type and lexical state with actual execution.

On hold for grammar discussion (not final language requirements):
4. How operator constraints are represented/inferred and exposed in signatures.
5. How far annotations can be omitted in explicit generic declarations and which inference rules are used.

Existing conservative constraints and annotation requirements remain until these decisions are revisited. Higher-rank support must not force a premature decision on either item.

Implementation sequence: combine #285–#287; scalar and narrowing rules; bracket type application; checked interpreter lowering and REPL reconciliation; tagged pattern matching; higher-rank quantified function types and safe instantiation. Compiler/VM uses checked IR; generic representation/optimization is a separate stage.
