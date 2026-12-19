import Go.Semantics.Interp
import Scalar
open Go
set_option maxHeartbeats 4000000
set_option maxRecDepth 4096

-- GENERATED FUNCTIONS

def accepts (a lo hi : Int) : Bool :=
  if decide (a < lo) then false else if decide (hi < 0) then true else decide (a ≤ hi)

theorem arity_equiv (a lo hi : Int) :
    run arity 32 "validArity" [.int a, .int lo, .int hi] =
    .ok [.bool (accepts a lo hi)] := by
  cbv
  cases h : decide (a < lo) <;> cbv
  all_goals cases g : decide (hi < 0) <;> cbv

theorem arity_spec (a lo hi : Int) :
    run arity 32 "validArity" [.int a, .int lo, .int hi] =
    .ok [.bool (decide (lo ≤ a ∧ (hi < 0 ∨ a ≤ hi)))] := by
  rw [arity_equiv]
  by_cases h : a < lo
  · simp [accepts, h, show ¬lo ≤ a by omega]
  · simp [accepts, h, show lo ≤ a by omega]

#print axioms arity_spec

-- Do not expand symbolic machine addition during evaluation. The range
-- proof below discharges the condition under which wrapping is inert.
attribute [local cbv_opaque] Go.wrap Int.add
theorem wrap_exact (z : Int) (bounds : -2 ^ 63 ≤ z ∧ z < 2 ^ 63) : wrap z = z := by
  apply Int.bmod_eq_of_le
  all_goals unfold intBits
  all_goals omega

def norm (i n : Int) : Int := if decide (i < 0) then wrap (i + n) else i

def found (i n : Int) : List Val :=
    if decide (i ≥ 0) then
      if decide (i < n) then [.int i, .bool true] else [.int 0, .bool false]
    else [.int 0, .bool false]

theorem position_equiv (n i : Int) :
    run position 64 "Position" [.int n, .int i] = .ok (found (norm i n) n) := by
  cbv
  cases h : decide (i < 0) <;> cbv
  · cases g : decide (i ≥ 0) <;> cbv
    all_goals cases e : decide (i < n) <;> cbv
  · cases g : decide (wrap (i + n) ≥ 0) <;> cbv
    all_goals cases e : decide (wrap (i + n) < n) <;> cbv

def returned : Option Int → List Val
  | some k => [.int k, .bool true]
  | none => [.int 0, .bool false]

theorem position_spec (n i : Int) (size : 0 ≤ n ∧ n < 2 ^ 63) (index : -2 ^ 63 ≤ i ∧ i < 2 ^ 63) :
    run position 64 "Position" [.int n, .int i] =
    .ok (returned (Monkey.position n i)) := by
  rw [position_equiv]
  unfold Monkey.position
  by_cases h : i < 0
  · have hw : wrap (i + n) = i + n := by
      exact wrap_exact _ (by omega)
    simp [norm, h, hw, found]
    repeat' first | rfl | split | omega
  · simp [norm, h, found]
    repeat' first | rfl | split | omega

#print axioms position_spec

attribute [local cbv_opaque] Int.sub

def sumResult (x y : Int) : List Val :=
  if decide (y > 0) && decide (x > wrap (9223372036854775807 - y)) then [.int 0, .bool false]
  else if decide (y < 0) && decide (x < wrap (-9223372036854775808 - y)) then [.int 0, .bool false]
  else [.int (wrap (x + y)), .bool true]

theorem add_equiv (x y : Int) :
    run addition 64 "checkedAdd" [.int x, .int y] = .ok (sumResult x y) := by
  cbv
  cases h : decide (y > 0) <;> cbv
  all_goals cases k : decide (x > wrap (9223372036854775807 - y)) <;> cbv
  all_goals cases g : decide (y < 0) <;> cbv
  all_goals cases j : decide (x < wrap (-9223372036854775808 - y)) <;> cbv

theorem add_spec (x y : Int) (hx : -2 ^ 63 ≤ x ∧ x < 2 ^ 63) (hy : -2 ^ 63 ≤ y ∧ y < 2 ^ 63) :
    run addition 64 "checkedAdd" [.int x, .int y] =
      .ok (if -2 ^ 63 ≤ x + y ∧ x + y < 2 ^ 63 then [.int (x + y), .bool true]
           else [.int 0, .bool false]) := by
  rw [add_equiv]
  have hi : y > 0 → wrap (9223372036854775807 - y) = 9223372036854775807 - y := by
    intro h
    exact wrap_exact _ (by omega)
  have lo : y < 0 → wrap (-9223372036854775808 - y) = -9223372036854775808 - y := by
    intro h
    exact wrap_exact _ (by omega)
  simp [sumResult]
  repeat' first | rfl | split | omega | (rw [wrap_exact (x + y) (by omega)])

-- Interpret the implementation's (sum, ok) pair at the Monkey boundary.
def addAnswer : Except Monkey.Fault Monkey.Value → List Val
  | .ok (.int v) => [.int v.toInt, .bool true]
  | .error .overflow => [.int 0, .bool false]
  | _ => []

theorem add_checked (x y : Int64) :
    run addition 64 "checkedAdd" [.int x.toInt, .int y.toInt] =
      .ok (addAnswer (Monkey.applyOp .add (.int x) (.int y))) := by
  rw [add_spec _ _ ⟨x.le_toInt, x.toInt_lt⟩ ⟨y.le_toInt, y.toInt_lt⟩]
  simp only [Monkey.applyOp, Monkey.checked]
  split
  · next h => simp only [addAnswer, Int64.toInt_ofInt_of_le h.1 h.2]
  · rfl

#print axioms add_checked

