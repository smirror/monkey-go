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

Provisional preferences (C/C as of 2026-12-02), on hold for grammar discussion;
not finalized and not authorization to implement these changes:
4. Infer operator constraints; decide their grammar, representation and exposure in signatures after discussion.
5. Broader/whole-function type inference; decide the grammar and permitted annotation omissions after discussion.

Existing conservative constraints and annotation requirements remain until these decisions are revisited. Higher-rank support must not force a premature decision on either item.

Implemented on the M4 integration branch (#288): combine #285–#287; scalar and narrowing rules; bracket type application; opt-in checked interpreter lowering and REPL reconciliation; tagged/literal pattern matching; annotation-directed higher-rank quantified function types and safe instantiation.

Remaining boundaries: arbitrary constraint solving and annotation omission (4/5); broader higher-rank inference/subsumption; typed imports; additional pattern forms; Compiler/VM lowering and eventual default-mode migration. No unchecked fallback or implicit generalization of mutable cells.
