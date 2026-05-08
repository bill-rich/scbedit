// mod_usa_hard_tai applies the Hard-USA combat-team unit swap from
// mod_usa_hard_swap, but ONLY when the AI player is a Tactical AI; vanilla
// Brutal AI plays unchanged.
//
// Strict-replacement design (rather than additive). Uses the generic
// scbedit TAI helpers (scbedit.FlagIsTacticalAI, scbedit.NewInitTAIFlagScript,
// scbedit.NewIsTAICondition, scbedit.NewIsNotTAICondition) so the same
// pattern can be applied to any faction's ScriptList.
//
//   1. The faction-agnostic setup script (scbedit.NewInitTAIFlagScript)
//      runs once on the first frame. Its true / false action branches set
//      the FLAG scbedit.FlagIsTacticalAI ("_IS_TAI") to 1 / 0 respectively.
//
//   2. For each vanilla Hard wave-condition script that gates a team we'll
//      clone (the 5 _USA_*_WAVE_H scripts), an extra Condition
//      `FLAG _IS_TAI=false` is appended to its first OrCondition's AND-list.
//      Vanilla teams now only fire when NOT TacticalAI.
//
//   3. A new TAI variant of each modified wave-condition script is created
//      (`<original>_TAI`) with the same AND-conditions plus
//      `FLAG _IS_TAI=true`. Tactical-AI teams fire only when TAI.
//
//   4. Every vanilla team that referenced an affected wave condition (28
//      Hard combat teams: 11 swap-eligible plus 17 non-swap) gets a "(TAI)"
//      clone. Clones point at the TAI condition. Swap-eligible clones get
//      the unit swap + an on-create wrapper that runs LOAD+GUARD/HUNT in
//      a SEQUENTIAL body. Non-swap clones are verbatim copies (just the
//      production-condition redirect) so TacticalAI keeps the full Hard
//      ladder (artillery, Burton, Aurora, Comanche guards, etc.).
//
//   5. The on-create wrapper for swap-eligible teams calls
//      TEAM_EXECUTE_SEQUENTIAL_SCRIPT against a sequential body whose
//      first action is TEAM_LOAD_TRANSPORTS and whose next action is
//      TEAM_GUARD_AREA / TEAM_HUNT. Sequential mode advances one
//      instruction per frame and waits for the team to be idle before
//      moving on, so MissileDefenders actually finish boarding their
//      Humvees before the team marches off (vanilla pattern, see e.g.
//      "USA Attack Sequence Center" -> "USA Attack Enemy Base Center").
//
// Fire Base teams (USA H Fire Base Units 1/2) are left untouched: their
// production conditions are not affected and the teams have no swap-
// eligible units, so they simply continue to fire for both Brutal AI and
// TacticalAI as vanilla.
//
// Swap rules (identical to mod_usa_hard_swap):
//
//   each AmericaTankCrusader      -> 1 AmericaVehicleHumvee + 2 MDs
//   each AmericaTankPaladin       -> 1 AmericaVehicleHumvee + 3 MDs,
//                                    plus 1 AmericaVehicleMedic per team that contained Paladins
//   each AmericaTankMicrowave     -> 1 AmericaVehicleHumvee + 3 MDs
//   each AmericaJetStealthFighter -> 1 AmericaJetRaptor
//
// Existing Humvees and MissileDefenders in the team are merged into the
// new totals.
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

	// Engine ids referenced by the on-create / sequential helper scripts.
	// The generic FLAG / SET_FLAG / PLAYER_IS_TACTICAL_AI ids live in
	// scbedit/tai.go.
	actLoadTransports         int32 = 51  // TEAM_LOAD_TRANSPORTS(TEAM)
	actHunt                   int32 = 60  // TEAM_HUNT(TEAM)
	actExecuteSequential      int32 = 190 // TEAM_EXECUTE_SEQUENTIAL_SCRIPT(TEAM, SCRIPT)
	actIdleForFramecount      int32 = 196 // TEAM_IDLE_FOR_FRAMECOUNT(TEAM, INT)
	actGuardArea              int32 = 204 // TEAM_GUARD_AREA(TEAM, TRIGGER_AREA)
	actFollowApproachPath     int32 = 245 // SKIRMISH_FOLLOW_APPROACH_PATH(TEAM, SKIRMISH_WAYPOINT_PATH, BOOLEAN)
	actMoveToApproachPath     int32 = 249 // SKIRMISH_MOVE_TO_APPROACH_PATH(TEAM, SKIRMISH_WAYPOINT_PATH)

	paramINT                int32 = 0
	paramSCRIPT             int32 = 2
	paramTEAM               int32 = 3
	paramBOOLEAN            int32 = 8
	paramTRIGGERAREA        int32 = 9
	paramSKIRMISHWAYPOINT   int32 = 42

	// Number of frames to idle after the post-arrival LOAD on the approach
	// path. ~3-4s at 30 LOGICFRAMES_PER_SECOND. Long enough for stragglers
	// to finish the aiEnter walk before the team launches into HUNT.
	approachLoadIdleFrames int32 = 120

	scriptOnCreateGuardWait   = "USA Guard Base + Load Wait (TAI)"
	scriptOnCreateHuntWait    = "USA Attack Hunt + Load Wait (TAI)"
	scriptSequentialLoadGuard = "USA Load And Guard (TAI)"
	scriptSequentialLoadHunt  = "USA Load And Hunt (TAI)"

	originalGuardBase  = "USA Guard Base"
	originalAttackHunt = "USA Attack Hunt"

	innerPerimeter = "[Skirmish]MyInnerPerimeter"
	thisTeamToken  = "<This Team>"

	taiSuffixCondition    = "_TAI"
	notTaiSuffixCondition = "_NOT_TAI"
	taiSuffixTeamName     = " (TAI)"
)

