package scbedit

// Engine condition / action / parameter IDs that scbedit users may want to
// reference by name. The engine rebinds Condition / ScriptAction chunks by
// NameKey on load, so int=0 + the correct internal_name also works — but
// having a typed constant is nicer than a magic number in a mod.
//
// Only constants we use directly are listed here. The complete enumerations
// are in the engine source under
// GeneralsMD/Code/GameEngine/Include/GameLogic/Scripts.h.
//
// Fork notes:
//   GeneralsZulu adds PLAYER_IS_TACTICAL_AI (id 109) on top of the vanilla
//   ConditionType enum. Existing ids 0..108 are unchanged from vanilla.

// Condition::ConditionType
const (
	CondPlayerIsTacticalAI int32 = 109 // fork-only (GeneralsZulu)
)

// Internal-name strings (NameKey values) for the same primitives.
const (
	NamePlayerIsTacticalAI = "PLAYER_IS_TACTICAL_AI"
)
