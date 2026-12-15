# One-shot line streams

`input_stream()` constructs a lazy `Stream[String]` using the session's
existing input grant. Creation, copying and transformation perform no I/O.
The interpreter and VM use the same reader and stream implementation.
The VM runs compiled callbacks. SMT rejects the external effects.

```monkey
let lines = input_stream().map(fn(s) { s.len() }).filter(fn(n) { n > 0 })
let first = lines.take(2).collect()
first // Ok([3, 2]) with lines "one", "", "hi"
```

| Operation on Stream[T] | Result |
| --- | --- |
| map(fn(T) -> U) | Stream[U] |
| filter(fn(T) -> Bool), take(nonnegative i64) | Stream[T] |
| next() | Result[Option[T],String] |
| collect() | Result[Array[T],String] |
| close() | Result[Unit,String] |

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
  and close it **before** leaving early (including return, break or ?).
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
