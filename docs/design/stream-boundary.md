# One-shot line streams

`input_stream()` constructs a lazy `Stream<String>` using the session's
existing input grant. Creation, copying and transformation perform no I/O.
The interpreter and VM use the same reader and stream implementation.
The VM runs compiled callbacks. SMT rejects the external effects.

```monkey
let lines = input_stream().map(fn(s) { s.len() }).filter(fn(n) { n > 0 })
let first = lines.take(2).collect()
first // Ok([3, 2]) with lines "one", "", "hi"
```

| Operation on Stream&lt;T> | Result |
| --- | --- |
| map(fn(T) -> U) | Stream&lt;U> |
| filter(fn(T) -> Bool), take(nonnegative i64) | Stream&lt;T> |
| next() | Result&lt;Option&lt;T>,String> |
| collect() | Result&lt;Array&lt;T>,String> |
| close() | Result&lt;Unit,String> |
| use(fn(Stream&lt;T>) -> Result&lt;U,String>) | Result&lt;U,String> |

## Scoped reads

Use `use` for a prefix whose length depends on the data. For example, a
reader can stop at the first empty line and leave the remaining input
available to its caller.

```monkey
let header = input_stream().use(fn(lines) {
    let mut fields = 0
    while let Some(line) = lines.next()? {
        if line == "" { break }
        fields += 1
    }
    ok(fields)
});
(header, input()) // (Ok(2), Ok(Some(body))) with "A\nB\n\nbody\n"
```

- Entry reserves the input without reading. Missing permission, a closed
  cursor or a conflicting lease fails before the callback runs. A nested
  `use` on this cursor returns `Err(stream_busy)`. The first read still
  selects the pipeline, so the callback can derive a map or filter first.
  An already selected pipeline may enter its own scope.
- The callback runs once. A `return`, a propagated `Err` via `?` or a
  diagnostic exits the callback and triggers cleanup. A `break` exits its
  loop only. Cleanup runs when the callback itself exits. EOF, a completed
  `take` or explicit `close` may release the input sooner.
- Cleanup closes the shared cursor, even if never read. Keeping or returning
  an alias cannot prolong the lease. Read and callback diagnostics and a
  returned `Err` take precedence over a cleanup failure. A successful
  callback becomes `Err(close_error)` if closing failed. Calling `close`
  again reports the same close result and does not close the reader twice.

Explicit `close` is useful when a REPL deliberately keeps a cursor between
submissions. It requires every early exit to remember the handle. A general
`defer` or `with` would need cleanup order and control-flow rules across
arbitrary scopes, including top-level submissions. A callback gives both
engines one existing call boundary and leaves ordinary values unchanged.

## Ownership and termination

- Copies share identity and consumption. The first read selects a pipeline.
  An alias of that pipeline may continue it with next or collect. A distinct
  pipeline over the same cursor cannot start another traversal. Calling
  input(), a competing stream or reentering from a callback returns
  `Err(stream_busy)` before reading or writing a prompt. This error leaves
  the active traversal intact. The REPL host can still read commands between
  submissions using the shared scanner.
- A present item is `Ok(Some(item))`. At clean EOF the active next returns
  `Ok(None)` repeatedly. A completed take closes immediately, even when
  its final item is filtered downstream. take(0) requests no lines. A
  scanner may buffer ahead. Unconsumed lines stay on a borrowed reader.
- collect consumes the remaining items. It releases the input on every
  exit, including a callback diagnostic. Read failures propagate through
  filter and discard the partial collection. A second collect, a read after
  failure, explicit early close or a spent competing pipeline returns
  `Err(stream_consumed)`. A terminal operation never reopens or rewinds.
- close on any alias ends the whole pipeline and is idempotent. A reentrant
  close returns `Err(stream_busy)`. Retain a handle during incremental use
  and close it **before** leaving early, or use a scoped callback.
  Dropping an unfinished cursor does not release the input. Prefer input()
  for one line, or take(n).collect() for automatic cleanup. No implicit
  for-in, yield or conversion from a replayable Iterator is provided.
