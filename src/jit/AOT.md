# Linking the checked scalar subset (#219)

Use this experiment for a trusted, self-contained calculation that will
run repeatedly. The ordinary CLI, REPL and Go build require no LLVM
installation. The VM remains the general bytecode engine. The [ORC
experiment](README.md) and this one share `jit.Lower`, including all
its type, control-flow, arithmetic and instruction limits.

## Build and run

Use a fresh, writable directory in `TMPDIR`. Run from the repository
root with Go, [LLVM llc](https://llvm.org/docs/CommandGuide/llc.html)
and the platform C compiler driver on PATH. The tested targets are
macOS arm64 (Mach-O, LLVM 23.1.7, Apple clang 21) and the native
Ubuntu 26.04 amd64 CI runner (ELF, distro LLVM and cc). Build for the
current host. Cross-compilation and a portable object ABI are outside
this experiment.

```sh
set -eu
out=$(mktemp -d "${TMPDIR:?}/monkey-aot.XXXXXX")
go build -o "$out/emit" ./src/jit/testdata/emit.go
cat > "$out/loop.mk" <<'MONKEY'
fn sum(limit:i64)->i64 {
    let mut total=0
    for i in range(limit) { total+=i }
    total
}
sum(1000)
MONKEY
"$out/emit" "$out/loop.mk" > "$out/loop.ll"
llc -O2 -filetype=obj -relocation-model=pic "$out/loop.ll" -o "$out/loop.o"
cc "$out/loop.o" -o "$out/loop"
"$out/loop"  # i64:499500
```

`emit` accepts one source file. It returns a nonzero status and writes
diagnostics to stderr on failure. Check each exit status before using
the output. For the optional IR optimization pass, insert
`opt -passes='default<O2>' -S "$out/loop.ll" -o "$out/optimized.ll"`
before llc and give llc the optimized input instead. To compare ORC on
the original IR, run `lli --jit-kind=orc "$out/loop.ll"`.

The object defines C entry point `main`. The platform driver links the
startup objects and system C runtime for `printf` and `exit`. The observed
Mac executable links libSystem, with no Go runtime or LLVM shared library.
The generated functions exchange i64 scalars. No heap pointers, dynamic
dispatch, general symbol imports, runtime file access or GC roots cross
this boundary. Adding boxed data or calls into the Go runtime would need
an explicit ownership and symbol-resolution contract. The executable is
native code. Use trusted tools, set a time limit for unbounded loops and
provide external isolation if needed.

Successful execution prints one line, `i64:<signed decimal>`, `bool:0`,
`bool:1`, `unit` or `none` (empty program). Integer overflow exits 101,
division by zero 102 and remainder by zero 103. On such a fault stdout
contains the bytecode instruction index. Only a host with the original
program and its source map can recover the operator location.

## Execution contract (#658)

[The fixtures](cases_test.go) specify the expected scalar type and value
or the first arithmetic fault and its one-based operator line and column.
They are not snapshots of any engine. The original 26 successful programs
and 9 faults are joined by two expressions whose operands fail differently
and a multiline remainder fault. Short-circuit cases must not evaluate the
faulting operand. The native fault PC is resolved through the source map
from the same bytecode program that was lowered.

```sh
# No LLVM installation required for the comparator and both Go engines.
go test -count=1 -run 'Execution|Observation|OutputOrder|UnsupportedLowering' ./src/jit

# With llc, opt, cc and lli on PATH, from the repository root:
out=$(mktemp -d)
MONKEY_TEST_AOT=1 MONKEY_REQUIRE_LLI=1 go test -count=1 -v -artifacts -outputdir "$out" ./src/jit
```

`TestAOT` checks each fixture on five paths:

1. Typed interpreter.
2. VM executing the compiled bytecode.
3. `llc -O0` on the original `program.ll`.
4. `llc -O2` on that same file.
5. `opt -passes='default<O2>' -S` on that file, then `llc -O2` on `optimized.ll`.

The original IR is generated once per case. Comparing 3 with 4 varies
code generation, and 4 with 5 varies IR optimization. The first reported
interval is a starting point for diagnosis, not proof of which component
is faulty. Even unanimous answers must match the independent expectation.
Only a complete run of all 38 cases on all five paths (190 observations)
prints the CI success marker. Unsupported cases, missing tools and timeouts
cannot satisfy the contract. ORC runs separately and is not a sixth vote.

The [typed search](SEARCH.md) reuses these observations and optionally all
five paths on generated expressions. It has a separate native-run switch.

### Reproducing a mismatch

On failure, inspect `execution-contract` in the Verification workflow or
look under `"$out"` for the failed subtest's `report.json`. It contains the
source, expected and observed results, first differing interval, tool versions,
argument vectors and the PC-to-source map. Run `Replay` at the same revision
from the repository root with the same tools on PATH. To isolate a compiler
stage, run the corresponding `Commands` in the artifact directory with the
saved `jit.mk` and IR files. Skip the `opt` step to link the saved optimized
IR directly. An exit code of 102 with stdout `2`, for example, means division
by zero at `SourceMap["2"]`, not source line 2. IR files are available only
for stages that produced them. Inspect the inputs before running any native
code. Remove the local output directory when finished.

This is a finite regression check, not a proof for all programs or an audit
of a shipped binary. Native stdout carries the result protocol, not Monkey
`print` effects. `TestOutputOrder` checks user output and skipped effects
only on the interpreter and VM. Floating-point transformations, external
I/O and unsupported language features are outside the scalar comparison.

## Cost

The following measurements are local, on Apple M4 Pro, Go 1.27.5,
GOMAXPROCS=1, GOGC=100 and GOMEMLIMIT=off.

Each cell is a median in milliseconds. Build times include running the
prebuilt emitter, optional opt, llc and cc. The first run immediately
follows each link. Seven builds per variant alternate order. The last
four rows use 24 new processes per variant after a warmup, rotating order.
VM includes the CLI frontend and a final print. ORC starts from the saved
IR. AOT starts with an already linked executable. All outputs were checked.

| Stage | Sum 1,000 | Sum 1,000,000 | Recurrence 200,000 |
| --- | ---: | ---: | ---: |
| Build | 50.70 | 50.45 | 53.55 |
| Build with opt | 70.01 | 67.33 | 72.21 |
| First run after link | 39.18 | 43.92 | 42.59 |
| First run after link with opt | 39.04 | 42.39 | 42.77 |
| VM | 4.26 | 99.25 | 44.60 |
| ORC | 18.75 | 21.85 | 21.26 |
| AOT | 2.85 | 6.01 | 4.41 |
| AOT with opt | 2.61 | 3.18 | 3.64 |

The sums are 499,500 and 499,999,500,000. For the recurrence, start
with 1 and replace the loop body with
`total=(total*48271+i)%2147483647`. The result is 310,126,697.
The inputs are constants. The optimizer can exploit that fact, including
returning a precomputed sum after overflow checks. These timings do not
establish general loop throughput. For the 1,000-element sum the object
was 1,696 bytes and the executable 33,560 bytes. Warm median peak RSS
was 1,744 KiB for the executable, 6,816 KiB for the VM CLI and 38,296 KiB
for lli. Compile-time peaks are separate. First-run latency varied widely,
from 29 to 213 ms for that executable.

Keep this as an opt-in experiment. A prebuilt native executable is useful
for repeated scalar work. Build cost, platform-specific distribution,
limited diagnostics and the absence of data, module and callback support
make a general AOT backend premature. No new command is installed.
