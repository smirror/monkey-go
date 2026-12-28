package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"slices"
)

// Permit local state without enabling the bounded loop entry points.
func (e *encoder) localState() bool {
	return e.maxLoopIterations > 0 || e.inductiveLoop
}

type loopProof struct {
	*inductionProof
	invariant function
	params    []term
	cells     []semantic.BindingID
}

func (p *inductionProof) loop(args []term, name string) (string, error) {
	invariant, err := p.lookup(name)
	if err != nil {
		return "", err
	}
	l := loopProof{inductionProof: p, invariant: invariant, params: args}
	entry := make(bindings)
	for i, param := range p.target.node.Parameters {
		id := p.analysis.Declarations[param]
		if id == 0 {
			return "", unsupported(param, "missing resolved parameter")
		}
		entry[id] = args[i]
	}
	p.inductiveLoop = true
	body := p.target.node.Body
	for i, stmt := range body.Statements {
		if loop, ok := stmt.(*ast.WhileStatement); ok && loop.Pattern == nil {
			prefix, suffix := *body, *body
			prefix.Statements = body.Statements[:i]
			suffix.Statements = body.Statements[i+1:]
			init, err := p.block(&prefix, entry, false, true)
			if err != nil {
				return "", err
			}
			base, err := p.predicate(invariant, l.state(entry))
			if err != nil {
				return "", err
			}
			step, err := l.arbitraryHead(entry, loop, &suffix)
			if err != nil {
				return "", err
			}
			return all(init.safe, base.safe, base.value, step), nil
		}
		decl, ok := stmt.(*ast.LetStatement)
		if !ok {
			return "", unsupported(stmt, "loop induction requires let bindings followed by a plain while")
		}
		if decl.Mutable {
			id := p.analysis.Declarations[decl.Name]
			if !inductionScalar(p.bindingType(id)) {
				return "", unsupported(decl, "loop induction requires integer or Bool cells")
			}
			l.cells = append(l.cells, id)
		}
	}
	return "", unsupported(body, "missing while for induction")
}

func (l *loopProof) state(env bindings) []term {
	args := slices.Clone(l.params)
	for _, id := range l.cells {
		args = append(args, env[id])
	}
	return args
}

// Keep immutable values fixed. Replace every mutable cell, not just those
// mentioned by the invariant, before encoding the guard and both successors.
func (l *loopProof) arbitraryHead(head bindings, loop *ast.WhileStatement, suffix *ast.BlockStatement) (string, error) {
	for _, id := range l.cells {
		head[id] = l.fresh("head."+l.analysis.Bindings[id].Symbol.Name, head[id].typ)
	}
	args := l.state(head)
	inv, err := l.predicate(l.invariant, args)
	if err != nil {
		return "", err
	}
	rank, err := l.apply(l.measure, args)
	if err != nil {
		return "", err
	}
	guard, err := l.whileCondition(loop, head, nil)
	if err != nil {
		return "", err
	}
	step, err := l.preserve(loop.Body, maps.Clone(head), rank)
	if err != nil {
		return "", err
	}
	result, err := l.block(suffix, head, true, true)
	if err != nil {
		return "", err
	}
	result, err = l.widen(suffix, result, l.target.typ.Arguments()[0])
	if err != nil {
		return "", err
	}
	post, err := l.postcondition(l.target, l.opts, l.params, result)
	if err != nil {
		return "", err
	}
	exit := all(result.safe, post.safe, post.value)
	return app("=>", all(inv.safe, inv.value), all(natural(rank), guard.safe, app("ite", guard.value, step, exit))), nil
}

func (l *loopProof) preserve(body *ast.BlockStatement, next bindings, rank term) (string, error) {
	step, err := l.block(body, next, false, true)
	if err != nil {
		return "", err
	}
	args := l.state(next)
	inv, err := l.predicate(l.invariant, args)
	if err != nil {
		return "", err
	}
	after, err := l.apply(l.measure, args)
	if err != nil {
		return "", err
	}
	return all(step.safe, inv.safe, inv.value, decreases(rank, after)), nil
}
