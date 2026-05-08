package scbedit

import (
	"os"
	"testing"
)

// TestMutateAndReparse loads SkirmishScripts.scb, mutates an existing team,
// adds a new team and a new condition script, serializes, re-parses, and
// confirms the mutations survive.
func TestMutateAndReparse(t *testing.T) {
	const path = "/home/hrich/SkirmishScripts.scb"
	orig, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	f, err := Parse(orig)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	// 1. Modify an existing team's production priority.
	teams := f.Teams()
	if teams == nil {
		t.Fatal("no ScriptTeams chunk")
	}
	target := teams.FindTeam("China H 5TH Wave Tanks F")
	if target == nil {
		t.Fatal("expected team not found")
	}
	target.SetInt("teamProductionPriority", 99)

	// 2. Add a brand-new team for vanilla SkirmishChina that mirrors the
	//    existing wave structure but uses a new production condition.
	newTeam := teams.AddTeam("ZuluTest VsUSA Tank Counter")
	newTeam.SetString("teamOwner", "SkirmishChina")
	newTeam.SetBool("teamIsSingleton", false)
	newTeam.SetBool("exportWithScript", true)
	newTeam.SetString("teamUnitType1", "ChinaTankBattleMaster")
	newTeam.SetInt("teamUnitMinCount1", 4)
	newTeam.SetInt("teamUnitMaxCount1", 6)
	newTeam.SetInt("teamProductionPriority", 50)
	newTeam.SetInt("teamMaxInstances", 1)
	newTeam.SetReal("teamDestroyedThreshold", 0.5)
	newTeam.SetString("teamProductionCondition", "ZuluTest_VsUSA_Cond")

	// 3. Add a new condition script that fires when the AI's enemy is USA.
	psl := f.PlayerScriptListByName("SkirmishChina")
	if psl == nil {
		t.Fatal("no SkirmishChina script list")
	}
	plBody, ok := psl.Body.(*NestedBody)
	if !ok {
		t.Fatalf("SkirmishChina script list body is %T", psl.Body)
	}
	cond := NewScript("ZuluTest_VsUSA_Cond")
	or := cond.Body.(*ScriptBody).AddOrCondition()
	or.AddCondition(f.Symbols, 0, "SKIRMISH_PLAYER_FACTION",
		StringParam(11 /*SIDE*/, "<This Player's Enemy>"),
		StringParam(45 /*FACTION_NAME*/, "FactionAmerica"),
	)
	plBody.AppendChunk(cond)

	// Make sure every label/key is in the symbol table.
	f.EnsureSymbols()

	// Serialize, re-parse, validate.
	out, err := f.Bytes()
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	f2, err := Parse(out)
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}

	teams2 := f2.Teams()
	if teams2 == nil {
		t.Fatal("re-parsed file missing ScriptTeams")
	}
	if got := teams2.FindTeam("China H 5TH Wave Tanks F").GetInt("teamProductionPriority"); got != 99 {
		t.Errorf("modified priority: got %d, want 99", got)
	}
	added := teams2.FindTeam("ZuluTest VsUSA Tank Counter")
	if added == nil {
		t.Fatal("added team missing after round-trip")
	}
	if got := added.GetString("teamOwner"); got != "SkirmishChina" {
		t.Errorf("added team owner: got %q", got)
	}
	if got := added.GetString("teamProductionCondition"); got != "ZuluTest_VsUSA_Cond" {
		t.Errorf("added team production condition: got %q", got)
	}
	if got := added.GetInt("teamUnitMaxCount1"); got != 6 {
		t.Errorf("added team max count: got %d", got)
	}

	psl2 := f2.PlayerScriptListByName("SkirmishChina")
	if psl2 == nil {
		t.Fatal("SkirmishChina script list missing after round-trip")
	}
	listBody := psl2.Body.(*NestedBody)
	found := listBody.FindScript("ZuluTest_VsUSA_Cond")
	if found == nil {
		t.Fatal("added condition script missing after round-trip")
	}
	sb := found.Body.(*ScriptBody)
	if len(sb.Children) != 1 {
		t.Fatalf("added script: expected 1 child, got %d", len(sb.Children))
	}
	or2, ok := sb.Children[0].Body.(*NestedBody)
	if !ok {
		t.Fatalf("script child body is %T, want *NestedBody (OrCondition)", sb.Children[0].Body)
	}
	if len(or2.Children) != 1 {
		t.Fatalf("OrCondition: expected 1 child condition, got %d", len(or2.Children))
	}
	cb := or2.Children[0].Body.(*ConditionBody)
	gotName, _ := f2.Symbols.NameOf(cb.NameSymID)
	if gotName != "SKIRMISH_PLAYER_FACTION" {
		t.Errorf("condition name: got %q", gotName)
	}
	if len(cb.Params) != 2 {
		t.Fatalf("condition params: expected 2, got %d", len(cb.Params))
	}
	if cb.Params[0].String != "<This Player's Enemy>" || cb.Params[1].String != "FactionAmerica" {
		t.Errorf("condition param strings: got %q, %q", cb.Params[0].String, cb.Params[1].String)
	}
}

// TestRoundTripAfterEnsureSymbols guarantees that calling EnsureSymbols on an
// unmodified file is a no-op (i.e. doesn't reorder or add anything).
func TestRoundTripAfterEnsureSymbols(t *testing.T) {
	const path = "/home/hrich/SkirmishScripts.scb"
	orig, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("fixture missing: %v", err)
	}
	f, err := Parse(orig)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	beforeLen := f.Symbols.Len()
	f.EnsureSymbols()
	if got := f.Symbols.Len(); got != beforeLen {
		t.Errorf("EnsureSymbols added symbols on unmodified file: %d -> %d", beforeLen, got)
	}
	out, err := f.Bytes()
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	if len(out) != len(orig) {
		t.Errorf("size changed: got %d, want %d", len(out), len(orig))
	}
}
