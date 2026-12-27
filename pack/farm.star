# specscore:implements feature/farm#req:build
def propose(distance, occupancy, funds):
    if distance != "adjacent":
        return "distant"
    if occupancy != "vacant":
        return "occupied"
    return "built" if funds == "funded" else "short"

# specscore:implements feature/farm#req:terrain
def setup(s):
    s["farms"] = [0] * len(s["tiles"])
    s["farmSites"] = [-1] * len(s["tiles"])
    s["cost"]["farm"] = [1, 1, 1, 0]
    for player in range(1, len(s["bank"])):
        s["bank"][player][2] = 1
    if "opening" in s:
        return {}
    return {4: 2, 5: 2, 7: 2, 11: 2, 13: 2, 14: 2}

def farmable(s, tile):
    terrain = s.get("terrain")
    if type(terrain) != "list" or tile < 0 or tile >= len(terrain):
        return False
    field = terrain[tile]
    return type(field) == "list" and len(field) == 2 and type(field[0]) == "int" and field[0] >= 0

def offers(s):
    return [["farm", i] for i in range(len(s["tiles"])) if farmable(s, i)]

def city(s, owner, corner):
    if type(owner) != "int" or owner <= 0 or owner >= len(s["bank"]):
        return False
    if type(corner) != "int" or corner < 0 or corner >= len(s["sites"]):
        return False
    site = s["sites"][corner]
    return (type(site) == "list" and len(site) == 3 and site[0] == owner and
            type(site[1]) == "int" and site[1] in (2, 3))

def first_city(s, tile, owner):
    for corner in s["tiles"][tile]:
        if city(s, owner, corner):
            return corner
    return -1

def valid_tile(s, m):
    return (len(m) == 2 and type(m[1]) == "int" and 0 <= m[1] and
            m[1] < len(s["tiles"]) and farmable(s, m[1]))

def permit(s, m):
    if m[0] != "farm":
        return True
    if not valid_tile(s, m):
        return False
    player, tile = s["p"], m[1]
    distance = "adjacent" if first_city(s, tile, player) >= 0 else "distant"
    occupancy = "vacant" if s["farms"][tile] == 0 and s["farmSites"][tile] == -1 else "occupied"
    cost = s["cost"]["farm"]
    bank = s["bank"][player]
    funded = all([bank[i] >= need for i, need in enumerate(cost)])
    return propose(distance, occupancy, "funded" if funded else "short") == "built"

# Standard rechecks the menu before debiting once and invoking this callback.
def apply(s, m):
    if m[0] == "farm":
        if not valid_tile(s, m):
            fail("invalid farm tile")
        tile, owner = m[1], s["p"]
        corner = first_city(s, tile, owner)
        if corner < 0 or s["farms"][tile] != 0 or s["farmSites"][tile] != -1:
            fail("invalid farm placement")
        s["farms"][tile], s["farmSites"][tile] = owner, corner

# specscore:implements feature/farm#req:city-link
def valid_link(s, tile, owner, corner):
    return (farmable(s, tile) and type(s["tiles"][tile]) == "list" and corner in s["tiles"][tile] and
            city(s, owner, corner))

def validate_farms(s):
    if type(s) != "dict":
        return False
    for key in ["tiles", "sites", "bank", "farms", "farmSites"]:
        if type(s.get(key)) != "list":
            return False
    if len(s["farms"]) != len(s["tiles"]) or len(s["farmSites"]) != len(s["tiles"]):
        return False
    for i, owner in enumerate(s["farms"]):
        corner = s["farmSites"][i]
        if type(owner) != "int" or type(corner) != "int":
            return False
        if owner == 0 and corner == -1:
            continue
        if not valid_link(s, i, owner, corner):
            return False
    return True

# The host invokes this once after combat, before scoring and menu refresh.
def reconcile(s):
    for i, owner in enumerate(s["farms"]):
        # Only placement chooses a city. An existing farm belongs to its original site.
        if owner and not valid_link(s, i, owner, s["farmSites"][i]):
            s["farms"][i], s["farmSites"][i] = 0, -1

# specscore:implements feature/farm#req:income
# Standard invokes this exactly once for each producing tile, after base income.
def produce(s, i):
    if not farmable(s, i):
        return
    owner = s["farms"][i]
    if owner:
        if not valid_link(s, i, owner, s["farmSites"][i]):
            fail("invalid farm link")
        resource = s["terrain"][i][0]
        s["bank"][owner][resource] += 1
