#include "libmonkey.h"
#include <assert.h>
#include <stdlib.h>
#include <string.h>

static monkey_text text(const char *s) {
    return (monkey_text){s, strlen(s)};
}

static void expect(monkey_result r, int64_t value) {
    assert(r.status == MONKEY_OK && r.has_i64 && r.value == value);
}

static int next(void *ctx, int64_t n, int64_t *out) {
    ++*(int *)ctx;
    if (n == INT64_MAX) return 1;
    *out = n + 1;
    return 0;
}

static void run(int engine) {
    uint64_t id = monkey_open(engine);
    assert(id != 0);
    int calls = 0;
    char name[] = "next";
    assert(monkey_register_i64(id, text(name), next, &calls) == MONKEY_OK);
    name[0] = 'x';
    assert(monkey_register_i64(id, text("next"), next, NULL) == MONKEY_DUPLICATE);
    assert(monkey_register_i64(id, text("bad"), NULL, NULL) == MONKEY_BAD_ARGUMENT);

    const char program[] =
        "let host = import(\"std:host\"); let mut seen = 0;"
        "fn step(n:i64){ seen += 1; host.callI64(\"next\", n).unwrapOr(0) + seen };"
        "fn id(n:i64){n}; fn flag(n:i64){false}; fn narrow(n:u8){1}; seen";
    char *source = malloc(sizeof program);
    assert(source);
    memcpy(source, program, sizeof program);
    expect(monkey_eval(id, text(source)), 0);
    free(source);

    expect(monkey_call_i64(id, text("step"), 40), 42);
    expect(monkey_call_i64(id, text("step"), 40), 43);
    expect(monkey_call_i64(id, text("step"), INT64_MAX), 3);
    assert(calls == 3);
    expect(monkey_call_i64(id, text("id"), INT64_MIN), INT64_MIN);
    expect(monkey_call_i64(id, text("id"), INT64_MAX), INT64_MAX);
    assert(monkey_call_i64(id, text("flag"), 1).status == MONKEY_NOT_I64);
    assert(monkey_call_i64(id, text("narrow"), 1).status == MONKEY_DIAGNOSTIC);
    assert(monkey_call_i64(id, text("step(0);step"), 0).status == MONKEY_BAD_ARGUMENT);
    assert(monkey_eval(id, (monkey_text){NULL, 1}).status == MONKEY_BAD_ARGUMENT);
    assert(monkey_eval(id, (monkey_text){"1\0", 2}).status == MONKEY_BAD_ARGUMENT);
    monkey_result bad = monkey_eval(id, text("step(false)"));
    assert(bad.status == MONKEY_DIAGNOSTIC && strstr(bad.message, "<host>:"));
    assert(monkey_eval(id, text("seen += 1; 1/0")).status == MONKEY_DIAGNOSTIC);
    expect(monkey_eval(id, text("seen")), 4);
    assert(calls == 3);
    assert(monkey_close(id) == MONKEY_OK);
    assert(monkey_close(id) == MONKEY_INVALID_HANDLE);
    assert(monkey_eval(id, text("seen")).status == MONKEY_INVALID_HANDLE);
    assert(strstr(bad.message, "<host>:"));
}

int main(void) {
    assert(monkey_open(0) == 0);
    run(MONKEY_INTERP);
    run(MONKEY_VM);
    return 0;
}
