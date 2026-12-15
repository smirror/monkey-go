// Package main builds the optional C shared library. The CLI never imports it.
package main

/*
#ifndef MONKEY_GO_EMBEDDING_H
#define MONKEY_GO_EMBEDDING_H

#include <stdint.h>
#include <stddef.h>

enum { MONKEY_INTERP = 1, MONKEY_VM = 2 };
enum {
    MONKEY_OK, MONKEY_BAD_ARGUMENT, MONKEY_INVALID_HANDLE, MONKEY_BUSY,
    MONKEY_DIAGNOSTIC, MONKEY_NOT_I64, MONKEY_DUPLICATE, MONKEY_INTERNAL
};
typedef struct { const char *data; size_t size; } monkey_text;
typedef struct { int status, has_i64; int64_t value; char message[256]; } monkey_result;
typedef int (*monkey_i64_fn)(void *ctx, int64_t arg, int64_t *out);

static inline int monkey_invoke(monkey_i64_fn fn, void *ctx, int64_t arg, int64_t *out) {
    return fn(ctx, arg, out);
}
#endif
*/
import "C"

import (
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"monkey-go/src/diagnostic"
	"monkey-go/src/engine"
	"monkey-go/src/lexer"
	"monkey-go/src/object"
	"monkey-go/src/token"
	"monkey-go/src/vm"
	"monkey-go/src/vmrepl"
)

func main() {}

type callback func(int64) (int64, bool)

type session struct {
	runner interface {
		Execute(string, string) engine.Result
	}
	callbacks map[string]callback
	busy      bool
}

func (s *session) dispatch(name string, n int64) (int64, bool) {
	fn := s.callbacks[name]
	if fn == nil {
		return 0, false
	}
	return fn(n)
}

// Never hold the registry lock across evaluation or a native callback.
var registry = struct {
	sync.Mutex
	last C.uint64_t
	live map[C.uint64_t]*session
}{live: make(map[C.uint64_t]*session)}

//export monkey_open
func monkey_open(kind C.int) C.uint64_t {
	s := &session{callbacks: make(map[string]callback)}
	switch kind {
	case C.MONKEY_INTERP:
		s.runner = engine.NewSession(engine.Options{Typed: true, CallI64: s.dispatch})
	case C.MONKEY_VM:
		s.runner = vmrepl.NewSession(vm.Options{CallI64: s.dispatch})
	default:
		return 0
	}
	registry.Lock()
	defer registry.Unlock()
	if registry.last == ^C.uint64_t(0) {
		return 0
	}
	registry.last++
	registry.live[registry.last] = s
	return registry.last
}

func acquire(id C.uint64_t, closeSession bool) (*session, C.int) {
	registry.Lock()
	defer registry.Unlock()
	s := registry.live[id]
	if s == nil {
		return nil, C.MONKEY_INVALID_HANDLE
	}
	if s.busy {
		return nil, C.MONKEY_BUSY
	}
	if closeSession {
		delete(registry.live, id)
	} else {
		s.busy = true
	}
	return s, C.MONKEY_OK
}

//export monkey_close
func monkey_close(id C.uint64_t) C.int {
	_, status := acquire(id, true)
	return status
}

// Go tests use aliases because test files cannot import C.
type (
	result    = C.monkey_result
	handle    = C.uint64_t
	text      = C.monkey_text
	character = C.char
	size      = C.size_t
)

func use(id C.uint64_t, run func(*session) result) (r result) {
	s, status := acquire(id, false)
	if s == nil {
		return result{status: status}
	}
	defer func() {
		registry.Lock()
		defer registry.Unlock()
		s.busy = false
		if recover() != nil {
			// A panicking engine may have left partially initialized bindings.
			delete(registry.live, id)
			r = result{status: C.MONKEY_INTERNAL}
		}
	}()
	return run(s)
}

func readText(t text) (string, bool) {
	if t.size == 0 {
		return "", true
	}
	if t.size > 1<<20 || t.data == nil {
		return "", false
	}
	str := C.GoStringN(t.data, C.int(t.size))
	return str, utf8.ValidString(str) && !strings.ContainsRune(str, 0)
}

func identifier(t text) (string, bool) {
	name, ok := readText(t)
	if !ok {
		return "", false
	}
	tok := lexer.New(name).NextToken()
	return name, tok.Type == token.IDENT && tok.Literal == name
}

func (s *session) register(name string, fn callback) result {
	if s.callbacks[name] != nil {
		return result{status: C.MONKEY_DUPLICATE}
	}
	s.callbacks[name] = fn
	return result{}
}

//export monkey_register_i64
func monkey_register_i64(id C.uint64_t, name C.monkey_text, fn C.monkey_i64_fn, ctx unsafe.Pointer) C.int {
	return use(id, func(s *session) result {
		key, ok := identifier(name)
		if !ok || fn == nil {
			return result{status: C.MONKEY_BAD_ARGUMENT}
		}
		return s.register(key, func(n int64) (int64, bool) {
			var out C.int64_t
			status := C.monkey_invoke(fn, ctx, C.int64_t(n), &out)
			return int64(out), status == 0
		})
	}).status
}

func failure(d diagnostic.Diagnostic) result {
	r := result{status: C.MONKEY_DIAGNOSTIC}
	message := diagnostic.Format(d)
	n := min(len(r.message)-1, len(message))
	for n < len(message) && !utf8.RuneStart(message[n]) {
		n--
	}
	for i, b := range []byte(message[:n]) {
		r.message[i] = character(b)
	}
	return r
}

func (s *session) execute(source string) result {
	got := s.runner.Execute("<host>", source)
	if len(got.Diagnostics) > 0 {
		return failure(got.Diagnostics[0])
	}
	if i, ok := got.Value.(*object.Integer); ok {
		return result{has_i64: 1, value: C.int64_t(i.Value)}
	}
	return result{}
}

//export monkey_eval
func monkey_eval(id C.uint64_t, source C.monkey_text) C.monkey_result {
	return use(id, func(s *session) result {
		src, ok := readText(source)
		if !ok {
			return result{status: C.MONKEY_BAD_ARGUMENT}
		}
		return s.execute(src)
	})
}

//export monkey_call_i64
func monkey_call_i64(id C.uint64_t, name C.monkey_text, arg C.int64_t) C.monkey_result {
	return use(id, func(s *session) result {
		key, ok := identifier(name)
		if !ok {
			return result{status: C.MONKEY_BAD_ARGUMENT}
		}
		// Adding zero gives an i64 expression. Literals can narrow and users can shadow i64().
		r := s.execute(key + "(" + strconv.FormatInt(int64(arg), 10) + "+0)")
		if r.status == C.MONKEY_OK && r.has_i64 == 0 {
			r.status = C.MONKEY_NOT_I64
		}
		return r
	})
}
