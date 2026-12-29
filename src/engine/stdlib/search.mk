export fn find<T>(items: Iterator<T>, test: fn(T) -> Bool) -> Option<T> {
    for item in items.filter(test) { return some(item) }
    none()
}

export fn any<T>(items: Iterator<T>, test: fn(T) -> Bool) -> Bool {
    find(items, test).isSome()
}

export fn all<T>(items: Iterator<T>, test: fn(T) -> Bool) -> Bool {
    for item in items {
        if !test(item) { return false }
    }
    true
}
