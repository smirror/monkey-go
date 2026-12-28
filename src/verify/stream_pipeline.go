package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
	"strconv"
)

// A copy aliases its pipe, whereas a transformation competes for the same
// cursor with its own take counters and EOF status. A scope is lexical;
// its first read (not entry) chooses the winning pipe.
type streamCursor struct {
	id, owner, closed string
	scoped            bool
}

type streamPipe struct {
	*streamCursor
	id, limited, eof string
	stages           []streamStage
}

type streamStage struct {
	kind, remaining string
	fn              *ast.FunctionLiteral
	result          *types.Type
}

func (m *streamModel) freshID() string {
	m.serial++
	return strconv.Itoa(m.serial)
}

func (m *streamModel) newPipe(cursor *streamCursor, limited string) *streamPipe {
	return &streamPipe{streamCursor: cursor, id: m.freshID(), limited: limited, eof: "false"}
}

func (f streamFrame) pipeline(node ast.Expression) (*streamPipe, error) {
	if err := f.charge(); err != nil {
		return nil, err
	}
	switch n := node.(type) {
	case *ast.Identifier:
		if p := f.pipes[f.analysis.References[n].Binding]; p != nil {
			return p, nil
		}
	case *ast.CallExpression:
		if f.inputFactory(n) {
			c := &streamCursor{id: f.freshID(), owner: "0", closed: "false"}
			return f.newPipe(c, "false"), nil
		}
		if field := f.intrinsicField(n); field != nil && f.nodeType(field.Left).Kind() == types.Stream {
			return f.extend(n, field)
		}
	}
	return nil, unsupported(node, "expected local stream pipeline or inputStream()")
}

func (f streamFrame) inputFactory(n *ast.CallExpression) bool {
	name, ok := n.Function.(*ast.Identifier)
	if !ok || len(n.Arguments) != 0 {
		return false
	}
	b := f.analysis.Bindings[f.analysis.References[name].Binding]
	return b.Kind == semantic.BuiltinBinding && (b.Symbol.Name == "inputStream" || b.Symbol.Name == "input_stream")
}

func streamCallback(n *ast.CallExpression) (*ast.FunctionLiteral, error) {
	fn, ok := n.Arguments[0].(*ast.FunctionLiteral)
	if !ok || !validStreamCallback(fn) {
		return nil, unsupported(n, "stream callback must be an inline function with one eager immutable parameter")
	}
	return fn, nil
}

func validStreamCallback(fn *ast.FunctionLiteral) bool {
	if fn.Contract != nil || len(fn.Parameters) != 1 {
		return false
	}
	param := fn.Parameters[0]
	return !param.ByName && !param.Mutable
}

func (f streamFrame) extend(n *ast.CallExpression, field *ast.FieldExpression) (*streamPipe, error) {
	base, err := f.pipeline(field.Left)
	if err != nil {
		return nil, err
	}
	p := f.newPipe(base.streamCursor, base.limited)
	stage := streamStage{kind: field.Name.Literal}
	switch stage.kind {
	case "take":
		stage.remaining, err = f.takeLimit(n.Arguments[0], p)
	case "filter", "map":
		err = f.bindTransform(n, &stage)
	default:
		return nil, unsupported(n, "stream transformation")
	}
	if err != nil {
		return nil, err
	}
	p.stages = append(slices.Clone(base.stages), stage)
	return p, nil
}

func (f streamFrame) takeLimit(node ast.Expression, p *streamPipe) (string, error) {
	count, err := f.value(node)
	if err != nil {
		return "", err
	}
	f.requireWhen(f.path, all(count.safe, app(">=", count.value, "0")))
	p.limited = f.guard(any(p.limited, app("=", count.value, "0")))
	return count.value, nil
}

func (f streamFrame) bindTransform(n *ast.CallExpression, s *streamStage) error {
	fn, err := streamCallback(n)
	if err != nil {
		return err
	}
	s.fn = fn
	s.result = f.nodeType(fn).Arguments()[0]
	if err := f.register(s.result); err != nil {
		return unsupported(n, err.Error())
	}
	return nil
}

// A rejected item does not reach subsequent stages. A last item still
// reaches them even though the next read is now disabled.
func (f streamFrame) transform(p *streamPipe, item term, keep string) (term, string, error) {
	for i := range p.stages {
		if err := f.charge(); err != nil {
			return term{}, "", err
		}
		s := &p.stages[i]
		if s.kind == "take" {
			f.advanceLimit(p, s, keep)
			continue
		}
		v, err := f.stageValue(s, item, keep)
		if err != nil {
			return term{}, "", err
		}
		if s.kind == "filter" {
			keep = f.guard(all(keep, v.value))
		} else {
			item = v
		}
	}
	return item, keep, nil
}

func (m *streamModel) advanceLimit(p *streamPipe, s *streamStage, keep string) {
	m.assignInt(&s.remaining, keep, app("-", s.remaining, "1"))
	p.limited = m.guard(any(p.limited, app("=", s.remaining, "0")))
}

func (f streamFrame) stageValue(s *streamStage, item term, keep string) (term, error) {
	frame := f.child(keep)
	frame.inStage = true
	param := s.fn.Parameters[0]
	id := f.analysis.Declarations[param]
	v, err := f.widen(param, item, f.bindingType(id))
	if err != nil {
		return term{}, err
	}
	frame.values[id] = v
	out, err := frame.blockValue(s.fn.Body, s.result)
	if err != nil {
		return term{}, err
	}
	f.requireWhen(keep, all(v.safe, out.safe))
	out.safe = "true"
	return out, nil
}
