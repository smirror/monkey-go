package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (m *streamModel) success(t *types.Type, payload string) string {
	return m.layouts[t.ID()].construct(0, []string{payload})
}

func (m *streamModel) failure(t *types.Type, code string) string {
	return m.layouts[t.ID()].construct(1, []string{m.codes[code]})
}

// A cleanup failure replaces only a successful result, never an Err or
// a diagnostic (the latter is a separate safety obligation).
func (m *streamModel) cleanup(t *types.Type, success string) string {
	if m.contract.CloseError {
		return m.failure(t, "close_error")
	}
	return success
}

func (m *streamModel) finish(p *streamPipe, path string) {
	closing := m.guard(all(path, app("not", p.closed)))
	p.closed = m.guard(any(p.closed, closing))
	m.assignInt(&m.lease, closing, "0")
	if m.contract.ownsInput() {
		m.released = m.guard(any(m.released, closing))
	}
}

func (m *streamModel) closedResult(p *streamPipe, name string, t *types.Type) string {
	consumed := m.failure(t, "stream_consumed")
	switch name {
	case "close":
		return m.cleanup(t, m.success(t, "true"))
	case "next":
		none := m.layouts[t.Arguments()[0].ID()].ctor(0)
		return app("ite", p.eof, m.success(t, none), consumed)
	default:
		return consumed
	}
}

func (m *streamModel) busy(p *streamPipe, name string) string {
	otherLease := all(app("distinct", m.lease, "0"), app("distinct", m.lease, p.streamCursor.id))
	if name == "close" { // any alias may end its cursor
		return otherLease
	}
	otherPipe := all(app("distinct", p.owner, "0"), app("distinct", p.owner, p.id))
	return any(otherLease, otherPipe)
}

func (f streamFrame) terminal(p *streamPipe, n *ast.CallExpression, name string, t *types.Type) (term, error) {
	// Callback arguments are eager even if reservation fails. Only an
	// inline literal can be accepted without evaluating a factory call.
	var fn *ast.FunctionLiteral
	switch name {
	case "use":
		var err error
		fn, err = streamCallback(n)
		if err != nil {
			return term{}, err
		}
	case "next", "collect", "close":
	default:
		return term{}, unsupported(n, "stream terminal")
	}
	return f.enter(p, fn, name, t)
}

// During a transformation every open cursor either is reading or
// competes for its input. Don't recursively expand its pipeline.
func (f streamFrame) reservationError(p *streamPipe, name string) string {
	switch {
	case f.contract.Unavailable && name != "close":
		return "input_unavailable"
	case f.inStage, name == "use" && p.scoped:
		return "stream_busy"
	default:
		return ""
	}
}

func (f streamFrame) enter(p *streamPipe, fn *ast.FunctionLiteral, name string, t *types.Type) (term, error) {
	closed := p.closed
	prior := f.closedResult(p, name, t)
	if code := f.reservationError(p, name); code != "" {
		return f.result(t, app("ite", closed, prior, f.failure(t, code)), "true"), nil
	}
	busy := f.guard(f.busy(p, name))
	f.path = f.guard(all(f.path, app("not", closed), app("not", busy)))
	v, err := f.reserved(p, fn, name, t)
	if err != nil {
		return term{}, err
	}
	return f.result(t, app("ite", closed, prior, app("ite", busy, f.failure(t, "stream_busy"), v)), "true"), nil
}

func (f streamFrame) reserved(p *streamPipe, fn *ast.FunctionLiteral, name string, t *types.Type) (string, error) {
	f.assignInt(&f.lease, f.path, p.streamCursor.id)
	switch name {
	case "close":
		f.finish(p, f.path)
		return f.cleanup(t, f.success(t, "true")), nil
	case "use":
		return f.scope(p, fn, t)
	default:
		f.assignInt(&p.owner, f.path, p.id)
		return f.consume(p, t, name == "collect")
	}
}

func (f streamFrame) scope(p *streamPipe, fn *ast.FunctionLiteral, t *types.Type) (string, error) {
	frame := f.child(f.path)
	frame.pipes[f.analysis.Declarations[fn.Parameters[0]]] = p
	p.scoped = true
	v, err := frame.blockValue(fn.Body, t)
	p.scoped = false
	if err != nil {
		return "", err
	}
	f.requireWhen(f.path, v.safe)
	f.finish(p, f.path)
	ok := f.layouts[t.ID()].test(0, v.value)
	return app("ite", ok, f.cleanup(t, v.value), v.value), nil
}
