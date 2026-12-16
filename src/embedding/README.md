# Embedding Monkey in C and C++

This experimental library runs a checked [interpreter or VM session](../../docs/reference/typed-execution.md#embedding-in-go) inside a trusted host. It requires a native Go toolchain with cgo and a C compiler. It uses neither LLVM nor the JIT. The regular CLI still builds with `CGO_ENABLED=0`.

## Build and run

From the repository root on macOS arm64 or Linux amd64, use Go from
`go.mod`, C11 and C++17. The [smoke test](testdata/check.sh) builds a
shared library and both examples in a temporary directory, runs them with
assertions enabled and removes its outputs. CI uses Ubuntu 26.04.

```sh
bash src/embedding/testdata/check.sh
GOEXPERIMENT=cgocheck2 go test -race -count=5 ./src/embedding
GOEXPERIMENT=cgocheck2 bash src/embedding/testdata/check.sh
```

To keep a library for a host, choose an empty build directory. This example
runs the [C host](testdata/host.c) beside the library. For deployment,
configure the native loader to use a trusted library location.

```sh
out=$(mktemp -d "${TMPDIR:-/tmp}/monkey-lib.XXXXXXXX")
lib=libmonkey.so
if [ "$(go env GOOS)" = darwin ]; then lib=libmonkey.dylib; fi
CGO_ENABLED=1 go build -buildmode=c-shared -o "$out/$lib" ./src/embedding
cc -std=c11 -I"$out" src/embedding/testdata/host.c -L"$out" -lmonkey \
    -Wl,-rpath,"$out" -o "$out/host"
(cd "$out" && ./host)
```

Use the generated `libmonkey.h` and library from the same build. Rebuild the
host when changing versions. Keep the library loaded for the process lifetime.
Only one copy of the Go runtime is needed for all sessions in this library.

| Host | Choice and cost |
| --- | --- |
| Go | Use the session API directly for Go values, all diagnostics and explicit I/O grants. |
| C or C++, shared | Build once and load from multiple hosts. On macOS arm64 with Go 1.27.5 and Apple clang 21, the library was 5.90 MB and the C host 34 kB. |
| C or C++, archive | Use `go build -buildmode=c-archive -o "$out/libmonkey.a" ./src/embedding` in a fresh directory and link the archive into each host. On the same Mac the archive was 14.87 MB, the linked C host 6.31 MB. This removes the separate Monkey library at runtime. |

Both [Go build modes](https://pkg.go.dev/cmd/go#hdr-Build_modes) produced the
same API and passed both examples on that Mac. Sizes are decimal, without
stripping or race instrumentation. CI checks races in the Go session tests
and runs the shared library with cgo pointer checks. On the Mac we also
ran both native hosts with `GOFLAGS=-race` on the Go library build.

## Additional hosts

Run one example from the repository root with its toolchain on `PATH`.
The default command above still needs only Go, C and C++. Use `all` to
run all six hosts against one shared library.

```sh
bash src/embedding/testdata/check.sh lean
bash src/embedding/testdata/check.sh haskell
bash src/embedding/testdata/check.sh rust
bash src/embedding/testdata/check.sh zig
bash src/embedding/testdata/check.sh all
```

Each example registers a host function `next`, loads [host.mk](testdata/host.mk)
and calls `step` in the interpreter (1) and VM (2). Two calls with 40 return
42 and 43 as the session counter increases. At the maximum signed 64-bit
integer, `next` reports overflow. Monkey uses zero as the fallback and adds
the counter, returning 3. The hosts also check both signed limits separately.
CI exercises the same Monkey source in the Go session tests. Run the
commands above to check the individual language bindings.

| Tested on macOS arm64 | Integration |
| --- | --- |
| [Lean 4.37.0](testdata/Host.lean) | [C adapter](testdata/lean_host.c) for Lean IO results and the exported callback. |
| [GHC 9.14.1](testdata/Main.hs) | [C adapter](testdata/haskell_host.c) for structs passed by value. Safe calls allow reentry into Haskell. The callback stays live through session close. |
| [Rust 1.99.1](testdata/host.rs) | Direct calls with `#[repr(C)]`. Keep the declarations in sync with `libmonkey.h` when updating the library. |
| [Zig 0.17.1](testdata/host.zig) | `zig translate-c` generates the bindings from the header at build time. |

Lean checks the theorem `nextValue_exact` when compiling the example.
For every `Int64` below its maximum, the Lean callback computes the
mathematical sum `n + 1`. The C guard, cross-language conversions and
Monkey execution are covered by runtime tests only.

## Session and calls

1. Call `monkey_open(MONKEY_INTERP)` or `monkey_open(MONKEY_VM)`. Zero means
   an unknown engine or no remaining IDs. The returned number identifies
   a live session in this library instance. Keep it inside the host process.
2. Optionally call `monkey_register_i64(id, name, fn, ctx)`. Each name grants
   **all code in this session** synchronous access through
   [std:host](../../docs/reference/standard-library.md#host-callbacks).
   A duplicate returns `MONKEY_DUPLICATE` and keeps the original registration.
3. Submit complete REPL inputs with `monkey_eval(id, source)`. Definitions
   and mutations persist. Program output is discarded. There is no file,
   external module or standard input grant.
4. Use `monkey_call_i64(id, name, n)` to evaluate a named call with one
   signed 64-bit argument. It uses normal checked name resolution, including
   macros. The VM appends each accepted input to its program, including
   these calls. Use bounded sessions or put long loops inside Monkey.
5. Call `monkey_close(id)` when idle. Success removes the session from the
   registry and lets Go collect it. Closed IDs are never reused. A stale
   or unknown ID returns `MONKEY_INVALID_HANDLE`.

For example, the C host registers `next` to add one. Its Monkey function
increments a counter and adds it to the callback result. Calling
`monkey_call_i64(id, text("step"), 40)` twice returns 42 and then 43.

`monkey_text` borrows `size` readable bytes of UTF-8 for one call. The library
copies them before use. The limit is 1 MiB. Null with nonzero size, embedded
NUL, invalid UTF-8, a null callback or a name other than one Monkey identifier
returns `MONKEY_BAD_ARGUMENT`. Lengths exclude a terminating NUL. As with any
C interface, invalid non-null pointers or overstated lengths are unsafe.

A `monkey_result` is returned by value and needs no release. Check `status`
first. On `MONKEY_OK`, read `value` only when `has_i64` is set. Evaluation
accepts other results and discards them. A named call returning another
type reports `MONKEY_NOT_I64` after execution. A language error gives
`MONKEY_DIAGNOSTIC` with the first diagnostic in `message`, a NUL-terminated
UTF-8 prefix of at most 255 bytes. Static errors prevent execution.
Runtime errors retain effects already performed.

## Ownership, threads and failures

The host owns the callback and its optional native context until a successful
close. Follow [cgo pointer rules](https://pkg.go.dev/cmd/cgo#hdr-Passing_pointers).
The callback writes its result through `out` and returns zero. Never retain
that pointer. Missing callbacks and nonzero returns become
`Err(callback_failed)` in Monkey. Check arithmetic before using signed C
operations. Catch all exceptions in C++ and return a failure code. Never
unwind or `longjmp` across the boundary.

Independent sessions can run concurrently. Serialize access to one handle.
Reentry, concurrent use and closing a busy session return `MONKEY_BUSY`
without waiting. Retry close after the active call returns. Synchronize
any native state shared across handles. The [C++ example](testdata/host.cpp)
keeps its context alive through close and tests reentry, a concurrent close,
session isolation and exception handling.

A recovered Go panic during evaluation or registration gives
`MONKEY_INTERNAL` and retires that handle. No further callback can run for
it. The library provides no resource isolation or recovery from native
faults, stack exhaustion or fatal runtime errors. Use a separate process
for untrusted programs.
