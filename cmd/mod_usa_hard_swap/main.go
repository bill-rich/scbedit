// mod_usa_hard_swap rewrites the unit composition of every vanilla
// SkirmishAmerica Hard combat team (the wave teams gated on _USA_*_WAVE_H plus
// the firebase-fillers) according to the following swap rules:
//
//   each AmericaTankCrusader        -> 1 AmericaVehicleHumvee + 2 AmericaInfantryMissileDefender
//   each AmericaTankPaladin         -> 1 AmericaVehicleHumvee + 3 AmericaInfantryMissileDefender
//                                      and add 1 AmericaVehicleMedic per team that contained Paladins
//   each AmericaTankMicrowave       -> 1 AmericaVehicleHumvee + 3 AmericaInfantryMissileDefender
//   each AmericaJetStealthFighter   -> 1 AmericaJetRaptor
//
// Existing Humvees and MissileDefenders in the team are preserved (counts
// merged into the new totals). Other unit types stay untouched.
//
// To make the new infantry actually ride inside the new Humvees, the mod also
// adds two layers:
//
// 1. New on-create wrappers (subroutines) that insert a 90-frame idle between
//    TEAM_LOAD_TRANSPORTS and the next movement order, giving missile
//    defenders time to physically board their Humvee before the team marches
//    off:
//      "USA Guard Base + Load Wait"  - LOAD, IDLE 90, GUARD InnerPerimeter
//      "USA Attack Hunt + Load Wait" - LOAD, IDLE 90, HUNT
//    Each modified team that gained Humvees+MDs has its teamOnCreateScript
//    rewritten to point at the right wrapper.
//
// 2. A generic-hook script "USA Periodic Load Transports" wired into
//    teamGenericScriptHook1 on each affected team. The hook fires every team
//    update tick with CONDITION_TRUE, calling TEAM_LOAD_TRANSPORTS. Loaded
//    units stay loaded (they aren't in iterate_TeamMemberList while inside the
//    container) so each call only retargets stragglers; the action is
//    effectively idempotent for already-mounted infantry.
//
// SpyDrone behaviour: vanilla skirmish scripts already fire
// SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST(SpecialPowerSpyDrone) whenever the
// player has a Humvee and fewer than two drones are deployed, so the new
// Humvees inherit that handling globally - no per-team wiring required.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/bill-rich/scbedit"
)

const (
	usaCrusader  = "AmericaTankCrusader"
	usaPaladin   = "AmericaTankPaladin"
	usaMicrowave = "AmericaTankMicrowave"
	usaStealth   = "AmericaJetStealthFighter"
	usaRaptor    = "AmericaJetRaptor"
	usaHumvee    = "AmericaVehicleHumvee"
	usaMD        = "AmericaInfantryMissileDefender"
	usaMedic     = "AmericaVehicleMedic"
	usaOwner     = "SkirmishAmerica"
	noneSlot     = "<none>"

	// Engine action / condition / parameter ids, all observed in vanilla
	// SkirmishScripts.scb usage.
	actLoadTransports    int32 = 51  // TEAM_LOAD_TRANSPORTS(TEAM)
	actGuardArea         int32 = 204 // TEAM_GUARD_AREA(TEAM, TRIGGER_AREA)
	actHunt              int32 = 60  // TEAM_HUNT(TEAM)
	actIdleForFramecount int32 = 196 // TEAM_IDLE_FOR_FRAMECOUNT(TEAM, INT)

	paramINT         int32 = 0
	paramTEAM        int32 = 3
	paramTRIGGERAREA int32 = 9

	idleFrames int32 = 90 // 90 frames @ 30 LOGICFRAMES_PER_SECOND = 3s

	scriptGuardBaseLoadWait  = "USA Guard Base + Load Wait"
	scriptAttackHuntLoadWait = "USA Attack Hunt + Load Wait"
	scriptPeriodicLoad       = "USA Periodic Load Transports"

	originalGuardBase  = "USA Guard Base"
	originalAttackHunt = "USA Attack Hunt"

	innerPerimeter = "[Skirmish]MyInnerPerimeter"
	thisTeamToken  = "<This Team>"
)

// hardCombatConditions is the set of teamProductionCondition values that
// gate the vanilla SkirmishAmerica Hard combat ladder.
var hardCombatConditions = map[string]bool{
	"_USA_1ST_WAVE_H":              true,
	"_USA_2ND_WAVE_H":              true,
	"_USA_3RD_WAVE_H":              true,
	"_USA_4TH_WAVE_H":              true,
	"_USA_5TH_WAVE_H":              true,
	"USA Build - Fill Fire Base 1": true,
	"USA Build - Fill Fire Base 2": true,
}

type unit struct {
	Type string
	Min  int32
	Max  int32
}

func (u unit) empty() bool {
	return u.Type == "" || u.Type == noneSlot || u.Max == 0
}

