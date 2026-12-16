@[extern "ml_open"] opaque openSession (engine : UInt32) : IO UInt64
@[extern "ml_close"] opaque closeSession (id : UInt64) : IO Unit
@[extern "ml_register"] opaque registerNext (id : UInt64) : IO Unit
@[extern "ml_eval"] opaque submit (id : UInt64) (src : @& String) : IO Unit
@[extern "ml_call"] opaque invoke (id : UInt64) (name : @& String) (arg : Int64) : IO Int64

@[export ml_next] def nextValue (n : Int64) : Int64 := n + 1

theorem nextValue_exact (n : Int64) (h : n < Int64.maxValue) :
    (nextValue n).toInt = n.toInt + 1 := by
  rw [nextValue, Int64.toInt_add, Int64.toInt_one]
  rw [Int64.lt_iff_toInt_lt, Int64.toInt_maxValue] at h
  have lo := n.le_toInt
  apply Int.bmod_eq_of_le <;> omega

def main : IO Unit := do
  let source ← IO.FS.readFile "host.mk"
  for engine in [1, 2] do
    let h ← openSession engine
    try
      registerNext h
      submit h source
      let answers ← [40, 40, Int64.maxValue].mapM (invoke h "step")
      let input := [Int64.minValue, Int64.maxValue]
      let bounds ← input.mapM (invoke h "identity")
      unless answers == [42, 43, 3] && input == bounds do
        throw (IO.userError s!"unexpected result {answers} {bounds}")
      let edges ← [Int64.minValue, Int64.maxValue - 1, Int64.maxValue].mapM (invoke h "checkedNext")
      unless edges == [Int64.minValue + 1, Int64.maxValue, 0] do
        throw (IO.userError s!"unexpected callback result {edges}")
      IO.println s!"Lean {engine} {answers} + i64 bounds"
    finally
      closeSession h
