# monkey-go

[![codecov](https://codecov.io/gh/smirror/monkey-go/branch/main/graph/badge.svg?token=NQRJCUX1MK)](https://codecov.io/gh/smirror/monkey-go)
[![CodeFactor](https://www.codefactor.io/repository/github/smirror/monkey-go/badge)](https://www.codefactor.io/repository/github/smirror/monkey-go)
[![CircleCI](https://dl.circleci.com/status-badge/img/gh/smirror/monkey-go/tree/main.svg?style=svg)](https://dl.circleci.com/status-badge/redirect/gh/smirror/monkey-go/tree/main)
[![CodeScene Code Health](https://codescene.io/projects/28045/status-badges/code-health)](https://codescene.io/projects/28045)
[![Actions Status](https://github.com/smirror/monkey-go/workflows/lint/badge.svg)](https://github.com/smirror/monkey-go/actions)

monkey-go is a Go implementation of the Monkey programming language, originally introduced in [*Writing an Interpreter in Go*](https://interpreterbook.com/). It extends the original language with an interactive REPL, file execution, optional static type checking, and value-oriented language and runtime features.

This README covers getting started and working with the repository. **Language syntax and semantics are documented in [language reference](docs/reference/index.md)** rather than duplicated here.

## Requirements

- Go 1.27.4 or later (as specified in [go.mod](go.mod)).
- Node.js 22.19 or later is optional, for the documentation site only.
- Z3 is optional, for SMT verification only.

## Quick start

Start the REPL directly:

```sh
go run main.go
```

Or build the CLI:

```sh
go build -o monkey .
./monkey repl
```

Enter `exit` or press Ctrl+D to leave the REPL. Multiline input is supported, and bindings remain available between submissions.

Run or check a `.mk` source file:

```sh
./monkey run program.mk
./monkey check program.mk
./monkey check --types program.mk
./monkey run --types program.mk
./monkey run --engine=vm program.mk
./monkey repl --types
./monkey repl --engine=vm
```

For example, save the following as `program.mk`:

```monkey
let message = "Hello, Monkey!";
print(message);
```

The interpreter remains the default for `run` and `repl`. Use `--types` to enable static checking or `--engine=vm` to select the experimental VM, which always checks. Plain `check` parses and expands macros. Neither check mode runs the program. Running without a subcommand starts the REPL. See [typed execution and migration](docs/reference/typed-execution.md) for current defaults, diagnostics and the planned transition.

### Formatting

Use `./monkey fmt program.mk` to preview, `./monkey fmt --diff program.mk`
to see changed lines, and `./monkey fmt --write program.mk` to apply them.
For CI, `./monkey fmt --check src/engine/stdlib/*.mk` lists files that need
[formatting](docs/reference/source-tools.md#formatting).

### Runtime permissions and arguments

Checked code can use [embedded Monkey modules](docs/reference/standard-library.md#embedded-monkey-modules)
for sequences, [search](docs/reference/standard-library.md#searching-iterators),
[Option and Result](docs/reference/standard-library.md#option-and-result-transformations),
assertions, math, byte conversion, checksums, CSV, JSON,
[regular expressions](docs/reference/standard-library.md#regular-expressions)
and [dates and times](docs/reference/standard-library.md#dates-and-times).
For example, after `import std.math as math`, `math.sqrt(4.0)` returns `Ok(2.0)`. External
file and module access requires an explicit directory grant. For binary files,
use [std:fs](docs/reference/standard-library.md#binary-files) with a file grant.

```sh
./monkey run --fs-root ./data program.mk
./monkey run --fs-root ./data --fs-write program.mk
./monkey run --module-root . main.mk
./monkey check --modules --module-root . main.mk
```

[Check a project](docs/reference/typed-modules.md#inspecting-a-project) with
`--modules` to list imports, source hashes and public signatures without
running module initializers. For diagnostics, type information, definitions
and member completion while editing, install the separate
[Monkey language server](docs/reference/source-tools.md#editor-support)
with `go install ./cmd/monkey-lsp`.

`--fs-root` grants program file reads; `--fs-write` additionally allows writes. `--module-root` independently grants module loading. Grants are not a process sandbox; only use trusted, dedicated directories.

Arguments following the program path are available to the program through `args()`:

```sh
./monkey run program.mk hello "two words"
```

Standard input is available to CLI programs. For syntax, module behavior, built-ins, and other language-level rules, consult the [language specification](docs/reference/language-spec.md).

### Optional verification

```sh
./monkey verify --function name program.mk
```

Verify integer safety and optional function contracts using Z3. See [SMT verification](docs/reference/verification.md).
Write [inline contracts](src/parser/CONTRACTS.md) with `requires` and `ensures`. The [scalar compiler experiments](src/verify/README.md) compare generated code with checked expressions.

## Documentation

- [Documentation](docs/index.md)
- [Language reference](docs/reference/index.md) — syntax, examples, type rules, built-in functions and runtime behavior.

Changes to language semantics should update the relevant reference and conformance tests together.

### Local documentation site (optional)

The `docs/` Markdown files are also used by a [Blume](https://useblume.dev/) documentation site:

```sh
npm install
npm run docs:dev
npm run docs:build
npm run docs:validate
npm run docs:preview
```

The static output is written to `dist/`. Documentation tooling is independent of the Go build and tests.

## Repository layout

- `src/` — lexer, parser, interpreter, runtime, static analysis, and tests.
- `src/conformance/` — execution-engine conformance fixtures and benchmarks.
- `docs/` — language reference.
- `main.go` — CLI entry point.

Go packages and their tests live under `src/`. Imports using older paths such as `monkey-go/<package>` should use `monkey-go/src/<package>` instead.

## Embedding in Go

The `monkey-go/src/engine` package exposes a session API for host applications:

```go
session := engine.NewSession(engine.Options{
    Stdout: os.Stdout,
    Args:   []string{"hello"},
})
result := session.Execute("example.mk", "let x = 40; x + 2")
if len(result.Diagnostics) == 0 {
    fmt.Println(result.Value.Inspect()) // 42
}
```

Import `monkey-go/src/engine` and `os` (and `fmt` for this example). Sessions retain their bindings across calls and must be accessed serially. Host integrations can explicitly grant file, module, or standard-input capabilities through engine options; access is denied by default where applicable. For static checking, set `Typed: true`. See [Go embedding options](docs/reference/typed-execution.md#embedding-in-go) for checked interpreter and VM sessions and the [engine package documentation](src/engine/README.md) for analysis-only sessions.

## Embedding in C and C++

The optional [C API](src/embedding/README.md) runs the checked interpreter or VM in a persistent session. The [C sample](src/embedding/testdata/host.c) registers a callback and calls a Monkey function. The [C++ sample](src/embedding/testdata/host.cpp) covers lifetime, threads and exceptions. Neither engine requires LLVM.

[Lean, Haskell, Rust and Zig examples](src/embedding/README.md#additional-hosts) use the same C API to call Monkey and receive callbacks in the host language.

## Testing

Run the [Monkey tests](docs/reference/source-tools.md#running-tests)
for the embedded standard library in either checked engine.

```sh
./monkey test src/engine/stdlib
./monkey test --engine=vm src/engine/stdlib
```

Run the Go test suite:

```sh
go test ./...
```

Run the execution-engine conformance suite and interpreter benchmarks:

```sh
go test ./src/conformance -v
go test ./src/conformance -run '^$' -bench BenchmarkInterpreter -benchmem
```

For phase-by-phase timings, typed workloads, and fresh CLI process latency/RSS,
see [performance measurement](src/conformance/PERFORMANCE.md).

Lexer, parser, evaluator, and built-in packages also contain native fuzz targets; run them individually with `go test -fuzz`. The test suite includes regression, conformance, and property-based coverage.

## References

- [Writing an Interpreter in Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System for Monkey](https://interpreterbook.com/lost/)
- [Writing a Compiler in Go](https://compilerbook.com/)
- [Monkey programming language](https://monkeylang.org/)