- Input uses [the existing line, UTF-8 and size rules](../reference/standard-library.md#standard-input).
  Errors include input_unavailable, invalid_utf8, io_error, cancelled and
  close_error. Missing permission is reported on demand. An I/O failure or
  the original callback diagnostic takes precedence over a cleanup failure.
  A later explicit close reports a stored close_error. Normal cleanup failure
  replaces a successful result. No operating system details escape.

## Embedding

`programio.NewLines` borrows a reader. Neither a stream nor the CLI closes
the host's stdin. `NewOwnedLines(ctx, reader)` transfers one interruptible
io.ReadCloser. The host also calls Lines.Close on teardown, including when
the stream was abandoned or never requested. Cancellation closes the reader
once to interrupt a blocked read. Its Close must be safe during Read.
The scanner checks cancellation on both sides of a read, including buffered
lines. Arbitrary Monkey callbacks run to their usual exit. Session operations
are serialized. Stream grants no network or filesystem access.

The scanner buffer is limited to 1 MiB including the delimiter. Exceeding
it is an I/O failure. `collect()` has no total element or byte limit.
Put `take(n)` before filtering to bound the number of input lines.
Placing it after filtering bounds only the output count. Hosts needing a
byte budget must also bound the reader. Closing a reader cannot preempt
CPU-bound callback code.

## File operations

For a bounded image, a binary checksum or a four-byte protocol field,
[readBytes and writeBytes](../reference/standard-library.md#binary-files)
use the same rooted read and write grants as text. A call owns one file
and closes it before returning. No handle escapes to an alias or an
unrelated session. Byte arrays retain ordinary value semantics. The VM
receives instructions, never a host file descriptor. SMT rejects these
external operations.

These workloads already know the filename and can replace the whole
output. Other operations need separate contracts before introduction.

| Operation considered | Decision |
| --- | --- |
| Directory enumeration | Defer until a caller needs discovery. Listing reveals names beyond known paths. A design would need an explicit listing grant, an entry limit, a name-byte budget and stable order. |
| Append | Defer for now. A partial append followed by a retry could duplicate data. Reporting a confirmed byte count and defining competing writers would be necessary for a log sink. |
| Incremental file reads | For now the host can supply owned line input with cancellation. A file-backed cursor would need its own lease per open file, plus limits on open handles and total bytes. Aliases, short reads and cleanup would follow the scoped input rules. |
| Incremental writes | Keep synchronous replacement for small outputs. A future writer must define flushing, partial progress, cancellation and which error is returned at close. |

## Clock and HTTP decisions

The [time module](../reference/standard-library.md#dates-and-times) works on
values. A caller can pass an explicit `Instant` to evaluate the age of a
record, including during replay. The current clock would require a separate
host grant with a test implementation. Calendar conversion needs no such
grant. There is no `now()` function or HTTP client.

The test in `src/engine/stdlib/response_test.mk` reads a release's
`published_at` from an in-memory response. Run it with
`monkey test --engine=vm src/engine/stdlib/response_test.mk` or select
`interp`. The consumer receives a function from a logical resource key to
`Result<Reply, String>`. It handles the status before decoding UTF-8, JSON
and the timestamp. A redirect and an invalid response body can therefore
be tested independently. The fixture also injects transport failures. It
does not invoke a network stack or measure real cancellation latency.

Captured responses suffice for this use case. A live consumer would
need a host transport with the following contract before adding an API.

- Each session starts without network access. A grant would bind a
  specific key to a fixed HTTPS GET endpoint chosen by the host. No
  caller-supplied URL, ambient credentials, inherited proxy settings,
  redirects or automatic retries. Other grants cannot enable requests.
- The host would set a finite deadline and request budget. The deadline
  covers connection setup through the final body read. Cancellation
  interrupts blocked reads and closes the owned response once. Limit
  headers separately and count actual body bytes, including after any
  decompression. Bound both wire and decoded body at 1 MiB each, even
  without a declared length. A larger response fails without a prefix.
- A completed HTTP exchange, including a 3xx or 4xx, would return a
  status and byte array inside `Ok`. Permission, timeout, cancellation,
  size, transport and close failures return `Err` without host details.
  Close before returning. Preserve the first failure if close also fails.
- A buffered response has no open handle. If a real workload requires
  streaming, reuse the [same ownership rules](#ownership-and-termination)
  for a leased body, including cleanup on early exit, diagnostics and
  session teardown. Async syntax is unnecessary for this decision.

## Measurement

Apple M4 Pro, darwin/arm64, Go 1.27.5. Median of five samples with the same
1,024 alternating one- and two-byte lines. Map to length, keep length > 1.
The full result contains 512 values. The first-eight case stops after 16
input lines with Stream. Iterator materializes the input first. The eager
case also maps and filters all values before taking eight. Each timed
iteration starts a new execution environment and scanner. Type checking,
lowering and compilation happen outside the timer.

| Engine | Pipeline | Full µs | First 8 µs | Full B/op | First 8 B/op | Full retained B/result | First 8 retained B/result |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Interpreter | Eager | 584.5 | 647.0 | 1398266 | 1398810 | 26667 | 298 |
| Interpreter | Iterator | 614.5 | 53.7 | 1380466 | 104056 | 17706 | 298 |
| Interpreter | Stream | 588.3 | 11.8 | 1323609 | 27168 | 17707 | 298 |
| VM | Eager | 350.1 | 385.9 | 283280 | 283800 | 26666 | 298 |
| VM | Iterator | 360.6 | 48.3 | 265496 | 85768 | 17706 | 298 |
| VM | Stream | 354.3 | 7.3 | 208624 | 8864 | 17706 | 298 |

B/op counts cumulative allocation. A separate GC experiment measures the
signed live-heap delta while keeping 128 independent output arrays alive
through a second GC. The source string and programs predate the baseline.
This estimates retained output, excluding peak working memory. Tiny roots
are sensitive to runtime noise. Eager filter reserves space for the entire
input. Iterator avoids the intermediate mapped array, and Stream also
avoids the input array. Full traversal times give no consistent speed
advantage. Prefix consumption is where reduced input work matters most.

With an existing array of 1,024 integers the separate Interpreter iterator
benchmark measured 675.3 vs 637.8 µs (eager vs lazy) for all items, and
615.6 vs 34.9 µs for eight. The latter allocated 1,392,881 vs 89,168 B/op.

```sh
go test ./src/conformance -run '^$' -bench '^BenchmarkRuntimeArrayStorage(Stream|Iterator)$' -benchmem -count=5 -benchtime=200ms -cpu=1
```

Both benchmarks also run in the Performance workflow's array-storage job.
