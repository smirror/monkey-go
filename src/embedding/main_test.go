//go:build cgo

package main

import (
	_ "embed"
	"math"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"

	"monkey-go/src/diagnostic"
)

func input(s string) text {
	return text{data: (*character)(unsafe.Pointer(unsafe.StringData(s))), size: size(len(s))}
}

func requireInt(t *testing.T, r result, want int64) {
	t.Helper()
	if r.status != 0 || r.has_i64 != 1 {
		t.Fatal("expected i64", r)
	}
	if int64(r.value) != want {
		t.Fatalf("got %d, want %d", r.value, want)
	}
}

func TestCheckedSession(t *testing.T) {
	if monkey_open(0) != 0 {
		t.Fatal("unknown engine")
	}
	for name, id := range map[string]handle{"interp": monkey_open(1), "vm": monkey_open(2)} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			const start = `let mut count=0;fn step(x:i64){count+=1;count+x};fn id(x:i64){x};let i64=fn(x:i64){0};count`
			requireInt(t, monkey_eval(id, input(start)), 0)
			runtime.GC()
			requireInt(t, monkey_call_i64(id, input("step"), 40), 41)
			requireInt(t, monkey_call_i64(id, input("step"), 40), 42)
			requireInt(t, monkey_call_i64(id, input("id"), math.MinInt64), math.MinInt64)
			requireInt(t, monkey_call_i64(id, input("id"), math.MaxInt64), math.MaxInt64)
			checkCallErrors(t, id)
			requireInt(t, monkey_eval(id, input("count")), 2)
			if monkey_close(id) != 0 || monkey_close(id) == 0 {
				t.Fatal(id)
			}
			if r := monkey_eval(id, input("1")); r.status == 0 {
				t.Fatal("closed handle")
			}
		})
	}
}

func checkCallErrors(t *testing.T, id handle) {
	t.Helper()
	if r := monkey_eval(id, input("fn flag(x:i64){true};fn narrow(x:u8){1};false")); r.status != 0 || r.has_i64 != 0 {
		t.Fatal(r)
	}
	for _, name := range []string{"flag", "narrow", "count", "missing"} {
		if r := monkey_call_i64(id, input(name), 1); r.status == 0 {
			t.Fatal(name, r)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	id := monkey_open(1)
	defer monkey_close(id)
	for _, s := range []text{{size: 1}, {data: input("x").data, size: 1<<20 + 1}, input("\x00"), input("\xff")} {
		if r := monkey_eval(id, s); r.status == 0 {
			t.Fatal(s)
		}
	}
	requireInt(t, monkey_eval(id, input(strings.Repeat(" ", (1<<20)-1)+"1")), 1)
	if r := monkey_eval(id, text{}); r.status != 0 {
		t.Fatal(r)
	}
}

func TestInvalidName(t *testing.T) {
	id := monkey_open(2)
	defer monkey_close(id)
	for _, name := range []string{"", "fn", "f ", " f", "f.g", "f(1);f", "/*ok*/f", "f\x00"} {
		if r := monkey_call_i64(id, input(name), 0); r.status == 0 || r.message[0] != 0 {
			t.Fatal(name, r)
		}
	}
	if monkey_register_i64(id, input("f"), nil, nil) == 0 {
		t.Fatal("nil callback")
	}
}

func TestDiagnosticPrefix(t *testing.T) {
	r := failure(diagnostic.Diagnostic{Message: strings.Repeat("長", 128)})
	var message []byte
	for _, b := range r.message {
		if b == 0 {
			break
		}
		message = append(message, byte(b))
	}
	if !utf8.Valid(message) {
		t.Fatal("split UTF-8 sequence")
	}
	if len(message) < 253 || len(message) > 255 {
		t.Fatal(len(message))
	}
}

//go:embed testdata/host.mk
var hostSource string

func TestCallbackLifetime(t *testing.T) {
	for name, id := range map[string]handle{"interp": monkey_open(1), "vm": monkey_open(2)} {
		t.Run(name, func(t *testing.T) {
			defer monkey_close(id)
			fn := func(n int64) (int64, bool) {
				if n == math.MaxInt64 {
					return 0, false
				}
				return n + 1, true
			}
			register := func(s *session) result { return s.register("next", fn) }
			if use(id, register).status != 0 || use(id, register).status == 0 {
				t.Fatal("duplicate registration")
			}
			requireInt(t, monkey_eval(id, input(hostSource+"\ncheckedNext(1)")), 2)
			runtime.GC()
			requireInt(t, monkey_call_i64(id, input("checkedNext"), 41), 42)
			requireInt(t, monkey_call_i64(id, input("identity"), math.MinInt64), math.MinInt64)
			requireInt(t, monkey_call_i64(id, input("step"), 40), 42)
			requireInt(t, monkey_call_i64(id, input("step"), 40), 43)
			requireInt(t, monkey_call_i64(id, input("step"), math.MaxInt64), 3)
			requireInt(t, monkey_eval(id, input(`host.callI64("unknown",1).unwrapOr(-1)`)), -1)
		})
	}
}

func TestBusyAndPanic(t *testing.T) {
	id := monkey_open(1)
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan result, 1)
	go func() {
		done <- use(id, func(s *session) result {
			close(started)
			<-release
			panic("engine failure")
		})
	}()
	<-started
	if monkey_close(id) == 0 || monkey_eval(id, input("1")).status == 0 {
		t.Error("active handle reused")
	}
	other := monkey_open(1)
	requireInt(t, monkey_eval(other, input("42")), 42)
	close(release)
	if (<-done).status == 0 || monkey_close(id) == 0 {
		t.Error("failed session not retired")
	}
	if monkey_close(other) != 0 {
		t.Fatal("unrelated handle retired")
	}
}
