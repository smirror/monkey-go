const std = @import("std");
const c = @import("monkey.zig");

fn text(s: []const u8) c.monkey_text {
    return .{ .data = s.ptr, .size = s.len };
}

fn next(_: ?*anyopaque, n: i64, out: [*c]i64) callconv(.c) c_int {
    if (n == std.math.maxInt(i64)) return 1;
    out[0] = n + 1;
    return 0;
}

fn call(id: u64, name: []const u8, n: i64) !i64 {
    const r = c.monkey_call_i64(id, text(name), n);
    if (r.status != c.MONKEY_OK or r.has_i64 != 1) return error.Call;
    return r.value;
}

pub fn main() !void {
    for ([_]c_int{ c.MONKEY_INTERP, c.MONKEY_VM }) |engine| {
        const h = c.monkey_open(engine);
        if (h == 0) return error.Open;
        defer if (c.monkey_close(h) != c.MONKEY_OK) @panic("close");
        if (c.monkey_register_i64(h, text("next"), next, null) != c.MONKEY_OK) return error.Register;
        if (c.monkey_eval(h, text(@embedFile("host.mk"))).status != c.MONKEY_OK) return error.Eval;
        const a = try call(h, "step", 40);
        const b = try call(h, "step", 40);
        const f = try call(h, "step", std.math.maxInt(i64));
        if (a != 42 or b != 43 or f != 3) return error.Value;
        for ([_]i64{ std.math.minInt(i64), std.math.maxInt(i64) }) |n| {
            if (try call(h, "identity", n) != n) return error.Boundary;
        }
        const lo = std.math.minInt(i64);
        const hi = std.math.maxInt(i64);
        if (try call(h, "checkedNext", lo) != lo + 1) return error.Negative;
        if (try call(h, "checkedNext", hi - 1) != hi) return error.Maximum;
        if (try call(h, "checkedNext", hi) != 0) return error.Overflow;
        std.debug.print("Zig {d} [{d}, {d}, {d}] + i64 bounds\n", .{ engine, a, b, f });
    }
}
