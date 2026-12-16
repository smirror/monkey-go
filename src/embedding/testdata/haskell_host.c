#include "libmonkey.h"
#include <string.h>

static monkey_text name_of(const char *name) {
    return (monkey_text){name, strlen(name)};
}

int host_eval(uint64_t id, const char *src, size_t n) {
    return monkey_eval(id, (monkey_text){src, n}).status;
}

int host_register(uint64_t id, const char *name, monkey_i64_fn fn) {
    return monkey_register_i64(id, name_of(name), fn, NULL);
}

int host_call(uint64_t id, const char *name, int64_t n, int64_t *out) {
    monkey_result r = monkey_call_i64(id, name_of(name), n);
    if (r.status == MONKEY_OK) *out = r.value;
    return r.status;
}
