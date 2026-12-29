
namespace Reads

-- Outer none means evaluation failed, not a missing element. Reuse the
-- actual Flight program, including its signed arithmetic and fuel limit.
abbrev Read (T : Type) := Option (T × Bool)

def positionRun (n i : Int) : Read Int :=
  match Go.run position 64 "Position" [.int n, .int i] with
  | .ok [.int k, .bool ok] => some (k, ok)
  | _ => none

def load (xs : List T) (k : Int) : Option T :=
  if k < 0 then none else xs[k.toNat]?

-- nil interface, or (Type() == NULL_OBJ, opaque payload). Calling Type
-- on nil fails. A typed nil pointer is not a nil interface.
abbrev Obj (α : Type) := Option (Bool × α)
def isNull (x : Obj α) : Option Bool := x.map Prod.fst

structure Record (α : Type) where
  value : Obj α := none
  present : Bool := false

inductive Result (α : Type) where
  | ptr (p : Option (Record α))
  | legacyError

structure Flat (T : Type) where
  elements : List T
structure Chunks (T : Type) where
  length : Int
  blocks : List (List T)
structure Hybrid (T : Type) where
  flat : Flat T
  chunks : Chunks T
  chunked : Bool
structure Typed (T α : Type) where
  values : Hybrid T
  box : T → Obj α
structure View (T α : Type) where
  base : Typed T α
  offset : Int
  length : Int
inductive Storage (T α : Type) where
  | direct (a : Typed T α)
  | view (s : View T α)
structure Arr (T α : Type) where
  Elements : List (Obj α)
  storage : Option (Storage T α)

def dispatch (direct : Typed T α → Int → Read (Obj α))
    (view : View T α → Int → Read (Obj α)) (s : Option (Storage T α)) (i : Int) : Read (Obj α) :=
  match s with
  | none => none
  | some (.direct a) => direct a i
  | some (.view v) => view v i

-- No floating operations: preserve the bit patterns, not float equality.
structure Magnitude where
  hi : UInt64 := 0
  lo : UInt64 := 0
  negative : Bool := false
inductive Descriptor where
  | nil | u8
structure FixedBox where
  value : Magnitude := {}
  descriptor : Descriptor := .nil
inductive ScalarBox where
  | integer (i : Int64)
  | float (bits : UInt64)
  | float32 (bits : UInt32)
  | fixed (v : FixedBox)

variable {T α : Type} [Inhabited T]

-- GENERATED READS

