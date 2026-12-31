# Bounded Stream verification

`verify.BuildWithStream` checks a function against **one explicit input
contract**. The ordinary `verify.Build` and `monkey verify` still refuse
stream effects. Building a query does not open a reader, run either engine
or invoke a solver. Only an unsatisfiable counterexample query proves the
claim, under the supplied contract and function precondition.

```go
checked := engine.AnalyzeTypes("prefix.mk", `
    fn f() -> Bool {
        let long = inputStream().map(fn(s){s.len()}).filter(fn(n){n > 1});
        long.take(1).collect() == ok([2])
    }`)
q, err := verify.BuildWithStream(checked,
    verify.Options{Function: "f", Prove: true},
    verify.StreamContract{Lines: []string{"a", "bb"}, End: "unknown"})
if err != nil { return err }
result, err := verify.Solve(ctx, q)
if err != nil { return err }
// Check result.Status == verify.Verified.
```

The filter drops the first line. The second reaches `take`, which ends the
traversal immediately. Removing `take` makes the unknown suffix reachable:
**both** the claim and its negation then give `verify.Failed`. This reports
an unmet safety obligation, not evidence of a particular value in the tail.
An unsupported program or invalid contract instead fails at build time.

## Input and ownership

- `Lines` lists up to 32 decoded UTF-8 lines, without LF delimiters. An
  empty string is a present line. The verifier's expression expansion
  budget also limits total bytes, stages and reads.
- `End` is required. `"eof"` means exactly those lines followed by clean
  EOF. `"io_error"`, `"invalid_utf8"` and `"cancelled"` supply **one** known
  read failure after the prefix. A new cursor on a borrowed reader then
  faces an unknown suffix: even a scanner size error can leave a buffered
  token. A `take(0)` in between neither reads nor resets that suffix.
  `"unknown"` leaves the tail unspecified immediately after the prefix.
  Reading a released owned source under a cancellation contract is also
  outside the model.
- Both `inputStream()` and `input_stream()` create fresh cursors on one
  initially unleased source. By default it is borrowed: a new cursor can
  read the suffix after release. With `Owned: true`, release closes the
  source; subsequent reads on new cursors report `io_error`. Setting `CloseError: true`
  implies ownership and makes cleanup fail with `close_error`.
- `Unavailable: true` models a missing grant. Supply no lines, ownership or
  close failure. Reservation fails with `input_unavailable`; explicit close
  is still allowed. Neither a denied reservation nor `close` reads a line.

## What the query checks

The encoder unrolls the prefix into guarded state changes for the input
position, lease, selected pipeline, take counters, closure and EOF. A copied
handle shares its pipeline. A distinct pipeline competes for the same cursor.
`next` stops at the first kept item; `collect` consumes the remainder or
returns the first read error, never a partial array. `use` reserves before
calling its callback and closes the cursor on exit. Read errors and returned
`Err` values outrank cleanup failure. A callback diagnostic, negative take
or unsafe intermediate expression fails verification even when its value is
discarded. See the [runtime rules](../design/stream-boundary.md) for busy,
consumed and repeated-close behavior.

Function parameters remain symbolic. With `Lines: []string{"a", "bb"}` and
`End: "eof"`, this proves safety for **every** `i64` value of `n`:

```monkey
fn f(n: i64) -> Bool {
    inputStream().filter(fn(s){n != 0}).map(fn(s){n / n}).collect().isOk()
}
```

Moving `map` before `filter` admits the counterexample `n == 0`. The
contract does not quantify over other input sources. As in [ordinary
verification](verification.md), `Prove: true` additionally requires a true
Bool result, and the selected function's pre- and postconditions apply.

## Supported syntax

Use immutable locals, expression statements and a final expression or
value return. Stream handles can be local aliases, method receivers or the
`use` parameter. Use inline single-argument eager callbacks. Their bodies
may capture immutable locals and use checked pure expressions. Stream calls
can occur in method chains, comparisons and short-circuit Boolean expressions.
Bind a result before using it in a more complex pure expression.

This is not a general effect verifier. It does not accept stream inputs or
escapes, arbitrary callback factories, mutation, loops or `?` in stream
blocks, stream effects in ordinary helper calls, `input()` or other host
I/O. It assumes serialized operations and the stated scanner events; it does
not verify a host reader, timing, cancellation races or resource budgets.
