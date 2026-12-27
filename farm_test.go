package farm

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func model(t *testing.T, args ...string) []string {
	t.Helper()
	cmd := exec.Command("lean", append([]string{"-DwarningAsError=true", "--run", "pack/Farm.lean"}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Lean failed: %v\n%s", err, output)
	}
	rows := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, proof := range []string{"success", "rejection", "once"} {
		header := "'" + proof + "' depends on axioms: [propext]"
		if len(rows) == 0 || rows[0] != header {
			t.Fatalf("missing proof header %s", header)
		}
		rows = rows[1:]
	}
	return rows
}

func TestFarmProofs(t *testing.T) {
	source, err := os.ReadFile("pack/Farm.lean")
	if err != nil {
		t.Fatal(err)
	}
	var audit, expected strings.Builder
	audit.Write(source)
	for _, proof := range []string{"success", "rejection", "once", "cityOnly", "retained", "destroyed", "neverTransfers", "ownerBonus", "noSpill"} {
		axioms := "propext"
		switch proof {
		case "success", "rejection", "once": // Already printed by the declaration fixture.
		case "ownerBonus", "noSpill":
			fmt.Fprintf(&audit, "\n#print axioms %s\n", proof)
		default:
			axioms += ", Classical.choice, Quot.sound"
			fmt.Fprintf(&audit, "\n#print axioms %s\n", proof)
		}
		fmt.Fprintf(&expected, "'%s' depends on axioms: [%s]\n", proof, axioms)
	}
	audit.WriteString("\n#print axioms desert\n")
	expected.WriteString("'desert' does not depend on any axioms\n")
	cmd := exec.Command("lean", "-DwarningAsError=true", "--stdin")
	cmd.Stdin = strings.NewReader(audit.String())
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != expected.String() {
		t.Fatalf("unexpected Lean proof dependencies (%v)\n%s", err, out)
	}
}

func load(t *testing.T) (*starlark.Thread, starlark.StringDict) {
	t.Helper()
	thread := &starlark.Thread{Name: "farm"}
	thread.SetMaxExecutionSteps(100000)
	code, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/farm.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return thread, code
}

// specscore:verifies feature/farm#ac:build
func TestKernel(t *testing.T) {
	var m struct {
		ID, Rule            string
		Proofs, Requires    []string
		Revision, Successes int
		Action              struct {
			Name, Accept, Event, Metric string
			Inputs                      [][]string
			Reject                      []string
		}
	}
	raw, err := os.ReadFile("pack/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	a := m.Action
	if m.ID != "farm" || m.Revision != 3 || m.Rule != "farm#req:build" || !slices.Equal(m.Requires, []string{"match.local@2"}) ||
		!slices.Equal(m.Proofs, []string{"success", "rejection", "once"}) || m.Successes != 1 ||
		a.Name != "farm" || a.Accept != "built" || a.Event != "farm.built" || a.Metric != "farm.builds" ||
		!slices.Equal(a.Reject, []string{"distant", "occupied", "short"}) ||
		fmt.Sprint(a.Inputs) != "[[adjacent distant] [vacant occupied] [funded short]]" {
		t.Fatal(m)
	}

	thread, code := load(t)
	var got []string
	for _, d := range a.Inputs[0] {
		for _, v := range a.Inputs[1] {
			for _, f := range a.Inputs[2] {
				facts := d + " " + v + " " + f
				value, err := starlark.Call(thread, code["propose"], starlark.Tuple{
					starlark.String(d), starlark.String(v), starlark.String(f)}, nil)
				if err != nil {
					t.Fatal(err)
				}
				decision, ok := starlark.AsString(value)
				if !ok {
					t.Fatal(value)
				}
				suffix := "ready"
				if decision == a.Accept {
					suffix = "spent|" + m.Rule + " " + a.Event + " " + facts
				}
				got = append(got, facts+" ready|"+decision+"|"+suffix, facts+" spent|spent|spent")
			}
		}
	}
	if rows := model(t); !slices.Equal(rows, got) {
		t.Fatalf("Lean %v\nStarlark with slot harness %v", rows, got)
	}
	if got[0] != "adjacent vacant funded ready|built|spent|farm#req:build farm.built adjacent vacant funded" {
		t.Fatal(got[0])
	}
	for _, row := range got[1:] {
		if strings.Contains(row, "|built|") {
			t.Fatal(row)
		}
	}
}

// specscore:verifies feature/farm#ac:build
func TestBoard(t *testing.T) {
	thread, code := load(t)
	_, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "fixtures.star", `
def check(ok, example):
    if not ok:
        fail(example)

def purchase(s, tile):
    # Simulate the single Standard debit before applying Farm's side effect.
    move = ["farm",tile]
    check(permit(s,move),"available purchase")
    for item,cost in enumerate(s["cost"]["farm"]):
        s["bank"][s["p"]][item] -= cost
    apply(s,move)

def test_seats(count):
    # Tiles 0–2 share city 5. Tile 0 also touches the owner's metropolis 2.
    tiles = [[5,1,2,4,0,3],[5,6,7,8,9,10],[5,11,12,13,14,15],
             [16,17,18,19,20,21],[2,22,23,24,25,26]]
    s = {"bank":[[]]+[[5,5,0,0] for _ in range(count)], "p":count, "cost":{},
         "tiles":tiles+[[27,28,29,30,31,32]]*14,
         "sites":[[0,0,[]] for _ in range(33)], "terrain":[[3,1]]*19}
    setup(s)
    for seat in range(1,count+1):
        check(s["bank"][seat]==[5,5,1,0],"per-seat starting balance")
    s["sites"][5] = [count,2,[]]
    s["sites"][2] = [count,3,[]]
    s["sites"][12] = [count,1,[]]
    s["sites"][16] = [1,2,[]]
    s["bank"][count][2] = 5
    for i in [0,1,2,4]:
        purchase(s,i)
    check(s["farmSites"][:3]==[5,5,5] and validate_farms(s),"clockwise selection")
    for seat in range(1,count+1):
        s["p"] = seat
        s["sites"][7] = [seat,2,[]]
        check(first_city(s,1,seat)>=0,"otherwise eligible")
        check(not permit(s,["farm",1]),"occupied tile")
    s["sites"][7] = [1,2,[]]
    s["p"] = 1
    purchase(s,3)
    before = [row[:] for row in s["bank"]]
    for level in [3,2]:
        s["sites"][5] = [count,level,[]]
        reconcile(s)
        check(s["farms"][:5]==[count,count,count,1,count] and s["farmSites"][:5]==[5,5,5,16,2],"city and metropolis retain farms")

    s["sites"][5] = [1,0,[[9,3]]]
    check(not validate_farms(s),"orphaned site")
    reconcile(s)
    owners,links = [0,0,0,1,count]+[0]*14,[-1,-1,-1,16,2]+[-1]*14
    check(s["farms"]==owners and s["farmSites"]==links,"raze every attached farm without reassignment")
    check(validate_farms(s) and s["bank"]==before,"no refund or transfer")
    for i in range(3):
        produce(s,i)
    check(s["bank"]==before,"no pay from lost farms")
    produce(s,3)
    produce(s,4)
    check(s["bank"][1]==[4,4,0,1] and s["bank"][count]==[1,1,1,1],"unrelated farms still produce")
    check(s["bank"][2:count]==before[2:count],"no spill")

    s["p"] = count
    check(permit(s,["farm",0]),"surviving city permits a fresh purchase")
    s["sites"][5] = [count,2,[]]
    reconcile(s)
    check(s["farms"]==owners and s["farmSites"]==links,"rebuilding restores nothing")
    purchase(s,0)
    check(s["bank"][count]==[0,0,0,1] and s["farmSites"][0]==5,"paid once for new link")
    s["sites"][5] = [count,1,[]]
    reconcile(s)
    check(s["farms"]==owners and s["farmSites"]==links,"settlement cannot retain a farm")
    for site in [2,5,12]:
        s["sites"][site] = [0,0,[]]
    reconcile(s)
    check(s["farms"][:5]==[0,0,0,1,0] and s["farmSites"][:5]==[-1,-1,-1,16,-1],"elimination")
    check(validate_farms(s),"aligned after elimination")

def test():
    for count in [2,3,4]:
        test_seats(count)
    # One representative tile with six corners, plus a disjoint tile repeated
    # to fill the remaining slots. Full geometry belongs to Standard.
    s = {"bank":[[],[1,1,0,1],[1,1,0,1]], "p":1, "cost":{"city":[1,3,0,1]},
         "tiles":[[0,1,2,3,4,5]]+[[6,7,8,9,10,11]]*18,
         "sites":[[0,0,[]] for i in range(12)],
         "terrain":[[3,1]]+[[0,2]]*18}
    check(setup(s)=={4:2,5:2,7:2,11:2,13:2,14:2},"brick overlay")
    check(s["farms"]==[0]*19 and s["farmSites"]==[-1]*19 and validate_farms(s),"empty farms")
    check(s["cost"]=={"city":[1,3,0,1],"farm":[1,1,1,0]},"cost")
    check(s["bank"]==[[],[1,1,1,1],[1,1,1,1]],"initial balances")
    check(offers(s)==[["farm",i] for i in range(19)],"candidate order")
    m=["farm",0]
    s["sites"][0]=[1,0,[[9,3]]]
    s["sites"][1]=[2,2,[]]
    s["sites"][6]=[1,2,[]]
    s["sites"][5]=[1,1,[]]
    check(not permit(s,m),"knight only, own settlement, rival and distant cities")
    for base in [2,3]:
        s["sites"][5]=[1,base,[]]
        check(permit(s,m),"city or metropolis")
    for invalid in [["farm"],["farm",-1],["farm",19],["farm",True],["farm",0,1]]:
        check(not permit(s,invalid),"malformed tile")
    for r in range(3):
        s["bank"][1][r]=0
        check(not permit(s,m),"missing resource")
        s["bank"][1][r]=1
    s["bank"][1][3]=0
    check(permit(s,m),"no iron needed")
    # Standard debits first. Farm must not recheck funds or charge twice.
    s["bank"][1]=[0,0,0,0]
    apply(s,m)
    check(s["farms"]==[1]+[0]*18 and s["bank"][1]==[0]*4,"single payment")
    s["bank"][1]=[1]*4
    check(not permit(s,m),"own farm occupies tile")
    s["p"]=2
    check(not permit(s,m),"opponent farm occupies tile")
    check(permit(s,["city",0]),"unrelated action")
    apply(s,["city",0])
    check(s["farms"][0]==1,"unchanged owner")
    check(s["farmSites"][0]==5 and validate_farms(s),"anchored to own metropolis")
    produce(s,1)
    produce(s,0)
    produce(s,0)
    check(s["bank"]==[[],[1,1,1,3],[1,1,1,1]],"owner keeps bonus on every trigger")
    s["sites"][6]=[2,2,[]]
    check(permit(s,["farm",1]),"second player")
    apply(s,["farm",1])
    check(s["farms"][1]==2,"second owner")
test()
`, code)
	if err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/farm#ac:terrain
func TestTerrain(t *testing.T) {
	thread, code := load(t)
	results, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "terrain.star", `
def board():
    return {"opening":0, "tiles":[[0,1,2,3,4,5]]*19, "p":1, "cost":{},
            "sites":[[1,2,[]]]+[[0,0,[]]]*5, "bank":[[],[1,1,0,0,1,1],[1,1,0,0,1,1]],
            "terrain":[[0,8]]*9+[[-1,0]]+[[1,6]]*9}

def exercise():
    s = board()
    s.pop("opening")
    rows = [sorted(setup(s))]
    s = board()
    rows.append(sorted(setup(s)))
    if s["terrain"] != board()["terrain"] or s["farms"] != [0]*19 or s["farmSites"] != [-1]*19:
        fail("bad placed initialization")
    if s["bank"] != [[],[1,1,1,0,1,1],[1,1,1,0,1,1]] or s["cost"]["farm"] != [1,1,1,0]:
        fail("bad starter or price")
    if offers(s) != [["farm",i] for i in range(19) if i != 9]:
        fail("desert offered")
    move = ["farm",9]
    for resource in range(-1,6):
        s = board()
        setup(s)
        s["terrain"][9] = [resource,0 if resource < 0 else 5]
        allowed = permit(s,move)
        if allowed != (resource >= 0) or (move in offers(s)) != allowed:
            fail("wrong eligibility",resource)
        if allowed:
            apply(s,move)
        else:
            # Even a forged desert farm cannot credit the last resource column.
            s["farms"][9],s["farmSites"][9] = 1,0
        if validate_farms(s) != allowed:
            fail("wrong link validation")
        before = s["bank"][1][:]
        produce(s,9)
        rows.append([int(allowed)]+[n-before[i] for i,n in enumerate(s["bank"][1])])
        reconcile(s)
        if not validate_farms(s) or s["farms"][9] != int(allowed):
            fail("wrong farm retained")
    return rows
rows = exercise()
desert = board()
setup(desert)
`, code)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, "terrain")
	actual := results["rows"].(*starlark.List)
	if len(rows) != 9 || actual.Len() != len(rows) {
		t.Fatal("wrong number of terrain examples")
	}
	for i, row := range rows {
		if got := actual.Index(i).String(); got != row {
			t.Fatalf("terrain row %d: Lean %s, Starlark %s", i, row, got)
		}
	}
	_, err = starlark.Call(thread, code["apply"], starlark.Tuple{
		results["desert"], starlark.NewList([]starlark.Value{starlark.String("farm"), starlark.MakeInt(9)}),
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "invalid farm tile") {
		t.Fatalf("expected direct desert placement to fail, got %v", err)
	}
}

// specscore:verifies feature/farm#ac:income
func TestIncome(t *testing.T) {
	thread, code := load(t)
	results, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "income.star", `
def income(count, owner, resource):
    s={"farms":[owner], "farmSites":[0 if owner else -1], "tiles":[[0,1,2,3,4,5]],
       "sites":[[owner,2,[]]]+[[0,0,[]]]*5,
       "bank":[[]]+[[0]*4 for _ in range(count)], "terrain":[[resource,1]]}
    produce(s,0)
    return s["bank"][1:]
rows=[income(n,owner,resource) for n in [2,3,4] for owner in range(n+1) for resource in range(4)]
`, code)
	if err != nil {
		t.Fatal(err)
	}
	rows := model(t, "income")
	got := results["rows"].(*starlark.List)
	if len(rows) != 48 || got.Len() != 48 {
		t.Fatal(rows, got)
	}
	for i, row := range rows {
		if got.Index(i).String() != row {
			t.Fatal(i, row, got.Index(i))
		}
	}
}

