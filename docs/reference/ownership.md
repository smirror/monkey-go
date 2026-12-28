# Checked ownership

Use `check --types` or `run --types`. The contextual modifier `affine`
before `struct` on the same line opts that declaration into **at most
one use**. No names are reserved: `Handle`, `Open`, `Closed`, `send` and
`close` below are ordinary user declarations. The modifier covers every
application of this particular generic family.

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

This is valid for an affine handle: dropping it is allowed. A linear
(exactly-once) rule would reject the same function because it neither
consumes `h` nor returns it to its caller. Affinity alone does not guarantee
release or insert cleanup code.

## Flow and limits

- After `if b { close(h) }`, a later `send(h)` is unsafe: `h` must still
  be available on **every** continuing path. The same applies to `match`
  arms and short-circuit operands. An arm that returns does not rejoin.
- Loops may run zero or many times. Use a fresh binding inside each
  iteration. Moving an outer value in a loop body, repeated condition or
  match guard is rejected, even if a `break` looks inevitable.
- Use immutable eager bindings and direct functions. For example,
  `fn forward<S>(x: Handle<S>) -> Handle<S> { x }` works, but passing a
  handle as an unrestricted `T` does not: the generic body may copy `T`.
  Bind explicitly and return the name rather than using a trailing `let`
  as an owned block result.
- No mutable slots, constants, lazy parameters, captured handles (even
  globals), bound receivers, matching or destructuring of handles, dynamic
  packing, nested ownership or storage in containers, other records, enums
  or defined types. [Public Ref was removed](./ref-types.md); a user-defined
  `Ref<T>` is just another container. Captured environments can be shared by
  function aliases, so moving a captured value is not safe.
- Ownership declarations are local to a checked entry program, not imported
  modules. Typed REPL submissions retain the declaration and functions, but
  cannot reuse an owned binding from an earlier submission. No runtime
  ownership flags or guarantees are added to unchecked evaluation.
