#include "libmonkey.h"
#include <lean/lean.h>

extern uint64_t ml_next(uint64_t);

static int next(void *ctx, int64_t n, int64_t *out) {
    (void)ctx;
    if (n == INT64_MAX) return 1;
    *out = (int64_t)ml_next((uint64_t)n);
    return 0;
}

static monkey_text text(b_lean_obj_arg s) {
    return (monkey_text){lean_string_cstr(s), lean_string_size(s) - 1};
}

static lean_obj_res fail(const char *msg) {
    return lean_io_result_mk_error(lean_mk_io_user_error(lean_mk_string(msg)));
}

lean_obj_res ml_open(uint32_t engine) {
    uint64_t h = monkey_open((int)engine);
    return h ? lean_io_result_mk_ok(lean_box_uint64(h)) : fail("open");
}

lean_obj_res ml_close(uint64_t h) {
    if (monkey_close(h) != MONKEY_OK) return fail("close");
    return lean_io_result_mk_ok(lean_box(0));
}

lean_obj_res ml_register(uint64_t h) {
    monkey_text name = {"next", 4};
    if (monkey_register_i64(h, name, next, NULL) != MONKEY_OK) return fail("register");
    return lean_io_result_mk_ok(lean_box(0));
}

lean_obj_res ml_eval(uint64_t h, b_lean_obj_arg source) {
    monkey_result r = monkey_eval(h, text(source));
    if (r.status != MONKEY_OK) return fail(*r.message ? r.message : "eval");
    return lean_io_result_mk_ok(lean_box(0));
}

lean_obj_res ml_call(uint64_t h, b_lean_obj_arg name, uint64_t arg) {
    monkey_result r = monkey_call_i64(h, text(name), (int64_t)arg);
    if (r.status != MONKEY_OK) return fail(*r.message ? r.message : "call");
    return lean_io_result_mk_ok(lean_box_uint64((uint64_t)r.value));
}
