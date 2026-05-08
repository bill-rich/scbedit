package scbedit

// TacticalAI helper builders. None of these are USA- or faction-specific.
// They produce script and condition chunks any mod can drop into any
// faction's ScriptList to gate teams or scripts on whether <This Player> is
// a Tactical AI.
//
// The mechanism: a one-shot setup script (NewInitTAIFlagScript) runs once
// per player on the first frame. Its condition is PLAYER_IS_TACTICAL_AI;
// the true / false action branches set the script flag FlagIsTacticalAI to
// 1 / 0 respectively. Every other script can then gate cheaply on
// FLAG FlagIsTacticalAI=1 (TAI-only) or FLAG FlagIsTacticalAI=0 (non-TAI)
// without re-invoking the engine API on every production tick.
//
// Per-player scoping comes from the engine's script-name qualifier: at AI
// init, each player's ScriptList is duplicated and every SCRIPT / FLAG /
// COUNTER name in it has the player's m_mpStartIndex appended (see
// Parameter::qualify in engine source). FlagIsTacticalAI therefore expands
// to "_IS_TAI<startIndex>" per player, so factions / players never share
// state by accident.

// FlagIsTacticalAI is the canonical flag name used by NewInitTAIFlagScript
// and the convenience condition builders below.
const FlagIsTacticalAI = "_IS_TAI"

// InitTAIFlagScriptName is the canonical setup-script name. Reusing the
// same name across factions is safe because of per-player qualification.
const InitTAIFlagScriptName = "Init TAI Flag"

// Engine ids referenced by these builders. Hardcoded from observed vanilla
// usage; the engine rebinds Conditions and ScriptActions by NameKey on
// load (Scripts.cpp:1660-1684, 2418-2442) so int=0 also works, but using
// the right id avoids a debug-log warning.
const (
	actSetFlagID int32 = 1 // SET_FLAG(FLAG, BOOLEAN)
	condFlagID   int32 = 2 // FLAG(FLAG, BOOLEAN)

	paramFLAGType    int32 = 5
	paramBOOLEANType int32 = 8
	paramSIDEType    int32 = 11
)

const thisPlayerToken = "<This Player>"

// NewInitTAIFlagScript returns a one-shot setup script. Add it to any
// faction's ScriptList to enable per-team TAI gating in that faction:
//
//   listBody := f.PlayerScriptListByName("SkirmishWhatever").Body.(*scbedit.NestedBody)
//   listBody.AppendChunk(scbedit.NewInitTAIFlagScript(f.Symbols))
//
// On the first eligible frame for that AI, the script's PLAYER_IS_TACTICAL_AI
// condition is evaluated. The true-action sets FlagIsTacticalAI=true; the
// false-action sets it to false. The script then disables itself.
func NewInitTAIFlagScript(syms *SymbolTable) *Chunk {
	c := NewScript(InitTAIFlagScriptName)
	sb := c.Body.(*ScriptBody)
	sb.Subroutine = false
	sb.OneShot = true
	or := sb.AddOrCondition()
	or.AddCondition(syms, CondPlayerIsTacticalAI, NamePlayerIsTacticalAI,
		StringParam(paramSIDEType, thisPlayerToken))
	sb.AddAction(syms, actSetFlagID, "SET_FLAG",
		StringParam(paramFLAGType, FlagIsTacticalAI),
		IntParam(paramBOOLEANType, 1))
	sb.AddActionFalse(syms, actSetFlagID, "SET_FLAG",
		StringParam(paramFLAGType, FlagIsTacticalAI),
		IntParam(paramBOOLEANType, 0))
	return c
}

// NewFlagCondition builds a `FLAG <flagName>=<value>` Condition chunk
// suitable for appending to an OrCondition's AND-list (or for use in
// hand-built scripts). Generic — not TAI-specific.
func NewFlagCondition(syms *SymbolTable, flagName string, value bool) *Chunk {
	intVal := int32(0)
	if value {
		intVal = 1
	}
	return &Chunk{
		Label:   "Condition",
		Version: 4,
		Body: &ConditionBody{
			Type:      condFlagID,
			NameSymID: syms.EnsureSymbol("FLAG"),
			Params: []Parameter{
				StringParam(paramFLAGType, flagName),
				IntParam(paramBOOLEANType, intVal),
			},
		},
	}
}

// NewIsTAICondition is shorthand for NewFlagCondition(syms, FlagIsTacticalAI, true).
// Use it to gate a script or team on "this AI player is a Tactical AI".
func NewIsTAICondition(syms *SymbolTable) *Chunk {
	return NewFlagCondition(syms, FlagIsTacticalAI, true)
}

// NewIsNotTAICondition is shorthand for
// NewFlagCondition(syms, FlagIsTacticalAI, false). Use it to gate a script
// or team on "this AI player is NOT a Tactical AI".
func NewIsNotTAICondition(syms *SymbolTable) *Chunk {
	return NewFlagCondition(syms, FlagIsTacticalAI, false)
}
