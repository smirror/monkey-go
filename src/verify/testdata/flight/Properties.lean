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
