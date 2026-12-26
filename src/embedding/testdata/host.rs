use std::ffi::{c_char, c_int, c_void};
use std::ptr;

#[repr(C)]
struct Text {
    data: *const c_char,
    size: usize,
}

fn text(s: &str) -> Text {
    Text {
        data: s.as_ptr().cast(),
        size: s.len(),
    }
}

#[repr(C)]
struct Outcome {
    status: c_int,
    has_i64: c_int,
    value: i64,
    message: [c_char; 256],
}

type Callback = unsafe extern "C" fn(*mut c_void, i64, *mut i64) -> c_int;

#[link(name = "monkey")]
unsafe extern "C" {
    fn monkey_open(engine: c_int) -> u64;
    fn monkey_close(id: u64) -> c_int;
    fn monkey_register_i64(id: u64, name: Text, f: Callback, ctx: *mut c_void) -> c_int;
    fn monkey_eval(id: u64, src: Text) -> Outcome;
    fn monkey_call_i64(id: u64, name: Text, value: i64) -> Outcome;
}

unsafe extern "C" fn next(_: *mut c_void, n: i64, out: *mut i64) -> c_int {
    let Some(answer) = n.checked_add(1) else {
        return 1;
    };
    // Monkey lends one writable i64 for the duration of the callback.
    unsafe { out.write(answer) };
    0
}

struct Session(u64);

impl Session {
    fn call(&self, name: &str, n: i64) -> i64 {
        let r = unsafe { monkey_call_i64(self.0, text(name), n) };
        assert_eq!((r.status, r.has_i64), (0, 1));
        r.value
    }
}

impl Drop for Session {
    fn drop(&mut self) {
        assert_eq!(unsafe { monkey_close(self.0) }, 0);
    }
}

fn main() {
    for engine in [1, 2] {
        let id = unsafe { monkey_open(engine) };
        assert_ne!(id, 0);
        let session = Session(id);
        unsafe {
            assert_eq!(
                monkey_register_i64(id, text("next"), next, ptr::null_mut()),
                0
            );
            assert_eq!(monkey_eval(id, text(include_str!("host.mk"))).status, 0);
        }
        let answers = [40, 40, i64::MAX].map(|n| session.call("step", n));
        assert_eq!(answers, [42, 43, 3]);
        for n in [i64::MIN, i64::MAX] {
            assert_eq!(session.call("identity", n), n);
        }
        let edges = [i64::MIN, i64::MAX - 1, i64::MAX].map(|n| session.call("checkedNext", n));
        assert_eq!(edges, [i64::MIN + 1, i64::MAX, 0]);
        println!("Rust {engine} {answers:?} + i64 bounds");
    }
}
