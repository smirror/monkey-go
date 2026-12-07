# Nominal enums and tagged sums (#266)

```monkey
enum Event {
    Idle,
    Move(i64, i64),
    Text(String),
}

let event = Event.Move(20, 22);
let answer = match event {
    Event.Idle => 0,
    Event.Move(x, y) => x + y,
    Event.Text(s) => s.len(),
};
```

A declaration defines a closed nominal type, distinct from a Struct,
integer, and every other enum declaration. Variants are named, and their
payloads are ordered zero or more previously resolvable closed types.
Both zero-payload variants with or without empty parentheses are accepted;
the canonical display omits empty parentheses. Declaration and pattern
payload lists allow a trailing comma; construction follows ordinary call
argument syntax. Generic and recursive declarations, forward references and
explicit integer discriminants are not supported in this first slice.

Qualified construction uses `Type.Variant`, sharing ordinary member/call
syntax rather than a separate Enum operator. No global constructor binding,
first-class variant function or implicit integer conversion is introduced.
A type alias may qualify a variant of the same declaration. Type annotations
are in the existing separate type namespace. Payload arguments evaluate
exactly once, left to right, and use the declared contextual types.
A payload evaluation exit propagates without constructing the enum.

The value owns an immutable payload and nominal layout; assignment of
another variant to a mutable binding of the same enum type is allowed.
Equality compares nominal layout, tag and payloads structurally, preserving
explicit Ref identity. Enum values are not hash keys. `type(value)` reports
ENUM. Payloads are accessed by patterns, not fields or positional indexing.
Existing Option and Result syntax and runtime objects are unchanged.

`match` validates the qualified type, tag, and payload arity before checking
coverage. Each payload position is recursively matched and typed. All
inhabited variants must be covered; literal restrictions within a variant
must also be exhaustive. Wildcards and binding patterns cover all remaining
possibilities. Payload products share cached type domains; repeated nested
closed types do not require eagerly expanding their Cartesian products.

Type declarations are direct top-level statements. Like Struct declarations,
they commit only after successful whole-submission checking and remain
available across typed REPL inputs. Unchecked declarations and patterns
are rejected; an unchecked member expression cannot resolve a type name
as a runtime receiver. Enum execution is interpreter-only; no new VM
instructions are introduced. Generic enum layout instantiation and recursive
ADT representation remain separate follow-up work.

See [member access and qualification](member-access.md) for the shared dot
syntax and ambiguity rule.

Enum values support user-defined instance methods via the same
[method declaration syntax](user-methods.md) as structs.