-- Specializations of the box parameter in typed_spec, not an assumption
-- that storage construction or updates choose the right callback.
theorem boxes_checked (x : Obj α) (i : Int64) (f : UInt64) (g : UInt32) (b : UInt8) :
    identityBox x = x ∧
    packedBox makeInteger i = some (false, .integer i) ∧
    packedBox makeFloat f = some (false, .float f) ∧
    packedBox makeFloat32 g = some (false, .float32 g) ∧
    packedBox makeByte b = some (false, .fixed ⟨⟨0, b.toUInt64, false⟩, .u8⟩) := by
  refine ⟨rfl, rfl, rfl, rfl, ?_⟩
  have h : ¬ b.toUInt64.toInt64 < 0 := by
    have small : b.toNat < 2^63 := by have := b.toNat_lt; omega
    rw [Int64.lt_iff_toInt_lt, ← UInt64.ofNat_toNat (x := b.toUInt64), UInt8.toNat_toUInt64,
        UInt64.toInt64_ofNat', Int64.toInt_ofNat_of_lt small]
    simp
  simp [packedBox, makeByte, fromInt64, h]

#print axioms boxes_checked

-- A missing index and a stored Go zero have different success bits.
def pair : Option T → T × Bool
  | none => (default, false)
  | some v => (v, true)

def select (xs : List T) (i : Int) : Option T :=
  (Monkey.position xs.length i).bind fun k => xs[k.toNat]?

def fits (i : Int) : Prop := -2^63 ≤ i ∧ i < 2^63

theorem position_run (n i : Int) (size : 0 ≤ n ∧ n < 2^63) (hi : fits i) :
    positionRun n i = some (pair (Monkey.position n i)) := by
  unfold positionRun
  rw [position_spec n i size hi]
  cases Monkey.position n i <;> rfl

-- Downstream failures should not make unification unfold the interpreter.
attribute [local irreducible] positionRun

theorem bounds (n i k : Int) (p : Monkey.position n i = some k) : 0 ≤ k ∧ k < n := by
  unfold Monkey.position at p
  split at p
  · split at p <;> simp at p <;> omega
  · contradiction

theorem seq_spec (xs : List T) (i : Int) (size : (xs.length : Int) < 2^63) (hi : fits i) :
    seqAt xs i = some (pair (select xs i)) := by
  unfold seqAt select
  rw [position_run _ _ ⟨Int.natCast_nonneg _, size⟩ hi]
  cases p : Monkey.position xs.length i with
  | none => rfl
  | some k =>
    have b := bounds _ _ _ p
    have hk : k.toNat < xs.length := by omega
    simp [pair, load, show ¬k < 0 by omega, hk]

theorem object_checked (xs : List (Obj α)) (i : Int64) (size : (xs.length : Int) < 2^63) :
    seqAt xs i.toInt = some (pair (select xs i.toInt)) :=
  seq_spec xs _ size ⟨i.le_toInt, i.toInt_lt⟩

#print axioms object_checked

-- Only a final block may be short. No assumption relates a directory
-- lookup to the concatenation: prove that relation by induction.
def blocksOK : List (List T) → Prop
  | [] => True
  | b :: bs => b.length ≤ 64 ∧ (bs = [] ∨ b.length = 64) ∧ blocksOK bs

omit [Inhabited T] in
theorem directory (bs : List (List T)) (ok : blocksOK bs) (k : Nat)
    (hk : k < bs.flatten.length) :
    (bs[k / 64]?.bind fun b => b[k % 64]?) = bs.flatten[k]? := by
  induction bs generalizing k with
  | nil => simp at hk
  | cons b bs ih =>
    obtain ⟨small, full, tail⟩ := ok
    simp only [List.flatten_cons, List.length_append] at hk ⊢
    by_cases h : k < b.length
    · rw [List.getElem?_append_left h, show k / 64 = 0 by omega, show k % 64 = k by omega]
      rfl
    · have len : b.length = 64 := by
        rcases full with rfl | hlen
        · simp at hk; omega
        · exact hlen
      rw [List.getElem?_append_right (by omega), show k / 64 = (k-b.length) / 64 + 1 by omega,
          List.getElem?_cons_succ, show k % 64 = (k-b.length) % 64 by omega]
      exact ih tail _ (by omega)

theorem chunk_spec (a : Chunks T) (i : Int) (ok : blocksOK a.blocks)
    (len : a.length = a.blocks.flatten.length) (size : a.length < 2^63) (hi : fits i) :
    chunkAt a i = some (pair (select a.blocks.flatten i)) := by
  unfold chunkAt select
  rw [position_run _ _ ⟨by omega, size⟩ hi, len]
  cases p : Monkey.position a.blocks.flatten.length i with
  | none => rfl
  | some k =>
    have b := bounds _ _ _ p
    have hk : k.toNat < a.blocks.flatten.length := by omega
    have addr := directory a.blocks ok k.toNat hk
    rw [List.getElem?_eq_getElem hk] at addr
    have div : k.tdiv 64 = ↑(k.toNat / 64) := by rw [Int.ofNat_tdiv, Int.toNat_of_nonneg b.1]; rfl
    have rem : k.tmod 64 = ↑(k.toNat % 64) := by rw [Int.ofNat_tmod, Int.toNat_of_nonneg b.1]; rfl
    have load_nat {U : Type} (xs : List U) (n : Nat) : load xs n = xs[n]? := by
      simp [load, show ¬(n : Int) < 0 by omega]
    simp only [pair, div, rem, load_nat, Option.bind_eq_bind, Option.bind_some, List.getElem?_eq_getElem hk]
    cases h : a.blocks[k.toNat / 64]? <;> simp [h] at addr ⊢
    simp [addr]

-- The storage policy is not consulted by Array.At. Use the active physical
-- representation, including both sides of adaptive promotion and fallback.
def Hybrid.contents (a : Hybrid T) : List T :=
  if a.chunked then a.chunks.blocks.flatten else a.flat.elements

def Hybrid.valid (a : Hybrid T) : Prop :=
  (a.contents.length : Int) < 2^63 ∧ (a.chunked = true →
    blocksOK a.chunks.blocks ∧ a.chunks.length = a.chunks.blocks.flatten.length)

theorem hybrid_spec (a : Hybrid T) (i : Int) (ok : a.valid) (hi : fits i) :
    hybridAt a i = some (pair (select a.contents i)) := by
  obtain ⟨size, valid⟩ := ok
  cases h : a.chunked <;> simp [hybridAt, Hybrid.contents, h, flatAt] at size ⊢
  · exact seq_spec _ _ size hi
  · obtain ⟨blocks, len⟩ := valid h
    exact chunk_spec _ _ blocks len (by simpa [len] using size) hi

def Typed.contents (a : Typed T α) := a.values.contents.map a.box

theorem typed_spec (a : Typed T α) (i : Int) (ok : a.values.valid) (hi : fits i) :
    typedAt a i = some (pair (select a.contents i)) := by
  unfold typedAt
  rw [hybrid_spec _ _ ok hi]
  simp only [Typed.contents, select, List.length_map, List.getElem?_map]
  cases Monkey.position a.values.contents.length i with
  | none => rfl
  | some k =>
    simp only [Option.bind_some]
    cases a.values.contents[k.toNat]? <;> rfl

def View.contents (s : View T α) := (s.base.contents.drop s.offset.toNat).take s.length.toNat

def View.valid (s : View T α) : Prop :=
  s.base.values.valid ∧ 0 ≤ s.offset ∧ 0 ≤ s.length ∧ s.offset + s.length ≤ s.base.contents.length

theorem view_spec (s : View T α) (i : Int) (ok : s.valid) (hi : fits i) :
    viewAt s i = some (pair (select s.contents i)) := by
  obtain ⟨base, off, len, last⟩ := ok
  have size : (s.base.contents.length : Int) < 2^63 := by
    simpa [Typed.contents] using base.1
  have eq : (s.contents.length : Int) = s.length := by
    simp only [View.contents, List.length_take, List.length_drop]
    omega
  unfold viewAt select
  rw [position_run _ _ ⟨len, by omega⟩ hi, eq]
  cases p : Monkey.position s.length i with
  | none => rfl
  | some k =>
    obtain ⟨lo, lt⟩ := bounds _ _ _ p
    have fit : fits (s.offset + k) := by unfold fits; omega
    have pos : Monkey.position s.base.contents.length (s.offset + k) = some (s.offset + k) := by
      unfold Monkey.position
      repeat' first | rfl | split | omega
    simp [pair, wrap_exact _ fit, typed_spec _ _ base fit, select, pos, View.contents,
      List.getElem?_take, show max k 0 < s.length by omega, List.getElem?_drop,
      show (s.offset + k).toNat = s.offset.toNat + k.toNat by omega]

def Arr.contents (a : Arr T α) : List (Obj α) :=
  match a.storage with
  | none => a.Elements
  | some (.direct t) => t.contents
  | some (.view s) => s.contents

def Arr.valid (a : Arr T α) : Prop :=
  match a.storage with
  | none => (a.Elements.length : Int) < 2^63
  | some (.direct t) => t.values.valid
  | some (.view s) => s.valid

theorem array_checked (a : Arr T α) (i : Int64) (ok : a.valid) :
    arrayRead a i.toInt = some (pair (select a.contents i.toInt)) := by
  have hi : fits i.toInt := ⟨i.le_toInt, i.toInt_lt⟩
  unfold Arr.valid at ok
  unfold arrayRead Arr.contents
  cases h : a.storage with
  | none =>
    rw [h] at ok
    exact object_checked _ _ ok
  | some storage =>
    rw [h] at ok
    cases storage with
    | direct t => exact typed_spec t _ ok hi
    | view s => exact view_spec s _ ok hi

#print axioms array_checked

theorem newSome_checked (x : Obj α) :
    newSome x = some (match x with
      | some (false, _) => (some ⟨x, true⟩, true)
      | _ => (none, false)) := by
  rcases x with _ | ⟨(_ | _), v⟩ <;> rfl

#print axioms newSome_checked

-- No comparison or unwrapping of the payload, even when it is itself None.
def answer : Option (Obj α) → Result α
  | none => .ptr (some ⟨none, false⟩)
  | some (some (false, x)) => .ptr (some ⟨some (false, x), true⟩)
  | _ => .legacyError

theorem lookup_checked (a : Arr T α) (i : Int64) (ok : a.valid) :
    arrayAt a i.toInt = some (answer (select a.contents i.toInt)) := by
  unfold arrayAt
  rw [array_checked _ _ ok]
  rcases select a.contents i.toInt with _ | (_ | ⟨(_ | _), v⟩) <;> rfl

#print axioms lookup_checked

end Reads
