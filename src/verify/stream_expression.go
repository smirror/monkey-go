package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Handles never enter the value encoder. Even a nested escape (e.g. an
// Ok containing a cursor) must pass ordinary layout registration, which
// rejects Stream. Frames share state, not local bindings, across callbacks.
type streamFrame struct {
	*streamModel
	path    string
	values  bindings
	pipes   map[semantic.BindingID]*streamPipe
	inStage bool
}

// State writes and safety obligations share the same SMT path guards.
func (m *streamModel) guard(value string) string { return m.define("Bool", value) }

func (m *streamModel) requireWhen(path, safe string) {
	m.safe = m.guard(all(m.safe, app("=>", path, safe)))
}

func (m *streamModel) assignInt(dst *string, path, value string) {
	*dst = m.define("Int", app("ite", path, value, *dst))
}

func (f streamFrame) child(path string) streamFrame {
	f.path = path
	f.values = maps.Clone(f.values)
	f.pipes = maps.Clone(f.pipes)
	return f
}

func (f streamFrame) blockValue(block *ast.BlockStatement, target *types.Type) (term, error) {
	safe := "true"
	for i, stmt := range block.Statements {
		last := i == len(block.Statements)-1
		v, err := f.statement(stmt, last)
		if err != nil {
			return term{}, err
		}
		safe = f.guard(all(safe, v.safe))
		if last {
			v.safe = safe
			return f.widen(stmt, v, target)
		}
	}
	return term{}, unsupported(block, "empty stream block")
}

func (f streamFrame) statement(stmt ast.Statement, last bool) (term, error) {
	switch n := stmt.(type) {
	case *ast.LetStatement:
		if !last {
			return f.bindLocal(n)
		}
	case *ast.ExpressionStatement:
		return f.value(n.Expression)
	case *ast.ReturnStatement:
		if last && n.ReturnValue != nil {
			return f.value(n.ReturnValue)
		}
	}
	return term{}, unsupported(stmt, "stream blocks require immutable locals and a final expression or return")
}

func (f streamFrame) bindLocal(n *ast.LetStatement) (term, error) {
	if n.Mutable || n.Constant {
		return term{}, unsupported(n, "stream bindings must be immutable locals")
	}
	id := f.analysis.Declarations[n.Name]
	t := f.bindingType(id)
	if t.Kind() == types.Stream {
		p, err := f.pipeline(n.Value)
		f.pipes[id] = p
		return term{"true", "true", types.UnitType}, err
	}
	v, err := f.value(n.Value)
	if err != nil {
		return term{}, err
	}
	v, err = f.widen(n, v, t)
	if err == nil {
		f.values[id] = term{v.value, "true", t}
	}
	return v, err
}

// Only these expression contexts can sequence stream operations. Other
// expressions use the ordinary pure encoder, including its effect refusal.
func (f streamFrame) value(node ast.Expression) (term, error) {
	t := f.nodeType(node)
	if err := f.checkValue(node, t); err != nil {
		return term{}, err
	}
	switch n := node.(type) {
	case *ast.PrefixExpression:
		if n.Operator == "!" {
			return f.negate(n.Right)
		}
	case *ast.InfixExpression:
		if types.Equal(t, types.Bool) {
			return f.predicateValue(n)
		}
	case *ast.CallExpression:
		if field := f.intrinsicField(n); field != nil {
			return f.method(n, field, t)
		}
	}
	return f.expression(node, f.values)
}

func (f streamFrame) negate(node ast.Expression) (term, error) {
	v, err := f.value(node)
	if err != nil {
		return term{}, err
	}
	if !types.Equal(v.typ, types.Bool) {
		return term{}, unsupported(node, "logical negation requires Bool")
	}
	return f.result(types.Bool, app("not", v.value), v.safe), nil
}

func (f streamFrame) checkValue(node ast.Expression, t *types.Type) error {
	if err := f.charge(); err != nil {
		return err
	}
	if source, _ := f.checked.DynamicCoercion(node); source != nil {
		return unsupported(node, "dynamic stream expression")
	}
	if source, _ := f.checked.SequenceCoercion(node); source != nil {
		return unsupported(node, "implicit sequence conversion")
	}
	if err := f.register(t); err != nil {
		return unsupported(node, err.Error())
	}
	return nil
}

func (f streamFrame) predicateValue(n *ast.InfixExpression) (term, error) {
	a, err := f.value(n.Left)
	if err != nil {
		return term{}, err
	}
	switch n.Operator {
	case "&&", "||":
		return f.shortCircuit(n, a)
	}
	b, err := f.value(n.Right)
	if err != nil {
		return term{}, err
	}
	switch n.Operator {
	case "==", "!=":
		return f.equality(n, a, b)
	default:
		return f.compare(n, types.Bool, a, b)
	}
}

func (f streamFrame) equality(n *ast.InfixExpression, a, b term) (term, error) {
	equal, err := f.compareAggregate(n, a, b)
	if err != nil {
		return term{}, err
	}
	if n.Operator == "!=" {
		equal = app("not", equal)
	}
	return f.result(types.Bool, equal, all(a.safe, b.safe)), nil
}

// Guard both evaluation safety and state changes on the RHS. Neither may
// affect a subsequent read when the left operand determines the answer.
func (f streamFrame) shortCircuit(n *ast.InfixExpression, a term) (term, error) {
	need := a.value
	if n.Operator == "||" {
		need = app("not", need)
	}
	f.path = f.guard(all(f.path, need))
	b, err := f.value(n.Right)
	if err != nil {
		return term{}, err
	}
	return f.result(types.Bool, app("ite", need, b.value, a.value), all(a.safe, app("=>", need, b.safe))), nil
}

func (f streamFrame) intrinsicField(n *ast.CallExpression) *ast.FieldExpression {
	field := f.callField(n)
	if field == nil || f.analysis.TypeMembers[field] {
		return nil
	}
	if f.hasMethodBinding(n) {
		return nil
	}
	return field
}

func (f streamFrame) hasMethodBinding(n *ast.CallExpression) bool {
	a := f.analysis
	if a.MethodCalls[n] != 0 || a.ConstraintCalls[n] != nil {
		return true
	}
	return a.ImportedMethodCalls[n].Signature != nil
}

func (f streamFrame) method(n *ast.CallExpression, field *ast.FieldExpression, t *types.Type) (term, error) {
	if f.nodeType(field.Left).Kind() == types.Stream {
		p, err := f.pipeline(field.Left)
		if err != nil {
			return term{}, err
		}
		return f.terminal(p, n, field.Name.Literal, t)
	}
	r, err := f.value(field.Left)
	if err != nil {
		return term{}, err
	}
	args, err := f.arguments(n.Arguments)
	if err != nil {
		return term{}, err
	}
	return f.collectionCall(n, r, args, t)
}

func (f streamFrame) arguments(nodes []ast.Expression) ([]term, error) {
	var args []term
	for _, arg := range nodes {
		v, err := f.value(arg)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	return args, nil
}
