# monkey-go

[![codecov](https://codecov.io/gh/smirror/monkey-go/branch/main/graph/badge.svg?token=NQRJCUX1MK)](https://codecov.io/gh/smirror/monkey-go)
[![CodeFactor](https://www.codefactor.io/repository/github/smirror/monkey-go/badge)](https://www.codefactor.io/repository/github/smirror/monkey-go)
[![CircleCI](https://dl.circleci.com/status-badge/img/gh/smirror/monkey-go/tree/main.svg?style=svg)](https://dl.circleci.com/status-badge/redirect/gh/smirror/monkey-go/tree/main)
[![CodeScene Code Health](https://codescene.io/projects/28045/status-badges/code-health)](https://codescene.io/projects/28045)
[![Actions Status](https://github.com/smirror/monkey-go/workflows/lint/badge.svg)](https://github.com/smirror/monkey-go/actions)

monkey-go is a Go implementation of the Monkey programming language, originally introduced in [*Writing an Interpreter in Go*](https://interpreterbook.com/). It extends the original language with an interactive REPL, file execution, optional static type checking, and a growing set of language and runtime features.

This README covers getting started and working with the repository. **Language syntax and semantics are documented in [docs/](docs/index.md)** rather than duplicated here.

## Requirements

- Go 1.27.4 or later (as specified in [go.mod](go.mod)).
- Node.js 22.19 or later is optional, for the documentation site only.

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
./monkey repl --types
```

For example, save the following as `program.mk`:

```monkey
let message = "Hello, Monkey!";
print(message);
```

`run` executes the file; `check` parses and expands macros without evaluating it. The optional `--types` flag enables static checking (and typed execution for `run` and `repl`). Running without a subcommand starts the REPL. See [typed execution](docs/typed-execution.md) and [analysis/session behavior](docs/type-analysis-session.md) for details.

### Runtime permissions and arguments

File and module access are disabled by default. Explicitly grant directories as needed:

```sh
./monkey run --fs-root ./data program.mk
./monkey run --fs-root ./data --fs-write program.mk
./monkey run --module-root . main.mk
```

`--fs-root` grants program file reads; `--fs-write` additionally allows writes. `--module-root` independently grants module loading. Grants are not a process sandbox; only use trusted, dedicated directories.

Arguments following the program path are available to the program through `args()`:

```sh
./monkey run program.mk hello "two words"
```

Standard input is available to CLI programs. For syntax, module behavior, built-ins, and other language-level rules, consult the [language specification](docs/language-spec.md).

## Documentation

Start with the [documentation index](docs/index.md), which links to language and implementation references.

- [Language specification](docs/language-spec.md) — normative interpreter semantics and syntax.
- [Static type checking](docs/type-checking.md) and [typed execution](docs/typed-execution.md) — optional type analysis and execution behavior.
- [Pattern matching](docs/pattern-matching.md), [explicit generics](docs/explicit-generics.md), and [type declarations](docs/type-declarations.md) — focused language documentation.
- [Shared semantic IR](docs/semantic-ir.md) and [bytecode v1](docs/bytecode-v1.md) — implementation design.
- [Conformance cases](src/conformance/cases.json) — executable behavior checks shared by execution engines.

Individual documents distinguish implemented behavior from proposals or partial implementations. Changes to language semantics should update the relevant specification, conformance fixtures, and tests together.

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
- `docs/` — language specifications and implementation notes.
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

Import `monkey-go/src/engine` and `os` (and `fmt` for this example). Sessions retain their bindings across calls and must be accessed serially. Host integrations can explicitly grant file, module, or standard-input capabilities through engine options; access is denied by default where applicable. See the [session analysis documentation](docs/type-analysis-session.md) for related semantics.

## Testing

Run the Go test suite:

```sh
go test ./...
```

Run the execution-engine conformance suite and interpreter benchmarks:

```sh
go test ./src/conformance -v
go test ./src/conformance -run '^$' -bench BenchmarkInterpreter -benchmem
```

Lexer, parser, evaluator, and built-in packages also contain native fuzz targets; run them individually with `go test -fuzz`. The test suite includes regression, conformance, and property-based coverage.

## References

- [Writing an Interpreter in Go](https://interpreterbook.com/)
- [The Lost Chapter: A Macro System for Monkey](https://interpreterbook.com/lost/)
- [Writing a Compiler in Go](https://compilerbook.com/)
- [Monkey programming language](https://monkeylang.org/)
