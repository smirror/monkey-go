package ast

func NominalGroupDeclaration(s Statement) bool {
	switch s.(type) {
	case *StructStatement, *EnumStatement:
		return true
	}
	return false
}

// A forward group ends at the last nominal or eligible literal import.
// Independent types and other changes to the type environment are barriers.
func NominalForwardGroup(nodes []Statement, start int) (int, []Statement) {
	if start < 0 || start >= len(nodes) {
		return start, nil
	}
	if !NominalGroupDeclaration(nodes[start]) {
		return start, nil
	}
	end := start
	var decls []Statement
	for i := start; i < len(nodes); i++ {
		s := nodes[i]
		switch n := s.(type) {
		case *StructStatement, *EnumStatement:
			decls = append(decls, s)
			end = i + 1
		case *TypeStatement, *InterfaceStatement, *MethodStatement, *ImplStatement:
			return end, decls
		case *LetStatement:
			var stop bool
			end, stop = forwardBindingEnd(n, end, i+1)
			if stop {
				return end, decls
			}
		}
	}
	return end, decls
}

// Ordinary value bindings do not end a group. An import which cannot be
// resolved ahead of time, or an associated declaration, does.
func forwardBindingEnd(n *LetStatement, end, next int) (int, bool) {
	if n.AssociatedType != nil {
		return end, true
	}
	call := importCall(n)
	if call == nil {
		return end, false
	}
	if !forwardImportAllowed(n, call) {
		return end, true
	}
	return next, false
}

// ImportMigration explains the replacement for the former callable loader.
const ImportMigration = `import is a statement; use import std.math as math or import "path.mk" as name`

func importCall(n *LetStatement) *CallExpression {
	call, ok := n.Value.(*CallExpression)
	if !ok {
		return nil
	}
	name, ok := call.Function.(*Identifier)
	if !ok || !name.ModuleImport {
		return nil
	}
	return call
}

// ForwardImport is a syntactic candidate only; semantic analysis must
// confirm the actual builtin binding. The value is still evaluated in order.
func ForwardImport(n *LetStatement) bool {
	return forwardImportAllowed(n, importCall(n))
}

func forwardImportAllowed(n *LetStatement, call *CallExpression) bool {
	if call == nil || len(call.Arguments) != 1 {
		return false
	}
	if n.Mutable || n.Constant {
		return false
	}
	if n.Name.Annotation != nil || n.AssociatedType != nil {
		return false
	}
	_, ok := call.Arguments[0].(*StringLiteral)
	return ok
}
