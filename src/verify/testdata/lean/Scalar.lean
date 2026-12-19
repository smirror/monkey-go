import Init

namespace Monkey

inductive Value where
  | int (n : Int64)
  | flag (b : Bool)
  | array (xs : List Int64)
  | option (v : Option Int64)
  deriving Repr, DecidableEq

inductive Fault where
  | overflow
  | divisionByZero
  | invalid
  deriving Repr, DecidableEq

inductive Op where
  | add | mul | div | lt | eq | get
  deriving Repr, DecidableEq

def checked (n : Int) : Except Fault Value :=
  if -2^63 ≤ n ∧ n < 2^63 then .ok (.int (Int64.ofInt n)) else .error .overflow

theorem checked_exact (n : Int) (lo : -2^63 ≤ n) (hi : n < 2^63) :
    ∃ i, checked n = .ok (.int i) ∧ i.toInt = n :=
  ⟨Int64.ofInt n, ite_eq_left ⟨lo, hi⟩, Int64.toInt_ofInt_of_le lo hi⟩

-- The same index specification is checked against the Go implementation.
def position (n i : Int) : Option Int :=
  if -n ≤ i ∧ i < n then some (if i < 0 then i + n else i) else none

def lookup (xs : List Int64) (i : Int64) : Option Int64 :=
  (position xs.length i.toInt).bind fun k => xs[k.toNat]?

theorem lookup_none (xs : List Int64) (i : Int64) :
    lookup xs i = none ↔ i.toInt < -(xs.length : Int) ∨ (xs.length : Int) ≤ i.toInt := by
  unfold lookup position
  split
  · simp only [Option.bind_some, List.getElem?_eq_none_iff]
    split <;> omega
  · simp only [Option.bind_none, true_iff]
    omega

theorem lookup_at (xs : List Int64) (i : Int64) (k : Fin xs.length)
    (h : i.toInt = k.val ∨ i.toInt = (k.val : Int) - xs.length) :
    lookup xs i = some xs[k] := by
  have valid : -(xs.length : Int) ≤ i.toInt ∧ i.toInt < xs.length := by omega
  have pos : (if i.toInt < 0 then i.toInt + xs.length else i.toInt).toNat = k.val := by
    split <;> omega
  simp [lookup, position, valid, pos, k.isLt]

def negate : Value → Except Fault Value
  | .int a => checked (-a.toInt)
  | _ => .error .invalid

def applyOp : Op → Value → Value → Except Fault Value
  | .add, .int a, .int b => checked (a.toInt + b.toInt)
  | .mul, .int a, .int b => checked (a.toInt * b.toInt)
  | .div, .int a, .int b =>
    if b == 0 then .error .divisionByZero else checked (a.toInt.tdiv b.toInt)
  | .get, .array xs, .int i => .ok (.option (lookup xs i))
  | .lt, .int a, .int b => .ok (.flag (a < b))
  | .eq, .flag a, .flag b => .ok (.flag (a == b))
  | .eq, .int a, .int b => .ok (.flag (a == b))
  | _, _, _ => .error .invalid

inductive Expr where
  | lit (v : Value)
  | input
  | array (xs : List Int64)
  | neg (e : Expr)
  | bin (op : Op) (left right : Expr)
  | branch (condition yes no : Expr)

def eval (x : Int64) : Expr → Except Fault Value
  | .lit v => .ok v
  | .input => .ok (.int x)
  | .array xs => .ok (.array xs)
  | .neg e => (eval x e).bind negate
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
  | pack (count : Nat)
  | neg
  | binary (op : Op)
  | jumpFalse (skip : Nat)
  | jump (skip : Nat)
  deriving Repr, DecidableEq

abbrev Code := List Instr
abbrev Stack := List Value

def integers : Stack → Option (List Int64)
  | [] => some []
  | .int x :: xs => (integers xs).map (x :: ·)
  | _ => none

theorem integers_map (xs : List Int64) : integers (xs.map Value.int) = some xs := by
  induction xs <;> simp_all [integers]

-- The next instruction is offset zero. A taken branch skips exactly k instructions.
def run (x : Int64) (s : Stack) (code : Code) : Except Fault Stack :=
  match code with
  | [] => .ok s
  | .push v :: rest => run x (v :: s) rest
  | .load :: rest => run x (.int x :: s) rest
  | .pack n :: rest =>
      if n ≤ s.length then
        match integers (s.take n).reverse with
        | some xs => run x (.array xs :: s.drop n) rest
        | none => .error .invalid
      else .error .invalid
  | .neg :: rest => do
      let a :: tail := s | .error .invalid
      let v ← negate a
      run x (v :: tail) rest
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
  | .array xs => xs.map (fun n => .push (.int n)) ++ [.pack xs.length]
  | .neg e => compile e ++ [.neg]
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

theorem push_all (x : Int64) (s : Stack) (xs : List Int64) (rest : Code) :
    run x s (xs.map (fun n => Instr.push (.int n)) ++ rest) =
      run x (xs.reverse.map Value.int ++ s) rest := by
  induction xs generalizing s with
  | nil => simp
  | cons a xs h => simp [run, h]

theorem compile_correct (x : Int64) (e : Expr) (s : Stack) (rest : Code) :
    run x s (compile e ++ rest) =
    (eval x e).bind (fun v => run x (v :: s) rest) := by
  induction e generalizing s rest with
  | lit v => simp [compile, run, eval, Except.bind]
  | input => simp [compile, run, eval, Except.bind]
  | array xs =>
    simp only [compile, List.append_assoc, push_all, List.cons_append, List.nil_append]
    rw [run]
    simp [eval, Except.bind, integers_map]
  | neg e h =>
    simp only [compile, List.append_assoc, List.cons_append, List.nil_append, h, eval]
    cases eval x e <;> simp [Except.bind, bind, run]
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
      | int _ | array _ | option _ => simp [Except.bind, bind, run]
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

def agrees (e : Expr) (code : Code) (cases : List (Int64 × Except Fault Value)) : Bool :=
  cases.all fun (x, expected) =>
    match eval x e, run x [] code, expected with
    | .ok a, .ok [b], .ok v => a == v && b == v
    | .error a, .error b, .error fault => a == fault && b == fault
    | _, _, _ => false

#print axioms checked_exact
#print axioms lookup_none
#print axioms lookup_at
#print axioms compile_correct

end Monkey
