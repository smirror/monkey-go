# HashMap literal evaluation and enumeration

A literal evaluates each key and then its value exactly once, left to right.
Repeated equal keys replace the prior value. This order also applies to
macro-expanded pairs, typed module exports and SMT array stores. A failing
key or value stops evaluation.

keys(), values() and entries() enumerate canonical key order, not insertion
order. entries() returns Array[Tuple[K,V]]. Primitive integer widths compare
by mathematical value; independently defined numeric types retain nominal
identity. String hash keys retain their full text in addition to the digest,
so distinct strings cannot be collapsed by a digest collision.

This deliberately changes previous unordered-literal behavior; any
observable dependence on Go map iteration is no longer supported.