// affectedWaveConditions are the vanilla wave-condition scripts that gate
// at least one swap-eligible Hard combat team. We modify each of these and
// produce a TAI clone for each.
var affectedWaveConditions = map[string]bool{
	"_USA_1ST_WAVE_H": true,
	"_USA_2ND_WAVE_H": true,
	"_USA_3RD_WAVE_H": true,
	"_USA_4TH_WAVE_H": true,
	"_USA_5TH_WAVE_H": true,
}

// -------- swap logic (identical to mod_usa_hard_swap) -----------------------

type unit struct {
	Type string
	Min  int32
	Max  int32
}

func (u unit) empty() bool { return u.Type == "" || u.Type == noneSlot || u.Max == 0 }

func transform(in []unit) (out []unit, swapped bool) {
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
	var hadPaladin bool
	for _, u := range in {
		if u.empty() {
			continue
		}
		switch u.Type {
		case usaCrusader:
			swapped = true
			addPreserved(usaHumvee, u.Min, u.Max)
			addPreserved(usaMD, 2*u.Min, 2*u.Max)
		case usaPaladin:
			swapped = true
			hadPaladin = true
			addPreserved(usaHumvee, u.Min, u.Max)
			addPreserved(usaMD, 3*u.Min, 3*u.Max)
		case usaMicrowave:
			swapped = true
			addPreserved(usaHumvee, u.Min, u.Max)
			addPreserved(usaMD, 3*u.Min, 3*u.Max)
		case usaStealth:
			swapped = true
			addPreserved(usaRaptor, u.Min, u.Max)
		default:
			addPreserved(u.Type, u.Min, u.Max)
		}
	}
	if hadPaladin {
		addPreserved(usaMedic, 1, 1)
	}
	out = make([]unit, 0, len(preservedOrder))
	for _, t := range preservedOrder {
		out = append(out, *preserved[t])
	}
	return out, swapped
}

func gainedTransport(after []unit) bool {
	var hasHumvee, hasMD bool
	for _, u := range after {
		if u.empty() {
			continue
		}
		if u.Type == usaHumvee && u.Max > 0 {
			hasHumvee = true
		}
		if u.Type == usaMD && u.Max > 0 {
			hasMD = true
		}
	}
	return hasHumvee && hasMD
}

