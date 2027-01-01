package effects

import "monkey-go/src/token"

// Edges point back to callers. A local closure gets its own vertex, even
// when its ID is the same as its owner's: defining it is not a call.
type vertex struct {
	id      ID
	callers []edge
	seen    Summary
}

type edge struct {
	caller *vertex
	site   Step
}

type fact struct {
	at   *vertex
	kind Kind
}

type graph struct {
	queue []fact
}

func (v *vertex) call(target *vertex, name string, span token.Span) {
	e := edge{v, Step{v.id, name, span}}
	target.callers = append(target.callers, e)
}

func (g *graph) mark(v *vertex, kind Kind, name string, span token.Span) {
	g.add(v, kind, Step{v.id, name, span}, nil)
}

func (g *graph) add(v *vertex, kind Kind, cause Step, tail []Step) {
	if v.seen[kind] != nil {
		return
	}
	if v.seen == nil {
		v.seen = make(Summary)
	}
	v.seen[kind] = append([]Step{cause}, tail...)
	g.queue = append(g.queue, fact{v, kind})
}

// Collect every direct cause before propagating. The first witness for a
// (vertex, kind) is shortest; its discovery enqueues that pair exactly once,
// even for mutual recursion. No recursion limit or optimistic cycle cut-off.
func (g *graph) solve() {
	for len(g.queue) > 0 {
		f := g.queue[0]
		g.queue = g.queue[1:]
		for _, e := range f.at.callers {
			g.add(e.caller, f.kind, e.site, f.at.seen[f.kind])
		}
	}
}
