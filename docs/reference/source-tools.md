# Source tools

## Formatting

```sh
./monkey fmt program.mk
./monkey fmt --diff a.mk b.mk
./monkey fmt --check src/engine/stdlib/*.mk
./monkey fmt --write a.mk b.mk
```

With one file and no mode, `fmt` prints the formatted source. Select one
mode before the paths to check or change several files. Use `--` before
a filename beginning with a dash.

| Mode | Effect | Exit status on a change |
| --- | --- | --- |
| `--check` | Print each path that needs formatting | 1 |
| `--diff` | Print a unified diff with zero lines of context | 1 |
| `--write` | Replace each changed file | 0 |

Formatting parses the source without expanding macros, checking types,
resolving imports or running code. It normalizes spaces and indents by
four spaces per enclosing line of open delimiters. It keeps line breaks
(including CRLF and the presence or absence of a final newline), comments,
literal spelling and the text around interpolation fields. Expressions in
the fields are formatted. Line breaks can affect how Monkey parses a
record literal or a `break` statement. The formatter checks the token text
and line numbers again before returning the result.

All inputs are parsed before any file is changed. Invalid syntax or usage
exits with 2. I/O errors exit with 1. Only `--write` modifies files. It
accepts writable regular files, rejects symlinks and skips unchanged
files. It checks for changes before replacing a file by rename in its
directory, preserving permission bits. The replacement has a new file
identity. Other hard links still point to the old file and additional
metadata such as extended attributes is not copied. Avoid concurrent edits.
An I/O failure on a later rename does not undo earlier replacements.

## Running tests

Save this example as `numbers_test.mk`.

```monkey
import std.test as t

fn test_sum() -> Bool {
    20 + 22 == 42
}

fn test_values() -> Result<Unit, String> {
    let xs = [21, 42]
    t.assert(xs.len() == 2, "expected two values")?
    t.equal(xs.map(fn(x) { x * 2 }), [42, 84])
}
```

```sh
./monkey test numbers_test.mk
./monkey test --engine=vm numbers_test.mk
./monkey test src/engine/stdlib
```

Pass regular files or directories after the options. Each directory must
contain at least one regular `*_test.mk` file. Discovery skips symlinks and
subdirectories. The runner sorts file paths, skips repeated paths and runs
tests in declaration order. It reports `ok` or `FAIL`, the quoted path,
one-based line and column, and the test name. Details go to standard error.
Exit status is 0 for success, 1 for test, discovery or I/O failures, and
2 for incorrect command usage. An empty suite fails.

Both engines check the entire file before running tests. Each top-level
value name starting with `test_` must have a unique, nonempty suffix and
bind an immutable, non-generic function with no arguments. Use `fn` or
`let`. A test passes on `true` or `Ok(())` and fails on `false`,
`Err(message)` or a diagnostic. The only permitted return types are
`Bool` and `Result<Unit, String>`. An assertion returns an ordinary
[Result](standard-library.md#assertions). Use `?` to stop at the first
failure or return the final assertion directly. Ignoring an assertion's
result discards the failure.

### Expected diagnostics

For a negative test, put `// expect-error KIND MESSAGE` on the first
line of a separate file. The whole file is one test. Exactly one diagnostic
must match the kind and full message. For example, these two lines test
integer division by zero.

```text
// expect-error runtime division by zero
1 / 0
```

The kinds `syntax`, `macro`, `semantic` and `type` run analysis only.
`runtime` runs the top-level program. A returned `Err` is a value and
does not match a diagnostic.

### Test isolation

Each test starts in a fresh session and reruns top-level initialization.
Bindings, macros, module caches and input cursors are private. Program
output is discarded, `args()` is empty and `input()` sees EOF. Neither
directory discovery nor loading the main source grants module or data access.

- `--module-root DIR` resolves imports as in [checked file execution](typed-modules.md).
- `--fs-root DIR` grants read-only access to data fixtures.
- With `--fs-root DIR --fs-write`, each test gets a fresh, empty, writable
  subdirectory of DIR as its data root. Existing fixtures in DIR are outside
  that root. The runner removes the subdirectory after success, failure or
  a diagnostic, and reports cleanup errors. A killed process may leave a
  directory behind. Use a dedicated scratch directory.

The runner does not impose a timeout or isolate CPU and memory. Run trusted
test files and keep the Go conformance suite for comparisons across engines.

### Auditing test selection

`./monkey test --shadow DIR [--force-all] [--fixed-input-digest DIGEST] tests`
**still runs every test**, just like normal and release runs. Use a dedicated
private directory outside the grants, one invocation at a time. Stderr lists
proposals and reasons before each file runs. `reduction` counts hypothetical
omissions; `full_wall` measures the full run including analysis, not a speedup.
`--force-all` selects everything.

Only unchanged passes are candidates for omission. The audit compares checked
bodies, calls and initialization, not compiler cache hits. Macros, unresolved
edges, uncontrolled effects and incomplete runs force conservative selection.
File reads require a caller-supplied digest covering **all** fixed file inputs
(including missing files); update it after edits. This asserts stability, not
sandboxing or replay. Engine, executable/runtime, target, optimization and
grants must match. No AOT result is inferred.

A failure outside the proposal disables reuse in DIR. `miss-v1.json` records
the first miss, hashed test and suite IDs, profiles, dependency fingerprints
and outcomes, not source, paths, diagnostics or fixture values. To reproduce,
restore the failing project and inputs locally, write the manifest's `Before`
object as `shadow-v1.json` in a fresh DIR and repeat the same invocation with
the original binary, grants and digest. Keep the original DIR for diagnosis.

## Editor support

Run `go install ./cmd/monkey-lsp` from the repository. Configure your
[LSP 3.17](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/)
client to launch `monkey-lsp` over standard input and output for Monkey
buffers. For a trusted multi-file project, start the server with
`monkey-lsp --module-root /absolute/path/to/project`. For example, in
Neovim, open a Monkey file and run this Lua in the buffer, using your
project path.

```lua
local root = "/absolute/path/to/project"
vim.lsp.start({
  name = "monkey",
  cmd = { "monkey-lsp", "--module-root", root },
  root_dir = root,
})
```

Without a grant, each buffer can use embedded modules only. The client's
workspace settings never grant file access. With a grant, open local
`file:` URIs for `.mk` files under that root. Unsaved text takes precedence
over disk for the same [logical import path](typed-modules.md).
Analysis expands macros and checks types without running the program or
module initializers. Use a dedicated source root and trusted code.

- Open, edit and close notifications update diagnostics for the buffer and
  its importers, including failed imports. A file seen as an imported
  library keeps its export rules until closed. Saving rechecks all open
  buffers. There is no background file watcher.
- Hover shows checked types. Go to definition resolves lexical bindings
  and exported declarations. For computed exports it points to the exported
  expression. Embedded modules have no local source location.
- After a simple name and a dot, completion lists module exports or record
  fields. On incomplete input it retries without the unfinished access,
  then on the prefix alone. Failed checks never reuse an older type result.

The server handles one client serially. It accepts whole documents and
ordered incremental edits, with UTF-16 positions. Stale versions are
ignored. A document is limited to 16 MiB and a framed JSON body to 32 MiB.
