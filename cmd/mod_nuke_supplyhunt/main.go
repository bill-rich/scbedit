// mod_nuke_supplyhunt installs an early-game "supply truck hunter" team for
// the Nuke China Skirmish AI when the targeted enemy is any China subfaction.
//
// The mod adds:
//   1. A one-shot setup script that registers an attack-priority set named
//      "Nuke China AntiSupply" prioritising every China supply-truck variant.
//   2. A subroutine script "_NUKE_CHINA_VS_CHINA_HUNT_SUPPLY" whose conditions
//      OR-match any China-side enemy and whose actions install the priority
//      set on the spawned team and order it to hunt.
//   3. A SkirmishChinaNukeGeneral team template "NukeChina VsChina Supply
//      Hunter" with one Nuke_ChinaTankBattleMaster, max 1 instance, gated on
//      the new condition.
//
// All three live in the SkirmishChinaNukeGeneral player's ScriptList so the
// engine can find them when evaluating the team owner's scripts.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/bill-rich/scbedit"
)

// Engine enum values pulled from GeneralsMD/Code/GameEngine sources.
const (
	// Parameter::ParameterType (Scripts.h:722-).
	paramINT                 int32 = 0
	paramTEAM                int32 = 3
	paramSIDE                int32 = 11
	paramOBJECT_TYPE         int32 = 15
	paramAI_MOOD             int32 = 20
	paramATTACK_PRIORITY_SET int32 = 28
	paramFACTION_NAME        int32 = 46

	// AttitudeType (AI.h:321).
	attitudeAggressive int32 = 2

	// Action enum values (ScriptAction::ScriptActionType, observed in vanilla).
	actSetAttackPriorityThing      int32 = 129
	actTeamApplyAttackPrioritySet  int32 = 43
	actTeamSetAttitude             int32 = 46
	actTeamHunt                    int32 = 60

	// Condition enum value (Condition::ConditionType).
	condSkirmishPlayerFaction int32 = 86
)

const (
	priorityName     = "Nuke China AntiSupply"
	setupScriptName  = "Setup Nuke China AntiSupply"
	condScriptName   = "_NUKE_CHINA_VS_CHINA_HUNT_SUPPLY"
	teamName         = "NukeChina VsChina Supply Hunter"
	hunterUnit       = "Nuke_ChinaTankBattleMaster"
	thisTeam         = "<This Team>"
	thisPlayerEnemy  = "<This Player's Enemy>"
	ownerNukeChina   = "SkirmishChinaNukeGeneral"
)

// SKIRMISH_PLAYER_FACTION compares Player::getSide() against the parameter
// string. getSide() returns the PlayerTemplate's "Side =" value, NOT its
// "FactionFoo" template name. The UI parameter type is named FACTION_NAME but
// the comparison is against the side string.
var chinaFactions = []string{
	"China",
	"ChinaTankGeneral",
	"ChinaInfantryGeneral",
	"ChinaNukeGeneral",
}

// supply truck object names per China subfaction
var supplyTruckObjects = []string{
	"ChinaVehicleSupplyTruck",
	"Tank_ChinaVehicleSupplyTruck",
	"Infa_ChinaVehicleSupplyTruck",
	"Nuke_ChinaVehicleSupplyTruck",
}

func main() {
	in := flag.String("i", "", "input .scb path")
	out := flag.String("o", "", "output .scb path")
	flag.Parse()
	if *in == "" || *out == "" {
		log.Fatalf("usage: mod_nuke_supplyhunt -i <in.scb> -o <out.scb>")
	}

	data, err := os.ReadFile(*in)
	if err != nil {
		log.Fatalf("read %s: %v", *in, err)
	}
	f, err := scbedit.Parse(data)
	if err != nil {
		log.Fatalf("parse: %v", err)
	}

	if err := installMod(f); err != nil {
		log.Fatalf("install: %v", err)
	}

	f.EnsureSymbols()
	out2, err := f.Bytes()
	if err != nil {
		log.Fatalf("serialize: %v", err)
	}
	if err := os.WriteFile(*out, out2, 0644); err != nil {
		log.Fatalf("write %s: %v", *out, err)
	}

	// Re-parse to prove the mutation round-trips through the parser.
	if _, err := scbedit.Parse(out2); err != nil {
		log.Fatalf("re-parse failed (mutation broke the file): %v", err)
	}

	fmt.Printf("wrote %s (%d bytes)\n", *out, len(out2))
}

func installMod(f *scbedit.File) error {
	if err := addTeam(f); err != nil {
		return fmt.Errorf("team: %w", err)
	}
	if err := addScripts(f); err != nil {
		return fmt.Errorf("scripts: %w", err)
	}
	return nil
}