func readUnits(d *scbedit.Dict) []unit {
	out := make([]unit, 7)
	for i := 0; i < 7; i++ {
		out[i] = unit{
			Type: d.GetString(slotKey("teamUnitType", i+1)),
			Min:  d.GetInt(slotKey("teamUnitMinCount", i+1)),
			Max:  d.GetInt(slotKey("teamUnitMaxCount", i+1)),
		}
	}
	return out
}

func writeUnits(d *scbedit.Dict, slots []unit) {
	if len(slots) > 7 {
		log.Fatalf("too many slots: %d", len(slots))
	}
	for i := 0; i < 7; i++ {
		minKey := slotKey("teamUnitMinCount", i+1)
		maxKey := slotKey("teamUnitMaxCount", i+1)
		typeKey := slotKey("teamUnitType", i+1)
		if i < len(slots) {
			d.SetString(typeKey, slots[i].Type)
			d.SetInt(minKey, slots[i].Min)
			d.SetInt(maxKey, slots[i].Max)
		} else {
			d.SetInt(minKey, 0)
			d.SetInt(maxKey, 0)
		}
	}
}

func slotKey(prefix string, n int) string { return fmt.Sprintf("%s%d", prefix, n) }

// -------- dict cloning --------------------------------------------------

func cloneDict(orig *scbedit.Dict) *scbedit.Dict {
	out := &scbedit.Dict{Pairs: make([]*scbedit.DictPair, 0, len(orig.Pairs))}
	for _, p := range orig.Pairs {
		c := *p
		out.Pairs = append(out.Pairs, &c)
	}
	return out
}

// -------- script construction helpers -----------------------------------

// cloneWaveConditionWithFlag emits "<orig.Name><suffix>": deep-copies the
// original's OrConditions and AND'd-in a freshly-built extra condition
// (from extraCondFactory) into each AND-block. Used to produce both
// <name>_TAI (FLAG _IS_TAI=true) and <name>_NOT_TAI (FLAG _IS_TAI=false)
// variants of a vanilla wave-condition script without modifying the
// original (so non-swap teams pointing at the vanilla script continue to
// fire unchanged for both BAI and TAI). extraCondFactory must return a
// fresh Chunk each call so two OrConditions can't end up sharing the same
// pointer.
func cloneWaveConditionWithFlag(orig *scbedit.Chunk, suffix string, extraCondFactory func() *scbedit.Chunk) *scbedit.Chunk {
	origBody := orig.Body.(*scbedit.ScriptBody)
	c := scbedit.NewScript(origBody.Name + suffix)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.Easy = origBody.Easy
	sb.Normal = origBody.Normal
	sb.Hard = origBody.Hard

	for _, child := range origBody.Children {
		if child.Label != "OrCondition" {
			continue
		}
		origOr, ok := child.Body.(*scbedit.NestedBody)
		if !ok {
			continue
		}
		newOr := sb.AddOrCondition()
		for _, condChunk := range origOr.Children {
			cb, ok := condChunk.Body.(*scbedit.ConditionBody)
			if !ok {
				continue
			}
			paramsCopy := make([]scbedit.Parameter, len(cb.Params))
			copy(paramsCopy, cb.Params)
			newOr.Children = append(newOr.Children, &scbedit.Chunk{
				Label:   "Condition",
				Version: 4,
				Body: &scbedit.ConditionBody{
					Type:      cb.Type,
					NameSymID: cb.NameSymID,
					Params:    paramsCopy,
				},
			})
		}
		newOr.Children = append(newOr.Children, extraCondFactory())
	}
	return c
}

// On-create wrappers: a single TEAM_EXECUTE_SEQUENTIAL_SCRIPT call. The
// engine then ticks the named sequential body one instruction per frame
// (waiting for team-idle between actions), giving the LOAD step time to
// finish before GUARD/HUNT moves the team.

func buildGuardBaseLoadWait(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptOnCreateGuardWait)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actExecuteSequential, "TEAM_EXECUTE_SEQUENTIAL_SCRIPT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramSCRIPT, scriptSequentialLoadGuard))
	return c
}

func buildAttackHuntLoadWait(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptOnCreateHuntWait)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actExecuteSequential, "TEAM_EXECUTE_SEQUENTIAL_SCRIPT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramSCRIPT, scriptSequentialLoadHunt))
	return c
}

