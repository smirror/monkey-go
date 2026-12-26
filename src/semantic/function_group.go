package semantic

import "monkey-go/src/ast"

// Named fn declarations are normalized to immutable function bindings.
// Generic declarations retain their separate recursive signature rules.
func groupMember(stmt ast.Statement) *ast.LetStatement {
	n, ok := stmt.(*ast.LetStatement)
	if !ok || n.Mutable || n.Constant || n.AssociatedType != nil || n.Name.Annotation != nil {
		return nil
	}
	fn, ok := n.Value.(*ast.FunctionLiteral)
	if !ok || len(fn.TypeParameters) != 0 {
		return nil
	}
	return n
}

// A later declaration may fill a missing name, never change the meaning of
// an existing reference. Shadowing (including a duplicate) starts a new run.
func (r *resolver) functionGroup(nodes []ast.Statement, ctx context) int {
	if len(nodes) < 2 || groupMember(nodes[0]) == nil || groupMember(nodes[1]) == nil {
		return 0
	}
	count := 0
	for _, stmt := range nodes {
		n := groupMember(stmt)
		if n == nil {
			break
		}
		if count > 0 {
			_, visible := ctx.scope.resolve(n.Name.Symbol())
			if visible || r.state.builtins[n.Name.Value] != 0 {
				break
			}
		}
		id := r.declare(declaration{name: n.Name, kind: LocalBinding, recursive: true}, ctx)
		r.recordSignature(id, r.functionSignature(n.Value.(*ast.FunctionLiteral)))
		count++
	}
	// Register a group for downstream stages only when a closure actually
	// captures a later binding. Binding IDs are allocated in declaration order.
	first := nodes[0].(*ast.LetStatement)
	last := r.result.Declarations[nodes[count-1].(*ast.LetStatement).Name]
	for _, stmt := range nodes[:count] {
		n := stmt.(*ast.LetStatement)
		fn := n.Value.(*ast.FunctionLiteral)
		r.function(fn, ctx)
		id := r.result.Declarations[n.Name]
		for captured := range r.result.Frames[r.result.Functions[fn]].Captures {
			if captured > id && captured <= last {
				if r.result.FunctionGroups == nil {
					r.result.FunctionGroups = make(map[*ast.LetStatement]int)
				}
				r.result.FunctionGroups[first] = count
				break
			}
		}
	}
	return count
}
