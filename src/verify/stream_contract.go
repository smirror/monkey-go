package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/programio"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"strings"
	"unicode/utf8"
)

// StreamContract describes one shared, initially unleased input. Lines are
// decoded scanner tokens, not raw bytes. CloseError implies Owned.
type StreamContract struct {
	Lines       []string
	End         string // eof, io_error, invalid_utf8, cancelled or unknown
	CloseError  bool
	Owned       bool
	Unavailable bool // no input grant; close is still allowed
}

// BuildWithStream opts one checked function into bounded line-stream
// verification. No input is read. An unmodeled read is a safety failure,
// not an assumption about the return value or an implicit EOF.
func BuildWithStream(checked *typecheck.Result, options Options, contract StreamContract) (Query, error) {
	e, err := newEncoder(checked, options, nil)
	if err != nil {
		return Query{}, err
	}
	fn, err := e.lookup(options.Function)
	if err != nil {
		return Query{}, err
	}
	m := &streamModel{encoder: e, contract: contract, offset: "0", lease: "0", released: "false", safe: "true"}
	if err := m.prepare(); err != nil {
		return Query{}, err
	}
	return m.buildStream(fn, options)
}

// All mutable state is SSA: each update selects the new value only on
// the path that performs the operation. Zero denotes no lease/owner.
type streamModel struct {
	*encoder
	contract                      StreamContract
	lines                         []term
	codes                         map[string]string
	offset, lease, released, safe string
	serial                        int
}

func (c StreamContract) ownsInput() bool { return c.Owned || c.CloseError }

func (c StreamContract) validate() error {
	switch c.End {
	case "eof", "io_error", "invalid_utf8", "cancelled", "unknown":
	default:
		return fmt.Errorf("invalid stream end %q", c.End)
	}
	if len(c.Lines) > 32 {
		return fmt.Errorf("stream contract exceeds 32 lines")
	}
	if !c.Unavailable {
		return nil
	}
	if c.ownsInput() || len(c.Lines) != 0 {
		return fmt.Errorf("stream contract conflicts with missing permission")
	}
	return nil
}

func (m *streamModel) prepare() error {
	if err := m.contract.validate(); err != nil {
		return err
	}
	if err := m.register(types.Text); err != nil {
		return err
	}
	for _, line := range m.contract.Lines {
		if !validStreamLine(line) {
			return fmt.Errorf("invalid decoded stream line")
		}
		v, err := m.textLiteral(&ast.StringLiteral{Value: line}, types.Text)
		if err != nil {
			return err
		}
		m.lines = append(m.lines, v)
	}
	return m.prepareCodes()
}

func validStreamLine(line string) bool {
	return len(line) < programio.MaxLineBytes && !strings.Contains(line, "\n") && utf8.ValidString(line)
}

func (m *streamModel) prepareCodes() error {
	m.codes = make(map[string]string)
	for _, code := range []string{"stream_busy", "stream_consumed", "input_unavailable", "io_error", "invalid_utf8", "cancelled", "close_error"} {
		v, err := m.textLiteral(&ast.StringLiteral{Value: code}, types.Text)
		if err != nil {
			return err
		}
		m.codes[code] = m.define(textSort, v.value)
	}
	return nil
}

func (m *streamModel) buildStream(fn function, options Options) (Query, error) {
	args, inputs, err := m.declareInputs(fn)
	if err != nil {
		return Query{}, err
	}
	pre, err := m.precondition(fn, options, args)
	if err != nil {
		return Query{}, err
	}
	frame := m.initialFrame(fn, args)
	body, err := frame.blockValue(fn.node.Body, fn.typ.Arguments()[0])
	if err != nil {
		return Query{}, err
	}
	post, err := m.postcondition(fn, options, args, body)
	if err != nil {
		return Query{}, err
	}
	return m.query(m.streamViolation(pre, body, post), inputs), nil
}

func (m *streamModel) initialFrame(fn function, args []term) streamFrame {
	frame := streamFrame{streamModel: m, path: "true", values: make(bindings), pipes: make(map[semantic.BindingID]*streamPipe)}
	for i, p := range fn.node.Parameters {
		frame.values[m.analysis.Declarations[p]] = args[i]
	}
	return frame
}

func (m *streamModel) streamViolation(pre, body, post term) string {
	goal := all(m.safe, body.safe, post.safe, post.value)
	return any(app("not", pre.safe), all(pre.value, app("not", goal)))
}