// Sequential bodies: LOAD + behaviour. After each action the engine sets
// framesToWait=-1, which advances when the team's AIGroup reports idle —
// i.e. all infantry have either boarded their Humvee or given up — so the
// GUARD/HUNT only fires once loading has settled.

func buildSequentialLoadGuard(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptSequentialLoadGuard)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	sb.AddAction(syms, actGuardArea, "TEAM_GUARD_AREA",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramTRIGGERAREA, innerPerimeter))
	return c
}

func buildSequentialLoadHunt(syms *scbedit.SymbolTable) *scbedit.Chunk {
	c := scbedit.NewScript(scriptSequentialLoadHunt)
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	sb.AddAction(syms, actHunt, "TEAM_HUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	return c
}

// taiAttackBodyName / taiAttackHookName produce the per-direction TAI
// counterparts of vanilla's "USA Attack Enemy Base <dir>" / "USA Attack
// Sequence <dir>" pairs, where dir is "Center" / "Flank" / "Back".
func taiAttackBodyName(dir string) string { return "USA TAI Attack Enemy Base " + dir }
func taiAttackHookName(dir string) string { return "USA TAI Attack Sequence " + dir }

// attackHookDirections lists the three vanilla approach-path directions and
// is the iteration source for building the TAI hook + body pair-set.
var attackHookDirections = []string{"Center", "Flank", "Back"}

// taiAttackHookFor maps a vanilla "USA Attack Sequence <dir>" hook value to
// its TAI variant. Returns (TAI name, true) for any of the three direction
// hooks; returns (orig, false) for any other value (so the caller knows
// not to redirect).
func taiAttackHookFor(orig string) (string, bool) {
	for _, dir := range attackHookDirections {
		if orig == "USA Attack Sequence "+dir {
			return taiAttackHookName(dir), true
		}
	}
	return orig, false
}

// buildTaiAttackEnemyBase creates the sequential body the team executes
// once its attack hook fires. Reordered vs vanilla "USA Attack Enemy Base
// <dir>": MOVE first so passengers and transport are stationary at the
// approach path waypoint, THEN re-LOAD any stragglers, hold the team
// idle for a few seconds so aiEnter can complete (sequential mode would
// otherwise advance as soon as the freshly-loaded units are off the
// member list, but TEAM_IDLE_FOR_FRAMECOUNT pins the team for an
// explicit framecount), then FOLLOW + HUNT.
func buildTaiAttackEnemyBase(syms *scbedit.SymbolTable, dir string) *scbedit.Chunk {
	c := scbedit.NewScript(taiAttackBodyName(dir))
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.AddOrCondition()
	sb.AddAction(syms, actMoveToApproachPath, "SKIRMISH_MOVE_TO_APPROACH_PATH",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramSKIRMISHWAYPOINT, dir))
	sb.AddAction(syms, actLoadTransports, "TEAM_LOAD_TRANSPORTS",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	sb.AddAction(syms, actIdleForFramecount, "TEAM_IDLE_FOR_FRAMECOUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.IntParam(paramINT, approachLoadIdleFrames))
	sb.AddAction(syms, actFollowApproachPath, "SKIRMISH_FOLLOW_APPROACH_PATH",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramSKIRMISHWAYPOINT, dir),
		scbedit.IntParam(paramBOOLEAN, 1))
	sb.AddAction(syms, actHunt, "TEAM_HUNT",
		scbedit.StringParam(paramTEAM, thisTeamToken))
	return c
}

// cloneAttackSequenceForTAI deep-copies vanilla "USA Attack Sequence <dir>"
// (preserving its OrCondition trigger -- _LAUNCH_ATTACK flag plus team-at-
// outer-perimeter), but redirects its TEAM_EXECUTE_SEQUENTIAL_SCRIPT
// action to call our reordered TAI body instead of the vanilla one.
func cloneAttackSequenceForTAI(orig *scbedit.Chunk, syms *scbedit.SymbolTable, dir string) *scbedit.Chunk {
	origBody := orig.Body.(*scbedit.ScriptBody)
	c := scbedit.NewScript(taiAttackHookName(dir))
	sb := c.Body.(*scbedit.ScriptBody)
	sb.Subroutine = true
	sb.Easy = origBody.Easy
	sb.Normal = origBody.Normal
	sb.Hard = origBody.Hard

	for _, child := range origBody.Children {
		if child.Label != "OrCondition" {
			continue
		}
		origOr, ok := child.Body.(*scbedit.NestedBody)
		if !ok {
			continue
		}
		newOr := sb.AddOrCondition()
		for _, condChunk := range origOr.Children {
			cb, ok := condChunk.Body.(*scbedit.ConditionBody)
			if !ok {
				continue
			}
			paramsCopy := make([]scbedit.Parameter, len(cb.Params))
			copy(paramsCopy, cb.Params)
			newOr.Children = append(newOr.Children, &scbedit.Chunk{
				Label:   "Condition",
				Version: 4,
				Body: &scbedit.ConditionBody{
					Type:      cb.Type,
					NameSymID: cb.NameSymID,
					Params:    paramsCopy,
				},
			})
		}
	}

	sb.AddAction(syms, actExecuteSequential, "TEAM_EXECUTE_SEQUENTIAL_SCRIPT",
		scbedit.StringParam(paramTEAM, thisTeamToken),
		scbedit.StringParam(paramSCRIPT, taiAttackBodyName(dir)))
	return c
}

// -------- script-list helpers -------------------------------------------

func usaScriptList(f *scbedit.File) *scbedit.NestedBody {
	listChunk := f.PlayerScriptListByName(usaOwner)
	if listChunk == nil {
		log.Fatalf("no ScriptList for player %q", usaOwner)
	}
	body, ok := listChunk.Body.(*scbedit.NestedBody)
	if !ok {
		log.Fatalf("%s ScriptList body is %T, want *NestedBody", usaOwner, listChunk.Body)
	}
	return body
}

// -------- output helpers ------------------------------------------------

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

// -------- main ----------------------------------------------------------

func main() {
	in := flag.String("i", "", "input .scb path (vanilla SkirmishScripts.scb)")
	out := flag.String("o", "", "output .scb path")
	flag.Parse()
	if *in == "" || *out == "" {
		log.Fatalf("usage: mod_usa_hard_tai -i <stock.scb> -o <out.scb>")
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
	listBody := usaScriptList(f)

	// 1) Clone two variants of every affected vanilla wave-condition script:
	//      <name>_TAI      = original conditions AND FLAG _IS_TAI=true
	//      <name>_NOT_TAI  = original conditions AND FLAG _IS_TAI=false
	//    The vanilla scripts themselves are NOT modified. Non-swap teams
	//    using the vanilla script keep firing for both BAI and TAI; only
	//    swap-eligible teams get redirected to the gated variants below.
	taiCondName := func(orig string) string { return orig + taiSuffixCondition }
	notTaiCondName := func(orig string) string { return orig + notTaiSuffixCondition }
	addedTaiConds := 0
	addedNotTaiConds := 0
	for cond := range affectedWaveConditions {
		orig := listBody.FindScript(cond)
		if orig == nil {
			log.Fatalf("vanilla script %q not found in %s ScriptList", cond, usaOwner)
		}
		listBody.AppendChunk(cloneWaveConditionWithFlag(orig, taiSuffixCondition,
			func() *scbedit.Chunk { return scbedit.NewIsTAICondition(f.Symbols) }))
		addedTaiConds++
		listBody.AppendChunk(cloneWaveConditionWithFlag(orig, notTaiSuffixCondition,
			func() *scbedit.Chunk { return scbedit.NewIsNotTAICondition(f.Symbols) }))
		addedNotTaiConds++
		fmt.Printf("CLONED COND        %s -> {%s, %s}\n", cond, taiCondName(cond), notTaiCondName(cond))
	}

	// 2) Walk every team using an affected wave condition. Only the
	//    swap-eligible ones get processed: the original team is redirected
	//    to <wave>_NOT_TAI (so TAI doesn't build the original composition),
	//    and a (TAI) clone is added pointing at <wave>_TAI with the swap
	//    applied. Non-swap teams stay completely untouched and continue to
	//    fire for both BAI and TAI via the unmodified vanilla wave script.
	addedTeams := 0
	rewired := 0
	skippedVerbatim := 0
	for _, td := range tb.Teams {
		if td.GetString("teamOwner") != usaOwner {
			continue
		}
		origCond := td.GetString("teamProductionCondition")
		if !affectedWaveConditions[origCond] {
			continue
		}

		origUnits := readUnits(td)
		swapped, didSwap := transform(origUnits)
		if !didSwap {
			skippedVerbatim++
			continue
		}

		// Redirect the original (vanilla-composition) team's production
		// condition to the NOT_TAI variant so it only fires for non-TAI.
		origName := td.GetString("teamName")
		td.SetString("teamProductionCondition", notTaiCondName(origCond))

		// Add a (TAI) clone with the swap composition + TAI condition.
		clone := cloneDict(td)
		clone.SetString("teamName", origName+taiSuffixTeamName)
		clone.SetString("teamProductionCondition", taiCondName(origCond))
		writeUnits(clone, swapped)
		if gainedTransport(swapped) {
			origOnCreate := td.GetString("teamOnCreateScript")
			switch origOnCreate {
			case originalGuardBase:
				clone.SetString("teamOnCreateScript", scriptOnCreateGuardWait)
			case originalAttackHunt:
				clone.SetString("teamOnCreateScript", scriptOnCreateHuntWait)
			}
			// Redirect the team's attack-sequence hook to a TAI variant
			// whose body does MOVE -> LOAD -> IDLE -> FOLLOW -> HUNT, so
			// stragglers get a re-load attempt while the team is stationary
			// at the approach-path waypoint. Other hook values (e.g. the
			// invasion-alert hook on Combat Zone teams) are left alone
			// because they don't drive an approach-path attack.
			if redirected, ok := taiAttackHookFor(td.GetString("teamGenericScriptHook0")); ok {
				clone.SetString("teamGenericScriptHook0", redirected)
			}
			rewired++
		}

		tb.Teams = append(tb.Teams, clone)
		addedTeams++
		fmt.Printf("REDIRECT+CLONE  %s\n        orig now gated on %s, clone gated on %s\n        before: %s\n        after:  %s\n",
			origName, notTaiCondName(origCond), taiCondName(origCond), fmtUnits(origUnits), fmtUnits(swapped))
	}

	// 4) Helper scripts: setup (faction-agnostic, from scbedit lib) +
	//    on-create wrappers + sequential bodies (LOAD+GUARD/HUNT) +
	//    per-direction TAI attack-sequence hook + body pairs (the
	//    MOVE -> LOAD -> IDLE -> FOLLOW -> HUNT post-arrival re-load).
	listBody.AppendChunk(scbedit.NewInitTAIFlagScript(f.Symbols))
	listBody.AppendChunk(buildGuardBaseLoadWait(f.Symbols))
	listBody.AppendChunk(buildAttackHuntLoadWait(f.Symbols))
	listBody.AppendChunk(buildSequentialLoadGuard(f.Symbols))
	listBody.AppendChunk(buildSequentialLoadHunt(f.Symbols))
	for _, dir := range attackHookDirections {
		origHook := listBody.FindScript("USA Attack Sequence " + dir)
		if origHook == nil {
			log.Fatalf("vanilla script %q not found in %s ScriptList", "USA Attack Sequence "+dir, usaOwner)
		}
		listBody.AppendChunk(cloneAttackSequenceForTAI(origHook, f.Symbols, dir))
		listBody.AppendChunk(buildTaiAttackEnemyBase(f.Symbols, dir))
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
		log.Fatalf("re-parse failed: %v", err)
	}

	fmt.Printf("\nTAI cond clones: %d   NOT_TAI cond clones: %d   Cloned/redirected teams: %d   Skipped verbatim: %d   Rewired (on-create): %d\n",
		addedTaiConds, addedNotTaiConds, addedTeams, skippedVerbatim, rewired)
	fmt.Printf("Wrote %s (%d bytes)\n", *out, len(out2))
}
