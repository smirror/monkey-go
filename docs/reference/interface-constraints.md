# Structural interface constraints

```monkey
interface Reader {
    fn read() -> i64;
}

fn read[T: Reader](value: T) {
    value.read()
}

struct Number { value: i64 }
fn Number.read(self) -> i64 { self.value }

enum Signal { Empty, Value(i64) }
fn Signal.read(self) -> i64 {
    match self {
        Signal.Empty => 0,
        Signal.Value(n) => n,
    }
}

read(new Number { value: 42 }); // 42
read[Signal](Signal.Value(21)); // 21
```

## Contract and syntax

A direct top-level interface declaration contains
one or more named method signatures, separated by semicolons (the final
semicolon is optional). Requirements use the existing function type
grammar, without self, named value parameters, bodies or lazy parameters.
For example `fn scale(i64) -> i64`. Each signature is closed and its
parameter and result types are matched exactly. Duplicate method names,
duplicate/reserved type names, empty interfaces and unknown types fail.

A Struct or Enum satisfies the contract when its declared instance methods
contain every required signature; no implements or impl statement is
needed. Type aliases share the nominal method set. Callable record fields
and intrinsic methods do not satisfy interface requirements.
A method's local mut self is compatible with an ordinary value receiver:
it does not implicitly write back to the caller. Extra methods are allowed.

## Generic checking

A quantified parameter may name one previously declared interface:
`fn read[T: Reader](value: T) -> i64`. Parameter annotations are required;
the result annotation can be omitted when the body determines its type.
Call-site type arguments are inferred normally or given explicitly. Generic bodies are checked using rigid variables and may call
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

## Execution and limitations

Interface names are constraints only, not first-class value types.
A constrained call invokes the instance method of its receiver, not a field
or free function. A method may be declared after the generic definition but
must be available at the concrete instantiation site. Only executed method
declarations are available at runtime. The receiver and eager arguments
evaluate once in order; methods retain their lexical captures and value
semantics.

Interfaces and constrained generic execution require typed execution
(`--types`). Automatic constraint inference, interface values,
union/intrinsic conformance, multiple bounds on one type parameter,
generic interface methods, associated types, default methods and
user-defined operators are not supported. The compiler/VM does not
execute this subset.
