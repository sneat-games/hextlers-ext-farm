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
		ID, Rule         string
		Proofs, Requires []string
		Successes        int
		Action           struct {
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
	if m.ID != "farm" || m.Rule != "farm#req:build" || !slices.Equal(m.Requires, []string{"match.local@2"}) ||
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

def test_seats(count):
    # The last seat builds next to every rival. Income credits the owner
    # only, even when the first seat rolls after the owner has lost its home.
    bank = [[]] + [[2,3,0,i] for i in range(1,count+1)]
    s = {"bank":bank, "p":count, "cost":{}, "tiles":[[0,1,2,3,4,5]]*19,
         "sites":[[p,1,[]] for p in range(1,count+1)] + [[0,0,[]] for _ in range(6-count)],
         "terrain":[[2,3]]*19}
    setup(s)
    for i in range(1,count+1):
        check(bank[i]==[2,3,1,i],"per-seat starting balance")
    m=["farm",18]
    check(permit(s,m),"last seat can build")
    s["bank"][count]=[1,2,0,count]
    apply(s,m)
    check(s["farms"][18]==count,"last seat owns tile")
    for p in range(1,count+1):
        s["p"]=p
        bank[p][2]=1
        check(not permit(s,m),"no rebuilding on occupied tile")
    s["p"]=1
    s["sites"][count-1]=[0,0,[]]
    s["sites"].append([count,1,[]])
    produce(s,18)
    check(bank[count]==[1,2,2,count],"persistent last-seat bonus")
    for p in range(1,count):
        check(bank[p]==[2,3,1,p],"no spill to other seats")
    # Standard clears the farm on elimination.
    s["farms"][18]=0
    produce(s,18)
    check(bank[count]==[1,2,2,count],"cleared farm pays nothing")
    check(permit(s,m),"released tile can be claimed")

def test():
    for count in [2,3,4]:
        test_seats(count)
    # One representative tile with six corners, plus a disjoint tile repeated
    # to fill the remaining slots. Full geometry belongs to Standard.
    s = {"bank":[[],[1,1,0,1],[1,1,0,1]], "p":1, "cost":{"city":[1,3,0,1]},
         "tiles":[[0,1,2,3,4,5]]+[[6,7,8,9,10,11]]*18,
         "sites":[[0,0,[]] for i in range(12)],
         "terrain":[[3,1],[0,2]]}
    check(setup(s)=={4:2,5:2,7:2,11:2,13:2,14:2},"brick overlay")
    check(s["farms"]==[0]*19,"empty farms")
    check(s["cost"]=={"city":[1,3,0,1],"farm":[1,1,1,0]},"cost")
    check(s["bank"]==[[],[1,1,1,1],[1,1,1,1]],"initial balances")
    check(offers(s)==[["farm",i] for i in range(19)],"candidate order")
    m=["farm",0]
    s["sites"][0]=[1,0,[[9,3]]]
    s["sites"][1]=[2,2,[]]
    s["sites"][6]=[1,1,[]]
    check(not permit(s,m),"knight only, enemy city and distant settlement")
    for base in [1,2,3]:
        s["sites"][5]=[1,base,[]]
        check(permit(s,m),"settlement, city or metropolis")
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
    s["sites"]=[[0,0,[]] for i in range(12)]
    s["sites"][11]=[1,1,[]]
    produce(s,1)
    produce(s,0)
    produce(s,0)
    check(s["bank"]==[[],[1,1,1,3],[1,1,1,1]],"owner keeps bonus on every trigger")
    s["sites"][6]=[2,1,[]]
    check(permit(s,["farm",1]),"second player")
    apply(s,["farm",1])
    check(s["farms"][1]==2,"second owner")
test()
`, code)
	if err != nil {
		t.Fatal(err)
	}
}

// specscore:verifies feature/farm#ac:income
func TestIncome(t *testing.T) {
	thread, code := load(t)
	results, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "income.star", `
def income(count, owner, resource):
    s={"farms":[owner], "bank":[[]]+[[0]*4 for _ in range(count)], "terrain":[[resource,1]]}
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
