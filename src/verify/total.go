package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// CheckTotal checks structural termination of a pure function and its callees
// on finite values. Successful type checking supplies exhaustive match coverage.
// This is independent of SMT unfolding and does not establish arithmetic safety.
func CheckTotal(checked *typecheck.Result, name string) error {
	if !acceptedUnit(checked) {
		return fmt.Errorf("structural termination requires successful static analysis")
	}
	c := totalChecker{newProofUnit(checked), make(map[*ast.FunctionLiteral]bool)}
	target, err := c.lookup(name)
	if err != nil {
		return err
	}
	return c.check(target, target.node)
}

type totalChecker struct {
	*proofUnit
	// Absent: unseen; false: on the DFS stack; true: checked including callees.
	complete map[*ast.FunctionLiteral]bool
}

func unknownTotal(site ast.Node, reason string) error {
	return unsupported(site, "structural termination unknown: "+reason)
}

func (c *totalChecker) check(fn function, site ast.Node) error {
	done, seen := c.complete[fn.node]
	if done {
		return nil
	}
	if seen {
		return unknownTotal(site, "mutual recursion")
	}
	if err := totalSignature(fn, site); err != nil {
		return err
	}
	c.complete[fn.node] = false
	body := totalBody{totalChecker: c, fn: fn.node, locals: make(map[semantic.BindingID]origin)}
	if err := body.checkBody(); err != nil {
		return err
	}
	c.complete[fn.node] = true
	return nil
}

func totalSignature(fn function, site ast.Node) error {
	generic := len(fn.node.TypeParameters) != 0 || !types.Concrete(fn.typ)
	if fn.typ.Kind() != types.Function || generic {
		return unknownTotal(site, "expected a monomorphic function")
	}
	if fn.node.Contract != nil && fn.node.Contract.Requires != nil {
		return unknownTotal(site, "a function with a precondition may be partial")
	}
	return nil
}

// Only immutable aliases and projections preserve provenance. In particular,
// matching a newly constructed value cannot establish descent from a parameter.
type origin struct {
	root   semantic.BindingID
	proper bool
}

type totalBody struct {
	*totalChecker
	fn         *ast.FunctionLiteral
	locals     map[semantic.BindingID]origin // unique lexical IDs, including shadowed binders
	candidates []semantic.BindingID          // parameter IDs by position; zero when eliminated
}

func (b *totalBody) checkBody() error {
	for _, param := range b.fn.Parameters {
		if param.Mutable || param.ByName {
			return unknownTotal(param, "expected immutable eager parameters")
		}
		id := b.analysis.Declarations[param]
		b.locals[id] = origin{root: id}
		b.candidates = append(b.candidates, id)
	}
	return b.block(b.fn.Body)
}

func (b *totalBody) origin(expr ast.Expression) origin {
	switch n := expr.(type) {
	case *ast.Identifier:
		return b.locals[b.analysis.References[n].Binding]
	case *ast.FieldExpression:
		if !b.analysis.TypeMembers[n] {
			part := b.origin(n.Left)
			part.proper = true
			return part
		}
	}
	return origin{}
}

func (b *totalBody) bind(pattern *ast.Pattern, source origin) {
	// A bare binder names the subject itself, even when its type narrows.
	if pattern.Kind != ast.BindingPattern {
		source.proper = true
	}
	for _, name := range pattern.Binders() {
		b.locals[b.analysis.Declarations[name]] = source
	}
}

