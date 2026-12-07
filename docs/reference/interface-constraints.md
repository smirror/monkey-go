# Explicit interface constraints

```monkey
interface Reader {
    method read() -> i64;
}

fn read[T: Reader](value: T) {
    value.read()
}

struct Number { value: i64 }

impl Number: Reader {
    method read(self) {
        self.value
    }
}

enum Signal { Empty, Value(i64) }

impl Signal: Reader {
    method read(self) {
        match self {
            Signal.Empty => 0,
            Signal.Value(n) => n,
        }
    }
}

read(new Number { value: 42 }); // 42
read[Signal](Signal.Value(21)); // 21
```

## Contract and syntax

A top-level interface declares one or more named method signatures, separated
by semicolons (the final semicolon is optional). Signatures contain parameter
types and a result type without self or a body; for example
`method scale(i64) -> i64`. Requirements have closed, exact, eager callable
signatures. Interfaces are nominal: two declarations with the same methods
are distinct contracts.

A Struct or Enum implements an interface only after a matching top-level
`impl Type: Interface { ... }` declaration. The implementation block contains
method definitions whose receiver is the declared type. Parameter and result
annotations may be omitted when supplied by the interface signature.
An implementation may reuse already declared instance methods with exact
matching signatures, so `impl Type: Interface {}` can explicitly register
a complete existing method set. All requirements must be fulfilled;
extra method declarations in the block and duplicate implementations are
errors. Type aliases share the same nominal identity. A type has one instance
method per name; multiple contracts may reuse it but cannot install competing
definitions. A matching method alone never implies conformance.

The previous qualified `fn Type.name` syntax and `fn` in interface
signatures are accepted for compatibility; `method` is canonical.

## Generic checking

A quantified parameter may name one previously declared interface:
`fn read[T: Reader](value: T)`. The ordinary [generic signature inference](explicit-generics.md)
rules apply. Call-site type arguments are inferred or given explicitly. Generic bodies are checked using
rigid variables, with only the methods guaranteed by the declared bound.
A rigid parameter with a different interface bound cannot satisfy the
requirement merely because its method set is identical or larger.

Bounds participate in alpha-canonical quantified type identity.
Instantiation and specialization resolve each obligation to a concrete
registered implementation or the same enclosing rigid contract.
The implementation must be visible at the instantiation site; subsequent
declarations cannot retroactively satisfy earlier calls.

## Execution and limitations

Interface names are constraints, not first-class value types. Calls invoke
the receiver's checked nominal method, not a field or a free function.
The receiver and eager arguments are evaluated once in order. Methods
retain lexical captures and value semantics. In a typed REPL, an
implementation is registered only when execution reaches the entire block.

Typed execution (`--types`) is required. Automatic constraint inference,
generic implementations, multiple bounds, interface inheritance, generic
interface methods, associated types, default methods, intrinsic conformance
and user-defined operators are not supported. The compiler/VM does not
execute this subset.

A concrete application can implement a contract, for example
`impl Box[i64]: Reader { method read(self) { self.value } }`.
This does not register an implementation for other type arguments.
