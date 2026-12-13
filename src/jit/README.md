# Experimental LLVM ORC PoC

This is an optional, out-of-process ORC experiment, not a default engine.
Install LLVM with `lli --jit-kind=orc` support. No LLVM libraries are required
to build Monkey. The implementation consumes the same checked bytecode as
the VM and rejects unsupported instructions before spawning LLVM.

```go
checked := engine.AnalyzeTypes("sample.mk", "if true { 40 + 2 } else { 0 }")
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
value, err := jit.Run(ctx, "", checked) // finds lli on PATH
```

Supported initially: i64/Bool/Unit literals, signed arithmetic, equality,
comparison, logical short-circuit, acyclic branches, return. Native integer
overflow, zero divisors and signed division/remainder edge cases are guarded;
faults report a class, not yet full source diagnostics. The stack-shape
analysis checks all reachable joins before generating LLVM IR. No bindings,
loops, functions, heap objects, host I/O, generic specialization or fallback.
The fixed output protocol only returns a scalar result.

`MONKEY_REQUIRE_LLI=1 go test ./src/jit -count=1` runs three-engine
differential checks. Without LLVM, native tests skip but lowering tests run.
The child process and temporary textual IR are intentional for this first
correctness slice; they are not a sandbox. Process startup/IR parse/JIT time
are included in end-to-end latency. No performance claim or adoption
decision until in-process ORC or a persistent runner and measurement are
evaluated separately. #218 remains open.
