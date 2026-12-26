-- specscore:formalizes feature/farm#req:build
inductive Decision where | built | spent | distant | occupied | short
  deriving DecidableEq

def name : Decision → String
  | .built => "built" | .spent => "spent" | .distant => "distant"
  | .occupied => "occupied" | .short => "short"

def step (ready adjacent vacant funded : Bool) : Decision :=
  if !ready then .spent else if !adjacent then .distant else
  if !vacant then .occupied else if !funded then .short else .built

def nextSlot (s a v f : Bool) := s && step s a v f != .built

theorem success (s a v f : Bool) :
    step s a v f = .built ↔ s ∧ a ∧ v ∧ f := by
  cases s <;> cases a <;> cases v <;> cases f <;> simp [step]

theorem rejection (s a v f : Bool) :
    step s a v f ≠ .built → nextSlot s a v f = s := by
  cases s <;> cases a <;> cases v <;> cases f <;> simp [nextSlot, step]

theorem once (s a v f : Bool) :
    step s a v f = .built → step (nextSlot s a v f) a v f = .spent := by
  cases s <;> cases a <;> cases v <;> cases f <;> simp [nextSlot, step]

#print axioms success
#print axioms rejection
#print axioms once

-- specscore:formalizes feature/farm#req:income
-- Model the delta to a single balance. The production trigger belongs to Standard.
def bonus (owner resource seat item : Nat) : Nat :=
  if owner ≠ 0 ∧ owner = seat ∧ resource = item then 1 else 0

theorem ownerBonus (seat resource : Nat) (active : seat ≠ 0) :
    bonus seat resource seat resource = 1 := by simp [bonus, active]

theorem noSpill (owner resource seat item : Nat)
    (other : owner ≠ seat ∨ resource ≠ item) :
    bonus owner resource seat item = 0 := by
  cases other with
  | inl h => simp [bonus, h]
  | inr h => simp [bonus, h]

def main (args : List String) : IO Unit := do
  if args == ["income"] then
    for count in [2, 3, 4] do
      for owner in [0:count+1] do
        for resource in [:4] do
          IO.println ((List.range count).map fun index =>
            (List.range 4).map (fun item => bonus owner resource (index + 1) item))
    return
  let bs := [true, false]
  for a in bs do
    for v in bs do
      for f in bs do
        let key := String.intercalate " " [if a then "adjacent" else "distant",
          if v then "vacant" else "occupied", if f then "funded" else "short"]
        for s in bs do
          let d := name (step s a v f)
          let ev := if d == "built" then "|farm#req:build farm.built " ++ key else ""
          let slot := if s then "ready" else "spent"
          let after := if nextSlot s a v f then "ready" else "spent"
          IO.println s!"{key} {slot}|{d}|{after}{ev}"