// specscore:verifies feature/farm#ac:city-link
// specscore:verifies feature/farm#ac:build
func TestCityLinks(t *testing.T) {
	th, code := load(t)
	th.SetMaxExecutionSteps(1000000)
	out, err := starlark.ExecFileOptions(&syntax.FileOptions{}, th, "links.star", `
def board(n,p):
    s = {"p":p, "sites":[[0,0,[]] for _ in range(7)], "tiles":[[5,1,2,4,0,3]],
         "cost":{}, "bank":[[]]+[[1,1,0,0] for _ in range(n)], "terrain":[[0,2]]}
    setup(s)
    return s
def rows_for(n,p):
    rows = []
    m = ["farm",0]
    for owner in range(n+1):
        for level in range(5):
            for touches in [False,True]:
                s = board(n,p)
                s["sites"][5 if touches else 6] = [owner,level,[]]
                allowed = permit(s,m)
                if allowed:
                    apply(s,m)
                rows.append("%s %d" % ("built" if allowed else "distant",s["farmSites"][0]))
    for mask in range(8):
        s = board(n,p)
        s["sites"][2] = [p,2,[]]
        apply(s,m)
        for corner,bit in [(5,1),(2,2),(0,4)]:
            s["sites"][corner] = [p,3 if corner == 0 else 2,[]] if mask & bit else [0,0,[]]
        reconcile(s)
        # Only masks with the original corner 2 keep the farm, independent of Lean.
        expected = ([p],[2]) if mask in [2,3,6,7] else ([0],[-1])
        if (s["farms"],s["farmSites"]) != expected or not validate_farms(s):
            fail("wrong result for mask",mask,p)
        rows.append("%d %d" % (s["farms"][0],s["farmSites"][0]))
    return rows
def examples():
    s = board(2,1)
    s["sites"][5] = [1,2,[]]
    s["sites"][6] = [1,2,[]]
    s["sites"][0] = [2,3,[]]
    for owners,links in [([],[-1]),([0],[]),([1],[-1]),([0],[5]),([1],[0]),([1],[6]),([3],[5]),([1],[7]),([True],[5]),([1],[False])]:
        s["farms"],s["farmSites"] = owners,links
        if validate_farms(s):
            fail("invalid farm accepted",owners,links)
    if validate_farms({}):
        fail("missing fields")
    out = []
    for n in [2,3,4]:
        for p in range(1,n+1):
            out.extend(rows_for(n,p))
    return out
rows = examples()
`, code)
	if err != nil {
		t.Fatal(err)
	}
	want := model(t, "city-links")
	got := out["rows"].(*starlark.List)
	if len(want) != 380+72 || got.Len() != len(want) {
		t.Fatal("wrong number of city-link rows", len(want), got.Len())
	}
	for i, w := range want {
		if g, _ := starlark.AsString(got.Index(i)); g != w {
			t.Fatalf("city-link row %d: Lean %q, Starlark %q", i, w, g)
		}
	}
}
