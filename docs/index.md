---
title: Monkey Go documentation
description: Language specification and implementation reference.
---

Monkey Go is an implementation of the Monkey programming language in Go.
The documents below are the existing source of truth; proposed and partially
implemented features are identified in the individual documents.

## Language

- [Interpreter baseline](./language-spec.md)
- [Tagged pattern matching](./pattern-matching.md)
- [Explicit generic function declarations](./explicit-generics.md)
- [M4 language decisions](./m4-decisions.md)

## Static analysis and implementation

- [Static type model](./static-type-model.md)
- [Static type checking](./type-checking.md)
- [Static analysis and session state](./type-analysis-session.md)
- [Shared semantic IR](./semantic-ir.md)

For installation, running programs, and REPL usage, see the
[repository README](https://github.com/smirror/monkey-go#readme).
