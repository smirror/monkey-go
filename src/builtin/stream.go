package builtin

import (
	"monkey-go/src/object"
	"monkey-go/src/programio"
	"slices"
)

// A derived pipeline competes for the same cursor. Copies of the same
// pipeline may continue reading it, including across REPL submissions.
type Stream struct {
	*streamCursor
	stages  []streamStage
	limited bool
	eof     bool
}

type streamCursor struct {
	lines    *programio.Lines
	owner    *Stream
	busy     bool
	scoped   bool
	closed   bool
	closeErr object.Object
}

type streamStage struct {
	call      Callback
	transform elementTransform
	remaining int64
}

func (*Stream) Type() object.ObjectType { return "STREAM" }
func (*Stream) Inspect() string         { return "<Stream>" }

func InputStream(lines *programio.Lines) object.BuiltinFunction {
	return inputStream("input_stream", lines)
}

func inputStream(name string, lines *programio.Lines) object.BuiltinFunction {
	return func(args ...object.Object) object.Object {
		if len(args) != 0 {
			return runtimeError("%s requires no arguments", name)
		}
		return &Stream{streamCursor: &streamCursor{lines: lines}}
	}
}

func (s *Stream) extend(stage streamStage) *Stream {
	return &Stream{streamCursor: s.streamCursor, stages: append(slices.Clone(s.stages), stage), limited: s.limited}
}

func (s *Stream) transform(resolve ResolveCallback, fn object.Object, transform elementTransform) object.Object {
	call, err := resolve(fn, 1)
	if err != nil {
		return err
	}
	return s.extend(streamStage{call: call, transform: transform})
}

func (s *Stream) Take(n int64) *Stream {
	next := s.extend(streamStage{remaining: n})
	next.limited = s.limited || n == 0
	return next
}

func (s *Stream) claim() object.Object {
	if failure := s.reserve(); failure != nil {
		return failure
	}
	s.owner = s
	return nil
}

// A scope leases input immediately, but only the first read selects a pipeline.
func (s *Stream) reserve() object.Object {
	switch {
	case s.busy:
		return inputFailure("stream_busy")
	case s.owner == s:
		return nil
	case s.owner != nil:
		return inputFailure("stream_busy")
	case s.lines == nil:
		return inputFailure("input_unavailable")
	case s.scoped:
		return nil
	case !s.lines.Acquire():
		return inputFailure("stream_busy")
	default:
		return nil
	}
}

func (s *Stream) finish(failure object.Object) object.Object {
	s.closed = true
	if s.lines != nil && s.lines.Release() != nil {
		s.closeErr = inputFailure("close_error")
	}
	s.lines = nil
	s.stages = nil
	s.owner = nil
	if failure != nil {
		return failure
	}
	return s.closeErr
}

func (s *Stream) close() object.Object {
	if s.busy {
		return inputFailure("stream_busy")
	}
	if s.owner == nil && s.lines != nil {
		if failure := s.claim(); failure != nil {
			return failure
		}
	}
	if !s.closed {
		s.finish(nil)
	}
	if s.closeErr != nil {
		return s.closeErr
	}
	return Ok(&object.Unit{})
}

func StreamClose(args ...object.Object) object.Object {
	return unary("close", args, func(v object.Object) object.Object {
		s, ok := v.(*Stream)
		if !ok {
			return runtimeError("close requires Stream")
		}
		return s.close()
	})
}

func StreamNext(args ...object.Object) object.Object {
	return unary("next", args, func(v object.Object) object.Object {
		s, ok := v.(*Stream)
		if !ok {
			return runtimeError("next requires Stream")
		}
		return s.consume(false)
	})
}

func (s *Stream) Collect() object.Object { return s.consume(true) }

func (s *Stream) consume(all bool) object.Object {
	if s.closed {
		if !all && s.eof {
			return Ok(None())
		}
		return inputFailure("stream_consumed")
	}
	if failure := s.claim(); failure != nil {
		return failure
	}
	s.busy = true
	defer func() { s.busy = false }()
	if all {
		return s.collect()
	}
	item, failure := s.read()
	if failure != nil {
		return failure
	}
	if item == nil {
		return Ok(None())
	}
	return Ok(Some(item))
}

func (s *Stream) collect() object.Object {
	var values []object.Object
	for !s.closed {
		item, failure := s.read()
		if failure != nil {
			return failure
		}
		if item != nil {
			values = append(values, item)
		}
	}
	return Ok(&object.Array{Elements: values})
}

func (s *Stream) read() (object.Object, object.Object) {
	for !s.limited {
		line, present, failure := readLine(s.lines)
		if !present {
			return nil, s.end(failure)
		}
		item, keep, err := s.apply(&object.String{Value: line})
		if err != nil {
			return nil, s.finish(err)
		}
		if !keep {
			continue
		}
		if s.limited {
			return item, s.end(nil)
		}
		return item, nil
	}
	return nil, s.end(nil)
}

func (s *Stream) end(failure object.Object) object.Object {
	result := s.finish(failure)
	s.eof = result == nil
	return result
}

func (s *Stream) apply(item object.Object) (object.Object, bool, *object.Error) {
	for i := range s.stages {
		stage := &s.stages[i]
		if stage.call == nil {
			stage.remaining--
			s.limited = s.limited || stage.remaining == 0
			continue
		}
		value, keep, err := stage.transform(item, stage.call(item))
		if err != nil || !keep {
			return nil, false, err
		}
		item = value
	}
	return item, true, nil
}