func (b *totalBody) block(block *ast.BlockStatement) error {
	for _, stmt := range block.Statements {
		if err := b.statement(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (b *totalBody) statement(stmt ast.Statement) error {
	switch n := stmt.(type) {
	case *ast.ExpressionStatement:
		return b.expr(n.Expression)
	case *ast.ReturnStatement:
		return b.expr(n.ReturnValue)
	case *ast.LetStatement:
		return b.let(n)
	case *ast.DestructureStatement:
		return b.destructure(n)
	default:
		return unknownTotal(stmt, "unsupported statement: "+stmt.TokenLiteral())
	}
}

func (b *totalBody) let(n *ast.LetStatement) error {
	if n.Mutable || n.Constant {
		return unknownTotal(n, "expected an immutable let binding")
	}
	if err := b.expr(n.Value); err != nil {
		return err
	}
	b.locals[b.analysis.Declarations[n.Name]] = b.origin(n.Value)
	return nil
}

func (b *totalBody) destructure(n *ast.DestructureStatement) error {
	if n.Mutable {
		return unknownTotal(n, "mutable destructuring")
	}
	if err := b.expr(n.Value); err != nil {
		return err
	}
	b.bind(n.Pattern, b.origin(n.Value))
	return nil
}

func (b *totalBody) expr(expr ast.Expression) error {
	switch n := expr.(type) {
	case nil: // absent guard or bare return
		return nil
	case *ast.PrefixExpression:
		return b.expr(n.Right)
	case *ast.InfixExpression:
		return b.infix(n)
	case *ast.IfExpression:
		return b.conditional(n)
	case *ast.MatchExpression:
		return b.match(n)
	case *ast.CallExpression:
		return b.call(n)
	default:
		return b.value(expr)
	}
}

func (b *totalBody) value(expr ast.Expression) error {
	switch n := expr.(type) {
	case *ast.Identifier:
		return b.read(n)
	case *ast.FieldExpression:
		return b.field(n)
	case *ast.TupleLiteral:
		return b.values(n.Elements)
	case *ast.RecordLiteral:
		return b.record(n)
	default:
		return totalLiteral(expr)
	}
}

func totalLiteral(expr ast.Expression) error {
	switch expr.(type) {
	case *ast.Boolean, *ast.UnitLiteral, *ast.IntegerLiteral, *ast.WideIntegerLiteral, *ast.FloatLiteral, *ast.StringLiteral:
		return nil
	default:
		return unknownTotal(expr, "unsupported expression: "+expr.TokenLiteral())
	}
}

func (b *totalBody) read(n *ast.Identifier) error {
	ref := b.analysis.References[n]
	if _, ok := b.locals[ref.Binding]; !ok || ref.Use != semantic.Read {
		return unknownTotal(n, "nonlocal read or indirect function value: "+n.Value)
	}
	return nil
}

func (b *totalBody) infix(n *ast.InfixExpression) error {
	if token.IsAssignment(n.Operator) {
		return unknownTotal(n, "assignment")
	}
	return b.values([]ast.Expression{n.Left, n.Right})
}

func (b *totalBody) conditional(n *ast.IfExpression) error {
	if err := b.expr(n.Condition); err != nil {
		return err
	}
	if err := b.block(n.Consequence); err != nil {
		return err
	}
	if n.Alternative != nil {
		return b.block(n.Alternative)
	}
	return nil
}

func (b *totalBody) match(n *ast.MatchExpression) error {
	if err := b.expr(n.Subject); err != nil {
		return err
	}
	subject := b.origin(n.Subject)
	for _, arm := range n.Arms {
		if err := b.matchArm(arm, subject); err != nil {
			return err
		}
	}
	return nil
}

func (b *totalBody) matchArm(arm ast.MatchArm, subject origin) error {
	b.bind(arm.Pattern, subject)
	if err := b.expr(arm.Guard); err != nil {
		return err
	}
	return b.block(arm.Body)
}

func (b *totalBody) field(n *ast.FieldExpression) error {
	if b.constructor(n) {
		return nil
	}
	if _, _, ok := b.analysis.Types[n.Left].FieldIndex(n.Name.Literal); !ok {
		return unknownTotal(n, "expected a record field")
	}
	return b.expr(n.Left)
}

func (b *totalBody) record(n *ast.RecordLiteral) error {
	for _, field := range n.Fields {
		if err := b.expr(field.Value); err != nil {
			return err
		}
	}
	return nil
}

func (b *totalBody) values(values []ast.Expression) error {
	for _, value := range values {
		if err := b.expr(value); err != nil {
			return err
		}
	}
	return nil
}

func (b *totalBody) constructor(field *ast.FieldExpression) bool {
	if !b.analysis.TypeMembers[field] {
		return false
	}
	if id, owner := b.checked.AssociatedReference(field); id != 0 || owner != "" {
		return false
	}
	return b.analysis.Types[field].Kind() == types.Enum || ast.TaggedConstructor(field) != ""
}

func (b *totalBody) call(call *ast.CallExpression) error {
	if err := b.values(call.Arguments); err != nil {
		return err
	}
	if field, ok := call.Function.(*ast.FieldExpression); ok && b.constructor(field) {
		return nil
	}
	name, ok := call.Function.(*ast.Identifier)
	if !ok {
		return unknownTotal(call, "indirect or method call")
	}
	return b.directCall(call, name)
}

func (b *totalBody) directCall(call *ast.CallExpression, name *ast.Identifier) error {
	id := b.analysis.References[name].Binding
	if binding := b.analysis.Bindings[id]; binding.Kind == semantic.BuiltinBinding {
		return totalBuiltin(call, binding.Symbol.Name)
	}
	callee, ok := b.functions[id]
	if !ok {
		return unknownTotal(call, "indirect or unsupported call: "+name.Value)
	}
	if callee.node != b.fn {
		return b.check(callee, call)
	}
	return b.decrease(call)
}

func totalBuiltin(call *ast.CallExpression, name string) error {
	switch name {
	case "some", "none", "ok", "err":
		return nil
	default:
		return unknownTotal(call, "unsupported builtin: "+name)
	}
}

func (arg origin) descendsFrom(root semantic.BindingID) bool {
	if root == 0 { // eliminated by an earlier recursive call
		return false
	}
	return arg.root == root && arg.proper
}

// Intersect across all self calls. Picking a different smaller argument on
// each edge could alternate forever by reconstructing the other argument.
func (b *totalBody) decrease(call *ast.CallExpression) error {
	if len(call.Arguments) != len(b.candidates) {
		return unknownTotal(call, "recursive arity mismatch")
	}
	decreased := false
	for i, root := range b.candidates {
		arg := b.origin(call.Arguments[i])
		if !arg.descendsFrom(root) {
			b.candidates[i] = 0
		} else {
			decreased = true
		}
	}
	if !decreased {
		return unknownTotal(call, "no common parameter decreases structurally in every recursive call")
	}
	return nil
}
