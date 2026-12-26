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
	if start < 0 || start >= len(nodes) || !NominalGroupDeclaration(nodes[start]) {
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
			if n.AssociatedType != nil {
				return end, decls
			}
			if call, ok := n.Value.(*CallExpression); ok {
				if id, ok := call.Function.(*Identifier); ok && id.Value == "import" {
					if !ForwardImport(n) {
						return end, decls
					}
					end = i + 1
				}
			}
		}
	}
	return end, decls
}

// ForwardImport is a syntactic candidate only; semantic analysis must
// confirm the actual builtin binding. The value is still evaluated in order.
func ForwardImport(n *LetStatement) bool {
	if n.Mutable || n.Constant || n.Name.Annotation != nil || n.AssociatedType != nil {
		return false
	}
	call, ok := n.Value.(*CallExpression)
	if !ok || len(call.Arguments) != 1 {
		return false
	}
	name, ok := call.Function.(*Identifier)
	if !ok || name.Value != "import" {
		return false
	}
	_, ok = call.Arguments[0].(*StringLiteral)
	return ok
}
