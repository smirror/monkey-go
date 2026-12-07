# Typed execution

Run, check, or interactively evaluate programs with static type checking:

```sh
./monkey check --types program.mk
./monkey run --types program.mk
./monkey repl --types
```

```monkey
let xs: Array[i64] = [1, 2, 3];
let double = fn(x: i64) -> i64 { x * 2 };
print(double(xs.get(0).unwrapOr(0))); // 2
```

The default execution mode is dynamic. The `--types` flag checks names
and types before executing any program expression. A failed check never
falls back to dynamic execution. Plain `check` checks syntax and macro
expansion only; neither check mode executes program expressions.

Typed conditions and logical operators require Bool. Type-annotated declarations,
explicit generic functions, annotated higher-rank callables, named types,
constants and non-default numeric widths require typed execution.

In the typed REPL, successful declarations and mutations remain visible
across submissions. A failed static check changes neither runtime state
nor macro definitions. A runtime failure retains effects that already
occurred, including output and writes; declarations not reached during
execution are not installed (type declarations and macros follow their
separate declaration rules). Constant initializers are checked and folded
before execution; invalid initializers prevent execution of the submission.

Typed imports require an explicit module-source grant; see
[typed modules](typed-modules.md). Static checking does not prevent all
runtime errors. For rules on annotations, inference, assignability and
narrowing, see [static type checking](type-checking.md).
