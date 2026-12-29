export fn fold<T, U>(items: Iterator<T>, initial: U, combine: fn(U, T) -> U) -> U {
    let mut acc = initial
    for item in items {
        acc = combine(acc, item)
    }
    acc
}

export fn zip<A, B>(left: Array<A>, right: Array<B>) -> Iterator<Tuple<A, B>> {
    left.iter().zip(right.iter())
}
