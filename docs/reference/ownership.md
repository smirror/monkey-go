# Checked ownership

Use `check --types` or `run --types`. Put `affine` (**at most one use**)
or `linear` (**exactly one use on each normal path**) before `struct` on
the same line. Both modifiers are contextual. No names are reserved:
`Handle`, `Open`, `Closed`, `send` and `close` below are ordinary user
declarations. The modifier covers every application of this particular
generic family.

```monkey
struct Open {}
struct Closed {}
affine struct Handle<S> { id: i64 }
fn open() -> Handle<Open> { Handle { id: 42 } }
fn send(h: Handle<Open>) -> Handle<Open> { h }
fn close(h: Handle<Open>) -> Handle<Closed> { Handle<Closed> { id: h.id } }

let h = open();
let next = send(h);
let closed = close(next);
// send(next)          // already moved
// close(next)         // already moved
// send(closed)        // Handle<Closed> is not Handle<Open>
closed.id              // 42
```

[Generic applications](./type-declarations.md#generic-nominal-types) are
invariant even when the state parameter has no field. Ownership is a separate
check: `let copy = h` moves the value, so even before `close(copy)` the old
`h` is unavailable. An eager parameter receives ownership; returning the
value (including a function's tail expression) transfers it back. A field
read consumes the **whole** record. These are not borrows. Ordinary fields,
state markers and unmarked structs remain copyable. Constructing another
record creates a new value; the checker cannot ensure that two integer IDs
represent different external resources or that a function really performs I/O.

## At most once versus exactly once

```monkey
struct Open {}
affine struct Handle<S> { id: i64 }
fn open() -> Handle<Open> { Handle { id: 42 } }
fn unused(h: Handle<Open>) { () }
unused(open())
```

This is valid for an affine handle: dropping it is allowed. Change just
`affine struct Handle<S>` to `linear struct Handle<S>` and the checker
rejects `unused`: it neither consumes `h` nor returns it to its caller.
The complete `send`/`close` example still works: the final field read
consumes the closed handle, which is also linear. Merely writing `h; ()`
or discarding the result of `open()` does **not** satisfy linearity.

Here the closed state is a separate copyable receipt, so `close` leaves no
further obligation:

```monkey
struct Open {}
struct Closed { id: i64 }
linear struct Handle<S> { id: i64 }
fn open() -> Handle<Open> { Handle { id: 42 } }
fn close(h: Handle<Open>) -> Closed { Closed { id: h.id } }
fn pass<S>(h: Handle<S>) -> Handle<S> { return h }
fn finish(h: Handle<Open>, x: Option<i64>) -> Option<i64> {
    let receipt = close(h);
    let n = x?;
    some(receipt.id + n)
}
finish(pass(open()), some(1)) // Some(43)
```

Moving `x?` before `close(h)` would leak `h` on the `None` path. Explicit
`return`, function fallthrough, and [postfix `?`](./failure-propagation.md)
returning `None` or `Err` are normal exits. `Result<T, Never>` has no error
exit. A later argument that returns early can also prevent a callee from
receiving a linear argument already evaluated. Finish fallible work before
transferring that argument. At top level consume all linear values in the
same checked submission; there is no checked caller to accept them.

For a fieldless token use an empty struct pattern as an explicit consuming
statement: `linear struct Ticket {}; fn finish(t: Ticket) { let Ticket {} = t; () }`.
The pattern must not supply the block result.

The check is static. A path known to have type `Never` has no normal
fallthrough. A runtime diagnostic (such as division by zero), interruption
or nontermination does not run implicit cleanup. The checker does not
predict runtime faults, prove termination or insert destructors. Checking
syntax alone and unchecked execution provide **no ownership guarantee**.

## Flow and limits

- After `if b { close(h) }`, a later `send(h)` is unsafe: `h` must still
  be available on **every** continuing path. The same applies to `match`
  arms, short-circuit operands and optional subscript coordinates. An arm
  that returns does not rejoin. Continuing branches must agree on which
  linear bindings remain live; the checker does not correlate later tests.
- Loops may run zero or many times. Use a fresh binding inside each
  iteration. Moving an outer value in a loop body, repeated condition or
  match guard is rejected, even if a `break` looks inevitable. A linear
  local must be consumed before the next iteration, `break` or `continue`,
  including when a label targets an outer loop.
- Use immutable eager bindings and direct functions. For example,
  `fn forward<S>(x: Handle<S>) -> Handle<S> { x }` works, but passing a
  handle as an unrestricted `T` does not: the generic body may copy `T`.
  Bind explicitly and return the name rather than using a trailing `let`
  as an owned block result.
- No mutable slots, constants, lazy parameters, captured handles (even
  globals), bound receivers, matching or destructuring of handles (except
  the empty pattern above), dynamic packing, nested ownership or storage
  in containers, other records, enums or defined types.
  [Public Ref was removed](./ref-types.md); a user-defined
  `Ref<T>` is just another container. Captured environments can be shared by
  function aliases, so moving a captured value is not safe.
- Ownership declarations are local to a checked entry program, not imported
  modules. Typed REPL submissions retain the declaration and functions, but
  cannot reuse an owned binding from an earlier submission. No runtime
  ownership flags or guarantees are added to unchecked evaluation.
