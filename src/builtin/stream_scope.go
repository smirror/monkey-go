package builtin

import "monkey-go/src/object"

// StreamUse closes the cursor even if a callback only reads a prefix.
func StreamUse(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("use requires a Stream and one callback")
	}
	s, ok := args[0].(*Stream)
	if !ok {
		return runtimeError("use requires Stream")
	}
	call, err := resolve(args[1], 1)
	if err != nil {
		return err
	}
	return s.use(call)
}

func (s *Stream) use(call Callback) object.Object {
	if s.closed {
		return inputFailure("stream_consumed")
	}
	if s.scoped {
		return inputFailure("stream_busy")
	}
	if failure := s.reserve(); failure != nil {
		return failure
	}
	return s.scopeResult(s.runScoped(call))
}

func (s *Stream) scopeResult(result object.Object) object.Object {
	r, ok := result.(*object.Result)
	if !ok {
		return result // callback diagnostic
	}
	value, success := r.Get()
	if !success {
		if _, valid := value.(*object.String); !valid {
			return runtimeError("use callback must return a String error")
		}
		return r
	}
	if s.closeErr != nil {
		return s.closeErr
	}
	return r
}

func (s *Stream) runScoped(call Callback) object.Object {
	s.scoped = true
	defer func() {
		s.scoped = false
		if !s.closed {
			s.finish(nil)
		}
	}()
	return callbackResult("use", call(s))
}
