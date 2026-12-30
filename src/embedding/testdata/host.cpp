#include "libmonkey.h"
#include <cassert>
#include <chrono>
#include <exception>
#include <future>
#include <string_view>

static monkey_text text(std::string_view s) { return {s.data(), s.size()}; }

struct Context {
    uint64_t id;
    std::promise<void> entered, resume;

    explicit Context(int engine) : id(monkey_open(engine)) { assert(id); }
    ~Context() { if (monkey_close(id) != MONKEY_OK) std::terminate(); }
};

extern "C" int echo(void *ctx, int64_t n, int64_t *out) noexcept {
    try {
        auto &c = *static_cast<Context *>(ctx);
        if (n < 0) throw n;
        assert(monkey_eval(c.id, text("0")).status == MONKEY_BUSY);
        c.entered.set_value();
        c.resume.get_future().wait();
        *out = n;
        return 0;
    } catch (...) {
        return 1;
    }
}

int main() {
    for (int engine : {MONKEY_INTERP, MONKEY_VM}) {
        Context c(engine), other(engine);
        assert(monkey_register_i64(c.id, text("echo"), echo, &c) == MONKEY_OK);
        auto src = text(R"(fn run(n:i64){import std.host as host; host.callI64("echo",n).unwrapOr(0)})");
        assert(monkey_eval(c.id, src).status == MONKEY_OK);
        assert(monkey_eval(other.id, src).status == MONKEY_OK);
        auto failure = monkey_call_i64(c.id, text("run"), -1);
        assert(failure.status == MONKEY_OK && failure.value == 0);

        auto call = std::async(std::launch::async, [&] {
            return monkey_call_i64(c.id, text("run"), 42);
        });
        assert(c.entered.get_future().wait_for(std::chrono::seconds(10)) == std::future_status::ready);
        assert(monkey_close(c.id) == MONKEY_BUSY);
        assert(monkey_register_i64(c.id, text("busy"), echo, &c) == MONKEY_BUSY);
        auto separate = monkey_call_i64(other.id, text("run"), 42);
        assert(separate.status == MONKEY_OK && separate.value == 0);
        c.resume.set_value();
        auto r = call.get();
        assert(r.status == MONKEY_OK && r.has_i64 && r.value == 42);
    }
}
