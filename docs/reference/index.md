---
title: Language reference
description: Current Monkey syntax, examples, types, built-in operations, and runtime behavior.
---

Start with the [language specification](./language-spec.md) for variables,
operators, control flow, functions, macros, collections, errors, and modules.
Use the following topic references for more detailed examples and rules.

## Basics and types

- [Language specification](./language-spec.md)
- [Typed execution](./typed-execution.md)
- [Source tools](./source-tools.md) and [editor support](./source-tools.md#editor-support)
- [Static type checking](./type-checking.md)
- [SMT verification](./verification.md) and [structural termination](./verification.md#structural-termination)
- [Typed modules](./typed-modules.md)
- [Fixed-width numeric values](./fixed-numeric.md)
- [Constants](./constants.md)
- [Dependent lengths (isolated experiment)](./dependent-types.md)

## Data and value semantics

- [Tuples](./tuple-types.md)
- [Matrices](./matrix-types.md)
- [Dense Matrix and Tensor](./dense-tensor.md)
- [HashMap ordering](./hashmap-order.md)
- [Lazy Iterator](./iterator.md)
- [One-shot Stream](../design/stream-boundary.md)
- [Named types and structs](./type-declarations.md)
- [Enums](./enum-types.md)
- [Value updates](./value-updates.md)
- [Shared state and closures](./ref-types.md)

## Functions and methods

- [Functions](./language-spec.md#functions)
- [Explicit generics](./explicit-generics.md)
- [Explicit interface constraints](./interface-constraints.md)
- [Dynamic interface values](./dynamic-interface.md)
- [Higher-rank callable types](./higher-rank-types.md)
- [Member access](./member-access.md)
- [User-defined methods](./user-methods.md)
- [Receiver methods](./intrinsic-methods.md)

## Error handling and library

- [Pattern matching](./pattern-matching.md)
- [Named Struct patterns](./struct-patterns.md)
- [Option and Result propagation](./failure-propagation.md)
- [Deferred cleanup at block exit](./language-spec.md#deferred-cleanup)
- [Standard library](./standard-library.md)
