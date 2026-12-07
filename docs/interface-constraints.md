# Structural interface constraints (#269)

```monkey
interface Reader {
    fn read() -> i64;
}

let read = fn[T: Reader](value: T) -> i64 {
    value.read()
};

struct Number { value: i64 }
fn Number.read(self) -> i64 { self.value }

enum Signal { Empty, Value(i64) }
fn Signal.read(self) -> i64 {
    match self {
        Signal.Empty => 0,
        Signal.Value(n) => n,
    }
}

read(new Number { value: 42 });
read[Signal](Signal.Value(21));
```

## Contract and syntax

Use one Go-style structural interface mechanism, not separate Interface
and Trait mechanisms. A direct top-level interface declaration contains
one or more named method signatures, separated by semicolons (the final
semicolon is optional). Requirements use the existing function type
grammar, without self, named value parameters, bodies or lazy parameters.
For example `fn scale(i64) -> i64`. Each signature is closed and its
parameter and result types are matched exactly. Duplicate method names,
duplicate/reserved type names, empty interfaces and unknown types fail.

A Struct or Enum satisfies the contract when its declared instance methods
contain every required signature; no implements or impl statement is
needed. Type aliases share the nominal method set. Callable record fields
and intrinsic methods do not count in this initial implementation.
A method's local mut self is compatible with an ordinary value receiver:
it does not implicitly write back to the caller. Extra methods are allowed.

## Generic checking

A quantified parameter may name one previously declared interface:
`fn[T: Reader](value: T) -> i64`. Existing parameter/result annotations
remain required; call-site type arguments are inferred normally or given
explicitly. Generic bodies are checked using rigid variables and may call
only methods guaranteed by the declared bound. A stronger structural
bound can satisfy a weaker one in a nested generic call. Constraint
requirements do not make numeric operators, fields or other operations
available automatically.

Bounds are included in alpha-canonical quantified type identity. Two
interfaces with identical method sets describe equivalent bounds even
if their declaration names differ. Different quantified signatures are
still invariant; no general higher-rank subsumption is introduced.
Fresh instantiations retain obligations through calls, callbacks, mutable
specialization and function annotations. Every obligation must resolve to
a concrete conforming nominal type or a compatible rigid parameter before
the submission is accepted. The method set is captured at the instantiation
site, so a later declaration cannot retroactively satisfy an earlier use.
Unresolved obligations cannot escape through unconstrained generalization.

## Execution and boundaries

Interface names are constraints only, not first-class value types.
No interface wrapper, type erasure conversion, object inheritance or
new ownership rules are added. A concrete method call still lowers
directly to its existing lexical closure. The interpreter executes
checked generic bodies with erased type parameters: a constrained call
uses the receiver's nominal declaration identity to look up the exact
registered method, without trying fields, free functions or unrelated
methods. The session-local registry contains only executed checked method
declarations and shares their lexical closures; a method may be declared
after the generic definition but must be available at the concrete
instantiation site. Receiver and eager arguments evaluate once in order.
Checked analysis records the method contract at the call and concrete
implementation binding IDs for each discharged instantiation obligation.

No VM instructions or compiler monomorphization are added. The compiler
rejects this unsupported executable subset. Constraint inference from
method use, first-class interface values, union/intrinsic conformance,
multiple bounds, generic interface methods, associated types, default
methods and user-defined operators are deferred. The initial explicit
bound syntax does not settle the earlier open decision about automatic
constraint inference.