// addTeam appends the hunter team template to the ScriptTeams chunk.
func addTeam(f *scbedit.File) error {
	tb := f.Teams()
	if tb == nil {
		return fmt.Errorf("no ScriptTeams chunk")
	}
	if tb.FindTeam(teamName) != nil {
		return fmt.Errorf("team %q already present (mod already installed?)", teamName)
	}
	d := tb.AddTeam(teamName)
	d.SetString("teamOwner", ownerNukeChina)
	d.SetBool("teamIsSingleton", false)
	d.SetString("teamUnitType1", hunterUnit)
	d.SetInt("teamProductionPriority", 200)
	d.SetInt("teamUnitMaxCount1", 1)
	d.SetInt("teamUnitMinCount1", 1)
	// Zero out the rest of the unit slots; the dict layout reserves them and
	// vanilla teams write all seven explicitly.
	for i := 2; i <= 7; i++ {
		d.SetInt(fmt.Sprintf("teamUnitMaxCount%d", i), 0)
		d.SetInt(fmt.Sprintf("teamUnitMinCount%d", i), 0)
	}
	d.SetString("teamDescription", "Nuke China early-game hunter targeting China supply trucks")
	d.SetInt("teamMaxInstances", 1)
	d.SetInt("teamProductionPrioritySuccessIncrease", 0)
	d.SetInt("teamProductionPriorityFailureDecrease", 0)
	d.SetInt("teamInitialIdleFrames", 0)
	d.SetBool("teamExecutesActionsOnCreate", true)
	d.SetReal("teamDestroyedThreshold", 0.5)
	d.SetInt("teamAggressiveness", attitudeAggressive)
	d.SetString("teamProductionCondition", condScriptName)
	d.SetBool("teamAutoReinforce", false)
	d.SetBool("teamAttackCommonTarget", true)
	return nil
}

// addScripts appends both scripts to the SkirmishChinaNukeGeneral ScriptList.
func addScripts(f *scbedit.File) error {
	listChunk := f.PlayerScriptListByName(ownerNukeChina)
	if listChunk == nil {
		return fmt.Errorf("no ScriptList for player %q", ownerNukeChina)
	}
	listBody, ok := listChunk.Body.(*scbedit.NestedBody)
	if !ok {
		return fmt.Errorf("ScriptList body is %T, want *NestedBody", listChunk.Body)
	}
	listBody.AppendChunk(buildSetupScript(f.Symbols))
	listBody.AppendChunk(buildHuntScript(f.Symbols))
	return nil
}

// buildSetupScript returns a one-shot script that registers each China
// supply-truck variant in the "Nuke China AntiSupply" attack-priority set.
func buildSetupScript(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(setupScriptName)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.OneShot = true
	sb.Subroutine = false
	// Always-true trigger: an OrCondition with no children evaluates true.
	sb.AddOrCondition()
	for _, obj := range supplyTruckObjects {
		sb.AddAction(syms, actSetAttackPriorityThing, "SET_ATTACK_PRIORITY_THING",
			scbedit.StringParam(paramATTACK_PRIORITY_SET, priorityName),
			scbedit.StringParam(paramOBJECT_TYPE, obj),
			scbedit.IntParam(paramINT, 100),
		)
	}
	return c
}

// buildHuntScript returns the subroutine the team's production condition
// resolves to. Conditions OR-match any China-side enemy. Actions install the
// priority set and turn the team loose.
func buildHuntScript(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(condScriptName)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	or := sb.AddOrCondition()
	for _, faction := range chinaFactions {
		or.AddCondition(syms, condSkirmishPlayerFaction, "SKIRMISH_PLAYER_FACTION",
			scbedit.StringParam(paramSIDE, thisPlayerEnemy),
			scbedit.StringParam(paramFACTION_NAME, faction),
		)
	}
	sb.AddAction(syms, actTeamApplyAttackPrioritySet, "TEAM_APPLY_ATTACK_PRIORITY_SET",
		scbedit.StringParam(paramTEAM, thisTeam),
		scbedit.StringParam(paramATTACK_PRIORITY_SET, priorityName),
	)
	sb.AddAction(syms, actTeamSetAttitude, "TEAM_SET_ATTITUDE",
		scbedit.StringParam(paramTEAM, thisTeam),
		scbedit.IntParam(paramAI_MOOD, attitudeAggressive),
	)
	sb.AddAction(syms, actTeamHunt, "TEAM_HUNT",
		scbedit.StringParam(paramTEAM, thisTeam),
	)
	return c
}
