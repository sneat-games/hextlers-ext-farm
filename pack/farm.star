# specscore:implements feature/farm#req:build
def propose(distance, occupancy, funds):
    if distance != "adjacent":
        return "distant"
    if occupancy != "vacant":
        return "occupied"
    return "built" if funds == "funded" else "short"

# The match owns the terrain layout. These six tiles supply brick.
def setup(s):
    s["farms"] = [0] * len(s["tiles"])
    s["cost"]["farm"] = [1, 1, 1, 0]
    for player in range(1, len(s["bank"])):
        s["bank"][player][2] = 1
    return {4: 2, 5: 2, 7: 2, 11: 2, 13: 2, 14: 2}

def offers(s):
    return [["farm", i] for i in range(len(s["tiles"]))]

def permit(s, m):
    if m[0] != "farm":
        return True
    if len(m) != 2 or type(m[1]) != "int" or m[1] < 0 or m[1] >= len(s["tiles"]):
        return False
    player, tile = s["p"], m[1]
    distance = "distant"
    for corner in s["tiles"][tile]:
        owner, base, _ = s["sites"][corner]
        if owner == player and base > 0:
            distance = "adjacent"
            break
    occupancy = "vacant" if s["farms"][tile] == 0 else "occupied"
    cost = s["cost"]["farm"]
    bank = s["bank"][player]
    funded = all([bank[i] >= need for i, need in enumerate(cost)])
    return propose(distance, occupancy, "funded" if funded else "short") == "built"

# Standard rechecks the menu before debiting once and invoking this callback.
def apply(s, m):
    if m[0] == "farm":
        s["farms"][m[1]] = s["p"]

# specscore:implements feature/farm#req:income
# Standard invokes this exactly once for each producing tile, after base income.
def produce(s, i):
    owner = s["farms"][i]
    if owner:
        resource = s["terrain"][i][0]
        s["bank"][owner][resource] += 1
