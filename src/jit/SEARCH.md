# Typed differential search (#661)

From the repository root, run the PR sample without LLVM:

```sh
out=$(mktemp -d)
MONKEY_SEARCH_DIR="$out" MONKEY_SEARCH_CASES=64 MONKEY_SEARCH_SEED=661 \
  go test -count=1 -v -timeout=25m ./src/jit -run '^TestTypedSearch$'
```

The defaults are 64 generated cases and seed 661. `0` cases runs just the
six fixed #560 witnesses from [the scalar corpus](../conformance/scalar.go):
increment, discarded evaluation, skipped branch, rare input 31415926,
leftmost failure and guarded division. Two original mutations used the same
increment input. The [workflow](../../.github/workflows/typed-search.yml)
uses [the same script](../../scripts/typed-search.sh) for the PR budget and
a manual 10,000-case run with a selectable decimal seed. Once the workflow
is on the default branch, a maintainer can select **Run workflow** under
**Typed differential search** in Actions. Before merge, use the same entry
point with `RUNNER_TEMP` set to a fresh directory and both `MONKEY_SEARCH_*`
variables (`CASES` and `SEED`) set as above. Both jobs use the typed
interpreter and VM. On failure look in `typed-search-replay` for the log and,
for a confirmed disagreement, the replay files.

`scalar-v1` builds depth-four expression trees by result type: i64 leaves,
negation, `+ - * / %`, comparisons, Bool literals, `&& ||` and conditional
expressions. Literals and arguments mix scalar boundaries with random i64s.
The enclosing `f` is always `i64 -> i64`. This is a bounded sample, not a
proof or an independent oracle: a shared bug can pass. The ordinary
`TestExecutionDiscardOverflow` separately requires the checked addition to
fault at line 1, column 23 even when multiplied by zero.

For a smaller native sample with `llc`, `opt` and `cc` on PATH:

```sh
MONKEY_SEARCH_AOT=1 MONKEY_SEARCH_CASES=8 MONKEY_SEARCH_DIR="$out" \
  go test -count=1 -v ./src/jit -run '^TestTypedSearch$'
```

This adds the three [AOT paths](AOT.md#execution-contract-658), not ORC.
Each variant has the contract's ten-second deadline. Native compilation
also runs on reduction candidates, so `MONKEY_TEST_AOT` alone does not
enable native search. Managed inputs are loop-free and nonrecursive; the Go
test timeout bounds the entire run.

## Reduction and replay

On the first disagreement, the reducer tries smaller subexpressions,
branch arms, literals and arguments using checked AST spans. Every accepted
edit shortens the source, checks again and reruns all selected paths. It
keeps each path's outcome kind and which paths agree on the complete value
or first fault (including position). Values and columns can move. Type
errors, missing results, unsupported lowering and timeouts fail a search
or replay and never count as reductions. This greedy order does not promise
a global minimum.

Use a fresh absolute `MONKEY_SEARCH_DIR` or Go's `-artifacts` flag to keep
`reduced.mk` and `manifest.json`. The manifest includes original source,
seed, generator version, budget, depth, paths, tool versions, mutation mode
and both sets of observations. Replay **trusted files only**, at the same
revision with the recorded tools. It runs the reduced file directly using
the manifest settings, without regenerating the corpus. Unlike a shrinking
step, replay requires every recorded value and fault location to match exactly:

```sh
MONKEY_SEARCH_REPLAY="$out" go test -count=1 -v ./src/jit -run '^TestTypedReplay$'
```

To exercise the failure path without changing production code:

```sh
sample=$(mktemp -d)
go test -count=1 -v -artifacts -outputdir "$sample" ./src/jit -run '^TestTypedInjection$'
MONKEY_SEARCH_REPLAY=$(dirname "$(find "$sample" -name reduced.mk -print -quit)") \
  go test -count=1 -v ./src/jit -run '^TestTypedReplay$'
```

The test replaces the first `e * 0` with zero only in the VM's source,
then checks and compiles that version. On darwin/arm64, Go 1.27.5, one
run detected **3/3** deliberately exposed overflows (one mutation, not
three distinct bugs). Detection and shrinking took 4.34 ms, excluding
artifact writing and replay. Complete source sizes including the trailing
newline were 57→57, 88→59 and 96→59 bytes (241→175 total, 27% smaller).
Seed 661 took 0.81 s for 10,000 generated plus six fixed managed cases;
eight generated plus six fixed on five paths took 3.19 s with LLVM 23.1.8.
Timings are illustrative, not thresholds. Promote confirmed bugs to ordinary
fixtures with an independently checked expectation, not a generator seed.