// transform applies the swap rules to one team's slot list. Same-type results
// are merged into a single slot so the team stays within the 7-slot limit.
func transform(in []unit) []unit {
	preservedOrder := []string{}
	preserved := map[string]*unit{}
	addPreserved := func(t string, mn, mx int32) {
		if u, ok := preserved[t]; ok {
			u.Min += mn
			u.Max += mx
			return
		}
		u := &unit{Type: t, Min: mn, Max: mx}
		preserved[t] = u
		preservedOrder = append(preservedOrder, t)
	}
	addReplacement := func(target string, mn, mx int32) {
		addPreserved(target, mn, mx)
	}

	var hadPaladin bool
	for _, u := range in {
		if u.empty() {
			continue
		}
		switch u.Type {
		case usaCrusader:
			addReplacement(usaHumvee, u.Min, u.Max)
			addReplacement(usaMD, 2*u.Min, 2*u.Max)
		case usaPaladin:
			addReplacement(usaHumvee, u.Min, u.Max)
			addReplacement(usaMD, 3*u.Min, 3*u.Max)
			hadPaladin = true
		case usaMicrowave:
			addReplacement(usaHumvee, u.Min, u.Max)
			addReplacement(usaMD, 3*u.Min, 3*u.Max)
		case usaStealth:
			addReplacement(usaRaptor, u.Min, u.Max)
		default:
			addPreserved(u.Type, u.Min, u.Max)
		}
	}
	if hadPaladin {
		addReplacement(usaMedic, 1, 1)
	}

	out := make([]unit, 0, len(preservedOrder))
	for _, t := range preservedOrder {
		out = append(out, *preserved[t])
	}
	return out
}

// gainedTransport returns true if the after-list contains both Humvees and
// MissileDefenders, meaning the team needs the load-wait and periodic-load
// wiring.
func gainedTransport(after []unit) bool {
	var hasHumvee, hasMD bool
	for _, u := range after {
		if u.empty() {
			continue
		}
		switch u.Type {
		case usaHumvee:
			if u.Max > 0 {
				hasHumvee = true
			}
		case usaMD:
			if u.Max > 0 {
				hasMD = true
			}
		}
	}
	return hasHumvee && hasMD
}

// buildGuardBaseLoadWait returns a subroutine script that loads, waits 90
// frames for boarding, then guards the inner perimeter. Used as the on-create
// wrapper for any modified team whose original on-create was "USA Guard Base".
func buildGuardBaseLoadWait(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptGuardBaseLoadWait)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition() // empty -> always true (matches vanilla "USA Guard Base")
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	sb.AddAction(syms, actIdleForFramecount, "TEAM_IDLE_FOR_FRAMECOUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.IntParam(paramINT, idleFrames))
	sb.AddAction(syms, actGuardArea, "TEAM_GUARD_AREA",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramTRIGGERAREA, innerPerimeter))
	return c
}

// buildAttackHuntLoadWait is the wrapper for teams whose original on-create
// was "USA Attack Hunt" (TEAM_EXIT_ALL + TEAM_HUNT). The vanilla EXIT_ALL is
// dropped on purpose: the team's whole point is now to keep MissileDefenders
// inside the Humvees, so we want them mounted, not ejected.
func buildAttackHuntLoadWait(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptAttackHuntLoadWait)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	sb.AddAction(syms, actIdleForFramecount, "TEAM_IDLE_FOR_FRAMECOUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.IntParam(paramINT, idleFrames))
	sb.AddAction(syms, actHunt, "TEAM_HUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	return c
}

// buildPeriodicLoad is the generic-hook script. Hooks evaluate every Team
// update tick (no engine-side cadence throttling), so we keep the body to one
// idempotent action.
func buildPeriodicLoad(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptPeriodicLoad)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = false
	sb.AddOrCondition()
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	return c
}

// rewireTeam updates teamOnCreateScript and teamGenericScriptHook1 on a team
// that gained transport+infantry from the swap. Returns the new on-create
// name, or "" if the original on-create wasn't one we know how to wrap.
func rewireTeam(d *scbedit.Dict) string {
	original := d.GetString("teamOnCreateScript")
	var replacement string
	switch original {
	case originalGuardBase:
		replacement = scriptGuardBaseLoadWait
	case originalAttackHunt:
		replacement = scriptAttackHuntLoadWait
	default:
		return ""
	}
	d.SetString("teamOnCreateScript", replacement)
	d.SetString("teamGenericScriptHook1", scriptPeriodicLoad)
	return replacement
}

