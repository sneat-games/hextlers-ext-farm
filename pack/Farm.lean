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

-- The "adjacent" CLI input represents a player's own touching city or metropolis.
def eligible (player owner level : Nat) (touches : Bool) : Bool :=
  touches && player > 0 && owner == player && (level == 2 || level == 3)

theorem cityOnly (p owner level : Nat) (touches : Bool) :
    eligible p owner level touches = true ↔
    touches ∧ p > 0 ∧ owner = p ∧ (level = 2 ∨ level = 3) := by
  simp [eligible, and_assoc]

-- specscore:formalizes feature/farm#req:city-link
-- Keep eligible vertices in tile order. An absent anchor is represented
-- by none in Lean and -1 in the board's farmSites array.
def candidates (p : Nat) (tile : List Nat) (sites : Nat → Nat × Nat) : List Nat :=
  tile.filter fun v => eligible p (sites v).1 (sites v).2 true

def reconcile (owner prior : Nat) (valid : List Nat) : Nat × Option Nat :=
  if prior ∈ valid then (owner, some prior) else (0, none)

theorem retained (owner prior : Nat) (valid : List Nat) (h : prior ∈ valid) :
    reconcile owner prior valid = (owner, some prior) := by simp [reconcile, h]

theorem destroyed (owner prior : Nat) (valid : List Nat) (h : prior ∉ valid) :
    reconcile owner prior valid = (0, none) := by simp [reconcile, h]

theorem neverTransfers (owner prior : Nat) (valid : List Nat) :
    (reconcile owner prior valid).1 = 0 ∨ (reconcile owner prior valid).1 = owner := by
  unfold reconcile
  split <;> simp

def siteIndex : Option Nat → Int
  | none => -1
  | some v => Int.ofNat v

def showCityLinks : IO Unit := do
  let tile := [5,1,2,4,0,3]
  for count in [2,3,4] do
    for p in [1:count+1] do
      for owner in [:count+1] do
        for level in [:5] do
          for touches in [false,true] do
            let site := if touches then 5 else 6
            let homes := fun v => if v = site then (owner,level) else (0,0)
            let first := (candidates p tile homes).head?
            let decision := step true (eligible p owner level touches) true true
            IO.println s!"{name decision} {siteIndex first}"
      -- Only the original site 2 matters, regardless of cities at sites 5 and 0.
      for mask in [:8] do
        let homes := fun (v : Nat) =>
          let bit := if v = 5 then 1 else if v = 2 then 2 else 4
          if v ∈ [5,2,0] ∧ mask / bit % 2 = 1 then (p,if v = 0 then 3 else 2) else (0,0)
        let (owner,anchor) := reconcile p 2 (candidates p tile homes)
        IO.println s!"{owner} {siteIndex anchor}"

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

-- specscore:formalizes feature/farm#req:terrain
def brickTiles (placed : Bool) : List Nat :=
  if placed then [] else [4,5,7,11,13,14]

-- A desert has no resource. Iron at the same tile index is productive.
def farmable (resource : Option Nat) : Bool := resource.isSome

def harvest (owner seat item : Nat) (resource : Option Nat) : Nat :=
  match resource with
  | none => 0
  | some r => bonus owner r seat item

theorem desert (owner seat item : Nat) :
    farmable none = false ∧ harvest owner seat item none = 0 := by
  exact ⟨rfl, rfl⟩

def main (args : List String) : IO Unit := do
  if args == ["terrain"] then
    for placed in [false, true] do
      IO.println (brickTiles placed)
    for resource in [none, some 0, some 1, some 2, some 3, some 4, some 5] do
      IO.println ((if farmable resource then 1 else 0) ::
        (List.range 6).map fun item => harvest 1 1 item resource)
    return
  if args == ["city-links"] then
    return ← showCityLinks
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
