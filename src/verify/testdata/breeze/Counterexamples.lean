import LHL.Notation
import LHL.WfCheck
import LHL.Interp.Entry

-- Hand encodings for seven LLVM mutants and three lookup mutants. The LHL integers are unbounded.
namespace MonkeyMutants

open LHL LHL.Interp

def program (body : Cmd) : Program where
  ints := ["x", "fault", "value"]
  arrays := []
  procs := [("main", ⟨[], [], body⟩)]
  main := "main"

def observe (e : Exit) : Int × Int := (e.state.gv "fault", e.state.gv "value")

def spec (x : Int) (want : Int × Int) : Spec where
  pre := fun s => s.gv "x" = x
  post := fun _ e => observe e = want

def run (c : Cmd) (x : Int) :=
  runMain (program c) 32 (mkEntry (program c) (vals [("x", x)]) (arrs [])) []

-- Require a concrete, well-formed run. A timeout or LHL fault cannot be a witness.
def gives (c : Cmd) (x : Int) (want : Int × Int) : Bool :=
  checkProgram (program c) && match run c x with
    | .done (.ok e, _) => observe e == want
    | _ => false

theorem refute (c : Cmd) (x : Int) (want got : Int × Int)
    (h : gives c x got = true) (diff : got ≠ want) :
    ¬ Holds (spec x want) (program c) := by
  apply not_holds_of_runMain (n := 32) (hs := []) (gv := vals [("x", x)]) (contents := arrs [])
    (bad := fun e => observe e == got) rfl (by rfl)
  · intro e he
    exact fun hpost => diff ((eq_of_beq he).symm.trans hpost)
  · change runRefutes (run c x) _ = true
    simp only [gives, Bool.and_eq_true] at h
    obtain ⟨_, h⟩ := h
    split at h <;> simp_all [runRefutes]

def maxI : Int := 9223372036854775807
def ok (v : Expr) := (G "fault" ::= 0 ;; G "value" ::= v)
def fault (k : Expr) := (G "fault" ::= k ;; G "value" ::= 0)
def guardInc (onOverflow good : Cmd) := IF (G "x" ==? .lit maxI) onOverflow good
def inc := guardInc (fault 101) (ok (G "x" + 1))
def discard := guardInc (fault 101) (ok ((G "x" + 1) * 0))
def skipBranch := IF (0 ==? 1) inc (ok 0)
def eagerInc := guardInc (fault 101) (ok 0)
def rare := IF (G "x" ==? 31415926) inc (ok (G "x"))

example : gives inc maxI (101, 0) = true := by decide
example : gives discard maxI (101, 0) = true := by decide
example : gives skipBranch maxI (0, 0) = true := by decide
example : gives rare 31415926 (0, 31415927) = true := by decide

theorem lostGuard : ¬ Holds (spec maxI (101, 0))
    (program (guardInc (ok (-9223372036854775808)) (ok (G "x" + 1)))) :=
  refute _ _ _ (0, -9223372036854775808) (by decide) (by decide)

theorem lostEvaluation : ¬ Holds (spec maxI (101, 0)) (program (ok 0)) :=
  refute _ _ _ (0, 0) (by decide) (by decide)

theorem eager : ¬ Holds (spec maxI (0, 0)) (program eagerInc) :=
  refute _ _ _ (101, 0) (by decide) (by decide)

theorem wrongValue : ¬ Holds (spec 31415926 (0, 31415927)) (program (ok (G "x"))) :=
  refute _ _ _ (0, 31415926) (by decide) (by decide)

theorem wrongFault : ¬ Holds (spec maxI (101, 0))
    (program (guardInc (fault 102) (ok (G "x" + 1)))) :=
  refute _ _ _ (102, 0) (by decide) (by decide)

-- With left-to-right evaluation the first addition may fail before 1/0.
def leftFirst := guardInc (fault 101) (fault 102)
def reciprocal := IF (G "x" ==? 0) (fault 102) (ok (41 / G "x"))

example : gives leftFirst maxI (101, 0) = true := by decide
example : gives (IF (G "x" ==? 0) (ok 0) reciprocal) 0 (0, 0) = true := by decide

theorem reordered : ¬ Holds (spec maxI (101, 0)) (program (fault 102)) :=
  refute _ _ _ (102, 0) (by decide) (by decide)

theorem eagerDivision : ¬ Holds (spec 0 (0, 0)) (program reciprocal) :=
  refute _ _ _ (102, 0) (by decide) (by decide)

-- Lookup encodes Some(v) as (0,v) and None as (1,0).
def missing := fault 1
def indexIs (i : Expr) := G "x" ==? i ||? G "x" ==? (i - 3)
def lookup := IF (indexIs 0) (ok 10) (IF (indexIs 1) (ok 0) (IF (indexIs 2) (ok 30) missing))

example : gives lookup 1 (0, 0) = true := by decide
example : gives lookup (-2) (0, 0) = true := by decide
example : gives lookup 3 (1, 0) = true := by decide
example : gives lookup 31415926 (1, 0) = true := by decide

theorem dropZero : ¬ Holds (spec 1 (0, 0)) (program (IF (G "x" ==? 1) missing lookup)) :=
  refute _ _ _ (1, 0) (by decide) (by decide)

theorem upperBound : ¬ Holds (spec 3 (1, 0)) (program (IF (G "x" ==? 3) (ok 0) lookup)) :=
  refute _ _ _ (0, 0) (by decide) (by decide)

theorem rareLookup : ¬ Holds (spec 31415926 (1, 0))
    (program (IF (G "x" ==? 31415926) (ok 10) lookup)) :=
  refute _ _ _ (0, 10) (by decide) (by decide)

#print axioms reordered
#print axioms eagerDivision
#print axioms dropZero
#print axioms upperBound
#print axioms rareLookup
#print axioms lostGuard
#print axioms lostEvaluation
#print axioms eager
#print axioms wrongValue
#print axioms wrongFault

end MonkeyMutants