-- At[int64] calls Position before indexing. Flight charges one extra step
-- per block of 64 elements for len and again up to the accessed position.
-- Keep eight steps visible to cbv to finish the return after the load.
theorem index_ok (xs : List Int) (k : Int) (lo : 0 ≤ k) (hi : k.toNat < xs.length)
    (s : St) (enough : k.toNat / 64 + 8 ≤ s.steps) :
    Go.index (.slice xs [] true) k s =
    (.ok (.int xs[k.toNat]), {s with steps := s.steps - k.toNat / 64 - 8 + 8}) := by
  rw [Nat.sub_add_cancel (by omega : 8 ≤ s.steps - k.toNat / 64)]
  have bound : k.toNat / 64 ≤ s.steps := by omega
  simp [Go.index, asSlice, Go.charge, chunk, Nat.min_eq_left (Nat.le_of_lt hi),
    lo, show k < (xs.length : Int) by omega]
  change ((fun _ => Val.int xs[k.toNat]) <$> (if k.toNat / 64 ≤ s.steps then
    set {s with steps := s.steps - k.toNat / 64} else throw Abrupt.outOfFuel : M Unit)) s = _
  rw [ite_eq_left bound]
  rfl

def readResult (xs : List Int) (i : Int) : List Val :=
  returned ((Monkey.position xs.length i).bind fun k => xs[k.toNat]?)

-- Preserve the symbolic slice length but evaluate concrete argument lists.
attribute [local cbv_opaque] List.length Nat.div readResult Go.index
@[local cbv_eval] theorem pair_len {α} (a b : α) : [a,b].length = 2 := rfl

-- This equality lets cbv use a symbolic step budget without a dependent branch.
@[local cbv_eval] theorem charge_bool (k : Nat) :
    charge k = (do
      let s ← get
      bif k.ble s.steps then set { s with steps := s.steps - k } else throw .outOfFuel) := by
  simp [charge, Bool.cond_eq_ite, Nat.ble_eq]

theorem lookup_equiv (xs : List Int) (i : Int)
    (size : (xs.length : Int) < 2 ^ 63) (index : -2 ^ 63 ≤ i ∧ i < 2 ^ 63) :
    run position (2 * (xs.length / 64) + 128) "At" [ints xs, .int i] =
    .ok (readResult xs i) := by
  have nn : 0 ≤ (xs.length : Int) := Int.natCast_nonneg _
  have validNeg : -(xs.length : Int) ≤ i ↔ 0 ≤ i + xs.length := by omega
  have hw : i < 0 → wrap (i + xs.length) = i + xs.length := by
    intro neg
    exact wrap_exact _ (by omega)
  have enough (k : Int) (hk : k.toNat < xs.length) : k.toNat / 64 ≤ xs.length.div 64 :=
    Nat.div_le_div_right (Nat.le_of_lt hk)
  have hit (k : Int) (p : Monkey.position xs.length i = some k) (hk : k.toNat < xs.length) :
      readResult xs i = [.int xs[k.toNat], .bool true] := by
    simp [readResult, p, List.getElem?_eq_getElem hk, returned]
  -- Seven interpreter steps precede the charge for len.
  have allow := Nat.ble_eq_true_of_le (show xs.length / 64 ≤ 2 * (xs.length / 64) + 121 by omega)
  have paid : 2 * (xs.length / 64) + 121 - xs.length / 64 = xs.length / 64 + 121 := by omega
  cbv at allow paid
  cbv
  rw [allow, paid]
  cbv
  clear allow paid
  cases h : decide (i < 0) <;> cbv
  · cases g : decide (i ≥ 0) <;> cbv
    all_goals cases e : decide (i < xs.length) <;> cbv
    all_goals simp only [decide_eq_true_eq, decide_eq_false_iff_not] at h g e
    all_goals try omega
    · simp [readResult, Monkey.position, e, returned]
    · have hk := (Int.toNat_lt g).mpr e
      have pos : Monkey.position xs.length i = some i := by
        simp [Monkey.position, show -(xs.length : Int) ≤ i by omega, e, h]
      erw [hit i pos hk, index_ok xs i g hk]
      · cbv
      · have := enough i hk
        simp only
        omega
  · cases g : decide (wrap (i + xs.length) ≥ 0) <;> cbv
    all_goals cases e : decide (wrap (i + xs.length) < xs.length) <;> cbv
    all_goals simp only [decide_eq_true_eq, decide_eq_false_iff_not] at h g e
    all_goals rw [hw h] at g e
    all_goals try omega
    · have outside := mt validNeg.mp g
      simp [readResult, Monkey.position, outside, returned]
    · have hk := (Int.toNat_lt g).mpr e
      have inside := And.intro (validNeg.mpr g) (Int.lt_of_lt_of_le h nn)
      have pos : Monkey.position xs.length i = some (i + xs.length) := by
        simp [Monkey.position, inside, h]
      erw [hw h, hit _ pos hk, index_ok xs _ g hk]
      · cbv
      · have := enough _ hk
        simp only
        omega

theorem lookup_checked (xs : List Int64) (i : Int64) (size : (xs.length : Int) < 2 ^ 63) :
    run position (2 * (xs.length / 64) + 128) "At" [ints (xs.map Int64.toInt), .int i.toInt] =
      .ok (returned ((Monkey.lookup xs i).map Int64.toInt)) := by
  have h := lookup_equiv (xs.map Int64.toInt) i.toInt (by simpa using size) ⟨i.le_toInt, i.toInt_lt⟩
  simp only [readResult, List.length_map, List.getElem?_map] at h
  rw [h]
  unfold Monkey.lookup
  cases Monkey.position xs.length i.toInt <;> rfl

#print axioms lookup_checked
