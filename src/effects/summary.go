// Package effects infers possible dependencies of checked Monkey code.
// It does not execute code, grant permissions or prove that a call terminates.
package effects

import "monkey-go/src/token"

// ID uses the project path and top-level declaration name, as in #660.
// Binding numbers, frame slots and source offsets are local to one check.
type ID struct{ Module, Name string }

// Init names the code run when a module (or the entry) is initialized.
const Init = "$init"

// Kind denotes a possible effect, not a requirement to grant a capability.
type Kind string

const (
	FileRead          Kind = "file-read"
	FileWrite         Kind = "file-write"
	Stdin             Kind = "stdin"
	Stdout            Kind = "stdout"
	Clock             Kind = "clock"
	Random            Kind = "random"
	Arguments         Kind = "arguments"
	StateRead         Kind = "state-read"
	StateWrite        Kind = "state-write"
	ArithmeticFailure Kind = "arithmetic-failure"
	Unknown           Kind = "unknown"
)

// Step locates a call or the operation responsible for an effect. Nested
// functions belong to the enclosing definition, not a new project-level name.
type Step struct {
	Owner     ID
	Operation string
	Span      token.Span
}

// Summary maps each possible effect to one witness from caller to cause.
// No entry for a kind means no known occurrence; Unknown must be checked
// separately. Even an empty summary is not permission to eliminate a call.
type Summary map[Kind][]Step

// Report lists top-level declarations and initializers. An ambiguous name
// yields Unknown. A missing definition is not an empty summary.
type Report map[ID]Summary
