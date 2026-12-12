# Stream design boundary (proposal, #372)

Iterator is a replayable, immutable computation description. Stream is a
separate one-shot external input capability, not an alias of Iterator.

Proposed first slice:
- Explicit construction from a host-provided input capability only. No
  implicit conversion of Array or Range and no filesystem/network access
  simply by constructing a stream.
- Copies of a Stream value identify the same consumption state. A
  transformed Stream shares its upstream consumption state; starting
  a competing traversal is rejected. An affine type system is not
  assumed in the first interpreter implementation.
- A read yields Result[Option[T],String]: Some for an item, None for
  clean EOF, Err for a recoverable external failure. Resource ownership,
  cancellation and close semantics must be explicit and idempotent.
- Terminal operations must not silently rewind, retry or reopen the source.
  A terminal failure must not be mistaken for EOF or discarded by filter.
- Do not expose Stream through existing for-in until its I/O failure and
  close behavior have an explicit source-level contract.

This document is a design proposal, not an implemented Stream API.
Iterator remains unchanged. Benchmark full traversals and short-circuit
traversals separately; a full lazy traversal may be slower despite fewer
intermediate arrays. B/op measures cumulative allocations, not retained
memory. A live-heap experiment requires controlled GC and retained roots.
