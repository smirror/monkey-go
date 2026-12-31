package verify

import (
	"monkey-go/src/types"
	"strconv"
)

// A read sweeps the bounded input once. Demand stops on the first kept
// item for next, but not for collect. The offset belongs to the input, not
// the pipe: releasing a borrowed lease makes the untouched suffix available.
type streamRead struct {
	payload       *types.Type
	value, demand string
	collect       bool
}

func (m *streamModel) beginRead(t *types.Type, collect bool, path string) streamRead {
	payload := t.Arguments()[0]
	value := m.layouts[payload.ID()].ctor(0)
	if collect {
		value = sequenceUnits(m.sort(payload), nil)
	}
	return streamRead{payload, value, path, collect}
}

func (f streamFrame) consume(p *streamPipe, t *types.Type, collect bool) (string, error) {
	r := f.beginRead(t, collect, f.path)
	for i, line := range f.lines {
		if err := f.charge(); err != nil {
			return "", err
		}
		read := f.guard(all(r.demand, app("not", p.limited), app("not", f.released), app("=", f.offset, strconv.Itoa(i))))
		f.assignInt(&f.offset, read, strconv.Itoa(i+1))
		item, keep, err := f.transform(p, line, read)
		if err != nil {
			return "", err
		}
		f.emit(&r, item, keep)
	}
	tail := f.guard(all(r.demand, app("not", p.limited)))
	ending := f.guard(all(f.path, any(p.limited, tail)))
	value := f.success(t, r.value)
	end := f.endResult(t, tail, value)
	f.finish(p, ending)
	p.eof = f.guard(any(p.eof, all(ending, f.layouts[t.ID()].test(0, end))))
	return app("ite", ending, end, value), nil
}

func (m *streamModel) emit(r *streamRead, item term, keep string) {
	var next string
	if r.collect {
		next = app("seq.++", r.value, app("seq.unit", item.value))
	} else {
		next = m.layouts[r.payload.ID()].construct(1, []string{item.value})
		r.demand = m.guard(all(r.demand, app("not", keep)))
	}
	r.value = m.define(m.sort(r.payload), app("ite", keep, next, r.value))
}

// A completed take closes without asking about the next scanner event.
// A read failure discards the partial payload and outranks close failure.
func (m *streamModel) endResult(t *types.Type, tail, value string) string {
	clean := m.cleanup(t, value)
	fallback := clean
	switch m.contract.End {
	case "unknown":
		m.requireWhen(tail, m.released)
	case "eof":
	default:
		if m.contract.End == "cancelled" {
			// Context status can mask a closed pipe on a released source.
			m.requireWhen(tail, app("not", m.released))
		}
		// A failure describes one event, not the rest of a borrowed
		// scanner. Even ErrTooLong can leave a token for the next Scan.
		// Only consuming the event advances past the modeled prefix.
		event := all(tail, app("not", m.released))
		m.requireWhen(event, app("=", m.offset, strconv.Itoa(len(m.lines))))
		m.assignInt(&m.offset, event, strconv.Itoa(len(m.lines)+1))
		fallback = m.failure(t, m.contract.End)
	}
	read := app("ite", m.released, m.failure(t, "io_error"), fallback)
	return app("ite", tail, read, clean)
}
