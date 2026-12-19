import Init

namespace Monkey

inductive Value where
  | int (n : Int64)
  | flag (b : Bool)
  deriving Repr, DecidableEq

inductive Fault where
  | overflow
  | invalid
  deriving Repr, DecidableEq

inductive Op where
  | add | mul | lt | eq
  deriving Repr, DecidableEq

def checked (n : Int) : Except Fault Value :=
  if -2^63 ≤ n ∧ n < 2^63 then .ok (.int (Int64.ofInt n)) else .error .overflow

theorem checked_exact (n : Int) (lo : -2^63 ≤ n) (hi : n < 2^63) :
    ∃ i, checked n = .ok (.int i) ∧ i.toInt = n :=
  ⟨Int64.ofInt n, ite_eq_left ⟨lo, hi⟩, Int64.toInt_ofInt_of_le lo hi⟩

def applyOp : Op → Value → Value → Except Fault Value
  | .add, .int a, .int b => checked (a.toInt + b.toInt)
  | .mul, .int a, .int b => checked (a.toInt * b.toInt)
  | .lt, .int a, .int b => .ok (.flag (a < b))
  | .eq, .int a, .int b => .ok (.flag (a == b))
  | _, _, _ => .error .invalid

inductive Expr where
  | lit (v : Value)
  | input
  | bin (op : Op) (left right : Expr)
  | branch (condition yes no : Expr)

def eval (x : Int64) : Expr → Except Fault Value
  | .lit v => .ok v
  | .input => .ok (.int x)
  | .bin op a b => do
      let left ← eval x a
      let right ← eval x b
      applyOp op left right
  | .branch c y n => do
      let .flag test ← eval x c | .error .invalid
      if test then eval x y else eval x n

inductive Instr where
  | push (v : Value)
  | load
  | binary (op : Op)
  | jumpFalse (skip : Nat)
  | jump (skip : Nat)
  deriving Repr, DecidableEq

abbrev Code := List Instr
abbrev Stack := List Value

-- The next instruction is offset zero. A taken branch skips exactly k instructions.
def run (x : Int64) (s : Stack) (code : Code) : Except Fault Stack :=
  match code with
  | [] => .ok s
  | .push v :: rest => run x (v :: s) rest
  | .load :: rest => run x (.int x :: s) rest
  | .binary op :: rest => do
      let b :: a :: tail := s | .error .invalid
      let v ← applyOp op a b
      run x (v :: tail) rest
  | .jump k :: rest =>
      if k ≤ rest.length then run x s (rest.drop k) else .error .invalid
  | .jumpFalse k :: rest =>
      match s with
      | .flag true :: tail => run x tail rest
      | .flag false :: tail =>
          if k ≤ rest.length then run x tail (rest.drop k) else .error .invalid
      | _ => .error .invalid
termination_by code.length
decreasing_by all_goals simp <;> omega

def compile : Expr → Code
  | .lit v => [.push v]
  | .input => [.load]
  | .bin op a b => compile a ++ compile b ++ [.binary op]
  | .branch c y n =>
      let left := compile y
      let right := compile n
      compile c ++ (.jumpFalse (left.length + 1) :: (left ++ .jump right.length :: right))

theorem skipBranch (x : Int64) (s : Stack) (yes no rest : Code) :
    run x (.flag false :: s) (.jumpFalse (yes.length + 1) ::
      (yes ++ .jump no.length :: (no ++ rest))) = run x s (no ++ rest) := by
  rw [run]
  simp [List.drop_append_of_le_length]

theorem skipElse (x : Int64) (s : Stack) (no rest : Code) :
    run x s (.jump no.length :: (no ++ rest)) = run x s rest := by
  rw [run]
  simp

theorem compile_correct (x : Int64) (e : Expr) (s : Stack) (rest : Code) :
    run x s (compile e ++ rest) =
    (eval x e).bind (fun v => run x (v :: s) rest) := by
  induction e generalizing s rest with
  | lit v => simp [compile, run, eval, Except.bind]
  | input => simp [compile, run, eval, Except.bind]
  | bin op a b ha hb =>
    simp only [compile, List.append_assoc, List.cons_append, List.nil_append, ha, eval]
    cases eval x a <;> simp [Except.bind, bind, hb]
    cases eval x b <;> simp [Except.bind, bind, run]
  | branch c y n hc hy hn =>
    simp only [compile, List.append_assoc, List.cons_append, hc, eval]
    cases eval x c with
    | error err => rfl
    | ok v =>
      cases v with
      | int i => simp [Except.bind, bind, run]
      | flag b =>
        cases b with
        | false => simp [Except.bind, bind, skipBranch, hn]
        | true =>
          simp [Except.bind, bind, run, hy]

-- Machine failures and ordinary values are both observable, even when
-- the final arithmetic result would be zero.
private def risky := Expr.bin .add .input (.lit (.int 1))
private def zero := Expr.lit (.int 0)

example : eval Int64.maxValue (.bin .mul risky zero) = .error .overflow := by rfl
example : eval Int64.maxValue (.branch (.lit (.flag false)) risky zero) =
    .ok (.int 0) := by rfl
example : eval Int64.maxValue zero = .ok (.int 0) := by rfl
example : eval Int64.maxValue risky = .error .overflow := by rfl

def agrees (e : Expr) (code : Code) (cases : List (Int64 × Option Int64)) : Bool :=
  cases.all fun (x, expected) =>
    match eval x e, run x [] code, expected with
    | .ok (.int a), .ok [.int b], some n => a == n && b == n
    | .error .overflow, .error .overflow, none => true
    | _, _, _ => false

#print axioms checked_exact
#print axioms compile_correct

end Monkey