// applyToTeam reads the seven unit slots from the dict, transforms them, and
// writes them back. Returns whether anything changed plus the before/after
// slot lists for reporting.
func applyToTeam(d *scbedit.Dict) (changed bool, before, after []unit) {
	before = make([]unit, 7)
	for i := 0; i < 7; i++ {
		before[i] = unit{
			Type: d.GetString(slotKey("teamUnitType", i+1)),
			Min:  d.GetInt(slotKey("teamUnitMinCount", i+1)),
			Max:  d.GetInt(slotKey("teamUnitMaxCount", i+1)),
		}
	}
	after = transform(before)
	if equalNonEmpty(before, after) {
		return false, before, after
	}
	if len(after) > 7 {
		log.Fatalf("transform overflowed 7 slots (got %d)", len(after))
	}
	for i := 0; i < 7; i++ {
		typeKey := slotKey("teamUnitType", i+1)
		minKey := slotKey("teamUnitMinCount", i+1)
		maxKey := slotKey("teamUnitMaxCount", i+1)
		if i < len(after) {
			d.SetString(typeKey, after[i].Type)
			d.SetInt(minKey, after[i].Min)
			d.SetInt(maxKey, after[i].Max)
		} else {
			// Slot unused. Leave the original type string alone (some vanilla
			// teams leave a stale type with count=0 in unused slots; we mimic
			// that). Just zero the counts so the engine skips the slot.
			d.SetInt(minKey, 0)
			d.SetInt(maxKey, 0)
		}
	}
	return true, before, after
}

func slotKey(prefix string, n int) string { return fmt.Sprintf("%s%d", prefix, n) }

func equalNonEmpty(a, b []unit) bool {
	na := compact(a)
	nb := compact(b)
	if len(na) != len(nb) {
		return false
	}
	for i := range na {
		if na[i] != nb[i] {
			return false
		}
	}
	return true
}

func compact(u []unit) []unit {
	out := make([]unit, 0, len(u))
	for _, x := range u {
		if !x.empty() {
			out = append(out, x)
		}
	}
	return out
}

func fmtUnits(u []unit) string {
	parts := []string{}
	for _, x := range u {
		if x.empty() {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s(%d-%d)", x.Type, x.Min, x.Max))
	}
	return strings.Join(parts, ", ")
}

func main() {
	in := flag.String("i", "", "input .scb path")
	out := flag.String("o", "", "output .scb path")
	flag.Parse()
	if *in == "" || *out == "" {
		log.Fatalf("usage: mod_usa_hard_swap -i <in.scb> -o <out.scb>")
	}

	data, err := os.ReadFile(*in)
	if err != nil {
		log.Fatalf("read %s: %v", *in, err)
	}
	f, err := scbedit.Parse(data)
	if err != nil {
		log.Fatalf("parse: %v", err)
	}

	tb := f.Teams()
	if tb == nil {
		log.Fatal("no ScriptTeams chunk")
	}

	candidates := 0
	modified := 0
	rewired := 0
	for _, td := range tb.Teams {
		if td.GetString("teamOwner") != usaOwner {
			continue
		}
		if !hardCombatConditions[td.GetString("teamProductionCondition")] {
			continue
		}
		candidates++
		changed, before, after := applyToTeam(td)
		name := td.GetString("teamName")
		if !changed {
			fmt.Printf("SKIP  %s   %s\n", name, fmtUnits(before))
			continue
		}
		modified++
		fmt.Printf("MOD   %s\n        before: %s\n        after:  %s\n", name, fmtUnits(before), fmtUnits(after))
		if gainedTransport(after) {
			if newOnCreate := rewireTeam(td); newOnCreate != "" {
				rewired++
				fmt.Printf("        oncreate -> %q + hook1 -> %q\n", newOnCreate, scriptPeriodicLoad)
			}
		}
	}
	fmt.Printf("\nCandidates: %d   Modified: %d   Rewired: %d\n", candidates, modified, rewired)

	// Add the new helper scripts to SkirmishAmerica's ScriptList. They reference
	// internal action names so EnsureSymbols below registers anything missing.
	if rewired > 0 {
		listChunk := f.PlayerScriptListByName(usaOwner)
		if listChunk == nil {
			log.Fatalf("no ScriptList for player %q", usaOwner)
		}
		listBody, ok := listChunk.Body.(*scbedit.NestedBody)
		if !ok {
			log.Fatalf("ScriptList body is %T, want *NestedBody", listChunk.Body)
		}
		listBody.AppendChunk(buildGuardBaseLoadWait(f.Symbols))
		listBody.AppendChunk(buildAttackHuntLoadWait(f.Symbols))
		listBody.AppendChunk(buildPeriodicLoad(f.Symbols))
		fmt.Printf("Added 3 scripts to %s ScriptList\n", usaOwner)
	}

	f.EnsureSymbols()
	out2, err := f.Bytes()
	if err != nil {
		log.Fatalf("serialize: %v", err)
	}
	if err := os.WriteFile(*out, out2, 0644); err != nil {
		log.Fatalf("write %s: %v", *out, err)
	}
	if _, err := scbedit.Parse(out2); err != nil {
		log.Fatalf("re-parse failed (mutation broke the file): %v", err)
	}
	fmt.Printf("wrote %s (%d bytes)\n", *out, len(out2))
}
