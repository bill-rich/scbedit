# SCB language reference (catalog)

Authoritative catalog of the conditions, actions, parameter types, team-template fields,
special tokens, and SCB chunk types used inside Generals Zero Hour `.scb` files. Generated
from `GeneralsMD/Code/GameEngine` source.

## Usage by an LLM

When authoring or interpreting SCB content:

1. Look up primitives by `name` (the `internal_name` field is the canonical string used as
   the NameKey on disk).
2. Trust the `behavior` field over UI labels or intuition. Engine implementations frequently
   diverge from their UI strings (see the most common case: `SKIRMISH_PLAYER_FACTION` compares
   against `Player::getSide()`, not against the FactionFoo template name).
3. `untested_label: true` means EA never used this in vanilla data; behavior is
   plausible-but-unverified.
4. `obsolete: true` means there is no engine handler — the primitive evaluates to false
   (conditions) or does nothing (actions).
5. The `int` enum value can be `0` and the engine will rebind by name on load, AS LONG AS
   the `internal_name` matches a real primitive. Misspelled names load as NO_OP / CONDITION_FALSE
   with only a debug warning.
6. `params` reference `ParameterType` enum entries (see Parameter types section).
7. Special tokens (e.g. `<This Player's Enemy>`) belong in string-typed parameters of the
   right semantic type (SIDE, TEAM). See Special tokens section.

## Cross-cutting facts

- File format: chunked binary, magic `CkMp`. Chunk hierarchy: `PlayerScriptsList` →
  `ScriptList` (one per player slot, positionally aligned with `ScriptsPlayers`) → `Script` /
  `ScriptGroup` → (`OrCondition` → `Condition`)+ ; `ScriptAction` ; `ScriptActionFalse`.
- A `Script` is buildable as a team's `teamProductionCondition` if the script's `m_easy/m_normal/m_hard`
  flag matches the player's difficulty. If not found, the team is permanently disabled.
- Skirmish: at AI-player init, the engine duplicates the `ScriptList` matching the player's
  faction's `Side =` and appends the player's `m_mpStartIndex` to every script name. Cross-references
  inside the duplicated scripts (production conditions, on-create scripts, teamGenericScriptHookN)
  get the same suffix.
- Qualifier appended only for `SIDE`/`TEAM`/`SCRIPT`/`SCRIPT_SUBROUTINE`/`COUNTER`/`FLAG`
  parameter types. NOT for `OBJECT_TYPE`, `ATTACK_PRIORITY_SET`, `FACTION_NAME`, `WAYPOINT`,
  `TRIGGER_AREA`, etc. (so attack-priority-set names are global). `<This Team>` is preserved.
- Empty `OrCondition` chunks evaluate to true (no AND-terms means `andTerm` stays true).
- `COORD3D` parameter (id 16) has a unique wire format: 3 floats instead of int+real+string.
- `Parameter::ReadParameter` silently rewrites several strings (Fundamentalist→GLA, MISSILE→SMALL_MISSILE,
  deprecated capture-building upgrades, OBJECT_STATUS strings). A pure round-trip won't be
  byte-identical for files containing these.

## Authoring traps (engine-validated)

When generating SCB content, the most common silent failures:

1. **`SKIRMISH_PLAYER_FACTION` compares against `Player::getSide()`** (e.g. `"China"`, not
   `"FactionChina"`) despite the parameter being labeled `FACTION_NAME`. (`ScriptConditions.cpp:2194`)
2. **A team whose `teamOwner` is not present in the `ScriptsPlayers` chunk is silently
   dropped** at parse time. (`SidesList.cpp:460-477`)
3. **`teamProductionCondition` referencing a script that `findScriptByName` cannot resolve
   permanently disables the team** (`m_productionConditionAlwaysFalse=true`). Same for difficulty
   mismatches. (`Team.cpp:1171-1207`)
4. **Action / Condition chunks rebind by NameKey on load.** Type-id `0` + correct
   `internal_name` works; misspelled `internal_name` silently demotes to `NO_OP` /
   `CONDITION_FALSE` with only a debug warning.
5. **Team creation runs the production-condition's actions only if `teamExecutesActionsOnCreate=true`.**
   Otherwise wire on-spawn behavior via `teamOnCreateScript` and/or `teamGenericScriptHookN`.

## Team lifecycle (cookbook)

For a team to spawn and act:
1. The team's `teamOwner` must match a `playerName` in the `ScriptsPlayers` chunk.
2. The script named in `teamProductionCondition` must exist in the `ScriptList` for some
   player AND have the right difficulty flag set (easy/normal/hard) AND its conditions must
   evaluate true. The conditions execute with `m_currentPlayer` set to the team's controlling
   player.
3. The team's `teamProductionPriority` must be the highest among currently-eligible teams,
   or be tied at the highest with random selection picking it.
4. The AI must have an idle factory + sufficient money for the unit costs.
5. On spawn, behavior wiring fires in this order:
   - production-condition script's actions (if `teamExecutesActionsOnCreate=true`)
   - `teamOnCreateScript` (subroutine call with `<This Team>` set)
   - each non-empty `teamGenericScriptHookN` (registered for periodic execution)


## SCB chunk types

```yaml
- chunk: ScriptsPlayers
  body: "int  numDicts (only present in version >= 2)\nint  numNames\nrepeat numNames times:\n  AsciiString\
    \ playerName\n  Dict        sideDict      (only when numDicts != 0)\n"
  parser: ParsePlayersDataChunk  (Source/GameLogic/Map/SidesList.cpp:435)
  writer: <inline in skirmish-script writer; primary writer is in the World Builder save path>
  notes: 'Caps at MAX_PLAYER_COUNT entries; extras are silently skipped. Player names

    are stored into a static array static_readPlayerNames so the subsequent

    PlayerScriptsList reader can match scripts to player slots by index.

    '
  source: SidesList.cpp:435-452
- chunk: ScriptTeams
  body: 'Sequence of Dict entries (one per team), read until end-of-chunk via

    file.readDict() in a loop.

    '
  parser: ParseTeamsDataChunk  (Source/GameLogic/Map/SidesList.cpp:460)
  writer: SidesList::WriteSidesDataChunk's team loop (SidesList.cpp:372-376; emitted as part of the SidesList
    chunk, not a standalone ScriptTeams chunk in the main map; in skirmish .scb the same dict layout is
    used)
  notes: 'Each dict''s teamOwner is checked against findSkirmishSideInfo(player); if

    no matching side exists, the team dict is *silently dropped*. This is the

    primary failure mode where a skirmish team disappears: its owner doesn''t

    match any active skirmish side at parse time.

    '
  source: SidesList.cpp:460-477
- chunk: PlayerScriptsList
  body: 'Container chunk. Children are zero or more ScriptList chunks (one per

    player slot, in player-slot order).

    '
  parser: ScriptList::ParseScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:525)
  writer: ScriptList::WriteScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:574)
  notes: 'Reader uses a static buffer s_readLists[MAX_PLAYER_COUNT] indexed by the

    order the child ScriptList chunks appear; getReadScripts() drains it.

    SidesList correlates these by index against either the side list (full map)

    or the player-name array populated by ScriptsPlayers (skirmish .scb).

    '
  source: Scripts.cpp:525-548, Scripts.cpp:574-586
- chunk: ScriptList
  body: 'Container chunk. Child chunks are: ''Script'' (top-level scripts) and

    ''ScriptGroup'' (groups of scripts), in any order.

    '
  parser: ScriptList::ParseScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:611)
  writer: ScriptList::WriteScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:596)
  notes: 'A new ScriptList instance is created per ScriptList chunk; the index in

    pInfo->numLists determines which player slot the list belongs to.

    '
  source: Scripts.cpp:611-623, Scripts.cpp:596-601
- chunk: ScriptGroup
  body: 'AsciiString groupName

    byte        isGroupActive

    byte        isGroupSubroutine    (only present in K_SCRIPT_GROUP_DATA_VERSION_2)

    children:   zero or more ''Script'' child chunks

    '
  parser: ScriptGroup::ParseGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:877)
  writer: ScriptGroup::WriteGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:854)
  notes: 'Parser reads version-2 fields conditionally; older files lack

    isGroupSubroutine and default it to false (constructor default).

    Each parsed group is appended via ScriptList::addGroup(AT_END).

    '
  source: Scripts.cpp:854-892
- chunk: Script
  body: "AsciiString scriptName\nAsciiString comment\nAsciiString conditionComment\nAsciiString actionComment\n\
    byte        isActive\nbyte        isOneShot\nbyte        easy\nbyte        normal\nbyte        hard\n\
    byte        isSubroutine\nint         delayEvaluationSeconds\nchildren:   zero or more 'OrCondition'\
    \ child chunks (combined via OR)\n            zero or more 'ScriptAction' child chunks (run on TRUE)\n\
    \            zero or more 'ScriptActionFalse' child chunks (run on FALSE)\n"
  parser: Script::ParseScript  (Source/GameLogic/ScriptEngine/Scripts.cpp:1232) via Script::ParseScriptFromListDataChunk
    (top-level) or Script::ParseScriptFromGroupDataChunk (inside a ScriptGroup)
  writer: Script::WriteScriptDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1201)
  notes: 'The same Script chunk format is used both at the ScriptList top-level and

    inside a ScriptGroup; they are distinguished only by which parent registered

    the parser (ParseScriptFromListDataChunk vs ParseScriptFromGroupDataChunk).

    '
  source: Scripts.cpp:1201-1290
- chunk: OrCondition
  body: 'children: zero or more ''Condition'' child chunks (combined via AND)

    '
  parser: OrCondition::ParseOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1433)
  writer: OrCondition::WriteOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1414)
  notes: 'Each OrCondition chunk represents one disjunct of the script''s condition.

    Multiple OrCondition chunks at the Script level are OR''d together; the

    Conditions inside a single OrCondition are AND''d together (CNF inverted).

    The script is "true" if any one OrCondition is true.

    '
  source: Scripts.cpp:1414-1449
- chunk: Condition
  body: 'int      conditionType (Condition::ConditionType enum)

    NameKey  internalNameKey  (only present in K_SCRIPT_CONDITION_VERSION_4+)

    int      numParms

    repeat numParms: Parameter chunk-body  (NOT a sub-chunk; inline payload)

    '
  parser: Condition::ParseConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1654)
  writer: Condition::WriteConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1625)
  notes: 'On read, if the int conditionType doesn''t match the saved NameKey, the

    parser searches the ConditionTemplate table for the NameKey and rewrites

    the type. If neither matches, the condition is forced to CONDITION_FALSE

    with numParms=0. Pre-VERSION_2 condition files for certain types get an

    auto-injected SURFACES_ALLOWED=3 parameter (see ParameterChangesVer2 in

    ParseConditionDataChunk).

    Parameter wire format: each parameter is read inline by Parameter::ReadParameter.

    '
  source: Scripts.cpp:1625-1700
- chunk: ScriptAction
  body: 'int      actionType (ScriptAction::ScriptActionType enum)

    NameKey  internalNameKey  (only present in K_SCRIPT_ACTION_VERSION_2+)

    int      numParms

    repeat numParms: Parameter chunk-body  (inline)

    '
  parser: ScriptAction::ParseActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2587) calls into
    ScriptAction::ParseAction (Scripts.cpp:2411)
  writer: ScriptAction::WriteActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2381)
  notes: 'Same NameKey-rematch logic as Condition: actionType is rewritten if the

    NameKey doesn''t match the int value. Many "heal old files" fixups live in

    ParseAction (Scripts.cpp:2462-2568): default-injecting SIDE parameters for

    SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST, MAP_REVEAL_*, BOOLEAN for

    TEAM_FOLLOW_WAYPOINTS/SPEECH_PLAY/CAMERA_LOOK_TOWARD_WAYPOINT, AI_MOOD

    upgrades for NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE, REAL/PERCENT defaults

    for camera actions, etc. If the final numParms doesn''t match the

    ActionTemplate''s expected count, the action is forced to NO_OP with

    numParms=0.

    '
  source: Scripts.cpp:2381-2578, Scripts.cpp:2587-2609
- chunk: ScriptActionFalse
  body: 'Identical body to ScriptAction (int actionType, NameKey, int numParms,

    inline parameters).

    '
  parser: ScriptAction::ParseActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2648) shares
    ScriptAction::ParseAction (Scripts.cpp:2411)
  writer: ScriptAction::WriteActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2618)
  notes: 'Distinguished from ScriptAction only by the chunk *name* — the body

    format is identical. Parsed actions are appended to the script''s

    m_actionFalse list (run when the OrCondition list evaluates to false).

    The same heal-old-files fixups apply (because both go through ParseAction).

    '
  source: Scripts.cpp:2618-2665
```

## Special tokens

```yaml
- token: <This Player>
  resolves_to: 'The player owning the script that is currently executing

    (ScriptEngine::getCurrentPlayer()). For map scripts this is the side they

    were authored under; for skirmish-AI duplicated scripts this is the

    duplicated AI side.

    '
  param_types:
  - SIDE
  source: Scripts.h:42, ScriptEngine.cpp:5833
  gotchas:
  - Cached as a player-mask in the parameter's int slot on first resolution; the cache survives for the
    parameter's lifetime, so if getCurrentPlayer drifts (e.g. due to script reentry), the cached mask
    is stale until the parameter is reconstructed.
- token: <Local Player>
  resolves_to: 'ThePlayerList->getLocalPlayer() — the human player viewing the screen.

    In Generals Challenge contexts, the literal string ''ThePlayer'' is *also*

    interpreted as <Local Player> (per the comment about designers having

    referenced ThePlayer in challenge maps).

    '
  param_types:
  - SIDE
  source: Scripts.h:43, ScriptEngine.cpp:5829
  gotchas:
  - In non-Challenge contexts, 'ThePlayer' is treated as a literal player name (see findPlayerWithNameKey
    fall-through), not as Local Player.
- token: <This Player's Enemy>
  resolves_to: 'The current AI''s targeted enemy (Player::getCurrentEnemy()). If unset,

    falls back to the first PLAYER_HUMAN player in ThePlayerList that is *not*

    the dummy ''ThePlayer'' (in Generals Challenge contexts, the dummy is skipped).

    '
  param_types:
  - SIDE
  source: Scripts.h:48, ScriptEngine.cpp:5836, ScriptEngine.cpp:5800-5821
  gotchas:
  - Re-evaluated every call (no int-mask cache) because the AI's target enemy can change at runtime —
    see ScriptConditions.cpp:181.
  - Returns null with a DEBUG_CRASH('No enemy found') when there is no current player at all (rare, but
    happens during shutdown).
- token: ThePlayer
  resolves_to: 'String literal "ThePlayer". In Generals Challenge contexts, treated as

    <Local Player>. Otherwise resolved via the normal NAMEKEY path: a player

    named ''ThePlayer'' (used as a designer placeholder in some campaign maps).

    '
  param_types:
  - SIDE
  source: Scripts.h:45, ScriptEngine.cpp:5829, ScriptEngine.cpp:5808
  gotchas:
  - In Generals Challenge maps, ThePlayer becomes the dummy player slot; the enemy-resolution code (getSkirmishEnemyPlayer)
    explicitly skips this dummy when picking an enemy fallback.
- token: teamThePlayer
  resolves_to: 'Default team name for the ''ThePlayer'' player slot — i.e., the team named

    ''team'' + the player''s name. Not a runtime token but a convention used by

    SidesList::isPlayerDefaultTeam to detect player-default teams.

    '
  param_types:
  - TEAM
  source: Scripts.h:46, SidesList.cpp:566
  gotchas:
  - Pure naming convention — there is no special-case in getTeamNamed for this string.
- token: <This Team>
  resolves_to: 'The team the currently-executing script is running on (the calling Team).

    Resolved per-call via ScriptEngine::getTeamNamed.

    '
  param_types:
  - TEAM
  source: Scripts.h:36
  gotchas:
  - Parameter::qualify special-cases <This Team> and does *not* append the skirmish qualifier; all other
    team names get qualified for skirmish duplication.
- token: <Any Team>
  resolves_to: 'Wildcard meaning ''any team'' in conditions/actions that support it.

    Interpretation is per-condition; getTeamNamed itself does not return a

    sentinel for this string.

    '
  param_types:
  - TEAM
  source: Scripts.h:37
  gotchas:
  - Whether a particular condition honors <Any Team> is action-by-action; check the individual evaluator.
- token: <This Object>
  resolves_to: 'The object the currently-executing script is operating on (the unit

    parameter that triggered the script).

    '
  param_types:
  - UNIT
  source: Scripts.h:39
  gotchas: []
- token: <Any Object>
  resolves_to: 'Wildcard meaning ''any object'' in conditions/actions that support it.

    '
  param_types:
  - UNIT
  - OBJECT_TYPE
  source: Scripts.h:40
  gotchas: []
- token: Water Grid
  resolves_to: 'Sentinel string identifying the global water grid as a target/object

    (used by water-related actions and reveal/shroud helpers).

    '
  param_types:
  - TEXT_STRING
  - OBJECT_TYPE
  source: Scripts.h:50
  gotchas: []
- token: Center / Flank / Backdoor / Special
  resolves_to: 'Predefined skirmish waypoint *path* names. Each AI start position has a

    Center, Flank, Backdoor, and Special path defined for skirmish scripts to

    reference, resolved per-player against the MP start index.

    '
  param_types:
  - SKIRMISH_WAYPOINT_PATH
  - WAYPOINT_PATH
  source: Scripts.h:53-56
  gotchas: []
- token: Home Base / Any Supply Depot
  resolves_to: 'Predefined skirmish ''area'' identifiers used by skirmish AI to refer

    abstractly to the player''s home base and to any supply depot, respectively.

    '
  param_types:
  - TEXT_STRING
  source: Scripts.h:59-60
  gotchas: []
- token: '[Skirmish]MyInnerPerimeter / [Skirmish]MyOuterPerimeter / [Skirmish]EnemyOuterPerimeter / [Skirmish]EnemyInnerPerimeter'
  resolves_to: 'Skirmish trigger-area names. ScriptEngine::getQualifiedTriggerAreaByName

    expands these to InnerPerimeterN / OuterPerimeterN where N is the relevant

    player''s MP start index + 1.

    '
  param_types:
  - TRIGGER_AREA
  source: Scripts.h:63-66, ScriptEngine.cpp:5908-5934
  gotchas:
  - '[Skirmish]EnemyXxx returns a perimeter named ''...-1'' if no current enemy is set (then TerrainLogic
    returns null, and a !!!WARNING!!! is appended to the debug log).'
```

## Parameter types

```yaml
- name: INT
  id: 0
  storage: int
  semantic: 'Plain signed integer. Used wherever a count, ID, or generic numeric is needed

    (timer counts, object counts, mission-attempt counts, etc.).

    '
  qualify: false
  source: Scripts.h:724
  gotchas: []
- name: REAL
  id: 1
  storage: real
  semantic: '32-bit IEEE float. Generic real number (rates, multipliers, percentages

    expressed as 0..1, etc.).

    '
  qualify: false
  source: Scripts.h:725
  gotchas: []
- name: SCRIPT
  id: 2
  storage: string
  semantic: 'Name of any script (subroutine or trigger). Resolved by

    ScriptEngine::findScriptByName at use-time. Used for hooks like

    teamProductionCondition, generic team script hooks, "Run Script Sequentially",

    etc.

    '
  qualify: true
  source: Scripts.h:726, Scripts.cpp:1807
  gotchas:
  - Qualifier suffix is appended on skirmish-AI duplication so per-faction copies of the same script can
    coexist.
  - If lookup fails after qualification, the dependent feature (e.g. team production gate) is disabled
    silently.
- name: TEAM
  id: 3
  storage: string
  semantic: 'Name of a team template (TeamPrototype). Resolved via

    ScriptEngine::getTeamNamed. Special string <This Team> means the team that the

    enclosing script is running on (resolved per-call, not qualified).

    '
  qualify: true
  source: Scripts.h:727, Scripts.cpp:1802
  gotchas:
  - The literal string <This Team> is preserved across qualify; everything else gets the suffix appended.
  - Skirmish-built teams are duplicated with a qualifier suffix per AI faction; references must match
    the qualified name to resolve.
- name: COUNTER
  id: 4
  storage: string
  semantic: 'Counter name. Counters are a per-side AsciiString-keyed integer table managed

    by the script engine. The string is the lookup key; the runtime value lives in

    a separate table on the player.

    '
  qualify: true
  source: Scripts.h:728, Scripts.cpp:1808
  gotchas:
  - Qualified per-faction in skirmish so <faction>'s 'wave_counter' doesn't collide.
- name: FLAG
  id: 5
  storage: string
  semantic: 'Flag name (boolean variable). Same shape as COUNTER but stores a boolean.

    '
  qualify: true
  source: Scripts.h:729, Scripts.cpp:1809
  gotchas:
  - Qualified per-faction in skirmish.
- name: COMPARISON
  id: 6
  storage: int
  semantic: 'One of: LESS_THAN(0), LESS_EQUAL(1), EQUAL(2), GREATER_EQUAL(3), GREATER(4),

    NOT_EQUAL(5). Used by every condition that is a numeric compare

    (PLAYER_HAS_CREDITS, COUNTER, etc.).

    '
  qualify: false
  source: Scripts.h:730, Scripts.h:779-786
  gotchas: []
- name: WAYPOINT
  id: 7
  storage: string
  semantic: 'Name of a single waypoint defined on the map. Resolved against

    TerrainLogic''s waypoint list.

    '
  qualify: false
  source: Scripts.h:731
  gotchas:
  - Special skirmish waypoint name strings ('Center', 'Flank', 'Backdoor', 'Special') are used by skirmish
    scripts; see Scripts.h:53-56.
- name: BOOLEAN
  id: 8
  storage: int
  semantic: '0 or 1. Stored in the int slot.

    '
  qualify: false
  source: Scripts.h:732
  gotchas: []
- name: TRIGGER_AREA
  id: 9
  storage: string
  semantic: 'Name of a polygon trigger. Resolved via TerrainLogic; skirmish-aware lookup

    via ScriptEngine::getQualifiedTriggerAreaByName handles the special tokens

    [Skirmish]MyInnerPerimeter, MyOuterPerimeter, EnemyInnerPerimeter,

    EnemyOuterPerimeter, which expand to InnerPerimeterN/OuterPerimeterN where N

    is the player''s MP start index + 1.

    '
  qualify: false
  source: Scripts.h:733, ScriptEngine.cpp:5906
  gotchas:
  - '[Skirmish]EnemyXxx tokens silently return null if no current enemy is set.'
- name: TEXT_STRING
  id: 10
  storage: string
  semantic: 'Generic free-text string. Not localized; used for debug messages, internal

    keys, etc.

    '
  qualify: false
  source: Scripts.h:734
  gotchas: []
- name: SIDE
  id: 11
  storage: string
  semantic: 'Reference to a player slot. Resolved by

    ScriptEngine::getPlayerFromAsciiString. Accepts literal player slot names

    (e.g. "PlyrChina", "SkirmishChinaNukeGeneral") plus the special tokens

    <This Player>, <Local Player>, <This Player''s Enemy>, ThePlayer (in Generals

    Challenge contexts only). The resolved Player''s mask is cached in the int

    slot of the parameter on first lookup, except for <This Player''s Enemy>

    which is recomputed each call (because the AI''s target enemy changes).

    '
  qualify: true
  source: ScriptConditions.cpp:170, ScriptEngine.cpp:5826, Scripts.cpp:1795
  gotchas:
  - playerFromParam stores 0xFFFF0000 in the int slot when resolution fails; on the next call this non-zero
    value short-circuits getPlayerFromMask which returns null, so the failure persists silently.
  - <This Player's Enemy> is *not* cached and is re-resolved every evaluation.
  - 'Qualify behaviour: appends qualifier and tests equality against playerTemplateName; only rewrites
    the string if the qualified form matches the duplicating template''s expected name.'
- name: SOUND
  id: 12
  storage: string
  semantic: 'Audio cue name. Looked up against the sound system at play-time.

    '
  qualify: false
  source: Scripts.h:736
  gotchas: []
- name: SCRIPT_SUBROUTINE
  id: 13
  storage: string
  semantic: 'Name of a subroutine script (a Script with isSubroutine=true). Resolved

    via ScriptEngine::findScriptByName; called via ExecuteSubroutineActions.

    '
  qualify: true
  source: Scripts.h:737, Scripts.cpp:1810
  gotchas:
  - Qualified per-faction in skirmish.
  - Calling a non-subroutine script via this parameter is undefined / will crash assertions in debug.
- name: UNIT
  id: 14
  storage: string
  semantic: 'Name of a specific named unit (object instance) on the map. Resolved via

    ScriptEngine::getUnitNamed. Supports the special token <This Object>.

    '
  qualify: false
  source: Scripts.h:738
  gotchas:
  - didUnitExist(name) tells you whether this unit ever existed; useful for distinguishing 'destroyed'
    from 'never spawned'.
- name: OBJECT_TYPE
  id: 15
  storage: string
  semantic: 'Name of a ThingTemplate. ReadParameter rewrites strings starting with

    ''Fundamentalist'' to start with ''GLA'' for backward compatibility with

    pre-release map files.

    '
  qualify: false
  source: Scripts.h:739, Scripts.cpp:2126
  gotchas:
  - '''Fundamentalist*'' rename happens at read time; saved files always use ''GLA*''.'
- name: COORD3D
  id: 16
  storage: coord3d
  semantic: 'A 3D world position (x,y,z). Wire format is *not* the standard

    int/real/string triple; it is three reals (x,y,z) in that order. Use

    getCoord3D / setCoord3D, never getInt/getString.

    '
  qualify: false
  source: Scripts.h:740, Scripts.cpp:2090, Scripts.cpp:2112
  gotchas:
  - If you read/write COORD3D with the int+real+string code path the file will be corrupt.
- name: ANGLE
  id: 17
  storage: real
  semantic: 'Angle in radians. Display layer multiplies by 180/PI for UI (degrees).

    '
  qualify: false
  source: Scripts.h:741
  gotchas: []
- name: TEAM_STATE
  id: 18
  storage: string
  semantic: 'Name of a TeamState (string, e.g. ''IDLE'', ''COMBAT''). Compared verbatim against

    Team::getState() / setState().

    '
  qualify: false
  source: Scripts.h:742
  gotchas:
  - States are not validated at parse-time; a typo silently never matches.
- name: RELATION
  id: 19
  storage: int
  semantic: 'Diplomatic relation enum: REL_ENEMY=ENEMIES, REL_NEUTRAL=NEUTRAL,

    REL_FRIEND=ALLIES (values come from GameCommon.h).

    '
  qualify: false
  source: Scripts.h:743, Scripts.h:788-792
  gotchas: []
- name: AI_MOOD
  id: 20
  storage: int
  semantic: 'AttitudeType: ATTITUDE_SLEEP, ATTITUDE_PASSIVE, ATTITUDE_NORMAL,

    ATTITUDE_ALERT, ATTITUDE_AGGRESSIVE.

    '
  qualify: false
  source: Scripts.h:744
  gotchas:
  - ParseAction has a heal-old-files path that converts a stray INT in NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE
    to AI_MOOD on read.
- name: DIALOG
  id: 21
  storage: string
  semantic: 'Speech / dialog cue name; resolved via TheAudio->getSpeech-like path.

    '
  qualify: false
  source: Scripts.h:745
  gotchas: []
- name: MUSIC
  id: 22
  storage: string
  semantic: 'Music track name; resolved via TheAudio->getTrack.

    '
  qualify: false
  source: Scripts.h:746
  gotchas: []
- name: MOVIE
  id: 23
  storage: string
  semantic: 'Movie / video clip name; resolved via the movie subsystem (open/load).

    '
  qualify: false
  source: Scripts.h:747
  gotchas: []
- name: WAYPOINT_PATH
  id: 24
  storage: string
  semantic: 'Name of a waypoint-path (waypoint label).  Followed by units/teams via the

    waypoint follower path.

    '
  qualify: false
  source: Scripts.h:748
  gotchas: []
- name: LOCALIZED_TEXT
  id: 25
  storage: string
  semantic: 'Key into the localization (.csf/.str) string table. The runtime looks up the

    UnicodeString via the localized text manager.

    '
  qualify: false
  source: Scripts.h:749
  gotchas:
  - Distinct from TEXT_STRING which is raw, non-localized.
- name: BRIDGE
  id: 26
  storage: string
  semantic: 'Name of a bridge object (looked up via ScriptEngine::getUnitNamed). Used by

    bridge-broken / bridge-repaired conditions.

    '
  qualify: false
  source: Scripts.h:750, ScriptConditions.cpp:264
  gotchas: []
- name: KIND_OF_PARAM
  id: 27
  storage: int
  semantic: 'A KindOfType enum value. On write, the int is round-tripped through

    KindOfMaskType::getNameFromSingleBit so the string slot carries the symbolic

    name. On read, the string is looked up against the KindOf bit-name table to

    reconstruct the int.

    '
  qualify: false
  source: Scripts.h:751, Scripts.cpp:2086, Scripts.cpp:2165
  gotchas:
  - Read-side hard-fails (DEBUG_CRASH + throw ERROR_BUG) if the string is not in the KindOf table.
  - Legacy names CRUSHER, CRUSHABLE, OVERLAPPABLE all silently rewrite to OBSTACLE; MISSILE rewrites to
    SMALL_MISSILE.
- name: ATTACK_PRIORITY_SET
  id: 28
  storage: string
  semantic: 'Name of an attack priority set defined in INI. Looked up by the

    AttackPriorityInfo system.

    '
  qualify: false
  source: Scripts.h:752
  gotchas: []
- name: RADAR_EVENT_TYPE
  id: 29
  storage: int
  semantic: 'RadarEventType: RADAR_EVENT_CONSTRUCTION, _UPGRADE, _UNDER_ATTACK,

    _INFORMATION, _INFILTRATION. RADAR_EVENT_INVALID treated as bug.

    '
  qualify: false
  source: Scripts.h:753
  gotchas: []
- name: SPECIAL_POWER
  id: 30
  storage: string
  semantic: 'SpecialPowerTemplate name (e.g. ''SuperweaponMissileStrike''). Resolved against

    the SpecialPowerStore.

    '
  qualify: false
  source: Scripts.h:754
  gotchas: []
- name: SCIENCE
  id: 31
  storage: string
  semantic: 'ScienceType name (general/faction/''buzzword''). Resolved via ScienceStore.

    Used for general''s promotions & faction-specific abilities.

    '
  qualify: false
  source: Scripts.h:755
  gotchas: []
- name: UPGRADE
  id: 32
  storage: string
  semantic: 'UpgradeTemplate name. ReadParameter rewrites three obsolete capture-building

    upgrades (Upgrade_AmericaRangerCaptureBuilding,

    Upgrade_ChinaRedguardCaptureBuilding, Upgrade_GLARebelCaptureBuilding) to

    Upgrade_InfantryCaptureBuilding for backward compat.

    '
  qualify: false
  source: Scripts.h:756, Scripts.cpp:2141
  gotchas:
  - Three named upgrades are silently rewritten on read.
- name: COMMANDBUTTON_ABILITY
  id: 33
  storage: int
  semantic: '1..12 index into the object''s command set buttons. Identifies which button

    on the unit''s command UI to fire.

    '
  qualify: false
  source: Scripts.h:757
  gotchas: []
- name: BOUNDARY
  id: 34
  storage: int
  semantic: 'Index into the map''s boundary list (multi-map boundaries feature). UI shows

    the boundary''s color name.

    '
  qualify: false
  source: Scripts.h:758
  gotchas: []
- name: BUILDABLE
  id: 35
  storage: int
  semantic: 'BuildableStatus enum (BSTATUS_YES, BSTATUS_NO, BSTATUS_ONLY_BY_AI, ...). Used

    to gate whether a particular object type is buildable.

    '
  qualify: false
  source: Scripts.h:759
  gotchas: []
- name: SURFACES_ALLOWED
  id: 36
  storage: int
  semantic: 'Surface mask: 1=ground, 2=air, 3=air+ground. Comment in Scripts.h above the

    Surfaces[] table.

    '
  qualify: false
  source: Scripts.h:760, Scripts.h:90-94
  gotchas:
  - Older scripts (CONDITION_VERSION < 2) for certain conditions had this missing; ParseConditionDataChunk
    auto-appends a SURFACES_ALLOWED=3 parameter.
- name: SHAKE_INTENSITY
  id: 37
  storage: int
  semantic: 'View::CameraShakeType. Comment in Scripts.h notes this must stay in sync

    with the View enum.

    '
  qualify: false
  source: Scripts.h:761
  gotchas: []
- name: COMMAND_BUTTON
  id: 38
  storage: string
  semantic: 'Name of a CommandButton from INI. Used by actions that fire a specific

    button on a unit/team by name.

    '
  qualify: false
  source: Scripts.h:762
  gotchas: []
- name: FONT_NAME
  id: 39
  storage: string
  semantic: 'Name of a font registered with the GameWindow font system. Used by HUD/

    in-game-text actions.

    '
  qualify: false
  source: Scripts.h:763
  gotchas: []
- name: OBJECT_STATUS
  id: 40
  storage: string
  semantic: 'String name of an ObjectStatus bit. ReadParameter looks the string up in the

    ObjectStatusMaskType bit-name table and stores a MAKE_OBJECT_STATUS_MASK

    in the parameter''s m_objectStatus field. Use Parameter::getStatus() at

    runtime, not getString/getInt.

    '
  qualify: false
  source: Scripts.h:764, Scripts.cpp:2152
  gotchas:
  - If the string is not found in the table, m_objectStatus stays unset (no DEBUG_CRASH); the script will
    silently fail to match anything.
- name: COMMANDBUTTON_ALL_ABILITIES
  id: 41
  storage: string
  semantic: 'Name of a command button representing ''all abilities'' style multi-button

    references. (Distinct from COMMANDBUTTON_ABILITY which is a 1..12 index.)

    '
  qualify: false
  source: Scripts.h:765
  gotchas: []
- name: SKIRMISH_WAYPOINT_PATH
  id: 42
  storage: string
  semantic: 'Name of a predefined skirmish waypoint path (e.g. ''Center'', ''Flank'',

    ''Backdoor'', ''Special''). Resolved per-player against the player''s MP start

    index.

    '
  qualify: false
  source: Scripts.h:766
  gotchas: []
- name: COLOR
  id: 43
  storage: int
  semantic: 'ARGB color packed into a 32-bit int. UI extracts (m_int>>16)&0xff,

    (m_int>>8)&0xff, m_int&0xff for R/G/B.

    '
  qualify: false
  source: Scripts.h:767, Scripts.cpp:1979
  gotchas: []
- name: EMOTICON
  id: 44
  storage: string
  semantic: 'Name of an emoticon (animated overhead icon).

    '
  qualify: false
  source: Scripts.h:768
  gotchas: []
- name: OBJECT_PANEL_FLAG
  id: 45
  storage: string
  semantic: 'Name of one of the Object panel flags (TheObjectFlagsNames table). Used by

    actions like changeObjectPanelFlagForSingleObject.

    '
  qualify: false
  source: Scripts.h:769, Scripts.cpp:2667
  gotchas:
  - Adding to TheObjectFlagsNames also requires updating ScriptActions::changeObjectPanelFlagForSingleObject;
    comment at top of that function.
- name: FACTION_NAME
  id: 46
  storage: string
  semantic: 'Generic faction name string (''GLA'', ''America'', ''China'', ''Munkee'', etc.).

    Used by skirmish scripts to scope actions to a faction.

    '
  qualify: false
  source: Scripts.h:770
  gotchas: []
- name: OBJECT_TYPE_LIST
  id: 47
  storage: string
  semantic: 'Name of an ObjectTypes list (managed by ScriptEngine::getObjectTypes).

    objectTypesFromParam looks up the named list and copies its entries into the

    out parameter; if no list of that name exists, the string itself is treated

    as a single object type.

    '
  qualify: false
  source: Scripts.h:771, ScriptConditions.cpp:196
  gotchas:
  - 'Fall-through: if the named list does not exist the parameter is interpreted as a literal single ObjectType
    name, no warning.'
- name: REVEALNAME
  id: 48
  storage: string
  semantic: 'Name of a reveal/look-event identifier; used to associate reveal/shroud

    actions with later undo actions referring to the same name.

    '
  qualify: false
  source: Scripts.h:772
  gotchas: []
- name: SCIENCE_AVAILABILITY
  id: 49
  storage: string
  semantic: 'Name of a ScienceAvailability bucket: ''Available'', ''Disabled'', ''Hidden'',

    etc. Used by player-science-availability actions.

    '
  qualify: false
  source: Scripts.h:773
  gotchas: []
- name: LEFT_OR_RIGHT
  id: 50
  storage: int
  semantic: 'Evac direction enum: EVAC_BURST_FROM_CENTER (0), EVAC_TO_LEFT (1),

    EVAC_TO_RIGHT (2).

    '
  qualify: false
  source: Scripts.h:774, Scripts.cpp:1958
  gotchas: []
- name: PERCENT
  id: 51
  storage: real
  semantic: 'Percentage as a 0..1 real (UI multiplies by 100 for display).

    '
  qualify: false
  source: Scripts.h:775
  gotchas:
  - ParseAction heal-paths inject default PERCENT=0 parameters when older files have CAMERA_MOD_SET_FINAL_ZOOM/PITCH
    with only 1 parameter.
```

## Team template (dict) fields

```yaml
- key: teamName
  type: string
  storage_field: <SidesList m_teamrec entry name>
  default: ''
  semantic: 'Unique name of the team template within the map. Used as the key for all

    team references (teamProductionCondition, TEAM parameters, getTeamNamed).

    '
  consumed_by: Team.cpp:226, SidesList.cpp:465
  gotchas:
  - Skirmish duplication appends a qualifier; the dict-level name is the un-qualified template name.
- key: teamOwner
  type: string
  storage_field: <TeamPrototype m_owningPlayer lookup key>
  default: ''
  semantic: 'Name of the owning player slot. Must match a SidesInfo playerName. In skirmish

    mode, ParseTeamsDataChunk silently drops teams whose owner doesn''t resolve.

    '
  consumed_by: Team.cpp:227, SidesList.cpp:466
  gotchas:
  - 'Skirmish: teams with unknown owners are dropped at parse-time without a warning to the user.'
- key: teamIsSingleton
  type: bool
  storage_field: TeamPrototype::TEAM_SINGLETON flag
  default: false
  semantic: 'If true, only one Team instance is ever produced from this prototype.

    '
  consumed_by: Team.cpp:228, Team.cpp:813
  gotchas: []
- key: teamHome
  type: string
  storage_field: m_homeLocation (resolved via waypoint lookup) + m_hasHomeLocation
  default: '"" (m_hasHomeLocation=false)'
  semantic: 'Name of a waypoint that defines the team''s home location. Resolved at

    construction by walking TheTerrainLogic->getFirstWaypoint() until a

    name match is found.

    '
  consumed_by: Team.cpp:692
  gotchas:
  - If the named waypoint doesn't exist, m_hasHomeLocation silently stays false; the team has no home
    base anchor.
- key: teamUnitType1..teamUnitType7
  type: string
  storage_field: m_unitsInfo[0..6].unitThingName
  default: '"" (slot is skipped if max<=0 or key absent)'
  semantic: 'ThingTemplate name for the i-th unit slot in the team composition.

    Up to 7 distinct unit types per team; m_numUnitsInfo counts how many

    slots are populated.

    '
  consumed_by: Team.cpp:624 (and Type2..7 at +10 line steps)
  gotchas:
  - Slot is only stored when *both* the type exists *and* MaxCount>0.
- key: teamUnitMinCount1..teamUnitMinCount7
  type: int
  storage_field: m_unitsInfo[0..6].minUnits
  default: 0
  semantic: 'Minimum count of this unit type required for the team to be considered

    ''full enough'' to deploy.

    '
  consumed_by: Team.cpp:622
  gotchas: []
- key: teamUnitMaxCount1..teamUnitMaxCount7
  type: int
  storage_field: m_unitsInfo[0..6].maxUnits
  default: 0
  semantic: 'Maximum count for the slot. If max<=0 the entire slot (type+min+max) is

    discarded at construction.

    '
  consumed_by: Team.cpp:623
  gotchas:
  - max<=0 is the on/off switch for the slot; setting max=0 drops it entirely.
- key: teamOnCreateScript
  type: string
  storage_field: m_scriptOnCreate
  default: ''
  semantic: 'Subroutine script run when the team is created. Resolved via

    findScriptByName at execution time. If teamExecutesActionsOnCreate=true,

    the production-condition script''s actions also fire here.

    '
  consumed_by: Team.cpp:705
  gotchas: []
- key: teamIsAIRecruitable
  type: bool
  storage_field: m_isAIRecruitable
  default: false
  semantic: 'If true, the AI may pull idle units from this team to fill other recruiting

    teams.

    '
  consumed_by: Team.cpp:706
  gotchas: []
- key: teamIsBaseDefense
  type: bool
  storage_field: m_isBaseDefense
  default: false (whatever Dict::getBool returns when missing)
  semantic: 'Marks the team as a base-defense team; AIPlayer treats these specially

    in production priority and target assignment.

    '
  consumed_by: Team.cpp:710
  gotchas: []
- key: teamIsPerimeterDefense
  type: bool
  storage_field: m_isPerimeterDefense
  default: false
  semantic: 'Perimeter-defense flag; complements teamIsBaseDefense for outer-ring units.

    '
  consumed_by: Team.cpp:711
  gotchas: []
- key: teamAutoReinforce
  type: bool
  storage_field: m_automaticallyReinforce
  default: false
  semantic: 'If true, AIPlayer will keep producing replacement units to bring the team

    back up to its declared composition (see AIPlayer.cpp:1569).

    '
  consumed_by: Team.cpp:712, AIPlayer.cpp:1569
  gotchas: []
- key: teamAggressiveness
  type: int
  storage_field: m_initialTeamAttitude
  default: ATTITUDE_NORMAL
  semantic: 'Initial AttitudeType for newly-spawned units in the team:

    ATTITUDE_SLEEP=0, PASSIVE=1, NORMAL=2, ALERT=3, AGGRESSIVE=4.

    '
  consumed_by: Team.cpp:714
  gotchas:
  - If the key is absent, the constructor explicitly sets ATTITUDE_NORMAL — *not* whatever raw 0 the dict
    returns.
- key: teamTransportsReturn
  type: bool
  storage_field: m_transportsReturn
  default: false
  semantic: 'After delivering reinforcements, the transport returns home rather than

    being abandoned.

    '
  consumed_by: Team.cpp:720
  gotchas: []
- key: teamAvoidThreats
  type: bool
  storage_field: m_avoidThreats
  default: false
  semantic: 'Path-planning hint: prefer routes that avoid known enemy threats.

    '
  consumed_by: Team.cpp:721
  gotchas: []
- key: teamAttackCommonTarget
  type: bool
  storage_field: m_attackCommonTarget
  default: false
  semantic: 'All units in the team focus-fire the same target (rather than independent

    targeting).

    '
  consumed_by: Team.cpp:723
  gotchas: []
- key: teamMaxInstances
  type: int
  storage_field: m_maxInstances
  default: 0
  semantic: 'Hard cap on simultaneously-alive Team instances of this prototype.

    AIPlayer.cpp:1515 refuses to build a new instance if countTeamInstancesAlive

    has already hit this number.

    '
  consumed_by: Team.cpp:725, AIPlayer.cpp:1515
  gotchas:
  - 0 means 'no instances allowed' as written, but the AI counts >= so this effectively blocks all production.
    Most maps set this to 1 or higher.
- key: teamOnIdleScript
  type: string
  storage_field: m_scriptOnIdle
  default: ''
  semantic: 'Subroutine script invoked once a team becomes idle (no orders).

    '
  consumed_by: Team.cpp:727
  gotchas: []
- key: teamInitialIdleFrames
  type: int
  storage_field: m_initialIdleFrames
  default: 0
  semantic: 'Number of game logic frames after team creation before the on-idle script

    can fire. AIPlayer.cpp:3539 short-circuits the idle handler when this is

    less than 1.

    '
  consumed_by: Team.cpp:728, AIPlayer.cpp:3539
  gotchas: []
- key: teamEnemySightedScript
  type: string
  storage_field: m_scriptOnEnemySighted
  default: ''
  semantic: 'Subroutine script invoked when any team member detects an enemy.

    '
  consumed_by: Team.cpp:729
  gotchas: []
- key: teamAllClearScript
  type: string
  storage_field: m_scriptOnAllClear
  default: ''
  semantic: 'Subroutine script invoked when an enemy-sighted state transitions back to

    no-enemies-visible.

    '
  consumed_by: Team.cpp:730
  gotchas: []
- key: teamOnDestroyedScript
  type: string
  storage_field: m_scriptOnDestroyed
  default: ''
  semantic: 'Subroutine script invoked when the team''s destruction threshold is reached

    (see teamDestroyedThreshold).

    '
  consumed_by: Team.cpp:731
  gotchas: []
- key: teamDestroyedThreshold
  type: real
  storage_field: m_destroyedThreshold
  default: 0.0
  semantic: 'Fraction of the team that must die before teamOnDestroyedScript fires

    (e.g. 0.5 = 50%). Comparison is done in Team::isTeamDestroyed.

    '
  consumed_by: Team.cpp:732
  gotchas: []
- key: teamOnUnitDestroyedScript
  type: string
  storage_field: m_scriptOnUnitDestroyed
  default: ''
  semantic: 'Subroutine script invoked every time a single team member is destroyed

    (independent of the threshold script).

    '
  consumed_by: Team.cpp:733
  gotchas: []
- key: teamProductionPriority
  type: int
  storage_field: m_productionPriority (mutable)
  default: 0
  semantic: 'Selection weight when AIPlayer chooses which team to build next. Higher

    is preferred. Mutated at runtime by success/failure deltas.

    '
  consumed_by: Team.cpp:735, AIPlayer.cpp:1569, AIPlayer.cpp:1681, AIPlayer.cpp:1707
  gotchas:
  - This field is mutable and changes at runtime; the on-disk value is only the starting point.
- key: teamProductionPrioritySuccessIncrease
  type: int
  storage_field: m_productionPrioritySuccessIncrease
  default: 0
  semantic: 'Amount added to m_productionPriority each time the team successfully

    completes its objective (TeamPrototype::increaseAIPriorityForSuccess).

    '
  consumed_by: Team.cpp:736, Team.cpp:945
  gotchas: []
- key: teamProductionPriorityFailureDecrease
  type: int
  storage_field: m_productionPriorityFailureDecrease
  default: 0
  semantic: 'Amount subtracted from m_productionPriority on team destruction / failure.

    '
  consumed_by: Team.cpp:737
  gotchas: []
- key: teamProductionCondition
  type: string
  storage_field: m_productionCondition (template) + m_productionConditionScript (resolved)
  default: ''
  semantic: 'Name of a script whose OrCondition list gates whether the team is buildable.

    The script is resolved via TheScriptEngine->findScriptByName the first time

    the team is checked for production. The script''s m_easy/m_normal/m_hard

    flags must include the player''s difficulty for the team to qualify; if the

    flags exclude the current difficulty the team is disabled permanently

    (m_productionConditionAlwaysFalse=true).

    '
  consumed_by: Team.cpp:740, Team.cpp:1154, Team.cpp:1176, AIPlayer.cpp:344, AIPlayer.cpp:355
  gotchas:
  - If the named script can't be resolved, m_productionConditionAlwaysFalse is set and the team is permanently
    disabled.
  - If teamExecutesActionsOnCreate=true, the production-condition script's *actions* also run when the
    team is created.
  - Each evaluation can be delayed by Script::getDelayEvalSeconds; cached via getFrameToEvaluate.
- key: teamExecutesActionsOnCreate
  type: bool
  storage_field: m_executeActions
  default: false
  semantic: 'If true, the production-condition script''s actions are executed when a team

    instance is created (in addition to gating production via its conditions).

    '
  consumed_by: Team.cpp:741, AIPlayer.cpp:2539, AIPlayer.cpp:2798, AIPlayer.cpp:2905
  gotchas: []
- key: teamGenericScriptHook0..teamGenericScriptHook15
  type: string
  storage_field: m_teamGenericScripts[0..MAX_GENERIC_SCRIPTS-1]
  default: '"" (each)'
  semantic: 'Up to MAX_GENERIC_SCRIPTS named subroutine scripts associated with this

    team. The name is built at parse time as ''teamGenericScriptHook'' + i.

    Each named script is resolved (and duplicated) lazily via

    TeamPrototype::getGenericScript on first request.

    '
  consumed_by: Team.cpp:746, Team.cpp:921
  gotchas:
  - If the named script doesn't resolve, a DEBUG_CRASH fires but the team continues with a null slot.
- key: teamTransport
  type: string
  storage_field: m_transportUnitType
  default: ''
  semantic: 'ThingTemplate of the transport used to deliver this team''s units (cargo

    plane, helicopter, APC, etc.).

    '
  consumed_by: Team.cpp:756
  gotchas: []
- key: teamTransportsExit
  type: bool
  storage_field: m_transportsExit
  default: false
  semantic: 'If true, the transport unloads its passengers and then leaves the map.

    '
  consumed_by: Team.cpp:757
  gotchas: []
- key: teamStartsFull
  type: bool
  storage_field: m_teamStartsFull
  default: false
  semantic: 'If true, the team is spawned at full strength rather than being slowly

    produced.

    '
  consumed_by: Team.cpp:758
  gotchas: []
- key: teamReinforcementOrigin
  type: string
  storage_field: m_startReinforceWaypoint
  default: ''
  semantic: 'Waypoint where the transport spawns to deliver this team.

    '
  consumed_by: Team.cpp:759
  gotchas: []
- key: teamVeterancy
  type: int
  storage_field: m_veterancy
  default: 0 (REGULAR)
  semantic: 'VeterancyLevel applied to all spawned units of this team.

    '
  consumed_by: Team.cpp:760
  gotchas: []
- key: teamDescription
  type: string
  storage_field: <not stored on TeamTemplateInfo>
  default: ''
  semantic: 'UI-only description shown in WorldBuilder. Defined in WellKnownKeys.h

    (DEFINE_KEY(teamDescription)) but not read by the TeamTemplateInfo

    constructor.

    '
  consumed_by: WorldBuilder UI only
  gotchas:
  - Persisted in the dict but ignored at runtime; safe to omit.
```

## Conditions

Grouped by category for findability; entries within a group are alphabetical.

### Trivial / always

```yaml
- name: CONDITION_FALSE
  id: 0
  internal_name: CONDITION_FALSE
  ui_name: Scripting_/ False.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Always returns false. Handled directly in ScriptEngine::evaluateCondition (not the

    ScriptConditions dispatcher).

    '
  source: ScriptEngine.cpp:7058
  dispatch: ScriptEngine.cpp:7058
  gotchas: []
  notes: ''
- name: CONDITION_TRUE
  id: 3
  internal_name: CONDITION_TRUE
  ui_name: Scripting_/ True.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Always returns true. Handled directly in ScriptEngine::evaluateCondition (not the

    ScriptConditions dispatcher).

    '
  source: ScriptEngine.cpp:7059
  dispatch: ScriptEngine.cpp:7059
  gotchas: []
  notes: ''
```

### Obsolete / no-op

```yaml
- name: DEFUNCT_PLAYER_SELECTED_GENERAL
  id: 66
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.

    No template is registered.

    '
  source: ScriptConditions.cpp:2871
  dispatch: ScriptConditions.cpp:2869
  gotchas:
  - Marked 'no longer in use' in Scripts.h.
  notes: ''
- name: DEFUNCT_PLAYER_SELECTED_GENERAL_FROM_NAMED
  id: 67
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.

    No template is registered.

    '
  source: ScriptConditions.cpp:2871
  dispatch: ScriptConditions.cpp:2870
  gotchas:
  - Marked 'no longer in use' in Scripts.h.
  notes: ''
- name: OBSOLETE_SCRIPT_1
  id: 58
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'No template registered, no engine handler. Falls through to the default branch and

    evaluates as false.

    '
  source: ''
  dispatch: ScriptConditions.cpp:2727
  gotchas:
  - Marked obsolete in Scripts.h.
  notes: ''
- name: OBSOLETE_SCRIPT_2
  id: 59
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'No template registered, no engine handler. Falls through to the default branch and

    evaluates as false.

    '
  source: ''
  dispatch: ScriptConditions.cpp:2727
  gotchas:
  - Marked obsolete in Scripts.h.
  notes: ''
```

### Counters, flags, timers

```yaml
- name: COUNTER
  id: 1
  internal_name: COUNTER
  ui_name: Scripting_/ Counter compared to a value.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - COMPARISON
  - INT
  behavior: 'Looks up (and lazily allocates) a script counter by name (param 0). Compares the counter''s

    integer value to param 2 using the comparison operator (param 1: <, <=, ==, >=, >, !=).

    Param 0 is mutated in-place: when the cached integer index is 0, allocateCounter() is

    called and the resolved index is written back via friend_setInt.

    '
  source: ScriptEngine.cpp:6333
  dispatch: ScriptEngine.cpp:7060
  gotchas:
  - Counter index is cached/written back into the parameter on first evaluation.
  notes: Routed by ScriptEngine::evaluateCondition, not ScriptConditions.
- name: FLAG
  id: 2
  internal_name: FLAG
  ui_name: Scripting_/ Flag compared to a value.
  untested_label: false
  obsolete: false
  params:
  - FLAG
  - BOOLEAN
  behavior: 'Looks up (and lazily allocates) a script flag by name (param 0). Returns true if the flag''s

    bool value equals param 1''s bool value, OR if the flag''s name is present in the engine''s

    pending UI-interactions list (m_uiInteractions). Param 0 is mutated in-place to cache

    the allocated flag index on first call.

    '
  source: ScriptEngine.cpp:6455
  dispatch: ScriptEngine.cpp:7061
  gotchas:
  - Returns true when the flag name is in the UI interactions queue, even if values do not match.
  - Flag index cached/written back into the parameter on first evaluation.
  notes: Routed by ScriptEngine::evaluateCondition, not ScriptConditions.
- name: TIMER_EXPIRED
  id: 4
  internal_name: TIMER_EXPIRED
  ui_name: Scripting_/ Timer expired.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  behavior: 'Looks up (and lazily allocates) a counter by name (param 0). Returns false if the counter

    is not flagged as a countdown timer (i.e. the timer was never started by a Set Timer

    action). Otherwise returns true when the counter''s value is < 1 (timers decrement to -1).

    '
  source: ScriptEngine.cpp:6712
  dispatch: ScriptEngine.cpp:7062
  gotchas:
  - Returns false until a corresponding Set Timer action runs (isCountdownTimer must be true).
  - Counter index is cached/written back into the parameter on first evaluation.
  notes: ''
```

### Audio / video / speech / music

```yaml
- name: HAS_FINISHED_AUDIO
  id: 49
  internal_name: HAS_FINISHED_AUDIO
  ui_name: Multimedia_/ Sound has completed playing.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'Returns TheScriptEngine->isAudioComplete(name, true). Latch is consumed on read.

    '
  source: ScriptConditions.cpp:1455
  dispatch: ScriptConditions.cpp:2845
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: HAS_FINISHED_SPEECH
  id: 48
  internal_name: HAS_FINISHED_SPEECH
  ui_name: Multimedia_/ Speech has completed playing.
  untested_label: false
  obsolete: false
  params:
  - DIALOG
  behavior: 'Returns TheScriptEngine->isSpeechComplete(name, true). Latch is consumed on read.

    '
  source: ScriptConditions.cpp:1447
  dispatch: ScriptConditions.cpp:2843
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: HAS_FINISHED_VIDEO
  id: 47
  internal_name: HAS_FINISHED_VIDEO
  ui_name: Multimedia_/ Video has completed playing.
  untested_label: false
  obsolete: false
  params:
  - MOVIE
  behavior: 'Returns TheScriptEngine->isVideoComplete(name, true). The ''true'' arg consumes the latched

    completion event so subsequent calls return false until the video plays again.

    '
  source: ScriptConditions.cpp:1439
  dispatch: ScriptConditions.cpp:2841
  gotchas:
  - Latch is consumed on read; only the first script that checks each completion sees true.
  notes: ''
- name: MUSIC_TRACK_HAS_COMPLETED
  id: 103
  internal_name: MUSIC_TRACK_HAS_COMPLETED
  ui_name: Multimedia_/ Music track has completed some number of times.
  untested_label: false
  obsolete: false
  params:
  - MUSIC
  - INT
  behavior: 'Returns TheAudio->hasMusicTrackCompleted(name, count). The UI string warns this script

    must only be used to start other music; using it to drive arbitrary logic breaks replays.

    '
  source: ScriptConditions.cpp:2684
  dispatch: ScriptConditions.cpp:2969
  gotchas:
  - Per the UI string, using this for anything other than chaining music breaks replay determinism.
  notes: ''
```

### Camera / cinematic

```yaml
- name: CAMERA_MOVEMENT_FINISHED
  id: 9
  internal_name: CAMERA_MOVEMENT_FINISHED
  ui_name: Camera_/ Camera movement finished.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Returns TheTacticalView->isCameraMovementFinished(). Inline in the dispatcher; no separate

    evaluator function.

    '
  source: ScriptConditions.cpp:2751
  dispatch: ScriptConditions.cpp:2750
  gotchas: []
  notes: ''
```

### Player resources / power

```yaml
- name: PLAYER_EXCESS_POWER_COMPARE_VALUE
  id: 83
  internal_name: PLAYER_EXCESS_POWER_COMPARE_VALUE
  ui_name: Player_/ Player has (comparison) kilowatts excess power supply.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Compares (Energy::getProduction() - Energy::getConsumption()) (in kilowatts) to INT

    using the COMPARISON operator.

    '
  source: ScriptConditions.cpp:1875
  dispatch: ScriptConditions.cpp:2909
  gotchas: []
  notes: ''
- name: PLAYER_HAS_CREDITS
  id: 26
  internal_name: PLAYER_HAS_CREDITS
  ui_name: Player_/ Player has (comparison) to a number of credits.
  untested_label: false
  obsolete: false
  params:
  - INT
  - COMPARISON
  - SIDE
  behavior: 'Compares param 0 (INT) to Player::getMoney()->countMoney(), using the param 1 operator.

    Note the comparison is "INT [op] credits" (param0 is the LHS, money is the RHS), the

    opposite of how the UI string reads.

    Returns false if the Player or Money object is missing OR if the player''s countMoney() == 0

    (early-exit due to the truthy check on getMoney()).

    '
  source: ScriptConditions.cpp:968
  dispatch: ScriptConditions.cpp:2776
  gotchas:
  - Direction of comparison is INT [op] money, not money [op] INT.
  - Returns false when player has exactly 0 credits, regardless of comparison and INT, due to the 'pPlayer->getMoney()'
    truthiness check on a Money*.
  notes: ''
- name: PLAYER_HAS_NO_POWER
  id: 46
  internal_name: PLAYER_HAS_NO_POWER
  ui_name: Player_/ Player's base currently has no power.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Returns the negation of evaluatePlayerHasPower(). Note: a missing player makes

    PlayerHasPower return false, so PLAYER_HAS_NO_POWER returns true for non-existent players.

    '
  source: ScriptConditions.cpp:2816
  dispatch: ScriptConditions.cpp:2815
  gotchas:
  - Non-existent player evaluates as 'no power' = true.
  notes: Inline in dispatcher; reuses evaluatePlayerHasPower.
- name: PLAYER_HAS_POWER
  id: 33
  internal_name: PLAYER_HAS_POWER
  ui_name: Player_/ Player's base currently has power.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Returns Energy::hasSufficientPower() for the resolved player. False if player or Energy

    object is missing.

    '
  source: ScriptConditions.cpp:1304
  dispatch: ScriptConditions.cpp:2813
  gotchas: []
  notes: ''
- name: PLAYER_POWER_COMPARE_PERCENT
  id: 82
  internal_name: PLAYER_POWER_COMPARE_PERCENT
  ui_name: Player_/ Player has (comparison) percent power supply to consumption.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Compares Player::getEnergy()->getEnergySupplyRatio() (a Real) against INT/100.0 using

    the COMPARISON operator.

    '
  source: ScriptConditions.cpp:1853
  dispatch: ScriptConditions.cpp:2906
  gotchas:
  - Floating-point equality (== / !=) on power ratio is unreliable.
  notes: ''
```

### Player units / structures

```yaml
- name: BUILDING_ENTERED_BY_PLAYER
  id: 50
  internal_name: BUILDING_ENTERED_BY_PLAYER
  ui_name: Player_/ Player has entered a specific building.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - UNIT
  behavior: 'Resolves the named building''s ContainModule, reads the most recent player mask of whoever

    last entered (getPlayerWhoEntered), and compares to the SIDE param''s player mask.

    '
  source: ScriptConditions.cpp:993
  dispatch: ScriptConditions.cpp:2786
  gotchas:
  - Tracks only the most recent enterer's mask; if a different player enters afterwards the condition
    no longer fires for the original.
  notes: ''
- name: BUILT_BY_PLAYER
  id: 23
  internal_name: BUILT_BY_PLAYER
  ui_name: Player_/ Player has built an object type.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - SIDE
  behavior: 'Counts current units of the given OBJECT_TYPE (single template or list) owned by the

    SIDE player. Returns true if the count is non-zero. Caches the result in the Condition''s

    customData/customFrame and re-uses it as long as TheScriptEngine->getFrameObjectCountChanged

    has not advanced.

    '
  source: ScriptConditions.cpp:873
  dispatch: ScriptConditions.cpp:2770
  gotchas:
  - Reads the live count of currently-owned units; does NOT track lifetime built count. A unit destroyed
    before the script runs counts as 'never built'.
  - Sticky cache by frame; expects the engine's frameObjectCountChanged to advance when objects are added/removed.
  notes: ''
- name: PLAYER_ALL_BUILDFACILITIES_DESTROYED
  id: 6
  internal_name: PLAYER_ALL_BUILDFACILITIES_DESTROYED
  ui_name: Player_/ All factories destroyed.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Resolves the SIDE param to a Player. Returns true if Player::hasAnyBuildFacility() is false.

    A non-existent player returns true.

    '
  source: ScriptConditions.cpp:232
  dispatch: ScriptConditions.cpp:2732
  gotchas:
  - Non-existent player returns true.
  notes: ''
- name: PLAYER_ALL_DESTROYED
  id: 5
  internal_name: PLAYER_ALL_DESTROYED
  ui_name: Player_/ All destroyed.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Resolves the SIDE param to a Player. Returns true if Player::hasAnyObjects() is false

    (player owns nothing). A non-existent player is treated as "all destroyed" -> true.

    '
  source: ScriptConditions.cpp:220
  dispatch: ScriptConditions.cpp:2730
  gotchas:
  - Non-existent player returns true.
  notes: ''
- name: PLAYER_BUILT_UPGRADE
  id: 68
  internal_name: PLAYER_BUILT_UPGRADE
  ui_name: Player_/ Player built an upgrade.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - UPGRADE
  behavior: 'Returns TheScriptEngine->isUpgradeComplete(playerIndex, upgradeName, true, INVALID_ID).

    Latch consumed on read.

    '
  source: ScriptConditions.cpp:1538
  dispatch: ScriptConditions.cpp:2873
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_BUILT_UPGRADE_FROM_NAMED
  id: 69
  internal_name: PLAYER_BUILT_UPGRADE_FROM_NAMED
  ui_name: Player_/ Player built an upgrade from a named unit.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - UPGRADE
  - UNIT
  behavior: 'Resolves the source unit (returns false if missing) and returns isUpgradeComplete bound

    to that source''s ObjectID. Latch consumed on read.

    '
  source: ScriptConditions.cpp:1538
  dispatch: ScriptConditions.cpp:2875
  gotchas:
  - Returns false if the source unit is gone.
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_DESTROYED_N_BUILDINGS_PLAYER
  id: 70
  internal_name: PLAYER_DESTROYED_N_BUILDINGS_PLAYER
  ui_name: Player_/ Player destroyed N or more of an opponent's buildings.
  untested_label: false
  obsolete: true
  params:
  - SIDE
  - INT
  - SIDE
  behavior: 'Stub: only verifies that both players resolve, then returns FALSE. The implementation

    contains a TODO; the comparison and counting are never performed.

    '
  source: ScriptConditions.cpp:1949
  dispatch: ScriptConditions.cpp:2879
  gotchas:
  - Always returns false; never actually counts destroyed buildings.
  notes: ''
- name: PLAYER_HAS_COMPARISON_UNIT_KIND_IN_TRIGGER_AREA
  id: 74
  internal_name: PLAYER_HAS_COMPARISON_UNIT_KIND_IN_TRIGGER_AREA
  ui_name: Player_/ Player has (comparison) kind of unit or structure in an area.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  - KIND_OF_PARAM
  - TRIGGER_AREA
  behavior: 'Same logic as the unit-type variant but tested via Object::isKindOf(KindOfType). No

    KINDOF_CRATE special case (dead/INERT objects are skipped unconditionally). The cache

    handling has a quirk: setCustomData(frame) is used at the end (overwriting the truthy

    1/-1 sentinel with the frame number), so subsequent cache reads compare against frame

    numbers and effectively recompute every call.

    '
  source: ScriptConditions.cpp:529
  dispatch: ScriptConditions.cpp:2892
  gotchas:
  - 'Cache is broken in this evaluator: customData is overwritten with a frame number rather than 1/-1,
    so the early-out path almost never hits.'
  notes: ''
- name: PLAYER_HAS_COMPARISON_UNIT_TYPE_IN_TRIGGER_AREA
  id: 73
  internal_name: PLAYER_HAS_COMPARISON_UNIT_TYPE_IN_TRIGGER_AREA
  ui_name: Player_/ Player has (comparison) unit type in an area.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  - OBJECT_TYPE
  - TRIGGER_AREA
  behavior: 'Counts the player''s units of the matching type that are inside the trigger area, skipping

    effectively-dead and KINDOF_INERT (but counting KINDOF_CRATE even if "dead"). Compares

    count to INT using COMPARISON. Result is sticky-cached on the Condition until any of the

    player''s teams reports didEnterOrExit, or frameObjectCountChanged advances. Dispatcher

    asserts >= 5 parameters or returns false.

    '
  source: ScriptConditions.cpp:436
  dispatch: ScriptConditions.cpp:2881
  gotchas:
  - Crates count even when dead; other dead-or-INERT objects do not.
  - Sticky cache; relies on Team didEnterOrExit and frameObjectCountChanged for invalidation.
  notes: ''
- name: PLAYER_HAS_N_OR_FEWER_BUILDINGS
  id: 32
  internal_name: PLAYER_HAS_N_OR_FEWER_BUILDINGS
  ui_name: Player_/ Player currently owns N or fewer buildings.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'Returns true when INT >= Player::countBuildings() (i.e. player has <= N buildings).

    The dispatcher passes the parameters in reversed order (param 1 then param 0), which the

    function expects.

    '
  source: ScriptConditions.cpp:1275
  dispatch: ScriptConditions.cpp:2809
  gotchas:
  - countBuildings() includes ALL of the player's buildings (no MP-victory filter); for a faction-only
    count, use PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS.
  notes: ''
- name: PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS
  id: 78
  internal_name: PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS
  ui_name: Player_/ Player currently owns N or fewer faction buildings.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'Counts the player''s objects matching kind mask {KINDOF_MP_COUNT_FOR_VICTORY, KINDOF_STRUCTURE}

    (i.e. faction buildings that count for victory) and returns true when INT >= count.

    '
  source: ScriptConditions.cpp:1288
  dispatch: ScriptConditions.cpp:2811
  gotchas: []
  notes: ''
- name: PLAYER_HAS_OBJECT_COMPARISON
  id: 57
  internal_name: PLAYER_HAS_OBJECT_COMPARISON
  ui_name: Player_/ Player has (comparison) unit type.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  - OBJECT_TYPE
  behavior: 'Counts the player''s currently-owned objects of the given type (single template or list)

    via Player::countObjectsByThingTemplate, and compares the count to INT using COMPARISON.

    Caches the result in Condition customData/customFrame; re-uses the cache when no objects

    have been added/removed (frameObjectCountChanged unchanged).

    '
  source: ScriptConditions.cpp:1776
  dispatch: ScriptConditions.cpp:2877
  gotchas:
  - Sticky cache by frame; if the engine fails to bump frameObjectCountChanged, the cached value persists.
  notes: ''
- name: PLAYER_LOST_OBJECT_TYPE
  id: 104
  internal_name: PLAYER_LOST_OBJECT_TYPE
  ui_name: Player_/ Player has lost an object of type.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  behavior: 'Counts the SIDE player''s currently owned + recently destroyed objects of the given type

    (the ''true'' flag to countObjectsByThingTemplate includes destroyed). Compares with the

    last-known count cached in TheScriptEngine->getObjectCount(playerIndex, typeName); if

    they differ, updates the cache and returns true iff the new sum is LESS than the prior

    cached count (i.e. a unit just left existence).

    '
  source: ScriptConditions.cpp:2691
  dispatch: ScriptConditions.cpp:2981
  gotchas:
  - 'MUTATES engine state: writes back the new count to TheScriptEngine->setObjectCount.'
  - 'Edge-triggered: only true on the evaluation that first observes the count drop.'
  - 'Multiple scripts watching the same player+type race: the first to evaluate updates the cache and
    the second sees no change.'
  notes: ''
```

### Player science / upgrades

```yaml
- name: PLAYER_ACQUIRED_SCIENCE
  id: 100
  internal_name: PLAYER_ACQUIRED_SCIENCE
  ui_name: Player_/ Player acquired a Science.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SCIENCE
  behavior: 'Resolves SCIENCE by internal name; returns false if invalid. Otherwise

    TheScriptEngine->isScienceAcquired(playerIndex, science, true) consumes any latched

    just-acquired event (the latch returns true once after the science is purchased).

    '
  source: ScriptConditions.cpp:1563
  dispatch: ScriptConditions.cpp:2861
  gotchas:
  - Latch is consumed on read (only first reader sees the acquire event).
  notes: ''
- name: PLAYER_CAN_PURCHASE_SCIENCE
  id: 102
  internal_name: PLAYER_CAN_PURCHASE_SCIENCE
  ui_name: Player_/ Player can purchase a particular Science (has all prereqs & points).
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SCIENCE
  behavior: 'Returns Player::isCapableOfPurchasingScience(science) (verifies prereqs and points).

    '
  source: ScriptConditions.cpp:1579
  dispatch: ScriptConditions.cpp:2863
  gotchas: []
  notes: ''
- name: PLAYER_HAS_SCIENCEPURCHASEPOINTS
  id: 101
  internal_name: PLAYER_HAS_SCIENCEPURCHASEPOINTS
  ui_name: Player_/ Player has a certain number of Science Purchase Points available.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'Returns Player::getSciencePurchasePoints() >= INT.

    '
  source: ScriptConditions.cpp:1595
  dispatch: ScriptConditions.cpp:2865
  gotchas: []
  notes: ''
```

### Player special powers

```yaml
- name: PLAYER_COMPLETED_SPECIAL_POWER
  id: 61
  internal_name: PLAYER_COMPLETED_SPECIAL_POWER
  ui_name: Player_/ Player completed using a special power.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  behavior: 'Returns TheScriptEngine->isSpecialPowerComplete(playerIndex, name, true, INVALID_ID).

    Latch consumed on read.

    '
  source: ScriptConditions.cpp:1513
  dispatch: ScriptConditions.cpp:2857
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_COMPLETED_SPECIAL_POWER_FROM_NAMED
  id: 64
  internal_name: PLAYER_COMPLETED_SPECIAL_POWER_FROM_NAMED
  ui_name: Player_/ Player completed using a special power from a named unit.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  - UNIT
  behavior: 'Same as PLAYER_COMPLETED_SPECIAL_POWER but matched to a specific source ObjectID; returns

    false if the unit is gone.

    '
  source: ScriptConditions.cpp:1513
  dispatch: ScriptConditions.cpp:2859
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_MIDWAY_SPECIAL_POWER
  id: 62
  internal_name: PLAYER_MIDWAY_SPECIAL_POWER
  ui_name: Player_/ Player is midway through using a special power.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  behavior: 'Returns TheScriptEngine->isSpecialPowerMidway(playerIndex, name, true, INVALID_ID).

    Latch consumed on read.

    '
  source: ScriptConditions.cpp:1488
  dispatch: ScriptConditions.cpp:2853
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_MIDWAY_SPECIAL_POWER_FROM_NAMED
  id: 65
  internal_name: PLAYER_MIDWAY_SPECIAL_POWER_FROM_NAMED
  ui_name: Player_/ Player is midway through using a special power from a named unit.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  - UNIT
  behavior: 'Same as PLAYER_MIDWAY_SPECIAL_POWER but matched to a specific source ObjectID.

    '
  source: ScriptConditions.cpp:1488
  dispatch: ScriptConditions.cpp:2855
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_TRIGGERED_SPECIAL_POWER
  id: 60
  internal_name: PLAYER_TRIGGERED_SPECIAL_POWER
  ui_name: Player_/ Player starts using a special power.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  behavior: 'Returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, specialPowerName, true,

    INVALID_ID). The ''true'' consumes the latched event. No source-unit constraint.

    '
  source: ScriptConditions.cpp:1463
  dispatch: ScriptConditions.cpp:2849
  gotchas:
  - Latch is consumed on read.
  notes: ''
- name: PLAYER_TRIGGERED_SPECIAL_POWER_FROM_NAMED
  id: 63
  internal_name: PLAYER_TRIGGERED_SPECIAL_POWER_FROM_NAMED
  ui_name: Player_/ Player start using a special power from a named unit.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  - UNIT
  behavior: 'Resolves the named source unit; if the unit no longer exists returns false. Otherwise

    returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, name, true, sourceObjectID).

    '
  source: ScriptConditions.cpp:1463
  dispatch: ScriptConditions.cpp:2851
  gotchas:
  - Returns false if the source unit is dead/missing.
  - Latch is consumed on read.
  notes: ''
```

### Player identity / mode

```yaml
- name: PLAYER_IS_TACTICAL_AI
  id: 109
  internal_name: PLAYER_IS_TACTICAL_AI
  ui_name: Player_/ Player is a Tactical AI (lobby slot SLOT_TACTICAL_AI).
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Resolves the SIDE param to a Player and returns Player::isTacticalAIPlayer(). True only

    when the player''s lobby slot was SLOT_TACTICAL_AI; false for human, classic Brutal AI,

    Easy/Medium AI, or any other slot type. A Tactical AI player additionally has

    DIFFICULTY_HARD set, so any script gated on diff=H also runs for them - use this

    condition to differentiate Tactical-AI behaviour from regular Brutal AI behaviour.

    '
  source: ScriptConditions.cpp:1631
  dispatch: ScriptConditions.cpp:2870
  gotchas:
  - 'Fork-only: added by GeneralsZulu, not present in vanilla EA Generals/ZH source.'
  - Tactical AI players also satisfy diff=H gating, so existing Hard scripts run unchanged.
  notes: 'Use with <This Player> to gate a team''s production-condition or on-create script to

    Tactical-AI-only behaviour. Use with <This Player''s Enemy> to react when fighting a

    Tactical AI.'
```

### Skirmish-specific

```yaml
- name: SKIRMISH_COMMAND_BUTTON_READY_ALL
  id: 89
  internal_name: SKIRMISH_COMMAND_BUTTON_READY_ALL
  ui_name: Skirmish_/ Command Ability is ready - all.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'Iterates members of the named TEAM (the SIDE param is ignored). For each member that

    actually possesses the command button''s special power (or upgrade), tests

    CommandButton::isReady(obj). Returns true only if every applicable member is ready

    (returns true on an empty/skipped team since allReady is the default).

    '
  source: ScriptConditions.cpp:2289
  dispatch: ScriptConditions.cpp:2936
  gotchas:
  - SIDE parameter is unused in the implementation.
  - Vacuously true if no team members have the ability.
  notes: ''
- name: SKIRMISH_COMMAND_BUTTON_READY_PARTIAL
  id: 90
  internal_name: SKIRMISH_COMMAND_BUTTON_READY_PARTIAL
  ui_name: Skirmish_/ Command Ability is ready - partial
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'Same iteration as the ALL variant but returns true on the first member where

    CommandButton::isReady is true. Returns false if no qualifying member is ready.

    '
  source: ScriptConditions.cpp:2289
  dispatch: ScriptConditions.cpp:2939
  gotchas:
  - SIDE parameter is unused.
  notes: ''
- name: SKIRMISH_NAMED_AREA_EXIST
  id: 95
  internal_name: SKIRMISH_NAMED_AREA_EXIST
  ui_name: Skirmish_/ Area exists.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TRIGGER_AREA
  behavior: 'Returns true if TheScriptEngine->getQualifiedTriggerAreaByName(name) is non-null. The

    SIDE param is ignored.

    '
  source: ScriptConditions.cpp:2485
  dispatch: ScriptConditions.cpp:2954
  gotchas:
  - SIDE parameter is unused.
  notes: ''
- name: SKIRMISH_PLAYER_FACTION
  id: 86
  internal_name: SKIRMISH_PLAYER_FACTION
  ui_name: Skirmish_/ Player is faction. - untested
  untested_label: true
  obsolete: false
  params:
  - SIDE
  - FACTION_NAME
  behavior: 'Resolves the SIDE param to a Player and returns true if Player::getSide() == FACTION_NAME

    string. Player::getSide() returns the PlayerTemplate''s "Side =" line value (e.g. "China",

    "ChinaTankGeneral"), NOT the "FactionFoo" template name. The FACTION_NAME parameter

    label is misleading.

    '
  source: ScriptConditions.cpp:2194
  dispatch: ScriptConditions.cpp:2927
  gotchas:
  - Compare against side strings (China, ChinaTankGeneral, ...), not template names (FactionChina).
  - UI says 'untested'.
  notes: ''
- name: SKIRMISH_PLAYER_HAS_BEEN_ATTACKED_BY_PLAYER
  id: 97
  internal_name: SKIRMISH_PLAYER_HAS_BEEN_ATTACKED_BY_PLAYER
  ui_name: Skirmish_/ Player has been attacked by player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SIDE
  behavior: 'Returns Player::getAttackedBy(otherPlayerIndex) for the first SIDE param (victim) tested

    against the second SIDE (attacker).

    '
  source: ScriptConditions.cpp:2611
  dispatch: ScriptConditions.cpp:2960
  gotchas:
  - Reads a sticky 'has been attacked' flag on Player; once it is true it remains so.
  notes: ''
- name: SKIRMISH_PLAYER_HAS_COMPARISON_CAPTURED_UNITS
  id: 94
  internal_name: SKIRMISH_PLAYER_HAS_COMPARISON_CAPTURED_UNITS
  ui_name: Skirmish_/ Player has captured units -- comparison
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Counts the SIDE player''s objects with Object::isCaptured() == true and compares to INT.

    '
  source: ScriptConditions.cpp:2439
  dispatch: ScriptConditions.cpp:2951
  gotchas: []
  notes: ''
- name: SKIRMISH_PLAYER_HAS_COMPARISON_GARRISONED
  id: 93
  internal_name: SKIRMISH_PLAYER_HAS_COMPARISON_GARRISONED
  ui_name: Skirmish_/ Player has garrisoned buildings -- comparison.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Counts the SIDE player''s objects whose ContainModule isGarrisonable() && containCount >
    0

    (garrisoned buildings) and compares to INT.

    '
  source: ScriptConditions.cpp:2388
  dispatch: ScriptConditions.cpp:2948
  gotchas: []
  notes: ''
- name: SKIRMISH_PLAYER_HAS_DISCOVERED_PLAYER
  id: 99
  internal_name: SKIRMISH_PLAYER_HAS_DISCOVERED_PLAYER
  ui_name: Skirmish_/ Player has discovered another player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SIDE
  behavior: 'Iterates every object owned by the FIRST SIDE param (the discovered player) and returns

    true if any of those objects has shroud status CLEAR or PARTIAL_CLEAR for the SECOND

    SIDE (the discoverer).

    '
  source: ScriptConditions.cpp:2644
  dispatch: ScriptConditions.cpp:2966
  gotchas:
  - 'Parameter ordering: first SIDE = the OWNER of the units being checked, second SIDE = the OBSERVER.
    The function body iterates the first player''s objects and tests visibility to the second.'
  notes: ''
- name: SKIRMISH_PLAYER_HAS_PREREQUISITE_TO_BUILD
  id: 92
  internal_name: SKIRMISH_PLAYER_HAS_PREREQUISITE_TO_BUILD
  ui_name: Skirmish_/ Player has prerequisites to build an object type.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  behavior: 'Returns ObjectTypes::canBuildAny(player), i.e. true if the SIDE player satisfies the

    prerequisites for any of the templates in the OBJECT_TYPE param (single type or list).

    '
  source: ScriptConditions.cpp:2374
  dispatch: ScriptConditions.cpp:2945
  gotchas: []
  notes: ''
- name: SKIRMISH_PLAYER_HAS_UNITS_IN_AREA
  id: 96
  internal_name: SKIRMISH_PLAYER_HAS_UNITS_IN_AREA
  ui_name: Skirmish_/ Player has units in an area
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TRIGGER_AREA
  behavior: 'Counts the SIDE player''s living, non-INERT, non-PROJECTILE objects inside the trigger.

    Returns true iff count > 0. Result is sticky-cached on the Condition; cache is

    invalidated if any of the player''s teams report didEnterOrExit OR

    frameObjectCountChanged advanced past the cached frame.

    '
  source: ScriptConditions.cpp:2492
  dispatch: ScriptConditions.cpp:2957
  gotchas: []
  notes: ''
- name: SKIRMISH_PLAYER_IS_OUTSIDE_AREA
  id: 98
  internal_name: SKIRMISH_PLAYER_IS_OUTSIDE_AREA
  ui_name: Skirmish_/ Player doesn't have units in an area.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TRIGGER_AREA
  behavior: 'Returns the negation of evaluateSkirmishPlayerHasUnitsInArea (after preflight checks for

    a valid player and trigger). If either the player or the trigger is missing, returns

    FALSE (NOT TRUE).

    '
  source: ScriptConditions.cpp:2627
  dispatch: ScriptConditions.cpp:2963
  gotchas:
  - Missing player/trigger returns false instead of true; is not a strict negation.
  - Shares cache state with SKIRMISH_PLAYER_HAS_UNITS_IN_AREA via the Condition object.
  notes: ''
- name: SKIRMISH_SPECIAL_POWER_READY
  id: 84
  internal_name: SKIRMISH_SPECIAL_POWER_READY
  ui_name: Skirmish_/ Player's special power is ready to fire.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  behavior: 'Iterates every object owned by the SIDE player; for any object that has a SpecialPowerModule

    matching the named special power AND can use it (canUseSpecialPower), returns true if its

    cooldown is ready. Otherwise records the earliest readyFrame across all candidates back

    into the SPECIAL_POWER param via friend_setInt and short-circuits future calls until the

    current game frame reaches that frame. If the named SpecialPowerTemplate doesn''t exist

    the param is set to -1 (permanent false).

    '
  source: ScriptConditions.cpp:1898
  dispatch: ScriptConditions.cpp:2912
  gotchas:
  - MUTATES the SPECIAL_POWER parameter (writes a frame number or -1 in place of the original int).
  - Skips objects under construction or disabled.
  notes: ''
- name: SKIRMISH_SUPPLIES_VALUE_WITHIN_DISTANCE
  id: 87
  internal_name: SKIRMISH_SUPPLIES_VALUE_WITHIN_DISTANCE
  ui_name: Skirmish Only_/ Supplies are within specified distance.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - REAL
  - TRIGGER_AREA
  - REAL
  behavior: 'Around the trigger''s center+radius (extended by REAL distance), iterates structures with

    SupplyWarehouseDockUpdate that are neutral or affiliated with the SIDE player. Computes

    box value (player->getSupplyBoxValue() * boxesStored) per warehouse and tracks the max.

    Returns true if maxValue > the second REAL param (compareToValue).

    '
  source: ScriptConditions.cpp:2205
  dispatch: ScriptConditions.cpp:2930
  gotchas:
  - Only warehouses with SupplyWarehouseDockUpdate are counted; supply piles outside that module are ignored.
  notes: ''
- name: SKIRMISH_TECH_BUILDING_WITHIN_DISTANCE
  id: 88
  internal_name: SKIRMISH_TECH_BUILDING_WITHIN_DISTANCE
  ui_name: Skirmish Only_/ Tech building is within specified distance.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - REAL
  - TRIGGER_AREA
  behavior: 'Sticky-cached check: returns true if any KINDOF_TECH_BUILDING within the trigger''s

    radius+REAL is allied to the SIDE player and not owned by them. Once it returns

    true/false, the cached value is reused indefinitely (no frame-based invalidation).

    '
  source: ScriptConditions.cpp:2253
  dispatch: ScriptConditions.cpp:2933
  gotchas:
  - Once cached, the result NEVER reevaluates for the lifetime of the Condition (per author comment, intended
    for one-shot checks).
  notes: ''
- name: SKIRMISH_UNOWNED_FACTION_UNIT_EXISTS
  id: 91
  internal_name: SKIRMISH_UNOWNED_FACTION_UNIT_EXISTS
  ui_name: Skirmish_/ Unowned faction unit -- comparison.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Counts objects on the NEUTRAL player that are DISABLED_UNMANNED (i.e. abandoned faction

    units) and compares the count to INT using COMPARISON. SIDE parameter is unused.

    '
  source: ScriptConditions.cpp:2327
  dispatch: ScriptConditions.cpp:2942
  gotchas:
  - SIDE parameter is unused; it's always the neutral player.
  - Counts only units flagged DISABLED_UNMANNED, not generic neutral-owned units.
  notes: ''
- name: SKIRMISH_VALUE_IN_AREA
  id: 85
  internal_name: SKIRMISH_VALUE_IN_AREA
  ui_name: Skirmish Only_/ Player has total value in area.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - COMPARISON
  - INT
  - TRIGGER_AREA
  behavior: 'Sums build-cost of all the SIDE player''s living, non-INERT objects inside the trigger,

    and compares the sum to INT using COMPARISON. Caches the result on the Condition; cache

    invalidates if any team didEnterOrExit OR frameObjectCountChanged differs from the

    cached frame.

    '
  source: ScriptConditions.cpp:2108
  dispatch: ScriptConditions.cpp:2924
  gotchas:
  - Cache invalidation uses '!=' on frameObjectCountChanged (unlike sibling functions which use '>');
    this still invalidates on each change.
  notes: ''
```

### Team unit / state

```yaml
- name: TEAM_ALL_HAS_OBJECT_STATUS
  id: 80
  internal_name: TEAM_ALL_HAS_OBJECT_STATUS
  ui_name: Team_/ Team has object status - all.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_STATUS
  behavior: 'Returns true if every member of the named team has the requested status bits. False if

    the team doesn''t exist or any member lacks the status.

    '
  source: ScriptConditions.cpp:2070
  dispatch: ScriptConditions.cpp:2918
  gotchas:
  - An empty team returns true (vacuous all-quantifier).
  notes: ''
- name: TEAM_ATTACKED_BY_OBJECTTYPE
  id: 20
  internal_name: TEAM_ATTACKED_BY_OBJECTTYPE
  ui_name: Team_/ Team is attacked by a specific unit type.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_TYPE
  behavior: 'Iterates all members of the named team; for each, tests the lastDamageInfo source against

    the OBJECT_TYPE param (single type or list). Returns true on first match. Returns false

    if no team member has a matching last damage source.

    '
  source: ScriptConditions.cpp:731
  dispatch: ScriptConditions.cpp:2764
  gotchas:
  - Each member only contributes its single most-recent damage event.
  notes: ''
- name: TEAM_ATTACKED_BY_PLAYER
  id: 22
  internal_name: TEAM_ATTACKED_BY_PLAYER
  ui_name: Team_/ Team has been attacked by a player.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  behavior: 'Iterates team members; for each, looks up the lastDamageInfo source ObjectID, finds that

    Object''s controlling player, and compares with the SIDE param. Returns true on first match.

    Skips members with no lastDamageInfo or whose source object is gone.

    '
  source: ScriptConditions.cpp:833
  dispatch: ScriptConditions.cpp:2768
  gotchas:
  - Does NOT use the recorded sourcePlayerMask fallback (only the source ObjectID), so attackers that
    are now dead may be missed.
  notes: ''
- name: TEAM_COMPLETED_SEQUENTIAL_EXECUTION
  id: 72
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'No template registered, no engine handler. Falls through to dispatcher default and

    evaluates as false.

    '
  source: ''
  dispatch: ScriptConditions.cpp:2727
  gotchas: []
  notes: ''
- name: TEAM_CREATED
  id: 25
  internal_name: TEAM_CREATED
  ui_name: Team_/ Team has been created.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'Returns Team::isCreated() for the named team. False if no such team.

    '
  source: ScriptConditions.cpp:928
  dispatch: ScriptConditions.cpp:2774
  gotchas: []
  notes: ''
- name: TEAM_DESTROYED
  id: 8
  internal_name: TEAM_DESTROYED
  ui_name: Team_/ Team is destroyed.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'Resolves team by name and returns true when Team::hasAnyObjects() is false. Non-existent

    team returns false (NOT true, contrary to the player variant).

    '
  source: ScriptConditions.cpp:244
  dispatch: ScriptConditions.cpp:2738
  gotchas:
  - Non-existent team returns false (asymmetric vs. PLAYER_ALL_DESTROYED).
  notes: ''
- name: TEAM_DISCOVERED
  id: 28
  internal_name: TEAM_DISCOVERED
  ui_name: Player_/ Player has discovered a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  behavior: 'Iterates team members; returns true if any member is visible to the SIDE player using the

    same held/stealth/shroud rules as NAMED_DISCOVERED.

    '
  source: ScriptConditions.cpp:1184
  dispatch: ScriptConditions.cpp:2784
  gotchas: []
  notes: ''
- name: TEAM_HAS_UNITS
  id: 10
  internal_name: TEAM_HAS_UNITS
  ui_name: Team_/ Team has units.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'Special-case for the magic name "<This Team>": returns whether the calling team has units.

    Otherwise iterates all team-prototype instances by name and returns true if any instance

    has units. Returns false if no matching prototype exists.

    '
  source: ScriptConditions.cpp:356
  dispatch: ScriptConditions.cpp:2748
  gotchas:
  - Honors <This Team>; iterates all instances of the named team prototype.
  notes: ''
- name: TEAM_OWNED_BY_PLAYER
  id: 31
  internal_name: TEAM_OWNED_BY_PLAYER
  ui_name: Player_/ Player owns a specific team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  behavior: 'Returns true iff Team::getControllingPlayer() equals the resolved SIDE Player.

    '
  source: ScriptConditions.cpp:1256
  dispatch: ScriptConditions.cpp:2807
  gotchas: []
  notes: ''
- name: TEAM_REACHED_WAYPOINTS_END
  id: 35
  internal_name: TEAM_REACHED_WAYPOINTS_END
  ui_name: Team_/ Team has reached the end of a specific waypoint path.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT_PATH
  behavior: 'Returns true if ANY team member''s AIUpdate has completed a waypoint whose path label

    matches the param. Comment notes this exploits group pathfinding (the leader is usually

    enough).

    '
  source: ScriptConditions.cpp:1348
  dispatch: ScriptConditions.cpp:2819
  gotchas: []
  notes: ''
- name: TEAM_SOME_HAVE_OBJECT_STATUS
  id: 81
  internal_name: TEAM_SOME_HAVE_OBJECT_STATUS
  ui_name: Team_/ Team has object status - partial.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_STATUS
  behavior: 'Returns true if any member of the named team has the requested status bits.

    '
  source: ScriptConditions.cpp:2070
  dispatch: ScriptConditions.cpp:2921
  gotchas: []
  notes: ''
- name: TEAM_STATE_IS
  id: 11
  internal_name: TEAM_STATE_IS
  ui_name: Team_/ Team state is.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM_STATE
  behavior: 'Resolves team by name; returns true if Team::getState() (an AsciiString set by team-state

    actions) equals param 1''s string. Non-existent team returns false.

    '
  source: ScriptConditions.cpp:610
  dispatch: ScriptConditions.cpp:2752
  gotchas: []
  notes: ''
- name: TEAM_STATE_IS_NOT
  id: 12
  internal_name: TEAM_STATE_IS_NOT
  ui_name: Team_/ Team state is not.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM_STATE
  behavior: 'Resolves team by name; returns true if Team::getState() does NOT equal the param string.

    Non-existent team returns false (so a missing team is reported as "neither in nor not in"

    a state).

    '
  source: ScriptConditions.cpp:626
  dispatch: ScriptConditions.cpp:2754
  gotchas:
  - Non-existent team returns false (NOT true), so this is not a strict negation of TEAM_STATE_IS.
  notes: ''
```

### Team location

```yaml
- name: TEAM_ENTERED_AREA_ENTIRELY
  id: 39
  internal_name: TEAM_ENTERED_AREA_ENTIRELY
  ui_name: Team_/ Team entirely enters an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns Team::didAllEnter(trigger, surfacesMask).

    '
  source: ScriptConditions.cpp:1676
  dispatch: ScriptConditions.cpp:2827
  gotchas:
  - Edge-triggered.
  notes: ''
- name: TEAM_ENTERED_AREA_PARTIALLY
  id: 40
  internal_name: TEAM_ENTERED_AREA_PARTIALLY
  ui_name: Team_/ One unit enters an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns Team::didPartialEnter(trigger, surfacesMask) (at least one team member just entered).

    '
  source: ScriptConditions.cpp:1695
  dispatch: ScriptConditions.cpp:2829
  gotchas:
  - Edge-triggered.
  notes: ''
- name: TEAM_EXITED_AREA_ENTIRELY
  id: 41
  internal_name: TEAM_EXITED_AREA_ENTIRELY
  ui_name: Team_/ Team entirely exits an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns Team::didAllExit(trigger, surfacesMask).

    '
  source: ScriptConditions.cpp:1714
  dispatch: ScriptConditions.cpp:2831
  gotchas:
  - Edge-triggered.
  notes: ''
- name: TEAM_EXITED_AREA_PARTIALLY
  id: 42
  internal_name: TEAM_EXITED_AREA_PARTIALLY
  ui_name: Team_/ One unit exits an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns Team::didPartialExit(trigger, surfacesMask).

    '
  source: ScriptConditions.cpp:1733
  dispatch: ScriptConditions.cpp:2833
  gotchas:
  - Edge-triggered.
  notes: ''
- name: TEAM_INSIDE_AREA_ENTIRELY
  id: 17
  internal_name: TEAM_INSIDE_AREA_ENTIRELY
  ui_name: Team_/ Team completely inside an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns Team::allInside(trigger, surfacesMask). False if team or trigger is missing.

    '
  source: ScriptConditions.cpp:650
  dispatch: ScriptConditions.cpp:2758
  gotchas: []
  notes: ''
- name: TEAM_INSIDE_AREA_PARTIALLY
  id: 7
  internal_name: TEAM_INSIDE_AREA_PARTIALLY
  ui_name: Team_/ Team has units in an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Resolves team and PolygonTrigger by name. Returns true if Team::someInsideSomeOutside or

    Team::allInside report any team member inside the trigger, filtered by the surfaces mask

    (param 2: ground/air/etc bits). Returns false if the trigger or team is missing.

    '
  source: ScriptConditions.cpp:394
  dispatch: ScriptConditions.cpp:2734
  gotchas: []
  notes: ''
- name: TEAM_OUTSIDE_AREA_ENTIRELY
  id: 18
  internal_name: TEAM_OUTSIDE_AREA_ENTIRELY
  ui_name: Team_/ Team is completely outside an area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  - SURFACES_ALLOWED
  behavior: 'Returns true iff neither evaluateTeamInsideAreaEntirely nor evaluateTeamInsideAreaPartially

    is true (i.e. zero matching members are inside).

    '
  source: ScriptConditions.cpp:670
  dispatch: ScriptConditions.cpp:2760
  gotchas:
  - If the team or trigger does not exist, both inner checks return false, so this returns true.
  notes: ''
```

### Team / unit health & damage

```yaml
- name: UNIT_COMPLETED_SEQUENTIAL_EXECUTION
  id: 71
  internal_name: ''
  ui_name: ''
  untested_label: false
  obsolete: true
  params: []
  behavior: 'No template registered, no engine handler. Falls through to dispatcher default and

    evaluates as false.

    '
  source: ''
  dispatch: ScriptConditions.cpp:2727
  gotchas: []
  notes: ''
- name: UNIT_EMPTIED
  id: 75
  internal_name: UNIT_EMPTIED
  ui_name: Unit_/ Unit has emptied its contents.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Per-unit transport tracker: stores a TransportStatus record per ObjectID with the previous

    frame''s container count. Returns true exactly when, on the previous frame, the count was

    >0 and on the current frame it is 0 (and previous frame == frame-1). Otherwise updates

    the record and returns false.

    '
  source: ScriptConditions.cpp:1965
  dispatch: ScriptConditions.cpp:2903
  gotchas:
  - Edge-triggered on the exact frame the transport reaches zero; one frame of latency required after
    spawn before the tracker can fire.
  notes: ''
- name: UNIT_HAS_OBJECT_STATUS
  id: 79
  internal_name: UNIT_HAS_OBJECT_STATUS
  ui_name: Unit_/ Unit has object status.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_STATUS
  behavior: 'Returns Object::getStatusBits().testForAny(statusMask) for the named unit. False if the

    unit doesn''t exist.

    '
  source: ScriptConditions.cpp:2059
  dispatch: ScriptConditions.cpp:2915
  gotchas: []
  notes: ''
- name: UNIT_HEALTH
  id: 52
  internal_name: UNIT_HEALTH
  ui_name: Unit_/ Unit health % compared to a value.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COMPARISON
  - INT
  behavior: 'Computes curHealth*100/initialHealth (rounded) and compares with INT using the COMPARISON

    operator. False if the unit or BodyModule does not exist.

    '
  source: ScriptConditions.cpp:940
  dispatch: ScriptConditions.cpp:2847
  gotchas: []
  notes: ''
```

### Sight / detection

```yaml
- name: ENEMY_SIGHTED
  id: 51
  internal_name: ENEMY_SIGHTED
  ui_name: Unit_/ Unit has sighted a(n) friendly/neutral/enemy unit belonging to a side.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - RELATION
  - SIDE
  behavior: 'Iterates objects within the named unit''s vision range using PartitionManager, with filters

    for relationship (friend/neutral/enemy per RELATION param), alive, not stealthed (unless

    detected/disguised), and on-map. Returns true if any of those objects'' controlling player

    matches the SIDE param. The dispatcher requires at least 3 parameters or returns false.

    '
  source: ScriptConditions.cpp:1045
  dispatch: ScriptConditions.cpp:2788
  gotchas:
  - '''ENEMY_SIGHTED'' is a misnomer; the RELATION param can also be friendly or neutral.'
  notes: ''
- name: TYPE_SIGHTED
  id: 76
  internal_name: TYPE_SIGHTED
  ui_name: Unit_/ Unit has sighted a type of unit belonging to a side.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_TYPE
  - SIDE
  behavior: 'Iterates objects in the named unit''s vision range filtered for alive, not-stealthed

    (unless detected/disguised), and on-map. Returns true if any visible object is owned by

    SIDE and its template name is in the OBJECT_TYPE param (single type or list).

    '
  source: ScriptConditions.cpp:1106
  dispatch: ScriptConditions.cpp:2799
  gotchas: []
  notes: ''
```

### Named unit / building

```yaml
- name: NAMED_ATTACKED_BY_OBJECTTYPE
  id: 19
  internal_name: NAMED_ATTACKED_BY_OBJECTTYPE
  ui_name: Unit_/ Unit is attacked by a specific unit type.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_TYPE
  behavior: 'Looks at the named unit''s BodyModule lastDamageInfo. If the damage record''s source

    ThingTemplate is set, tests it against the OBJECT_TYPE param (which can be a single type

    or a named ObjectType list). Falls back to looking up the source ObjectID and checking

    its template name when m_sourceTemplate is null. Returns false if no damage info exists.

    '
  source: ScriptConditions.cpp:679
  dispatch: ScriptConditions.cpp:2762
  gotchas:
  - Only checks the most recent damage source; there is no history.
  notes: ''
- name: NAMED_ATTACKED_BY_PLAYER
  id: 21
  internal_name: NAMED_ATTACKED_BY_PLAYER
  ui_name: Unit_/ Unit has been attacked by a player.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SIDE
  behavior: 'Examines the unit''s lastDamageInfo. Resolves the source player by either the recorded

    sourcePlayerMask or the source ObjectID''s controlling player, and compares to the SIDE

    param resolved via playerFromParam. Returns true on match.

    '
  source: ScriptConditions.cpp:795
  dispatch: ScriptConditions.cpp:2766
  gotchas:
  - 'Variable name ''victimPlayer'' inside the function is misleading: it actually holds the SUSPECTED
    ATTACKER (the SIDE parameter), not the victim.'
  notes: ''
- name: NAMED_BUILDING_IS_EMPTY
  id: 77
  internal_name: NAMED_BUILDING_IS_EMPTY
  ui_name: Unit_/ A specific building is empty.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns true if the named building has a ContainModule and getContainCount()==0.

    Returns false if the building does not exist or has no ContainModule.

    '
  source: ScriptConditions.cpp:1024
  dispatch: ScriptConditions.cpp:2801
  gotchas: []
  notes: ''
- name: NAMED_CREATED
  id: 24
  internal_name: NAMED_CREATED
  ui_name: Unit_/ Unit has been created.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns true if TheScriptEngine->getUnitNamed(name) is non-null. Per a TODO in the source,

    this is implemented as "exists" rather than true creation, so a unit that has been

    destroyed will go back to false.

    '
  source: ScriptConditions.cpp:918
  dispatch: ScriptConditions.cpp:2772
  gotchas:
  - Equivalent to 'unit exists right now', NOT a one-shot creation event.
  notes: ''
- name: NAMED_DESTROYED
  id: 15
  internal_name: NAMED_DESTROYED
  ui_name: Unit_/ Unit is destroyed.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Looks up the unit by name. If found, returns Object::isEffectivelyDead(). If not found

    but the engine''s didUnitExist tracker says it once existed, returns true. Otherwise false

    (unit never existed).

    '
  source: ScriptConditions.cpp:290
  dispatch: ScriptConditions.cpp:2740
  gotchas:
  - Returns false until the named unit has actually been spawned.
  notes: ''
- name: NAMED_DISCOVERED
  id: 27
  internal_name: NAMED_DISCOVERED
  ui_name: Player_/ Player has discovered a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SIDE
  behavior: 'For the named unit, returns false if the unit is held (DISABLED_HELD) or stealthed (without

    being detected/disguised). Otherwise returns true if Object::getShroudedStatus(playerIndex)

    is OBJECTSHROUD_CLEAR or OBJECTSHROUD_PARTIAL_CLEAR for the SIDE player.

    '
  source: ScriptConditions.cpp:1152
  dispatch: ScriptConditions.cpp:2782
  gotchas: []
  notes: ''
- name: NAMED_DYING
  id: 55
  internal_name: NAMED_DYING
  ui_name: Unit_/ Unit is dying.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns Object::isEffectivelyDead() while the unit still exists. If the unit is gone but

    the engine remembers it ever existed, returns false (already finished dying). If never

    seen, returns false.

    '
  source: ScriptConditions.cpp:321
  dispatch: ScriptConditions.cpp:2742
  gotchas: []
  notes: ''
- name: NAMED_ENTERED_AREA
  id: 37
  internal_name: NAMED_ENTERED_AREA
  ui_name: Unit_/ Unit enters an area.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TRIGGER_AREA
  behavior: 'Returns Object::didEnter(trigger): true on the frame the unit''s per-frame enter flag is

    set for that polygon. KINDOF_INERT objects are skipped (return false).

    '
  source: ScriptConditions.cpp:1634
  dispatch: ScriptConditions.cpp:2823
  gotchas:
  - 'Edge-triggered: only true while the engine still considers the object as having just entered.'
  notes: ''
- name: NAMED_EXITED_AREA
  id: 38
  internal_name: NAMED_EXITED_AREA
  ui_name: Unit_/ Unit exits an area.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TRIGGER_AREA
  behavior: 'Returns Object::didExit(trigger): true on the frame the unit''s per-frame exit flag is set.

    '
  source: ScriptConditions.cpp:1657
  dispatch: ScriptConditions.cpp:2825
  gotchas:
  - Edge-triggered.
  notes: ''
- name: NAMED_HAS_FREE_CONTAINER_SLOTS
  id: 108
  internal_name: NAMED_HAS_FREE_CONTAINER_SLOTS
  ui_name: Unit_/ Unit has free container slots.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns true if the named unit has a ContainModule with current count < max capacity.

    False otherwise (no unit, no container, or container full).

    '
  source: ScriptConditions.cpp:1609
  dispatch: ScriptConditions.cpp:2867
  gotchas: []
  notes: ''
- name: NAMED_INSIDE_AREA
  id: 13
  internal_name: NAMED_INSIDE_AREA
  ui_name: Unit_/ Unit inside an area.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TRIGGER_AREA
  behavior: 'Resolves the unit by name. Returns PolygonTrigger::pointInTrigger using the unit''s current

    position. Returns false if the unit or trigger does not exist.

    '
  source: ScriptConditions.cpp:413
  dispatch: ScriptConditions.cpp:2736
  gotchas:
  - Two templates are registered for NAMED_INSIDE_AREA in ScriptEngine.cpp (lines 4214 and 4306); the
    second overwrites the first. Only the second (Unit_/ Unit inside an area.) survives.
  notes: ''
- name: NAMED_NOT_DESTROYED
  id: 16
  internal_name: NAMED_NOT_DESTROYED
  ui_name: Unit_/ Unit exists and is alive.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns true only if the named unit currently exists AND !Object::isEffectivelyDead().

    Returns false in every other case (never existed, already gone, or dying).

    '
  source: ScriptConditions.cpp:307
  dispatch: ScriptConditions.cpp:2746
  gotchas: []
  notes: ''
- name: NAMED_OUTSIDE_AREA
  id: 14
  internal_name: NAMED_OUTSIDE_AREA
  ui_name: Unit_/ Unit outside an area.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TRIGGER_AREA
  behavior: 'Returns the boolean negation of evaluateNamedInsideArea (see NAMED_INSIDE_AREA). Note:

    if the unit is missing this still returns true (because the inside check returns false

    on missing unit and this negates it).

    '
  source: ScriptConditions.cpp:641
  dispatch: ScriptConditions.cpp:2756
  gotchas:
  - A missing/dead unit reports true (it is 'outside' all areas).
  notes: ''
- name: NAMED_OWNED_BY_PLAYER
  id: 30
  internal_name: NAMED_OWNED_BY_PLAYER
  ui_name: Player_/ Player owns the specific Unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SIDE
  behavior: 'Resolves the unit and the player; returns true iff Object::getControllingPlayer() equals

    the resolved Player.

    '
  source: ScriptConditions.cpp:1237
  dispatch: ScriptConditions.cpp:2805
  gotchas: []
  notes: ''
- name: NAMED_REACHED_WAYPOINTS_END
  id: 34
  internal_name: NAMED_REACHED_WAYPOINTS_END
  ui_name: Unit_/ Unit has reached the end of a specific waypoint path.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT_PATH
  behavior: 'Looks at the unit''s AIUpdate "completed waypoint" pointer. Returns true if any of the

    waypoint''s three path labels matches the WAYPOINT_PATH param string.

    '
  source: ScriptConditions.cpp:1321
  dispatch: ScriptConditions.cpp:2817
  gotchas:
  - Requires the unit to have an AIUpdate that records a completed waypoint; non-AI units never satisfy
    this.
  notes: ''
- name: NAMED_SELECTED
  id: 36
  internal_name: NAMED_SELECTED
  ui_name: Unit_/ Unit currently selected.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'In single-player only: returns true if the named unit is in TheInGameUI selected drawables.

    Always returns false in multiplayer. Result is cached in the Condition''s customData/

    customFrame and reused while TheInGameUI->getFrameSelectionChanged hasn''t advanced.

    '
  source: ScriptConditions.cpp:1392
  dispatch: ScriptConditions.cpp:2821
  gotchas:
  - Hard-coded to false in any multiplayer session.
  - Sticky-cached on the condition object.
  notes: ''
- name: NAMED_TOTALLY_DEAD
  id: 56
  internal_name: NAMED_TOTALLY_DEAD
  ui_name: Unit_/ Unit is finished dying.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'Returns true only if the unit no longer exists AND the engine has it in didUnitExist

    (it was once spawned).

    '
  source: ScriptConditions.cpp:339
  dispatch: ScriptConditions.cpp:2744
  gotchas: []
  notes: ''
```

### Bridges / supply / world events

```yaml
- name: BRIDGE_BROKEN
  id: 54
  internal_name: BRIDGE_BROKEN
  ui_name: Unit_/ Bridge is broken.
  untested_label: false
  obsolete: false
  params:
  - BRIDGE
  behavior: 'Early-returns false if no bridge damage states changed. Otherwise returns

    TheTerrainLogic->isBridgeBroken(obj).

    '
  source: ScriptConditions.cpp:258
  dispatch: ScriptConditions.cpp:2780
  gotchas: []
  notes: ''
- name: BRIDGE_REPAIRED
  id: 53
  internal_name: BRIDGE_REPAIRED
  ui_name: Unit_/ Bridge is repaired.
  untested_label: false
  obsolete: false
  params:
  - BRIDGE
  behavior: 'Early-returns false if no bridge damage states changed this update. Otherwise looks up

    the named bridge object and returns TheTerrainLogic->isBridgeRepaired(obj).

    '
  source: ScriptConditions.cpp:274
  dispatch: ScriptConditions.cpp:2778
  gotchas: []
  notes: ''
- name: SUPPLY_SOURCE_ATTACKED
  id: 106
  internal_name: SUPPLY_SOURCE_ATTACKED
  ui_name: Skirmish_/ Supply source is attacked.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'Returns Player::isSupplySourceAttacked() for the resolved player.

    '
  source: ScriptConditions.cpp:2589
  dispatch: ScriptConditions.cpp:2975
  gotchas: []
  notes: ''
- name: SUPPLY_SOURCE_SAFE
  id: 105
  internal_name: SUPPLY_SOURCE_SAFE
  ui_name: Skirmish_/ Supply source is safe.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'Throttled check (every 2*LOGICFRAMES_PER_SECOND): returns Player::isSupplySourceSafe(INT)

    where INT is the minimum required supplies. The result is sticky-cached on the

    Condition''s customData/customFrame between evaluations.

    '
  source: ScriptConditions.cpp:2567
  dispatch: ScriptConditions.cpp:2972
  gotchas:
  - Result lags behavior by up to 2 seconds (throttle).
  notes: ''
```

### Map / world / area

```yaml
- name: MISSION_ATTEMPTS
  id: 29
  internal_name: MISSION_ATTEMPTS
  ui_name: Player_/ Player has attempted the mission a number of times.
  untested_label: false
  obsolete: true
  params:
  - SIDE
  - COMPARISON
  - INT
  behavior: 'Stub: the function body just returns false. Effectively unimplemented.

    '
  source: ScriptConditions.cpp:1228
  dispatch: ScriptConditions.cpp:2803
  gotchas:
  - Always returns false.
  notes: Templated and dispatched but the implementation is a stub.
- name: START_POSITION_IS
  id: 107
  internal_name: START_POSITION_IS
  ui_name: Skirmish_/ Start position.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'Returns true if Player::getMpStartIndex() == (INT - 1). The script-author-facing values

    are 1-based (1, 2, 3 ...) but Player stores them 0-based.

    '
  source: ScriptConditions.cpp:2599
  dispatch: ScriptConditions.cpp:2978
  gotchas:
  - INT param is 1-based externally; subtract 1 internally.
  notes: ''
```

### Multiplayer / victory

```yaml
- name: MULTIPLAYER_ALLIED_DEFEAT
  id: 44
  internal_name: MULTIPLAYER_ALLIED_DEFEAT
  ui_name: Multiplayer_/ Multiplayer allied defeat.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Returns TheVictoryConditions->isLocalAlliedDefeat().

    '
  source: ScriptConditions.cpp:1760
  dispatch: ScriptConditions.cpp:2837
  gotchas: []
  notes: ''
- name: MULTIPLAYER_ALLIED_VICTORY
  id: 43
  internal_name: MULTIPLAYER_ALLIED_VICTORY
  ui_name: Multiplayer_/ Multiplayer allied victory.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Returns TheVictoryConditions->isLocalAlliedVictory().

    '
  source: ScriptConditions.cpp:1752
  dispatch: ScriptConditions.cpp:2835
  gotchas: []
  notes: ''
- name: MULTIPLAYER_PLAYER_DEFEAT
  id: 45
  internal_name: MULTIPLAYER_PLAYER_DEFEAT
  ui_name: Multiplayer_/ Multiplayer local player defeat check.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Returns isLocalDefeat() && !isLocalAlliedDefeat() (the local player is out but their

    alliance still has someone alive).

    '
  source: ScriptConditions.cpp:1768
  dispatch: ScriptConditions.cpp:2839
  gotchas: []
  notes: ''
```

## Script actions

Grouped by category; entries within a group are alphabetical.

### Trivial / NO_OP / debug

```yaml
- name: DEBUG_CRASH_BOX
  id: 216
  internal_name: DEBUG_CRASH_BOX
  ui_name: '{INTERNAL}_/Debug/Display a crash box (debug builds only).'
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  behavior: 'Debug-only: in internal/debug builds shows a crash dialog with the message; in retail it''s
    a no-op.

    '
  source: ''
  dispatch: ScriptActions.cpp:6891
  gotchas:
  - UI name marked '{INTERNAL}'; intended for engine bring-up only.
  notes: ''
- name: DEBUG_MESSAGE_BOX
  id: 0
  internal_name: DEBUG_MESSAGE_BOX
  ui_name: Scripting_/Debug/Display message and pause
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  behavior: 'Calls doDebugMessage(text, pause=true). In debug builds opens a modal message box; in release
    builds it''s a no-op (DEBUG_LOG only).

    '
  source: ScriptActions.cpp:340
  dispatch: ScriptActions.cpp:6549
  gotchas:
  - Debug-only output; safe in shipping but produces nothing visible.
  notes: ''
- name: DEBUG_STRING
  id: 101
  internal_name: DEBUG_STRING
  ui_name: Scripting_/Debug/Display string
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  behavior: 'Calls doDebugMessage(text, pause=false). Logs to console in debug builds; effectively a no-op
    in release builds.

    '
  source: ScriptActions.cpp:340
  dispatch: ScriptActions.cpp:6552
  gotchas: []
  notes: ''
- name: NO_OP
  id: 5
  internal_name: NO_OP
  ui_name: Scripting_/Debug/Null operation.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Does nothing (explicit no-op case in ScriptEngine::executeActions).

    '
  source: ''
  dispatch: ScriptEngine.cpp:7663
  gotchas: []
  notes: ''
```

### Scripts / control flow

```yaml
- name: CALL_SUBROUTINE
  id: 10
  internal_name: CALL_SUBROUTINE
  ui_name: Scripting_/Script/Run subroutine script.
  untested_label: false
  obsolete: false
  params:
  - SCRIPT_SUBROUTINE
  behavior: 'ScriptEngine::callSubroutine evaluates the named subroutine script''s actions immediately,
    inline, regardless of the subroutine''s own conditions.

    '
  source: ScriptEngine.cpp:6847
  dispatch: ScriptEngine.cpp:7649
  gotchas:
  - Subroutines must be flagged isSubroutine=true in the editor; otherwise they auto-run via the main
    loop too.
  notes: ''
- name: DISABLE_SCRIPT
  id: 9
  internal_name: DISABLE_SCRIPT
  ui_name: Scripting_/Script/Disable script.
  untested_label: false
  obsolete: false
  params:
  - SCRIPT
  behavior: 'ScriptEngine::disableScript flips a script''s m_isActive flag off by name.

    '
  source: ScriptEngine.cpp:6831
  dispatch: ScriptEngine.cpp:7648
  gotchas: []
  notes: ''
- name: ENABLE_SCRIPT
  id: 8
  internal_name: ENABLE_SCRIPT
  ui_name: Scripting_/Script/Enable Script.
  untested_label: false
  obsolete: false
  params:
  - SCRIPT
  behavior: 'ScriptEngine::enableScript flips a script''s m_isActive flag on by name.

    '
  source: ScriptEngine.cpp:6815
  dispatch: ScriptEngine.cpp:7647
  gotchas:
  - No-op if the named script doesn't exist.
  notes: ''
- name: SCRIPTING_OVERRIDE_HULK_LIFETIME
  id: 302
  internal_name: SCRIPTING_OVERRIDE_HULK_LIFETIME
  ui_name: Scripting_/ Hulk set override lifetime.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doOverrideHulkLifetime overrides the global vehicle-hulk lifetime in seconds; negative reverts
    to default.

    '
  source: ScriptActions.cpp:6191
  dispatch: ScriptActions.cpp:7617
  gotchas: []
  notes: ''
- name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT
  id: 190
  internal_name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT
  ui_name: Team_/ Execute script sequentially -- start.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SCRIPT
  behavior: 'doTeamStartSequentialScript binds the script to the team.

    '
  source: ScriptActions.cpp:4851
  dispatch: ScriptActions.cpp:7351
  gotchas: []
  notes: ''
- name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
  id: 191
  internal_name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
  ui_name: Team_/ Execute script sequentially -- looping.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SCRIPT
  - INT
  behavior: 'doTeamStartSequentialScript with looping count; 0 means forever.

    '
  source: ScriptActions.cpp:4851
  dispatch: ScriptActions.cpp:7355
  gotchas: []
  notes: ''
- name: TEAM_STOP_SEQUENTIAL_SCRIPT
  id: 192
  internal_name: TEAM_STOP_SEQUENTIAL_SCRIPT
  ui_name: Team_/ Execute script sequentially -- stop.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamStopSequentialScript cancels the team''s current sequential script.

    '
  source: ScriptActions.cpp:4889
  dispatch: ScriptActions.cpp:7359
  gotchas: []
  notes: ''
- name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT
  id: 187
  internal_name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT
  ui_name: Unit_/ Set a specific unit to execute a script sequentially.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SCRIPT
  behavior: 'doUnitStartSequentialScript binds the named script to the named unit; its actions execute
    one per frame, advancing only when the prior action''s wait condition (e.g. wait-for-not-contained)
    clears.

    '
  source: ScriptActions.cpp:4764
  dispatch: ScriptActions.cpp:7339
  gotchas:
  - Sequential scripts are how the game implements 'do A, then wait, then do B' chains. Param 'loops'
    is 0 == once.
  notes: ''
- name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
  id: 188
  internal_name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
  ui_name: Unit_/ Set a specific unit to execute a looping sequential script.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SCRIPT
  - INT
  behavior: 'doUnitStartSequentialScript with param2-1 loop count; 0 means forever.

    '
  source: ScriptActions.cpp:4764
  dispatch: ScriptActions.cpp:7343
  gotchas: []
  notes: ''
- name: UNIT_STOP_SEQUENTIAL_SCRIPT
  id: 189
  internal_name: UNIT_STOP_SEQUENTIAL_SCRIPT
  ui_name: Unit_/ Set a specific unit to stop executing a sequential script.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doUnitStopSequentialScript cancels the unit''s current sequential script.

    '
  source: ScriptActions.cpp:4789
  dispatch: ScriptActions.cpp:7347
  gotchas: []
  notes: ''
```

### Timers / counters / flags

```yaml
- name: ADD_TO_MSEC_TIMER
  id: 151
  internal_name: ADD_TO_MSEC_TIMER
  ui_name: Scripting_/Timer/Seconds countdown timer -- add seconds.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - COUNTER
  behavior: 'ScriptEngine::adjustTimer(action, ms=true, add=true) adds N seconds to the named timer.

    '
  source: ScriptEngine.cpp:6791
  dispatch: ScriptEngine.cpp:7645
  gotchas: []
  notes: ''
- name: DECREMENT_COUNTER
  id: 16
  internal_name: DECREMENT_COUNTER
  ui_name: Scripting_/Counters/Decrement counter.
  untested_label: false
  obsolete: false
  params:
  - INT
  - COUNTER
  behavior: 'ScriptEngine::subCounter subtracts the integer from the named counter.

    '
  source: ScriptEngine.cpp:6440
  dispatch: ScriptEngine.cpp:7637
  gotchas: []
  notes: ''
- name: DISABLE_COUNTDOWN_TIMER_DISPLAY
  id: 163
  internal_name: DISABLE_COUNTDOWN_TIMER_DISPLAY
  ui_name: Scripting_/ Timer -- hide all timers from the user.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDisableCountdownTimerDisplay hides the timer-display HUD.

    '
  source: ScriptActions.cpp:4141
  dispatch: ScriptActions.cpp:7206
  gotchas: []
  notes: ''
- name: DISPLAY_COUNTDOWN_TIMER
  id: 160
  internal_name: DISPLAY_COUNTDOWN_TIMER
  ui_name: Scripting_/ Timer -- display an individual timer to the user.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - LOCALIZED_TEXT
  behavior: 'doDisplayCountdownTimer creates an on-screen counter UI showing the named timer with localized
    label text.

    '
  source: ScriptActions.cpp:4125
  dispatch: ScriptActions.cpp:7190
  gotchas: []
  notes: ''
- name: DISPLAY_COUNTER
  id: 236
  internal_name: DISPLAY_COUNTER
  ui_name: Scripting_/ Counter -- display an individual counter to the user.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - LOCALIZED_TEXT
  behavior: 'doDisplayCounter creates an on-screen counter UI for the named counter with a localized label.

    '
  source: ScriptActions.cpp:4109
  dispatch: ScriptActions.cpp:7198
  gotchas: []
  notes: ''
- name: ENABLE_COUNTDOWN_TIMER_DISPLAY
  id: 162
  internal_name: ENABLE_COUNTDOWN_TIMER_DISPLAY
  ui_name: Scripting_/ Timer -- display all timers to the user.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doEnableCountdownTimerDisplay shows the timer-display HUD.

    '
  source: ScriptActions.cpp:4149
  dispatch: ScriptActions.cpp:7210
  gotchas: []
  notes: ''
- name: INCREMENT_COUNTER
  id: 15
  internal_name: INCREMENT_COUNTER
  ui_name: Scripting_/Counters/Increment counter.
  untested_label: false
  obsolete: false
  params:
  - INT
  - COUNTER
  behavior: 'ScriptEngine::addCounter adds the integer parameter to the named counter.

    '
  source: ScriptEngine.cpp:6425
  dispatch: ScriptEngine.cpp:7636
  gotchas: []
  notes: ''
- name: RESTART_TIMER
  id: 150
  internal_name: RESTART_TIMER
  ui_name: Scripting_/Timer/Timer -- restart stopped.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  behavior: 'ScriptEngine::restartTimer resumes a previously stopped timer from its remembered value.

    '
  source: ScriptEngine.cpp:6775
  dispatch: ScriptEngine.cpp:7640
  gotchas: []
  notes: ''
- name: SET_COUNTER
  id: 2
  internal_name: SET_COUNTER
  ui_name: Scripting_/Counters/Set counter to a value
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - INT
  behavior: 'Sets the named counter to the integer parameter via ScriptEngine::setCounter.

    '
  source: ScriptEngine.cpp:6357
  dispatch: ScriptEngine.cpp:7634
  gotchas: []
  notes: ''
- name: SET_FLAG
  id: 1
  internal_name: SET_FLAG
  ui_name: Scripting_/Flags/Set flag to value
  untested_label: false
  obsolete: false
  params:
  - FLAG
  - BOOLEAN
  behavior: 'Sets the named script flag to the boolean parameter via ScriptEngine::setFlag.

    '
  source: ScriptEngine.cpp:6484
  dispatch: ScriptEngine.cpp:7638
  gotchas: []
  notes: ''
- name: SET_MILLISECOND_TIMER
  id: 20
  internal_name: SET_MILLISECOND_TIMER
  ui_name: Scripting_/Timer/Seconds countdown timer -- set.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - REAL
  behavior: 'ScriptEngine::setTimer with millisecondTimer=true; expires after the given seconds.

    '
  source: ScriptEngine.cpp:6732
  dispatch: ScriptEngine.cpp:7642
  gotchas: []
  notes: ''
- name: SET_RANDOM_MSEC_TIMER
  id: 148
  internal_name: SET_RANDOM_MSEC_TIMER
  ui_name: Scripting_/Timer/Seconds countdown timer -- set random.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - REAL
  - REAL
  behavior: 'ScriptEngine::setTimer with millisecondTimer=true, random=true; expires uniformly between
    min and max seconds.

    '
  source: ScriptEngine.cpp:6732
  dispatch: ScriptEngine.cpp:7644
  gotchas: []
  notes: ''
- name: SET_RANDOM_TIMER
  id: 147
  internal_name: SET_RANDOM_TIMER
  ui_name: Scripting_/Timer/Frame countdown timer -- set random.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - INT
  - INT
  behavior: 'ScriptEngine::setTimer with random=true; expires uniformly between min and max frame counts.

    '
  source: ScriptEngine.cpp:6732
  dispatch: ScriptEngine.cpp:7643
  gotchas: []
  notes: ''
- name: SET_TIMER
  id: 6
  internal_name: SET_TIMER
  ui_name: Scripting_/Timer/Frame countdown timer -- set.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  - INT
  behavior: 'Calls ScriptEngine::setTimer(action, millisecondTimer=false, random=false). Starts a frame-based
    countdown timer with the given expiry frame count.

    '
  source: ScriptEngine.cpp:6732
  dispatch: ScriptEngine.cpp:7641
  gotchas: []
  notes: ''
- name: STOP_TIMER
  id: 149
  internal_name: STOP_TIMER
  ui_name: Scripting_/Timer/Timer -- stop.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  behavior: 'ScriptEngine::pauseTimer freezes the named timer at its current value.

    '
  source: ScriptEngine.cpp:6761
  dispatch: ScriptEngine.cpp:7639
  gotchas: []
  notes: ''
- name: SUB_FROM_MSEC_TIMER
  id: 152
  internal_name: SUB_FROM_MSEC_TIMER
  ui_name: Scripting_/Timer/Seconds countdown timer -- subtract seconds.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - COUNTER
  behavior: 'ScriptEngine::adjustTimer(action, ms=true, add=false) subtracts N seconds.

    '
  source: ScriptEngine.cpp:6791
  dispatch: ScriptEngine.cpp:7646
  gotchas: []
  notes: ''
```

### Player money / supply

```yaml
- name: PLAYER_GIVE_MONEY
  id: 155
  internal_name: PLAYER_GIVE_MONEY
  ui_name: Player_/ Gives/takes from player's money.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doPlayerGiveMoney adds (or subtracts, with negative N) cash to the side.

    '
  source: ScriptActions.cpp:4088
  dispatch: ScriptActions.cpp:7186
  gotchas: []
  notes: ''
- name: PLAYER_SELL_EVERYTHING
  id: 61
  internal_name: PLAYER_SELL_EVERYTHING
  ui_name: Player_/Set/Set a player to sell everything.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerSellEverything sells all of the side''s structures, refunding cash per Sellable behavior.

    '
  source: ScriptActions.cpp:2238
  dispatch: ScriptActions.cpp:6818
  gotchas: []
  notes: ''
- name: PLAYER_SET_MONEY
  id: 154
  internal_name: PLAYER_SET_MONEY
  ui_name: Player_/ Set player's money.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doPlayerSetMoney sets the side''s cash to N.

    '
  source: ScriptActions.cpp:4069
  dispatch: ScriptActions.cpp:7183
  gotchas: []
  notes: ''
- name: RESUME_SUPPLY_TRUCKING
  id: 247
  internal_name: RESUME_SUPPLY_TRUCKING
  ui_name: Scripting_/Idle or Restart/All idle Supply Trucks attempt to resume supply routes.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doResumeSupplyTrucking unsticks idle Supply Trucks and resumes their default supply route.

    '
  source: ScriptActions.cpp:3326
  dispatch: ScriptActions.cpp:7030
  gotchas: []
  notes: ''
- name: WAREHOUSE_SET_VALUE
  id: 212
  internal_name: WAREHOUSE_SET_VALUE
  ui_name: Unit_/ Set cash value of Warehouse.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doSetWarehouseValue sets the cash worth held inside the named Supply Warehouse.

    '
  source: ScriptActions.cpp:5193
  dispatch: ScriptActions.cpp:7423
  gotchas: []
  notes: ''
```

### Player upgrades / science / tech

```yaml
- name: PLAYER_ADD_RANKLEVEL
  id: 273
  internal_name: PLAYER_ADD_RANKLEVEL
  ui_name: Player_/Experience/Add or Subtract Rank Levels.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doPlayerAddRankLevels adjusts the side''s General rank by N (can be negative).

    '
  source: ScriptActions.cpp:6038
  dispatch: ScriptActions.cpp:7543
  gotchas: []
  notes: ''
- name: PLAYER_ADD_SKILLPOINTS
  id: 272
  internal_name: PLAYER_ADD_SKILLPOINTS
  ui_name: Player_/Experience/Add or Subtract Skill Points.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doPlayerAddSkillPoints adjusts the side''s General skill points by N (can be negative).

    '
  source: ScriptActions.cpp:6029
  dispatch: ScriptActions.cpp:7540
  gotchas: []
  notes: ''
- name: PLAYER_AFFECT_RECEIVING_EXPERIENCE
  id: 310
  internal_name: PLAYER_AFFECT_RECEIVING_EXPERIENCE
  ui_name: Player_/ Change the modifier to generals experience that a player receives.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - REAL
  behavior: 'doAffectSkillPointsModifier multiplies the rate at which the side accumulates General experience
    (0.0 disables, 1.0 normal).

    '
  source: ScriptActions.cpp:6467
  dispatch: ScriptActions.cpp:7665
  gotchas: []
  notes: ''
- name: PLAYER_DISABLE_BASE_CONSTRUCTION
  id: 62
  internal_name: PLAYER_DISABLE_BASE_CONSTRUCTION
  ui_name: Player_/Build/Set a player to be unable to build buildings.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerDisableBaseConstruction sets the side''s m_canBuildBase=false; dozers can''t place
    new buildings.

    '
  source: ScriptActions.cpp:2251
  dispatch: ScriptActions.cpp:6821
  gotchas: []
  notes: ''
- name: PLAYER_DISABLE_UNIT_CONSTRUCTION
  id: 64
  internal_name: PLAYER_DISABLE_UNIT_CONSTRUCTION
  ui_name: Player_/Build/Set a player to be unable to build units.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerDisableUnitConstruction sets the side''s m_canBuildUnits=false; factories accept
    no new orders.

    '
  source: ScriptActions.cpp:2277
  dispatch: ScriptActions.cpp:6827
  gotchas: []
  notes: ''
- name: PLAYER_ENABLE_BASE_CONSTRUCTION
  id: 65
  internal_name: PLAYER_ENABLE_BASE_CONSTRUCTION
  ui_name: Player_/Build/Set a player to be able to build buildings.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerEnableBaseConstruction sets the side''s m_canBuildBase=true.

    '
  source: ScriptActions.cpp:2290
  dispatch: ScriptActions.cpp:6830
  gotchas: []
  notes: ''
- name: PLAYER_ENABLE_UNIT_CONSTRUCTION
  id: 67
  internal_name: PLAYER_ENABLE_UNIT_CONSTRUCTION
  ui_name: Player_/Build/Set a player to be able to build units.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerEnableUnitConstruction sets the side''s m_canBuildUnits=true.

    '
  source: ScriptActions.cpp:2335
  dispatch: ScriptActions.cpp:6839
  gotchas: []
  notes: ''
- name: PLAYER_GRANT_SCIENCE
  id: 276
  internal_name: PLAYER_GRANT_SCIENCE
  ui_name: Player_/Science/Grant a Science to a given Player (ignoring prerequisites).
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SCIENCE
  behavior: 'doPlayerGrantScience grants the named Science to the side, ignoring point cost and prereqs.

    '
  source: ScriptActions.cpp:6063
  dispatch: ScriptActions.cpp:7552
  gotchas: []
  notes: ''
- name: PLAYER_PURCHASE_SCIENCE
  id: 277
  internal_name: PLAYER_PURCHASE_SCIENCE
  ui_name: Player_/Science/Player attempts to purchase a Science.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SCIENCE
  behavior: 'doPlayerPurchaseScience attempts the standard purchase: only succeeds if prereqs and points
    are satisfied.

    '
  source: ScriptActions.cpp:6075
  dispatch: ScriptActions.cpp:7555
  gotchas: []
  notes: ''
- name: PLAYER_SCIENCE_AVAILABILITY
  id: 298
  internal_name: PLAYER_SCIENCE_AVAILABILITY
  ui_name: Player_/Science/Set science availability.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SCIENCE
  - SCIENCE_AVAILABILITY
  behavior: 'doPlayerSetScienceAvailability sets a per-side per-Science availability flag (Available,
    Disabled, Hidden).

    '
  source: ScriptActions.cpp:6087
  dispatch: ScriptActions.cpp:7558
  gotchas: []
  notes: ''
- name: PLAYER_SELECT_SKILLSET
  id: 301
  internal_name: PLAYER_SELECT_SKILLSET
  ui_name: Player_/ Set the skillset for a computer player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doAffectPlayerSkillset switches the AI side''s General skillset/loadout to the numbered preset
    (1-5).

    '
  source: ScriptActions.cpp:6369
  dispatch: ScriptActions.cpp:7645
  gotchas: []
  notes: ''
- name: PLAYER_SET_RANKLEVEL
  id: 274
  internal_name: PLAYER_SET_RANKLEVEL
  ui_name: Player_/Experience/Set Rank Level.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doPlayerSetRankLevel sets the side''s General rank to N exactly.

    '
  source: ScriptActions.cpp:6047
  dispatch: ScriptActions.cpp:7546
  gotchas: []
  notes: ''
- name: PLAYER_SET_RANKLEVELLIMIT
  id: 275
  internal_name: PLAYER_SET_RANKLEVELLIMIT
  ui_name: Map_/Experience/Set Rank Level Limit for current Map.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'doMapSetRankLevelLimit sets the maximum allowed rank for the current map.

    '
  source: ScriptActions.cpp:6056
  dispatch: ScriptActions.cpp:7549
  gotchas: []
  notes: ''
- name: TECHTREE_MODIFY_BUILDABILITY_OBJECT
  id: 211
  internal_name: TECHTREE_MODIFY_BUILDABILITY_OBJECT
  ui_name: Map_/ Adjust the tech tree for a specific object type.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - BUILDABLE
  behavior: 'doModifyBuildableStatus changes whether a specific OBJECT_TYPE is buildable (Yes / No / Only).

    '
  source: ScriptActions.cpp:5149
  dispatch: ScriptActions.cpp:7414
  gotchas: []
  notes: ''
```

### Player factories / production / state

```yaml
- name: PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS
  id: 271
  internal_name: PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS
  ui_name: Player_/ Create team from all captured units.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  behavior: 'doCreateTeamFromCapturedUnits collects every unit captured by the side into the named team
    template.

    '
  source: ScriptActions.cpp:6019
  dispatch: ScriptActions.cpp:7537
  gotchas: []
  notes: ''
- name: PLAYER_DISABLE_FACTORIES
  id: 63
  internal_name: PLAYER_DISABLE_FACTORIES
  ui_name: Player_/Build/Set a player to be unable to build from a specific building.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  behavior: 'doPlayerDisableFactories disables one specific OBJECT_TYPE factory for the side; queues are
    cancelled.

    '
  source: ScriptActions.cpp:2264
  dispatch: ScriptActions.cpp:6824
  gotchas: []
  notes: ''
- name: PLAYER_ENABLE_FACTORIES
  id: 66
  internal_name: PLAYER_ENABLE_FACTORIES
  ui_name: Player_/Build/Set a player to be able to build from a specific building.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  behavior: 'doPlayerEnableFactories re-enables one specific OBJECT_TYPE factory for the side.

    '
  source: ScriptActions.cpp:2304
  dispatch: ScriptActions.cpp:6833
  gotchas: []
  notes: ''
- name: PLAYER_EXCLUDE_FROM_SCORE_SCREEN
  id: 311
  internal_name: PLAYER_EXCLUDE_FROM_SCORE_SCREEN
  ui_name: Player_/Score/Exclude this player from the score screen.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerExcludeFromScoreScreen omits the side from the post-game score screen.

    '
  source: ''
  dispatch: ScriptActions.cpp:6951
  gotchas:
  - Used in campaign for non-player entities.
  notes: ''
- name: PLAYER_EXIT_ALL_BUILDINGS
  id: 111
  internal_name: PLAYER_EXIT_ALL_BUILDINGS
  ui_name: Player_/Garrison/All units leave their garrisons.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerExitAllBuildings empties every garrisoned building owned by the side.

    '
  source: ScriptActions.cpp:3824
  dispatch: ScriptActions.cpp:7078
  gotchas: []
  notes: ''
- name: PLAYER_GARRISON_ALL_BUILDINGS
  id: 110
  internal_name: PLAYER_GARRISON_ALL_BUILDINGS
  ui_name: Player_/Garrison/Garrison as many buildings as player has units for.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerGarrisonAllBuildings fills as many garrisonable buildings as the side has eligible
    units for.

    '
  source: ScriptActions.cpp:3810
  dispatch: ScriptActions.cpp:7075
  gotchas: []
  notes: ''
- name: PLAYER_HUNT
  id: 96
  internal_name: PLAYER_HUNT
  ui_name: Player_/Hunt/Set all of a player's units to hunt.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerHunt sets every team owned by the side to AI_HUNT.

    '
  source: ScriptActions.cpp:2225
  dispatch: ScriptActions.cpp:6815
  gotchas: []
  notes: ''
- name: PLAYER_KILL
  id: 75
  internal_name: PLAYER_KILL
  ui_name: Player_/Damage or Remove/Kill a player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doPlayerKill applies lethal damage to all of the side''s units and structures.

    '
  source: ScriptActions.cpp:2583
  dispatch: ScriptActions.cpp:6881
  gotchas: []
  notes: ''
- name: PLAYER_RELATES_PLAYER
  id: 86
  internal_name: PLAYER_RELATES_PLAYER
  ui_name: Player_/Alliances/Change how a player relates to another player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SIDE
  - RELATION
  behavior: 'doPlayerRelatesPlayer sets the diplomacy relationship between two sides (ENEMIES/NEUTRAL/ALLIES).

    '
  source: ''
  dispatch: ScriptActions.cpp:6960
  gotchas: []
  notes: ''
- name: PLAYER_REMOVE_OVERRIDE_RELATION_TO_TEAM
  id: 186
  internal_name: PLAYER_REMOVE_OVERRIDE_RELATION_TO_TEAM
  ui_name: Player_/ Remove an override to a player's relationship to another team.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  behavior: 'doPlayerRemoveOverrideRelationToTeam clears that override.

    '
  source: ScriptActions.cpp:4716
  dispatch: ScriptActions.cpp:7302
  gotchas: []
  notes: ''
- name: PLAYER_REPAIR_NAMED_STRUCTURE
  id: 253
  internal_name: PLAYER_REPAIR_NAMED_STRUCTURE
  ui_name: Player_/ Repair named bridge or structure.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - UNIT
  behavior: 'doPlayerRepairNamedStructure dispatches a Dozer of the side to repair the named building/bridge.

    '
  source: ScriptActions.cpp:2317
  dispatch: ScriptActions.cpp:6836
  gotchas: []
  notes: ''
- name: PLAYER_SET_OVERRIDE_RELATION_TO_TEAM
  id: 185
  internal_name: PLAYER_SET_OVERRIDE_RELATION_TO_TEAM
  ui_name: Player_/ Override a player's relationship to another team.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  - RELATION
  behavior: 'doPlayerSetOverrideRelationToTeam overrides the player-vs-team diplomacy.

    '
  source: ScriptActions.cpp:4704
  dispatch: ScriptActions.cpp:7296
  gotchas: []
  notes: ''
- name: PLAYER_TRANSFER_OWNERSHIP_PLAYER
  id: 84
  internal_name: PLAYER_TRANSFER_OWNERSHIP_PLAYER
  ui_name: Player_/Transfer/Transfer assets from one player to another player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SIDE
  behavior: 'doTransferOwnershipFromPlayerToPlayer reassigns every unit/building of side A to side B.

    '
  source: ScriptActions.cpp:2844
  dispatch: ScriptActions.cpp:6945
  gotchas: []
  notes: ''
```

### AI player

```yaml
- name: AI_PLAYER_BUILD_SUPPLY_CENTER
  id: 285
  internal_name: AI_PLAYER_BUILD_SUPPLY_CENTER
  ui_name: Player_/AI/AI player build near a supply source.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  - INT
  behavior: 'doBuildSupplyCenter tells the AI side to build the given supply-center OBJECT_TYPE near a
    supply pile holding at least N resources.

    '
  source: ScriptActions.cpp:1106
  dispatch: ScriptActions.cpp:6596
  gotchas: []
  notes: ''
- name: AI_PLAYER_BUILD_TYPE_NEAREST_TEAM
  id: 343
  internal_name: AI_PLAYER_BUILD_TYPE_NEAREST_TEAM
  ui_name: Player_/AI/AI player build nearest specified team.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - OBJECT_TYPE
  - TEAM
  behavior: 'doBuildObjectNearestTeam tells the AI side to build the given OBJECT_TYPE near the indicated
    team (typically a defensive structure near a base).

    '
  source: ScriptActions.cpp:1117
  dispatch: ScriptActions.cpp:6599
  gotchas: []
  notes: ''
- name: AI_PLAYER_BUILD_UPGRADE
  id: 286
  internal_name: AI_PLAYER_BUILD_UPGRADE
  ui_name: Player_/AI/AI player build an upgrade.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - UPGRADE
  behavior: 'doBuildUpgrade tells the AI side to research the named upgrade.

    '
  source: ScriptActions.cpp:1130
  dispatch: ScriptActions.cpp:6602
  gotchas: []
  notes: ''
```

### Skirmish-specific

```yaml
- name: SKIRMISH_ATTACK_NEAREST_GROUP_WITH_VALUE
  id: 257
  internal_name: SKIRMISH_ATTACK_NEAREST_GROUP_WITH_VALUE
  ui_name: Skirmish_/ Team attacks nearest group matching value comparison.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMPARISON
  - INT
  behavior: 'doSkirmishAttackNearestGroupWithValue tells the team to attack the nearest enemy group whose
    total cash value matches the COMPARISON/INT condition (LESS, EQUAL, GREATER, etc.).

    '
  source: ScriptActions.cpp:5448
  dispatch: ScriptActions.cpp:7478
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_BUILD_BASE_DEFENSE_FLANK
  id: 254
  internal_name: SKIRMISH_BUILD_BASE_DEFENSE_FLANK
  ui_name: Skirmish Only_/Build/Build base defense on flank perimeter.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doBuildBaseDefense(true) queues one additional perimeter defense at the flank.

    '
  source: ScriptActions.cpp:1142
  dispatch: ScriptActions.cpp:6608
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_BUILD_BASE_DEFENSE_FRONT
  id: 250
  internal_name: SKIRMISH_BUILD_BASE_DEFENSE_FRONT
  ui_name: Skirmish Only_/Build/Build base defense on front perimeter.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doBuildBaseDefense(false) queues one additional perimeter defense at the AI''s front position.

    '
  source: ScriptActions.cpp:1142
  dispatch: ScriptActions.cpp:6605
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_BUILD_BUILDING
  id: 244
  internal_name: SKIRMISH_BUILD_BUILDING
  ui_name: Skirmish Only_/ Build a building.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  behavior: 'doBuildBuilding queues a single building of the given OBJECT_TYPE for the AI controlling
    player; placement is chosen by skirmish base layout heuristics.

    '
  source: ScriptActions.cpp:1094
  dispatch: ScriptActions.cpp:6593
  gotchas:
  - 'Skirmish-specific: only meaningful for AI players in skirmish/multiplayer.'
  notes: ''
- name: SKIRMISH_BUILD_STRUCTURE_FLANK
  id: 256
  internal_name: SKIRMISH_BUILD_STRUCTURE_FLANK
  ui_name: Skirmish Only_/Build/Build structure on flank perimeter.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  behavior: 'doBuildBaseStructure(name, true) queues a structure at the flank.

    '
  source: ScriptActions.cpp:1154
  dispatch: ScriptActions.cpp:6614
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_BUILD_STRUCTURE_FRONT
  id: 255
  internal_name: SKIRMISH_BUILD_STRUCTURE_FRONT
  ui_name: Skirmish Only_/Build/Build structure on front perimeter.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  behavior: 'doBuildBaseStructure(name, false) queues a structure of the given OBJECT_TYPE at the AI''s
    front.

    '
  source: ScriptActions.cpp:1154
  dispatch: ScriptActions.cpp:6611
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST
  id: 251
  internal_name: SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST
  ui_name: Skirmish_/ Special power -- fire at enemy's highest cost area.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - SPECIAL_POWER
  behavior: 'doSkirmishFireSpecialPowerAtMostCost fires the named special power at the enemy''s highest-cost
    concentration of structures and units.

    '
  source: ScriptActions.cpp:4231
  dispatch: ScriptActions.cpp:7234
  gotchas:
  - Skirmish only; AI-only.
  notes: ''
- name: SKIRMISH_FOLLOW_APPROACH_PATH
  id: 245
  internal_name: SKIRMISH_FOLLOW_APPROACH_PATH
  ui_name: Skirmish Only_/Move/Team follow approach path.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SKIRMISH_WAYPOINT_PATH
  - BOOLEAN
  behavior: 'doTeamFollowSkirmishApproachPath orders the team along a faction approach path defined in
    the map''s skirmish setup.

    '
  source: ScriptActions.cpp:1700
  dispatch: ScriptActions.cpp:6581
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_MOVE_TO_APPROACH_PATH
  id: 249
  internal_name: SKIRMISH_MOVE_TO_APPROACH_PATH
  ui_name: Skirmish Only_/Move/Team move to approach path.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SKIRMISH_WAYPOINT_PATH
  behavior: 'doTeamMoveToSkirmishApproachPath moves the team to the start of the named approach path.

    '
  source: ScriptActions.cpp:1767
  dispatch: ScriptActions.cpp:6586
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_PERFORM_COMMANDBUTTON_ON_MOST_VALUABLE_OBJECT
  id: 258
  internal_name: SKIRMISH_PERFORM_COMMANDBUTTON_ON_MOST_VALUABLE_OBJECT
  ui_name: Skirmish_/ Team performs command ability on most valuable object.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - REAL
  - BOOLEAN
  behavior: 'doSkirmishCommandButtonOnMostValuable orders the team to use the command button on the most
    expensive enemy within the radius; param4 picks ''all valid sources'' vs ''first only''.

    '
  source: ScriptActions.cpp:5481
  dispatch: ScriptActions.cpp:7482
  gotchas:
  - Skirmish only.
  notes: ''
- name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_ALL
  id: 259
  internal_name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_ALL
  ui_name: Skirmish_/ Delay a sequential script until the specified command ability is ready - all.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'Stays on the current sequential-script step until every team member''s command button is
    ready.

    '
  source: ''
  dispatch: ScriptActions.cpp:7486
  gotchas:
  - Hits DEBUG_CRASH if executed outside a sequential script context (ScriptActions.cpp:7488).
  notes: ''
- name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_PARTIAL
  id: 260
  internal_name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_PARTIAL
  ui_name: Skirmish_/ Delay a sequential script until the specified command ability is ready - partial.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'Stays on the current sequential-script step until at least one team member''s command button
    is ready.

    '
  source: ''
  dispatch: ScriptActions.cpp:7491
  gotchas:
  - Hits DEBUG_CRASH outside a sequential script (ScriptActions.cpp:7493).
  notes: ''
```

### Team production / queueing

```yaml
- name: BUILD_TEAM
  id: 69
  internal_name: BUILD_TEAM
  ui_name: Team_/AI/Start building a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doBuildTeam tells the team''s controlling player''s AI to start building this team''s units
    (queueing them at appropriate factories) and execute its on-build script when done.

    '
  source: ScriptActions.cpp:2357
  dispatch: ScriptActions.cpp:6845
  gotchas: []
  notes: ''
- name: RECRUIT_TEAM
  id: 177
  internal_name: RECRUIT_TEAM
  ui_name: Team_/Create/Recruit a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - REAL
  behavior: 'doRecruitTeam attempts to staff the named team template with already-existing recruitable
    units within param2 distance.

    '
  source: ScriptActions.cpp:2371
  dispatch: ScriptActions.cpp:6617
  gotchas: []
  notes: ''
- name: TEAM_AVAILABLE_FOR_RECRUITMENT
  id: 91
  internal_name: TEAM_AVAILABLE_FOR_RECRUITMENT
  ui_name: Team_/AI/Set whether members of a team can be recruited into another team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - BOOLEAN
  behavior: 'doTeamAvailableForRecruitment sets each team member''s AI to allow (or forbid) being recruited
    into other teams via TEAM_COLLECT_NEARBY_FOR_TEAM.

    '
  source: ScriptActions.cpp:3201
  dispatch: ScriptActions.cpp:7018
  gotchas: []
  notes: ''
- name: TEAM_DECREASE_PRIORITY
  id: 235
  internal_name: TEAM_DECREASE_PRIORITY
  ui_name: Team_/AI/Reduce priority by Failure Priority Decrease amount.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamDecreasePriority subtracts the team''s FailurePriorityDecrease from its current AI
    priority.

    '
  source: ScriptActions.cpp:2481
  dispatch: ScriptActions.cpp:6869
  gotchas: []
  notes: ''
- name: TEAM_INCREASE_PRIORITY
  id: 234
  internal_name: TEAM_INCREASE_PRIORITY
  ui_name: Team_/AI/Increase priority by Success Priority Increase amount.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamIncreasePriority adds the team''s SuccessPriorityIncrease (from team template) to its
    current AI priority.

    '
  source: ScriptActions.cpp:2459
  dispatch: ScriptActions.cpp:6866
  gotchas: []
  notes: ''
```

### Team behavior — attack & hunt

```yaml
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NAMED
  id: 262
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NAMED
  ui_name: Team_/ Use command ability -- all -- named enemy
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - UNIT
  behavior: 'doTeamUseCommandButtonOnNamed: every team member fires the command button at the named target.

    '
  source: ScriptActions.cpp:5548
  dispatch: ScriptActions.cpp:7510
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING
  id: 266
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING
  ui_name: Team_/ Use command ability -- all -- nearest enemy building.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamUseCommandButtonOnNearestBuilding: each member targets the nearest enemy building.

    '
  source: ScriptActions.cpp:5744
  dispatch: ScriptActions.cpp:7522
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING_CLASS
  id: 267
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING_CLASS
  ui_name: Team_/ Use command ability -- all -- nearest enemy building kindof.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - KIND_OF_PARAM
  behavior: 'doTeamUseCommandButtonOnNearestBuildingClass: each member targets the nearest enemy building
    matching the KindOf flag.

    '
  source: ScriptActions.cpp:5795
  dispatch: ScriptActions.cpp:7525
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_UNIT
  id: 263
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_UNIT
  ui_name: Team_/ Use command ability -- all -- nearest enemy unit
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamUseCommandButtonOnNearestEnemy: each member targets its nearest enemy unit.

    '
  source: ScriptActions.cpp:5591
  dispatch: ScriptActions.cpp:7513
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_GARRISONED_BUILDING
  id: 264
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_GARRISONED_BUILDING
  ui_name: Team_/ Use command ability -- all -- nearest enemy garrisoned building.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamUseCommandButtonOnNearestGarrisonedBuilding: each member targets the nearest enemy
    garrisoned building.

    '
  source: ScriptActions.cpp:5641
  dispatch: ScriptActions.cpp:7516
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_KINDOF
  id: 265
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_KINDOF
  ui_name: Team_/ Use command ability -- all -- nearest enemy object with kind of.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - KIND_OF_PARAM
  behavior: 'doTeamUseCommandButtonOnNearestKindof: each member targets the nearest enemy matching the
    KindOf flag.

    '
  source: ScriptActions.cpp:5693
  dispatch: ScriptActions.cpp:7519
  gotchas: []
  notes: ''
- name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_OBJECTTYPE
  id: 268
  internal_name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_OBJECTTYPE
  ui_name: Team_/ Use command ability -- all -- nearest object type.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - OBJECT_TYPE
  behavior: 'doTeamUseCommandButtonOnNearestObjectType: each member targets the nearest object of the
    given type.

    '
  source: ScriptActions.cpp:5847
  dispatch: ScriptActions.cpp:7528
  gotchas: []
  notes: ''
- name: TEAM_ATTACK_AREA
  id: 49
  internal_name: TEAM_ATTACK_AREA
  ui_name: Team_/Attack/Set to attack -- trigger area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  behavior: 'doTeamAttackArea orders the team to attack anything in the named trigger area.

    '
  source: ScriptActions.cpp:1415
  dispatch: ScriptActions.cpp:6764
  gotchas: []
  notes: ''
- name: TEAM_ATTACK_NAMED
  id: 50
  internal_name: TEAM_ATTACK_NAMED
  ui_name: Team_/Attack/Set to attack -- specific unit.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - UNIT
  behavior: 'doTeamAttackNamed orders the team to attack a specific named unit.

    '
  source: ScriptActions.cpp:1446
  dispatch: ScriptActions.cpp:6767
  gotchas: []
  notes: ''
- name: TEAM_ATTACK_TEAM
  id: 33
  internal_name: TEAM_ATTACK_TEAM
  ui_name: Team_/Attack/Set to attack -- another team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM
  behavior: 'doTeamAttackTeam orders teamA to attack any visible member of teamB. Implementation looks
    up both teams and issues an AI attack-object command.

    '
  source: ScriptActions.cpp:1038
  dispatch: ScriptActions.cpp:6724
  gotchas: []
  notes: ''
- name: TEAM_FOLLOW_WAYPOINTS
  id: 36
  internal_name: TEAM_FOLLOW_WAYPOINTS
  ui_name: Team_/Move/Set to follow a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT_PATH
  - BOOLEAN
  behavior: 'doTeamFollowWaypoints orders the team to follow the waypoint path starting at the given waypoint;
    param2 controls ''as a team'' (move together) vs individually.

    '
  source: ScriptActions.cpp:1819
  dispatch: ScriptActions.cpp:6567
  gotchas: []
  notes: ''
- name: TEAM_FOLLOW_WAYPOINTS_EXACT
  id: 281
  internal_name: TEAM_FOLLOW_WAYPOINTS_EXACT
  ui_name: Team_/Move/Set to EXACTLY follow a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT_PATH
  - BOOLEAN
  behavior: 'doTeamFollowWaypointsExact orders the team to follow the waypoint chain hitting each point
    precisely (no smoothing).

    '
  source: ScriptActions.cpp:1870
  dispatch: ScriptActions.cpp:6572
  gotchas: []
  notes: ''
- name: TEAM_HUNT
  id: 60
  internal_name: TEAM_HUNT
  ui_name: Team_/Hunt/Set to hunt.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamHunt sets the team''s AI to AI_HUNT, causing all units to roam toward and engage enemies.
    Uses the team''s installed attack priority set if any.

    '
  source: ScriptActions.cpp:2055
  dispatch: ScriptActions.cpp:6809
  gotchas:
  - Without a TEAM_APPLY_ATTACK_PRIORITY_SET, hunt picks the nearest enemy.
  notes: ''
- name: TEAM_HUNT_WITH_COMMAND_BUTTON
  id: 278
  internal_name: TEAM_HUNT_WITH_COMMAND_BUTTON
  ui_name: Team_/Hunt/Set to hunt using commandbutton ability.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamHuntWithCommandButton sets the team to AI_HUNT, but uses the given command button (special
    weapon/ability) when engaging.

    '
  source: ScriptActions.cpp:2076
  dispatch: ScriptActions.cpp:6812
  gotchas: []
  notes: ''
- name: TEAM_PANIC
  id: 113
  internal_name: TEAM_PANIC
  ui_name: Team_/Move/Set to follow a waypoint path -- panic.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT_PATH
  behavior: 'doTeamPanic sets the team to PANIC along a waypoint path; units run with the panic-flee animation.

    '
  source: ScriptActions.cpp:2527
  dispatch: ScriptActions.cpp:6872
  gotchas: []
  notes: ''
- name: TEAM_PARTIAL_USE_COMMANDBUTTON
  id: 269
  internal_name: TEAM_PARTIAL_USE_COMMANDBUTTON
  ui_name: Team_/ Use command ability -- partial -- self.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamPartialUseCommandButton: a percentage (param0) of team members fire the named command
    button on themselves.

    '
  source: ScriptActions.cpp:5947
  dispatch: ScriptActions.cpp:7531
  gotchas: []
  notes: ''
- name: TEAM_USE_COMMANDBUTTON_ABILITY
  id: 241
  internal_name: TEAM_USE_COMMANDBUTTON_ABILITY
  ui_name: Team_/ Use commandbutton ability.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  behavior: 'doTeamUseCommandButtonAbility fires every team member''s command button without a target.

    '
  source: ScriptActions.cpp:4462
  dispatch: ScriptActions.cpp:7327
  gotchas: []
  notes: ''
- name: TEAM_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
  id: 239
  internal_name: TEAM_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
  ui_name: Team_/ Use commandbutton ability at a waypoint.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - WAYPOINT
  behavior: 'doTeamUseCommandButtonAbilityAtWaypoint orders every team member to fire the command button
    at a waypoint position.

    '
  source: ScriptActions.cpp:4532
  dispatch: ScriptActions.cpp:7335
  gotchas: []
  notes: ''
- name: TEAM_USE_COMMANDBUTTON_ABILITY_ON_NAMED
  id: 238
  internal_name: TEAM_USE_COMMANDBUTTON_ABILITY_ON_NAMED
  ui_name: Team_/ Use commandbutton ability on an object.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - COMMANDBUTTON_ALL_ABILITIES
  - UNIT
  behavior: 'doTeamUseCommandButtonAbilityOnNamed orders every team member to fire the command button
    at a named target.

    '
  source: ScriptActions.cpp:4494
  dispatch: ScriptActions.cpp:7331
  gotchas: []
  notes: ''
```

### Team behavior — move & path

```yaml
- name: MOVE_TEAM_TO
  id: 13
  internal_name: MOVE_TEAM_TO
  ui_name: Team_/Move/Set to move to a location.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT
  behavior: 'doMoveToWaypoint orders every team member to move to the named waypoint via AI guard/move
    command.

    '
  source: ScriptActions.cpp:410
  dispatch: ScriptActions.cpp:6558
  gotchas: []
  notes: ''
- name: TEAM_ENTER_NAMED
  id: 53
  internal_name: TEAM_ENTER_NAMED
  ui_name: Team_/Transport/Transport -- load team into specific transport.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - UNIT
  behavior: 'doTeamEnterNamed orders every team member to enter transport unit B.

    '
  source: ScriptActions.cpp:1559
  dispatch: ScriptActions.cpp:6776
  gotchas: []
  notes: ''
- name: TEAM_FACE_NAMED
  id: 305
  internal_name: TEAM_FACE_NAMED
  ui_name: Team_/ Set team to face another unit.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - UNIT
  behavior: 'doTeamFaceNamed has every team member rotate to face the unit.

    '
  source: ScriptActions.cpp:6285
  dispatch: ScriptActions.cpp:7629
  gotchas: []
  notes: ''
- name: TEAM_FACE_WAYPOINT
  id: 306
  internal_name: TEAM_FACE_WAYPOINT
  ui_name: Team_/ Set team to face a waypoint.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT
  behavior: 'doTeamFaceWaypoint has every team member rotate to face the waypoint.

    '
  source: ScriptActions.cpp:6314
  dispatch: ScriptActions.cpp:7633
  gotchas: []
  notes: ''
- name: TEAM_GUARD
  id: 58
  internal_name: TEAM_GUARD
  ui_name: Team_/Guard/Set to guard -- current location.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamGuard puts the team into AIGuard at the team''s current location.

    '
  source: ScriptActions.cpp:1942
  dispatch: ScriptActions.cpp:6794
  gotchas: []
  notes: ''
- name: TEAM_GUARD_AREA
  id: 204
  internal_name: TEAM_GUARD_AREA
  ui_name: Team_/Guard/Set to guard -- area.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TRIGGER_AREA
  behavior: 'doTeamGuardArea orders the team to AIGuard the polygon trigger area.

    '
  source: ScriptActions.cpp:2013
  dispatch: ScriptActions.cpp:6803
  gotchas: []
  notes: ''
- name: TEAM_GUARD_FOR_FRAMECOUNT
  id: 195
  internal_name: TEAM_GUARD_FOR_FRAMECOUNT
  ui_name: Team_/ Set to guard -- number of frames.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'Aliases doTeamIdleForFramecount in the dispatch (note: same impl as TEAM_IDLE_FOR_FRAMECOUNT,
    despite the name).

    '
  source: ScriptActions.cpp:4967
  dispatch: ScriptActions.cpp:7371
  gotchas:
  - 'Bug or design quirk: dispatcher calls doTeamIdleForFramecount for both TEAM_GUARD_FOR_FRAMECOUNT
    and TEAM_IDLE_FOR_FRAMECOUNT (ScriptActions.cpp:7372 and 7376). Effectively, neither truly ''guards''.'
  notes: ''
- name: TEAM_GUARD_IN_TUNNEL_NETWORK
  id: 322
  internal_name: TEAM_GUARD_IN_TUNNEL_NETWORK
  ui_name: Team_/ Set to guard - from inside tunnel network.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamGuardInTunnelNetwork has the team enter the nearest tunnel network and guard from inside.

    '
  source: ScriptActions.cpp:6396
  dispatch: ScriptActions.cpp:7677
  gotchas: []
  notes: ''
- name: TEAM_GUARD_OBJECT
  id: 203
  internal_name: TEAM_GUARD_OBJECT
  ui_name: Team_/Guard/Set to guard -- specific unit.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - UNIT
  behavior: 'doTeamGuardObject orders the team to AIGuard the named unit (will follow if it moves).

    '
  source: ScriptActions.cpp:1990
  dispatch: ScriptActions.cpp:6800
  gotchas: []
  notes: ''
- name: TEAM_GUARD_POSITION
  id: 202
  internal_name: TEAM_GUARD_POSITION
  ui_name: Team_/Guard/Set to guard -- location.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT
  behavior: 'doTeamGuardPosition orders the team to AIGuard at the given waypoint.

    '
  source: ScriptActions.cpp:1965
  dispatch: ScriptActions.cpp:6797
  gotchas: []
  notes: ''
- name: TEAM_GUARD_SUPPLY_CENTER
  id: 312
  internal_name: TEAM_GUARD_SUPPLY_CENTER
  ui_name: Team_/Guard/Set to guard a supply source.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'doGuardSupplyCenter has the team guard the closest supply pile that holds at least N resources,
    switching to a newly attacked pile if needed.

    '
  source: ScriptActions.cpp:6381
  dispatch: ScriptActions.cpp:7669
  gotchas:
  - Skirmish-flavored; intended for AI sides.
  notes: ''
- name: TEAM_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
  id: 228
  internal_name: TEAM_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
  ui_name: Team_/ Move team towards the nearest object of a specific type.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_TYPE
  - TRIGGER_AREA
  behavior: 'doMoveTeamTowardsNearest is per-member: each unit in the team moves toward its own nearest
    match.

    '
  source: ScriptActions.cpp:5327
  dispatch: ScriptActions.cpp:7470
  gotchas: []
  notes: ''
- name: TEAM_WAIT_FOR_NOT_CONTAINED_ALL
  id: 279
  internal_name: TEAM_WAIT_FOR_NOT_CONTAINED_ALL
  ui_name: Team_/ Delay a sequential script until the team is no longer contained - all
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'Holds the sequential-script step until every team member is no longer contained.

    '
  source: ''
  dispatch: ScriptActions.cpp:7496
  gotchas:
  - Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7498).
  notes: ''
- name: TEAM_WAIT_FOR_NOT_CONTAINED_PARTIAL
  id: 280
  internal_name: TEAM_WAIT_FOR_NOT_CONTAINED_PARTIAL
  ui_name: Team_/ Delay a sequential script until the team is no longer contained - partial
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'Holds the sequential-script step until at least one team member is no longer contained.

    '
  source: ''
  dispatch: ScriptActions.cpp:7501
  gotchas:
  - Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7503).
  notes: ''
- name: TEAM_WANDER
  id: 112
  internal_name: TEAM_WANDER
  ui_name: Team_/Move/Set to follow a waypoint path -- wander.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT_PATH
  behavior: 'doTeamWander sets the team to WANDER along the named waypoint path; AI picks any waypoint,
    then a random next neighbor.

    '
  source: ScriptActions.cpp:2430
  dispatch: ScriptActions.cpp:6860
  gotchas: []
  notes: ''
- name: TEAM_WANDER_IN_PLACE
  id: 233
  internal_name: TEAM_WANDER_IN_PLACE
  ui_name: Team_/Move/Set to wander around current location.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamWanderInPlace sets the team to wander randomly within a small radius of their current
    location.

    '
  source: ScriptActions.cpp:2503
  dispatch: ScriptActions.cpp:6863
  gotchas: []
  notes: ''
```

### Team behavior — state & control

```yaml
- name: TEAM_AFFECT_OBJECT_PANEL_FLAGS
  id: 300
  internal_name: TEAM_AFFECT_OBJECT_PANEL_FLAGS
  ui_name: Team_/ Affect flags set on object panel - all.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_PANEL_FLAG
  - BOOLEAN
  behavior: 'doAffectObjectPanelFlagsTeam does it for every team member.

    '
  source: ScriptActions.cpp:6354
  dispatch: ScriptActions.cpp:7641
  gotchas: []
  notes: ''
- name: TEAM_CAPTURE_NEAREST_UNOWNED_FACTION_UNIT
  id: 270
  internal_name: TEAM_CAPTURE_NEAREST_UNOWNED_FACTION_UNIT
  ui_name: Team_/ Capture unowned faction unit -- nearest.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamCaptureNearestUnownedFactionUnit: each team member tries to capture (Jarmen-Kell-style)
    the nearest unowned faction unit (vehicle whose pilot has been killed).

    '
  source: ScriptActions.cpp:5986
  dispatch: ScriptActions.cpp:7534
  gotchas: []
  notes: ''
- name: TEAM_COLLECT_NEARBY_FOR_TEAM
  id: 92
  internal_name: TEAM_COLLECT_NEARBY_FOR_TEAM
  ui_name: Team_/AI/Set to collect nearby units.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamCollectNearbyForTeam absorbs nearby recruitable, idle units of the same player into
    this team.

    '
  source: ScriptActions.cpp:3214
  dispatch: ScriptActions.cpp:7021
  gotchas: []
  notes: ''
- name: TEAM_CREATE_RADAR_EVENT
  id: 214
  internal_name: TEAM_CREATE_RADAR_EVENT
  ui_name: Radar_/Create Event/Create a radar event at a specific team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - RADAR_EVENT_TYPE
  behavior: 'doTeamCreateRadarEvent creates a radar event at the team''s centroid.

    '
  source: ScriptActions.cpp:2943
  dispatch: ScriptActions.cpp:6973
  gotchas: []
  notes: ''
- name: TEAM_DELETE
  id: 72
  internal_name: TEAM_DELETE
  ui_name: Team_/Damage or Remove/Delete a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamDelete removes every (alive or dead) member of the team.

    '
  source: ScriptActions.cpp:2416
  dispatch: ScriptActions.cpp:6854
  gotchas: []
  notes: ''
- name: TEAM_DELETE_LIVING
  id: 326
  internal_name: TEAM_DELETE_LIVING
  ui_name: Team_/Damage or Remove/Delete a team, but ignore dead guys.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamDeleteLiving removes only living members of the team (preserves death events for dead
    members).

    '
  source: ScriptActions.cpp:2416
  dispatch: ScriptActions.cpp:6857
  gotchas: []
  notes: ''
- name: TEAM_EXIT_ALL
  id: 55
  internal_name: TEAM_EXIT_ALL
  ui_name: Team_/Transport/Transport -- unload team from all.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamExitAll has every transport/structure in the team unload its passengers.

    '
  source: ScriptActions.cpp:1604
  dispatch: ScriptActions.cpp:6782
  gotchas: []
  notes: ''
- name: TEAM_EXIT_ALL_BUILDINGS
  id: 106
  internal_name: TEAM_EXIT_ALL_BUILDINGS
  ui_name: Team_/Garrison/Exit all buildings a team is in.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamExitAllBuildings has every team member leave its current building.

    '
  source: ScriptActions.cpp:3516
  dispatch: ScriptActions.cpp:7063
  gotchas: []
  notes: ''
- name: TEAM_FLASH
  id: 79
  internal_name: TEAM_FLASH
  ui_name: User_/Flash/Flash a team for a specified amount of time.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'doTeamFlash flashes every team member''s selection ring for N seconds.

    '
  source: ScriptActions.cpp:2748
  dispatch: ScriptActions.cpp:6911
  gotchas: []
  notes: ''
- name: TEAM_FLASH_WHITE
  id: 243
  internal_name: TEAM_FLASH_WHITE
  ui_name: User_/Flash/Flash a team white for a specified amount of time.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'doTeamFlashWhite flashes every team member white for N seconds.

    '
  source: ScriptActions.cpp:2748
  dispatch: ScriptActions.cpp:6926
  gotchas: []
  notes: ''
- name: TEAM_GARRISON_NEAREST_BUILDING
  id: 105
  internal_name: TEAM_GARRISON_NEAREST_BUILDING
  ui_name: Team_/Garrison/Garrison a nearby building with a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamGarrisonNearestBuilding has the team garrison whichever empty garrisonable building
    is closest.

    '
  source: ScriptActions.cpp:3447
  dispatch: ScriptActions.cpp:7060
  gotchas: []
  notes: ''
- name: TEAM_GARRISON_SPECIFIC_BUILDING
  id: 103
  internal_name: TEAM_GARRISON_SPECIFIC_BUILDING
  ui_name: Team_/Garrison/Garrison a specific building with a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - UNIT
  behavior: 'doTeamGarrisonSpecificBuilding orders the team into the named building.

    '
  source: ScriptActions.cpp:3378
  dispatch: ScriptActions.cpp:7054
  gotchas: []
  notes: ''
- name: TEAM_IDLE_FOR_FRAMECOUNT
  id: 196
  internal_name: TEAM_IDLE_FOR_FRAMECOUNT
  ui_name: Team_/ Set to idle for some number of frames.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'doTeamIdleForFramecount inserts an idle-N-frames step for the team.

    '
  source: ScriptActions.cpp:4967
  dispatch: ScriptActions.cpp:7375
  gotchas: []
  notes: ''
- name: TEAM_KILL
  id: 74
  internal_name: TEAM_KILL
  ui_name: Team_/Damage or Remove/Kill an entire team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamKill applies lethal damage to every team member.

    '
  source: ScriptActions.cpp:2569
  dispatch: ScriptActions.cpp:6878
  gotchas: []
  notes: ''
- name: TEAM_LOAD_TRANSPORTS
  id: 51
  internal_name: TEAM_LOAD_TRANSPORTS
  ui_name: Team_/Transport/Transport -- automatically load.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamLoadTransports tells transports/passengers in the team to auto-pair and load.

    '
  source: ScriptActions.cpp:1476
  dispatch: ScriptActions.cpp:6770
  gotchas: []
  notes: ''
- name: TEAM_MERGE_INTO_TEAM
  id: 93
  internal_name: TEAM_MERGE_INTO_TEAM
  ui_name: Team_/Merge/Merge a team into another team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM
  behavior: 'doTeamMergeIntoTeam moves all members of team A into team B; team A is dissolved.

    '
  source: ScriptActions.cpp:3222
  dispatch: ScriptActions.cpp:7024
  gotchas: []
  notes: ''
- name: TEAM_REMOVE_ALL_OVERRIDE_RELATIONS
  id: 180
  internal_name: TEAM_REMOVE_ALL_OVERRIDE_RELATIONS
  ui_name: Team_/ Remove all overrides to team's relationship to teams and/or players.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamRemoveAllOverrideRelations clears every override on the team.

    '
  source: ScriptActions.cpp:4752
  dispatch: ScriptActions.cpp:7281
  gotchas: []
  notes: ''
- name: TEAM_REMOVE_OVERRIDE_RELATION_TO_PLAYER
  id: 184
  internal_name: TEAM_REMOVE_OVERRIDE_RELATION_TO_PLAYER
  ui_name: Team_/ Remove an override to a team's relationship to another player.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  behavior: 'doTeamRemoveOverrideRelationToPlayer clears that override.

    '
  source: ScriptActions.cpp:4740
  dispatch: ScriptActions.cpp:7291
  gotchas: []
  notes: ''
- name: TEAM_REMOVE_OVERRIDE_RELATION_TO_TEAM
  id: 179
  internal_name: TEAM_REMOVE_OVERRIDE_RELATION_TO_TEAM
  ui_name: Team_/ Remove an override to a team's relationship to another team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM
  behavior: 'doTeamRemoveOverrideRelationToTeam clears one specific override.

    '
  source: ScriptActions.cpp:4692
  dispatch: ScriptActions.cpp:7276
  gotchas: []
  notes: ''
- name: TEAM_SET_ATTITUDE
  id: 46
  internal_name: TEAM_SET_ATTITUDE
  ui_name: Team_/Mood/Set the general attitude of a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - AI_MOOD
  behavior: 'doTeamSetAttitude sets each team member''s AIAttitude.

    '
  source: ''
  dispatch: ScriptActions.cpp:6749
  gotchas: []
  notes: ''
- name: TEAM_SET_BOOBYTRAPPED
  id: 341
  internal_name: TEAM_SET_BOOBYTRAPPED
  ui_name: Team_/Status/Add boobytrap.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - TEAM
  behavior: 'doTeamSetBoobytrapped attaches the boobytrap to every team member.

    '
  source: ScriptActions.cpp:3750
  dispatch: ScriptActions.cpp:6997
  gotchas: []
  notes: ''
- name: TEAM_SET_EMOTICON
  id: 283
  internal_name: TEAM_SET_EMOTICON
  ui_name: Team_/ Set emoticon for duration (-1.0 permanent, otherwise duration in sec).
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - EMOTICON
  - REAL
  behavior: 'doTeamEmoticon places the named emoticon over each team member''s head; param2 < 0 means
    permanent, > 0 means duration in seconds.

    '
  source: ScriptActions.cpp:6105
  dispatch: ScriptActions.cpp:7561
  gotchas: []
  notes: ''
- name: TEAM_SET_OVERRIDE_RELATION_TO_PLAYER
  id: 183
  internal_name: TEAM_SET_OVERRIDE_RELATION_TO_PLAYER
  ui_name: Team_/ Override a team's relationship to another player.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  - RELATION
  behavior: 'doTeamSetOverrideRelationToPlayer overrides the team-vs-player diplomacy.

    '
  source: ScriptActions.cpp:4728
  dispatch: ScriptActions.cpp:7285
  gotchas: []
  notes: ''
- name: TEAM_SET_OVERRIDE_RELATION_TO_TEAM
  id: 178
  internal_name: TEAM_SET_OVERRIDE_RELATION_TO_TEAM
  ui_name: Team_/ Override a team's relationship to another team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM
  - RELATION
  behavior: 'doTeamSetOverrideRelationToTeam temporarily overrides the team-vs-team diplomacy.

    '
  source: ScriptActions.cpp:4680
  dispatch: ScriptActions.cpp:7270
  gotchas: []
  notes: ''
- name: TEAM_SET_REPULSOR
  id: 232
  internal_name: TEAM_SET_REPULSOR
  ui_name: Team_/Internal/Repulsor/Set the REPULSOR flag of a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - BOOLEAN
  behavior: 'doTeamSetRepulsor toggles REPULSOR on every team member.

    '
  source: ScriptActions.cpp:1339
  dispatch: ScriptActions.cpp:6755
  gotchas: []
  notes: ''
- name: TEAM_SET_STATE
  id: 37
  internal_name: TEAM_SET_STATE
  ui_name: Team_/Misc/Team custom state - set state.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - TEAM_STATE
  behavior: 'doSetTeamState sets a team''s custom state string used by team-state conditions.

    '
  source: ScriptActions.cpp:490
  dispatch: ScriptActions.cpp:6564
  gotchas: []
  notes: ''
- name: TEAM_SET_STEALTH_ENABLED
  id: 292
  internal_name: TEAM_SET_STEALTH_ENABLED
  ui_name: Team_/Status/Stealth set enabled or disabled.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - BOOLEAN
  behavior: 'doTeamSetStealthEnabled does the same for every team member.

    '
  source: ScriptActions.cpp:3654
  dispatch: ScriptActions.cpp:6985
  gotchas: []
  notes: ''
- name: TEAM_SET_UNMANNED_STATUS
  id: 339
  internal_name: TEAM_SET_UNMANNED_STATUS
  ui_name: Team_/Status/Make unmanned.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamSetUnmanned does the same for every team member.

    '
  source: ScriptActions.cpp:3690
  dispatch: ScriptActions.cpp:6991
  gotchas: []
  notes: ''
- name: TEAM_SPIN_FOR_FRAMECOUNT
  id: 261
  internal_name: TEAM_SPIN_FOR_FRAMECOUNT
  ui_name: Team_/ Set to continue current action for some number of frames.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - INT
  behavior: 'doTeamSpinForFramecount holds the team on its current task for at least N frames before letting
    the AI pick a new task.

    '
  source: ScriptActions.cpp:5535
  dispatch: ScriptActions.cpp:7506
  gotchas: []
  notes: ''
- name: TEAM_STOP
  id: 175
  internal_name: TEAM_STOP
  ui_name: Team_/ Set to stop.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamStop interrupts every team member''s AI command.

    '
  source: ScriptActions.cpp:4641
  dispatch: ScriptActions.cpp:7250
  gotchas: []
  notes: ''
- name: TEAM_STOP_AND_DISBAND
  id: 176
  internal_name: TEAM_STOP_AND_DISBAND
  ui_name: Team_/ Set to stop, then disband.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  behavior: 'doTeamStop with disband=true: stops every team member and merges them into the controlling
    player''s default team, marking them recruitable.

    '
  source: ScriptActions.cpp:4641
  dispatch: ScriptActions.cpp:7254
  gotchas: []
  notes: ''
- name: TEAM_TRANSFER_TO_PLAYER
  id: 153
  internal_name: TEAM_TRANSFER_TO_PLAYER
  ui_name: Team_/ Transfer control of a team to a player.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - SIDE
  behavior: 'doTeamTransferToPlayer reassigns every unit in team A to side B while keeping team membership
    intact.

    '
  source: ScriptActions.cpp:4051
  dispatch: ScriptActions.cpp:7180
  gotchas: []
  notes: ''
```

### Attack priorities

```yaml
- name: CHOOSE_VICTIM_ALWAYS_USES_NORMAL
  id: 329
  internal_name: CHOOSE_VICTIM_ALWAYS_USES_NORMAL
  ui_name: Map_/ Force ChooseVictim to ignore game difficulty and always use Normal setting.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doChooseVictimAlwaysUsesNormal forces ChooseVictim AI logic to ignore the difficulty setting
    and always behave as Normal.

    '
  source: ScriptActions.cpp:6515
  dispatch: ScriptActions.cpp:7689
  gotchas: []
  notes: ''
- name: SET_ATTACK_PRIORITY_KIND_OF
  id: 130
  internal_name: SET_ATTACK_PRIORITY_KIND_OF
  ui_name: AttackPrioritySet_/Set/Modify a set's priorities for all of a kind.
  untested_label: false
  obsolete: false
  params:
  - ATTACK_PRIORITY_SET
  - KIND_OF_PARAM
  - INT
  behavior: 'ScriptEngine::setPriorityKind sets priority for everything matching a KindOf flag (INFANTRY,
    VEHICLE, etc.).

    '
  source: ScriptEngine.cpp:6623
  dispatch: ScriptEngine.cpp:7660
  gotchas: []
  notes: ''
- name: SET_ATTACK_PRIORITY_THING
  id: 129
  internal_name: SET_ATTACK_PRIORITY_THING
  ui_name: AttackPrioritySet_/Set/Modify a set's priority for a single unit type.
  untested_label: false
  obsolete: false
  params:
  - ATTACK_PRIORITY_SET
  - OBJECT_TYPE
  - INT
  behavior: 'ScriptEngine::setPriorityThing finds (or creates) the named priority set and sets the priority
    of the given OBJECT_TYPE within it to the given int.

    '
  source: ScriptEngine.cpp:6547
  dispatch: ScriptEngine.cpp:7659
  gotchas:
  - Building a set is independent of applying it; combine with NAMED_APPLY_ATTACK_PRIORITY_SET / TEAM_APPLY_ATTACK_PRIORITY_SET
    to take effect.
  notes: ''
- name: SET_DEFAULT_ATTACK_PRIORITY
  id: 131
  internal_name: SET_DEFAULT_ATTACK_PRIORITY
  ui_name: AttackPrioritySet_/Set/Specify the set's default priority.
  untested_label: false
  obsolete: false
  params:
  - ATTACK_PRIORITY_SET
  - INT
  behavior: 'ScriptEngine::setPriorityDefault sets the fall-through default priority for objects not otherwise
    enumerated in the set.

    '
  source: ScriptEngine.cpp:6647
  dispatch: ScriptEngine.cpp:7661
  gotchas: []
  notes: ''
- name: TEAM_APPLY_ATTACK_PRIORITY_SET
  id: 43
  internal_name: TEAM_APPLY_ATTACK_PRIORITY_SET
  ui_name: AttackPrioritySet_/Apply/Team/Apply a team's attack priority set.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - ATTACK_PRIORITY_SET
  behavior: 'doTeamApplyAttackPrioritySet binds the given AttackPrioritySet to every member of the team.

    '
  source: ''
  dispatch: ScriptActions.cpp:6740
  gotchas:
  - Same dependency on prior priority-set construction; without configured priorities the set defaults
    to all-zero.
  notes: ''
```

### Object spawn / kill / damage

```yaml
- name: CREATE_NAMED_ON_TEAM_AT_WAYPOINT
  id: 40
  internal_name: CREATE_NAMED_ON_TEAM_AT_WAYPOINT
  ui_name: Unit_/Spawn/Spawn -- named unit on a team at a waypoint.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_TYPE
  - TEAM
  - WAYPOINT
  behavior: 'doCreateNamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team at
    the named waypoint, naming the unit so future scripts can reference it.

    '
  source: ''
  dispatch: ScriptActions.cpp:6730
  gotchas: []
  notes: ''
- name: CREATE_OBJECT
  id: 23
  internal_name: CREATE_OBJECT
  ui_name: Unit_/Spawn/Spawn object.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - TEAM
  - COORD3D
  - ANGLE
  behavior: 'doCreateObject (sub-overload) instantiates an OBJECT_TYPE on the given team at a coord with
    an angle.

    '
  source: ScriptActions.cpp:972
  dispatch: ScriptActions.cpp:6716
  gotchas:
  - Used by both CREATE_OBJECT and UNIT_SPAWN_NAMED_LOCATION_ORIENTATION; CREATE_OBJECT does not name
    the unit.
  notes: ''
- name: CREATE_REINFORCEMENT_TEAM
  id: 34
  internal_name: CREATE_REINFORCEMENT_TEAM
  ui_name: Team_/ Spawn a reinforcement team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - WAYPOINT
  behavior: 'doCreateReinforcements builds a team from its template and spawns it at the named waypoint,
    then begins its ''on create'' script.

    '
  source: ScriptActions.cpp:502
  dispatch: ScriptActions.cpp:6590
  gotchas:
  - Spawns the team's full unit list immediately; if the waypoint is occupied or fogged, behavior may
    be unpredictable.
  notes: ''
- name: CREATE_UNNAMED_ON_TEAM_AT_WAYPOINT
  id: 41
  internal_name: CREATE_UNNAMED_ON_TEAM_AT_WAYPOINT
  ui_name: Unit_/Spawn/Spawn -- unnamed unit on a team at a waypoint.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - TEAM
  - WAYPOINT
  behavior: 'doCreateUnnamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team
    at the named waypoint without a name.

    '
  source: ''
  dispatch: ScriptActions.cpp:6733
  gotchas: []
  notes: ''
- name: DAMAGE_MEMBERS_OF_TEAM
  id: 12
  internal_name: DAMAGE_MEMBERS_OF_TEAM
  ui_name: Team_/Damage/Damage the members of a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - REAL
  behavior: 'doDamageTeamMembers applies the given damage amount to every unit in the team. Pass -1 for
    instant kill.

    '
  source: ScriptActions.cpp:397
  dispatch: ScriptActions.cpp:6555
  gotchas:
  - Damage type is UNRESISTABLE (bypasses armor).
  notes: ''
- name: DELETE_ALL_UNMANNED
  id: 328
  internal_name: DELETE_ALL_UNMANNED
  ui_name: Scripting_/ Delete all unmanned (sniped) vehicles.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'deleteAllUnmanned removes every unmanned (sniped) vehicle on the map.

    '
  source: ScriptActions.cpp:6490
  dispatch: ScriptActions.cpp:7685
  gotchas: []
  notes: ''
- name: NAMED_DAMAGE
  id: 70
  internal_name: NAMED_DAMAGE
  ui_name: Unit_/Damage/Deal damage to a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doNamedDamage applies UNRESISTABLE damage of the given amount to the named unit.

    '
  source: ScriptActions.cpp:2385
  dispatch: ScriptActions.cpp:6848
  gotchas: []
  notes: ''
- name: NAMED_KILL
  id: 73
  internal_name: NAMED_KILL
  ui_name: Unit_/Damage or Remove/Kill a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedKill applies lethal damage to the named unit, triggering normal death sequence (explosion,
    kill credit).

    '
  source: ScriptActions.cpp:2556
  dispatch: ScriptActions.cpp:6875
  gotchas: []
  notes: ''
- name: UNIT_DESTROY_ALL_CONTAINED
  id: 207
  internal_name: UNIT_DESTROY_ALL_CONTAINED
  ui_name: Unit_/ Kill all units contained within a specific transport or structure.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doDestroyAllContained kills every passenger inside the named transport/structure (without
    destroying the container).

    '
  source: ScriptActions.cpp:5105
  dispatch: ScriptActions.cpp:7398
  gotchas: []
  notes: ''
- name: UNIT_SPAWN_NAMED_LOCATION_ORIENTATION
  id: 309
  internal_name: UNIT_SPAWN_NAMED_LOCATION_ORIENTATION
  ui_name: Unit_/ Spawn -- named unit on a team at a position with an orientation.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_TYPE
  - TEAM
  - COORD3D
  - ANGLE
  behavior: 'doCreateObject (overload) spawns a named unit of OBJECT_TYPE on the named team at an explicit
    Coord3D and angle.

    '
  source: ScriptActions.cpp:972
  dispatch: ScriptActions.cpp:7657
  gotchas: []
  notes: ''
```

### Object behavior — single (NAMED_*)

```yaml
- name: EXIT_SPECIFIC_BUILDING
  id: 104
  internal_name: EXIT_SPECIFIC_BUILDING
  ui_name: Unit_/Garrison/Empty a specific building.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doExitSpecificBuilding empties the named building of all garrisoned units.

    '
  source: ScriptActions.cpp:3416
  dispatch: ScriptActions.cpp:7057
  gotchas: []
  notes: ''
- name: MOVE_NAMED_UNIT_TO
  id: 38
  internal_name: MOVE_NAMED_UNIT_TO
  ui_name: Unit_/Move/Move a specific unit to a location.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT
  behavior: 'doNamedMoveToWaypoint orders the named unit to move to the named waypoint via AI move command.

    '
  source: ScriptActions.cpp:438
  dispatch: ScriptActions.cpp:6561
  gotchas: []
  notes: ''
- name: NAMED_ADD_SPECIAL_POWER_COUNTDOWN
  id: 167
  internal_name: NAMED_ADD_SPECIAL_POWER_COUNTDOWN
  ui_name: Unit_/ Special power countdown timer -- add seconds.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  - INT
  behavior: 'doNamedAddSpecialPowerCountdown adds (or subtracts) N seconds from the named unit''s special-power
    cooldown.

    '
  source: ScriptActions.cpp:4192
  dispatch: ScriptActions.cpp:7226
  gotchas: []
  notes: ''
- name: NAMED_APPLY_ATTACK_PRIORITY_SET
  id: 42
  internal_name: NAMED_APPLY_ATTACK_PRIORITY_SET
  ui_name: AttackPrioritySet_/Apply/Unit/Apply unit's attack priority set.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - ATTACK_PRIORITY_SET
  behavior: 'doNamedApplyAttackPrioritySet binds the given AttackPrioritySet to the named unit''s AI;
    subsequent attack-target selection consults it.

    '
  source: ''
  dispatch: ScriptActions.cpp:6737
  gotchas:
  - The set must have been defined first via SET_ATTACK_PRIORITY_THING / SET_ATTACK_PRIORITY_KIND_OF /
    SET_DEFAULT_ATTACK_PRIORITY.
  notes: ''
- name: NAMED_ATTACK_AREA
  id: 47
  internal_name: NAMED_ATTACK_AREA
  ui_name: Unit_/Attack/Set a specific unit to attack a specific trigger area.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TRIGGER_AREA
  behavior: 'doNamedAttackArea orders the named unit to attack any enemy inside the named TriggerArea
    polygon.

    '
  source: ScriptActions.cpp:1364
  dispatch: ScriptActions.cpp:6758
  gotchas: []
  notes: ''
- name: NAMED_ATTACK_NAMED
  id: 39
  internal_name: NAMED_ATTACK_NAMED
  ui_name: Unit_/Attack/Set unit to attack another unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - UNIT
  behavior: 'Implemented inline (case 6727) via doNamedAttackNamed; orders unit A to attack object B.

    '
  source: ScriptActions.cpp:1066
  dispatch: ScriptActions.cpp:6727
  gotchas: []
  notes: ''
- name: NAMED_ATTACK_TEAM
  id: 48
  internal_name: NAMED_ATTACK_TEAM
  ui_name: Unit_/Attack/Set a specific unit to attack a team.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - TEAM
  behavior: 'doNamedAttackTeam orders the named unit to attack the given team''s members.

    '
  source: ScriptActions.cpp:1390
  dispatch: ScriptActions.cpp:6761
  gotchas: []
  notes: ''
- name: NAMED_CUSTOM_COLOR
  id: 248
  internal_name: NAMED_CUSTOM_COLOR
  ui_name: User_/Flash/Set a specific unit to use a special indicator color.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COLOR
  behavior: 'doNamedCustomColor overrides the named unit''s faction-color tint with a custom RGB color
    (still uses faction model).

    '
  source: ScriptActions.cpp:2697
  dispatch: ScriptActions.cpp:6921
  gotchas:
  - Used for cinematics where two units of the same faction need to look distinct.
  notes: ''
- name: NAMED_DELETE
  id: 71
  internal_name: NAMED_DELETE
  ui_name: Unit_/Damage or Remove/Delete a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedDelete removes the named unit from the world without explosion or score event.

    '
  source: ScriptActions.cpp:2403
  dispatch: ScriptActions.cpp:6851
  gotchas: []
  notes: ''
- name: NAMED_ENTER_NAMED
  id: 52
  internal_name: NAMED_ENTER_NAMED
  ui_name: Unit_/Transport/Transport -- load unit into specific transport.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - UNIT
  behavior: 'doNamedEnterNamed orders unit A to enter transport unit B.

    '
  source: ScriptActions.cpp:1535
  dispatch: ScriptActions.cpp:6773
  gotchas: []
  notes: ''
- name: NAMED_EXIT_ALL
  id: 54
  internal_name: NAMED_EXIT_ALL
  ui_name: Unit_/Transport/Transport -- unload units from specific transport.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedExitAll orders the named transport to unload all riders.

    '
  source: ScriptActions.cpp:1584
  dispatch: ScriptActions.cpp:6779
  gotchas: []
  notes: ''
- name: NAMED_EXIT_BUILDING
  id: 109
  internal_name: NAMED_EXIT_BUILDING
  ui_name: Unit_/Garrison/Exit the building the unit is in.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedExitBuilding orders the named unit out of whatever building contains it.

    '
  source: ScriptActions.cpp:3791
  dispatch: ScriptActions.cpp:7072
  gotchas: []
  notes: ''
- name: NAMED_FACE_NAMED
  id: 303
  internal_name: NAMED_FACE_NAMED
  ui_name: Unit_/ Set unit to face another unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - UNIT
  behavior: 'doNamedFaceNamed orders the unit to rotate to face another unit (no movement).

    '
  source: ScriptActions.cpp:6243
  dispatch: ScriptActions.cpp:7621
  gotchas: []
  notes: ''
- name: NAMED_FACE_WAYPOINT
  id: 304
  internal_name: NAMED_FACE_WAYPOINT
  ui_name: Unit_/ Set unit to face a waypoint.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT
  behavior: 'doNamedFaceWaypoint rotates to face the waypoint.

    '
  source: ScriptActions.cpp:6264
  dispatch: ScriptActions.cpp:7625
  gotchas: []
  notes: ''
- name: NAMED_FIRE_SPECIAL_POWER_AT_NAMED
  id: 169
  internal_name: NAMED_FIRE_SPECIAL_POWER_AT_NAMED
  ui_name: Unit_/ Special power -- fire at unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  - UNIT
  behavior: 'doNamedFireSpecialPowerAtNamed fires the named unit''s specified SpecialPower at another
    named unit.

    '
  source: ScriptActions.cpp:4306
  dispatch: ScriptActions.cpp:7238
  gotchas: []
  notes: ''
- name: NAMED_FIRE_SPECIAL_POWER_AT_WAYPOINT
  id: 168
  internal_name: NAMED_FIRE_SPECIAL_POWER_AT_WAYPOINT
  ui_name: Unit_/ Special power -- fire at location.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  - WAYPOINT
  behavior: 'doNamedFireSpecialPowerAtWaypoint fires the named unit''s specified SpecialPower at the named
    waypoint location.

    '
  source: ScriptActions.cpp:4210
  dispatch: ScriptActions.cpp:7230
  gotchas: []
  notes: ''
- name: NAMED_FIRE_WEAPON_FOLLOWING_WAYPOINT_PATH
  id: 182
  internal_name: NAMED_FIRE_WEAPON_FOLLOWING_WAYPOINT_PATH
  ui_name: Unit_/ Fire waypoint-weapon following waypoint path.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT_PATH
  behavior: 'doNamedFireWeaponFollowingWaypointPath fires a waypoint-following weapon (e.g. Particle Cannon
    beam) along the path.

    '
  source: ScriptActions.cpp:4806
  dispatch: ScriptActions.cpp:7307
  gotchas: []
  notes: ''
- name: NAMED_FLASH
  id: 78
  internal_name: NAMED_FLASH
  ui_name: User_/Flash/Flash a specific unit for a specified amount of time.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doNamedFlash flashes a unit''s selection ring for N seconds.

    '
  source: ScriptActions.cpp:2711
  dispatch: ScriptActions.cpp:6908
  gotchas: []
  notes: ''
- name: NAMED_FLASH_WHITE
  id: 242
  internal_name: NAMED_FLASH_WHITE
  ui_name: User_/Flash/Flash a specific unit white for a specified amount of time.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doNamedFlashWhite flashes the unit white for N seconds (different visual from NAMED_FLASH).

    '
  source: ScriptActions.cpp:2711
  dispatch: ScriptActions.cpp:6914
  gotchas: []
  notes: ''
- name: NAMED_FOLLOW_WAYPOINTS
  id: 56
  internal_name: NAMED_FOLLOW_WAYPOINTS
  ui_name: Unit_/Move/Set a specific unit to follow a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT_PATH
  behavior: 'doNamedFollowWaypoints orders the named unit onto the waypoint chain.

    '
  source: ScriptActions.cpp:1646
  dispatch: ScriptActions.cpp:6788
  gotchas: []
  notes: ''
- name: NAMED_FOLLOW_WAYPOINTS_EXACT
  id: 282
  internal_name: NAMED_FOLLOW_WAYPOINTS_EXACT
  ui_name: Unit_/Move/Set a specific unit to EXACTLY follow a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - WAYPOINT_PATH
  behavior: 'doNamedFollowWaypointsExact orders the named unit to follow the chain exactly.

    '
  source: ScriptActions.cpp:1673
  dispatch: ScriptActions.cpp:6577
  gotchas: []
  notes: ''
- name: NAMED_GARRISON_NEAREST_BUILDING
  id: 108
  internal_name: NAMED_GARRISON_NEAREST_BUILDING
  ui_name: Unit_/Garrison/Garrison a nearby building with a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedGarrisonNearestBuilding orders the named unit into the closest garrisonable building.

    '
  source: ScriptActions.cpp:3578
  dispatch: ScriptActions.cpp:7069
  gotchas: []
  notes: ''
- name: NAMED_GARRISON_SPECIFIC_BUILDING
  id: 107
  internal_name: NAMED_GARRISON_SPECIFIC_BUILDING
  ui_name: Unit_/Garrison/Garrison a specific building with a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - UNIT
  behavior: 'doNamedGarrisonSpecificBuilding orders unit A to garrison building B.

    '
  source: ScriptActions.cpp:3542
  dispatch: ScriptActions.cpp:7066
  gotchas: []
  notes: ''
- name: NAMED_GUARD
  id: 57
  internal_name: NAMED_GUARD
  ui_name: Unit_/Move/Set to guard.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedGuard puts the named unit into AIGuard at its current location.

    '
  source: ScriptActions.cpp:1921
  dispatch: ScriptActions.cpp:6791
  gotchas: []
  notes: ''
- name: NAMED_HIDE_SPECIAL_POWER_DISPLAY
  id: 158
  internal_name: NAMED_HIDE_SPECIAL_POWER_DISPLAY
  ui_name: Unit_/ Special power countdown timer -- hide.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedHideSpecialPowerDisplay hides the per-object countdown for the named unit.

    '
  source: ScriptActions.cpp:4012
  dispatch: ScriptActions.cpp:7152
  gotchas: []
  notes: ''
- name: NAMED_HUNT
  id: 59
  internal_name: NAMED_HUNT
  ui_name: Unit_/Hunt/Set a specific unit to hunt.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedHunt sets the named unit to AI_HUNT, actively roaming for and engaging visible enemies.

    '
  source: ScriptActions.cpp:2036
  dispatch: ScriptActions.cpp:6806
  gotchas: []
  notes: ''
- name: NAMED_RECEIVE_UPGRADE
  id: 252
  internal_name: NAMED_RECEIVE_UPGRADE
  ui_name: ''
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doUnitReceiveUpgrade applies the named upgrade to the named unit (sets its UpgradeMask bit
    and triggers any UpgradeMux behavior).

    '
  source: ScriptActions.cpp:5428
  dispatch: ScriptActions.cpp:7474
  gotchas:
  - 'No template registered: action exists only as a dispatch case (ScriptActions.cpp:7474). Designer-only
    / programmer convenience; does not appear in the script editor''s UI.'
  notes: ''
- name: NAMED_SET_ATTITUDE
  id: 45
  internal_name: NAMED_SET_ATTITUDE
  ui_name: Unit_/Mood/Set the general attitude of a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - AI_MOOD
  behavior: 'doNamedSetAttitude sets the AIAttitude (NORMAL, AGGRESSIVE, ALERT, etc.) on the named unit''s
    AI.

    '
  source: ''
  dispatch: ScriptActions.cpp:6746
  gotchas: []
  notes: ''
- name: NAMED_SET_BOOBYTRAPPED
  id: 340
  internal_name: NAMED_SET_BOOBYTRAPPED
  ui_name: Unit_/Status/Add boobytrap.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE
  - UNIT
  behavior: 'doNamedSetBoobytrapped attaches a boobytrap of the given OBJECT_TYPE to the named unit.

    '
  source: ScriptActions.cpp:3718
  dispatch: ScriptActions.cpp:6994
  gotchas: []
  notes: ''
- name: NAMED_SET_EMOTICON
  id: 284
  internal_name: NAMED_SET_EMOTICON
  ui_name: Unit_/ Set emoticon for duration (-1.0 permanent, otherwise duration in sec).
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - EMOTICON
  - REAL
  behavior: 'doNamedEmoticon places the emoticon over the named unit; same duration semantics.

    '
  source: ScriptActions.cpp:6129
  dispatch: ScriptActions.cpp:7564
  gotchas: []
  notes: ''
- name: NAMED_SET_EVAC_LEFT_OR_RIGHT
  id: 334
  internal_name: NAMED_SET_EVAC_LEFT_OR_RIGHT
  ui_name: Unit/ Set which side of a container (likely a train) you want the riders to exit on.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - LEFT_OR_RIGHT
  behavior: 'doNamedSetEvacSide sets which side (LEFT or RIGHT) garrisoned riders exit from the named
    container.

    '
  source: ScriptActions.cpp:1625
  dispatch: ScriptActions.cpp:6785
  gotchas: []
  notes: ''
- name: NAMED_SET_HELD
  id: 225
  internal_name: NAMED_SET_HELD
  ui_name: Unit_/Move/Set unit to be held in place, ignoring Physics, Locomotors, etc.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  behavior: 'doNamedSetHeld sets the unit''s HELD bit; HELD units ignore physics, gravity, locomotors,
    and AI movement.

    '
  source: ScriptActions.cpp:3964
  dispatch: ScriptActions.cpp:7164
  gotchas: []
  notes: ''
- name: NAMED_SET_REPULSOR
  id: 231
  internal_name: NAMED_SET_REPULSOR
  ui_name: Unit_/Internal/Repulsor/Set the REPULSOR flag of a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  behavior: 'doNamedSetRepulsor toggles the unit''s REPULSOR flag; civilians flee from repulsor units.

    '
  source: ScriptActions.cpp:1327
  dispatch: ScriptActions.cpp:6752
  gotchas: []
  notes: ''
- name: NAMED_SET_SPECIAL_POWER_COUNTDOWN
  id: 166
  internal_name: NAMED_SET_SPECIAL_POWER_COUNTDOWN
  ui_name: Unit_/ Special power countdown timer -- set.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  - INT
  behavior: 'doNamedSetSpecialPowerCountdown sets the remaining time on the named unit''s special-power
    cooldown to N seconds.

    '
  source: ScriptActions.cpp:4174
  dispatch: ScriptActions.cpp:7222
  gotchas: []
  notes: ''
- name: NAMED_SET_STEALTH_ENABLED
  id: 291
  internal_name: NAMED_SET_STEALTH_ENABLED
  ui_name: Unit_/Status/Stealth set enabled or disabled.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  behavior: 'doNamedSetStealthEnabled enables/disables the unit''s StealthUpdate behavior.

    '
  source: ScriptActions.cpp:3642
  dispatch: ScriptActions.cpp:6982
  gotchas: []
  notes: ''
- name: NAMED_SET_STOPPING_DISTANCE
  id: 142
  internal_name: NAMED_SET_STOPPING_DISTANCE
  ui_name: Unit_/Move/Set stopping distance for current locomotor.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - REAL
  behavior: 'doNamedSetStoppingDistance sets the named unit''s locomotor stopping distance.

    '
  source: ScriptActions.cpp:3976
  dispatch: ScriptActions.cpp:7160
  gotchas: []
  notes: ''
- name: NAMED_SET_TOPPLE_DIRECTION
  id: 226
  internal_name: NAMED_SET_TOPPLE_DIRECTION
  ui_name: Unit_/ Set topple direction.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COORD3D
  behavior: 'doSetToppleDirection biases the named topple-able object (e.g. tree, lamppost) to fall in
    the given Coord3D direction when destroyed.

    '
  source: ScriptActions.cpp:5240
  dispatch: ScriptActions.cpp:7457
  gotchas: []
  notes: ''
- name: NAMED_SET_UNMANNED_STATUS
  id: 338
  internal_name: NAMED_SET_UNMANNED_STATUS
  ui_name: Unit_/Status/Make unmanned.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedSetUnmanned changes the named unit''s manned/unmanned bit (snipeable vehicle becomes
    unmanned, etc.).

    '
  source: ScriptActions.cpp:3675
  dispatch: ScriptActions.cpp:6988
  gotchas: []
  notes: ''
- name: NAMED_SHOW_SPECIAL_POWER_DISPLAY
  id: 159
  internal_name: NAMED_SHOW_SPECIAL_POWER_DISPLAY
  ui_name: Unit_/ Special power countdown timer -- display.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedShowSpecialPowerDisplay shows the per-object countdown for the named unit.

    '
  source: ScriptActions.cpp:4024
  dispatch: ScriptActions.cpp:7156
  gotchas: []
  notes: ''
- name: NAMED_START_SPECIAL_POWER_COUNTDOWN
  id: 165
  internal_name: NAMED_START_SPECIAL_POWER_COUNTDOWN
  ui_name: Unit_/ Special power countdown timer -- resume.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  behavior: 'doNamedStartSpecialPowerCountdown resumes a paused special-power cooldown.

    '
  source: ScriptActions.cpp:4157
  dispatch: ScriptActions.cpp:7218
  gotchas: []
  notes: ''
- name: NAMED_STOP
  id: 174
  internal_name: NAMED_STOP
  ui_name: Unit_/ Set a specific unit to stop.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doNamedStop interrupts the named unit''s current AI command (issues an AIidle).

    '
  source: ScriptActions.cpp:4623
  dispatch: ScriptActions.cpp:7246
  gotchas: []
  notes: ''
- name: NAMED_STOP_SPECIAL_POWER_COUNTDOWN
  id: 164
  internal_name: NAMED_STOP_SPECIAL_POWER_COUNTDOWN
  ui_name: Unit_/ Special power countdown timer -- pause.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SPECIAL_POWER
  behavior: 'doNamedStopSpecialPowerCountdown pauses the named unit''s special-power cooldown.

    '
  source: ScriptActions.cpp:4157
  dispatch: ScriptActions.cpp:7214
  gotchas: []
  notes: ''
- name: NAMED_TRANSFER_OWNERSHIP_PLAYER
  id: 85
  internal_name: NAMED_TRANSFER_OWNERSHIP_PLAYER
  ui_name: Player_/Transfer/Transfer a specific unit to the control of a player.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - SIDE
  behavior: 'doNamedTransferOwnership changes the named unit''s controlling player.

    '
  source: ScriptActions.cpp:2859
  dispatch: ScriptActions.cpp:6948
  gotchas: []
  notes: ''
- name: NAMED_USE_COMMANDBUTTON_ABILITY
  id: 240
  internal_name: NAMED_USE_COMMANDBUTTON_ABILITY
  ui_name: Unit_/ Use commandbutton ability.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COMMANDBUTTON_ABILITY
  behavior: 'doNamedUseCommandButtonAbility fires the named unit''s command button without a target.

    '
  source: ScriptActions.cpp:4322
  dispatch: ScriptActions.cpp:7311
  gotchas: []
  notes: ''
- name: NAMED_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
  id: 199
  internal_name: NAMED_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
  ui_name: Unit_/ Use commandbutton ability at a waypoint.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COMMANDBUTTON_ABILITY
  - WAYPOINT
  behavior: 'doNamedUseCommandButtonAbilityAtWaypoint fires the command button at a waypoint location.

    '
  source: ScriptActions.cpp:4389
  dispatch: ScriptActions.cpp:7319
  gotchas: []
  notes: ''
- name: NAMED_USE_COMMANDBUTTON_ABILITY_ON_NAMED
  id: 198
  internal_name: NAMED_USE_COMMANDBUTTON_ABILITY_ON_NAMED
  ui_name: Unit_/ Use commandbutton ability on an object.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COMMANDBUTTON_ABILITY
  - UNIT
  behavior: 'doNamedUseCommandButtonAbilityOnNamed fires the named unit''s specified command button targeted
    at another named unit.

    '
  source: ScriptActions.cpp:4355
  dispatch: ScriptActions.cpp:7315
  gotchas: []
  notes: ''
- name: NAMED_USE_COMMANDBUTTON_ABILITY_USING_WAYPOINT_PATH
  id: 337
  internal_name: NAMED_USE_COMMANDBUTTON_ABILITY_USING_WAYPOINT_PATH
  ui_name: Unit_/ Use commandbutton ability using a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - COMMANDBUTTON_ABILITY
  - WAYPOINT_PATH
  behavior: 'doNamedUseCommandButtonAbilityUsingWaypointPath fires a named unit''s command button (e.g.
    Particle Cannon, A10) along a waypoint path.

    '
  source: ScriptActions.cpp:4423
  dispatch: ScriptActions.cpp:7323
  gotchas: []
  notes: ''
```

### Object behavior — UNIT_* / OBJECT_*

```yaml
- name: OBJECT_ALLOW_BONUSES
  id: 319
  internal_name: OBJECT_ALLOW_BONUSES
  ui_name: Map_/ Adjust Object Bonuses based on difficulty.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doEnableOrDisableObjectDifficultyBonuses toggles whether difficulty-based bonuses are applied
    to AI units.

    '
  source: ScriptActions.cpp:6501
  dispatch: ScriptActions.cpp:7673
  gotchas: []
  notes: ''
- name: OBJECT_CREATE_RADAR_EVENT
  id: 213
  internal_name: OBJECT_CREATE_RADAR_EVENT
  ui_name: Radar_/Create Event/Create a radar event at a specific object.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - RADAR_EVENT_TYPE
  behavior: 'doObjectCreateRadarEvent creates a radar event at the named object''s position.

    '
  source: ScriptActions.cpp:2924
  dispatch: ScriptActions.cpp:6970
  gotchas: []
  notes: ''
- name: OBJECT_FORCE_SELECT
  id: 205
  internal_name: OBJECT_FORCE_SELECT
  ui_name: Scripting_/ Select the first object type on a team.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - OBJECT_TYPE
  - BOOLEAN
  - DIALOG
  behavior: 'doForceObjectSelection selects the first matching object on the team''s roster on the local
    client, optionally centering the camera and playing a dialog/voice cue.

    '
  source: ScriptActions.cpp:5054
  dispatch: ScriptActions.cpp:7392
  gotchas:
  - 'Local-only: only the local player''s screen is affected; in network multiplayer this can desync the
    UI experience.'
  notes: ''
- name: UNIT_AFFECT_OBJECT_PANEL_FLAGS
  id: 299
  internal_name: UNIT_AFFECT_OBJECT_PANEL_FLAGS
  ui_name: Unit_/ Affect flags set on object panel.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_PANEL_FLAG
  - BOOLEAN
  behavior: 'doAffectObjectPanelFlagsUnit sets/clears one of the unit''s object-panel flags (e.g. CanDriveAvailable).

    '
  source: ScriptActions.cpp:6343
  dispatch: ScriptActions.cpp:7637
  gotchas: []
  notes: ''
- name: UNIT_GUARD_FOR_FRAMECOUNT
  id: 193
  internal_name: UNIT_GUARD_FOR_FRAMECOUNT
  ui_name: Unit_/ Set to guard for some number of frames.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doUnitGuardForFramecount inserts a guard-N-frames step (used inside sequential scripts).

    '
  source: ScriptActions.cpp:4903
  dispatch: ScriptActions.cpp:7363
  gotchas: []
  notes: ''
- name: UNIT_IDLE_FOR_FRAMECOUNT
  id: 194
  internal_name: UNIT_IDLE_FOR_FRAMECOUNT
  ui_name: Unit_/ Set to idle for some number of frames.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doUnitIdleForFramecount inserts an idle-N-frames step.

    '
  source: ScriptActions.cpp:4924
  dispatch: ScriptActions.cpp:7367
  gotchas: []
  notes: ''
- name: UNIT_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
  id: 227
  internal_name: UNIT_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
  ui_name: Unit_/ Move unit towards the nearest object of a specific type.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - OBJECT_TYPE
  - TRIGGER_AREA
  behavior: 'doMoveUnitTowardsNearest moves the named unit toward the nearest instance of OBJECT_TYPE
    within the named trigger area.

    '
  source: ScriptActions.cpp:5248
  dispatch: ScriptActions.cpp:7466
  gotchas: []
  notes: ''
```

### Object lists / type lists

```yaml
- name: OBJECTLIST_ADDOBJECTTYPE
  id: 287
  internal_name: OBJECTLIST_ADDOBJECTTYPE
  ui_name: Scripting_/ Object Type List -- Add Object Type.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE_LIST
  - OBJECT_TYPE
  behavior: 'doObjectTypeListMaintenance(name, type, true) appends the OBJECT_TYPE to the named runtime
    list (used by ''PLAYER_HAS_N_OR_FEWER_TYPE_LIST'' conditions).

    '
  source: ScriptActions.cpp:6147
  dispatch: ScriptActions.cpp:7567
  gotchas: []
  notes: ''
- name: OBJECTLIST_REMOVEOBJECTTYPE
  id: 288
  internal_name: OBJECTLIST_REMOVEOBJECTTYPE
  ui_name: Scripting_/ Object Type List -- Remove Object Type.
  untested_label: false
  obsolete: false
  params:
  - OBJECT_TYPE_LIST
  - OBJECT_TYPE
  behavior: 'doObjectTypeListMaintenance(name, type, false) removes the OBJECT_TYPE.

    '
  source: ScriptActions.cpp:6147
  dispatch: ScriptActions.cpp:7570
  gotchas: []
  notes: ''
```

### Camera / view

```yaml
- name: CAMERA_ADD_SHAKER_AT
  id: 332
  internal_name: CAMERA_ADD_SHAKER_AT
  ui_name: Camera_/Add Camera Shaker Effect at.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - REAL
  behavior: 'doC3CameraShake produces a localized camera shake centered at a waypoint with amplitude,
    duration, and radius parameters.

    '
  source: ScriptActions.cpp:6227
  dispatch: ScriptActions.cpp:7602
  gotchas: []
  notes: ''
- name: CAMERA_BW_MODE_BEGIN
  id: 125
  internal_name: CAMERA_BW_MODE_BEGIN
  ui_name: Camera_/Fade Effects/Start black & white mode.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'doCameraBWModeBegin starts black-and-white post-process; param1 = frames to fade in.

    '
  source: ScriptActions.cpp:3855
  dispatch: ScriptActions.cpp:7087
  gotchas: []
  notes: ''
- name: CAMERA_BW_MODE_END
  id: 126
  internal_name: CAMERA_BW_MODE_END
  ui_name: Camera_/Fade Effects/End black & white mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraBWModeEnd ends black-and-white post-process; param1 = frames to fade out.

    '
  source: ScriptActions.cpp:3855
  dispatch: ScriptActions.cpp:7090
  gotchas: []
  notes: ''
- name: CAMERA_DISABLE_SLAVE_MODE
  id: 331
  internal_name: CAMERA_DISABLE_SLAVE_MODE
  ui_name: Camera_/Disable 3DSMax Camera Animation Playback mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doC3CameraDisableSlaveMode releases the 3DSMax camera playback.

    '
  source: ScriptActions.cpp:6219
  dispatch: ScriptActions.cpp:7597
  gotchas: []
  notes: ''
- name: CAMERA_ENABLE_SLAVE_MODE
  id: 330
  internal_name: CAMERA_ENABLE_SLAVE_MODE
  ui_name: Camera_/Enable 3DSMax Camera Animation Playback mode.
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  - TEXT_STRING
  behavior: 'doC3CameraEnableSlaveMode plays back a 3DSMax-authored camera animation matching the given
    thing/bone names.

    '
  source: ScriptActions.cpp:6209
  dispatch: ScriptActions.cpp:7588
  gotchas:
  - Used in cinematic-grade scripted scenes only.
  notes: ''
- name: CAMERA_FADE_ADD
  id: 121
  internal_name: CAMERA_FADE_ADD
  ui_name: Camera_/Fade Effects/Fade using an add blend to white.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - INT
  - INT
  - INT
  behavior: 'ScriptEngine::setFade with FADE_ADD; fades from value A to value B over up/hold/down frames
    using additive blend toward white.

    '
  source: ''
  dispatch: ScriptEngine.cpp:7652
  gotchas: []
  notes: ''
- name: CAMERA_FADE_MULTIPLY
  id: 124
  internal_name: CAMERA_FADE_MULTIPLY
  ui_name: Camera_/Fade Effects/Fade using a multiply blend to black.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - INT
  - INT
  - INT
  behavior: 'Same as above with FADE_MULTIPLY (multiply toward black).

    '
  source: ''
  dispatch: ScriptEngine.cpp:7655
  gotchas:
  - Template registered twice (line 1080 and again at 3557, second registration is empty/incomplete);
    first registration's parameters are used.
  notes: ''
- name: CAMERA_FADE_SATURATE
  id: 123
  internal_name: CAMERA_FADE_SATURATE
  ui_name: Camera_/Fade Effects/Fade using a saturate blend.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - INT
  - INT
  - INT
  behavior: 'Same as above with FADE_SATURATE (saturation push).

    '
  source: ''
  dispatch: ScriptEngine.cpp:7654
  gotchas: []
  notes: ''
- name: CAMERA_FADE_SUBTRACT
  id: 122
  internal_name: CAMERA_FADE_SUBTRACT
  ui_name: Camera_/Fade Effects/Fade using a subtractive blend to black.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - INT
  - INT
  - INT
  behavior: 'Same as above with FADE_SUBTRACT (toward black).

    '
  source: ''
  dispatch: ScriptEngine.cpp:7653
  gotchas: []
  notes: ''
- name: CAMERA_FOLLOW_NAMED
  id: 119
  internal_name: CAMERA_FOLLOW_NAMED
  ui_name: Camera_/Move/Follow a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  behavior: 'doCameraFollowNamed makes the tactical camera track the named unit; param2 snaps-to immediately
    if true.

    '
  source: ScriptActions.cpp:466
  dispatch: ScriptActions.cpp:6635
  gotchas: []
  notes: ''
- name: CAMERA_LETTERBOX_BEGIN
  id: 115
  internal_name: CAMERA_LETTERBOX_BEGIN
  ui_name: Camera_/Letterbox/Start letterbox mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraLetterboxBegin enables top/bottom letterbox bars and hides the in-game UI.

    '
  source: ScriptActions.cpp:3838
  dispatch: ScriptActions.cpp:7081
  gotchas: []
  notes: ''
- name: CAMERA_LETTERBOX_END
  id: 116
  internal_name: CAMERA_LETTERBOX_END
  ui_name: Camera_/ End letterbox mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraLetterboxEnd reverses the above.

    '
  source: ScriptActions.cpp:3838
  dispatch: ScriptActions.cpp:7084
  gotchas: []
  notes: ''
- name: CAMERA_LOOK_TOWARD_OBJECT
  id: 181
  internal_name: CAMERA_LOOK_TOWARD_OBJECT
  ui_name: Camera (R)_/ Rotate toward unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doRotateCameraTowardObject rotates the camera to face the named unit over a duration.

    '
  source: ScriptActions.cpp:938
  dispatch: ScriptActions.cpp:6656
  gotchas: []
  notes: ''
- name: CAMERA_LOOK_TOWARD_WAYPOINT
  id: 206
  internal_name: CAMERA_LOOK_TOWARD_WAYPOINT
  ui_name: Camera (R)_/ Rotate to look at a waypoint.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - REAL
  - BOOLEAN
  behavior: 'doRotateCameraTowardWaypoint rotates the camera toward the named waypoint over the given
    duration; param4 controls reverse rotation.

    '
  source: ScriptActions.cpp:949
  dispatch: ScriptActions.cpp:6659
  gotchas: []
  notes: ''
- name: CAMERA_MOD_FINAL_LOOK_TOWARD
  id: 31
  internal_name: CAMERA_MOD_FINAL_LOOK_TOWARD
  ui_name: '{Compatibility}_/Camera/Modify/Move/ Final camera look toward point.'
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  behavior: 'doModCameraFinalLookToward causes the camera to look toward the given waypoint at the end
    of the next camera move.

    '
  source: ScriptActions.cpp:873
  dispatch: ScriptActions.cpp:6647
  gotchas:
  - Marked '{Compatibility}'.
  notes: ''
- name: CAMERA_MOD_FREEZE_ANGLE
  id: 28
  internal_name: CAMERA_MOD_FREEZE_ANGLE
  ui_name: Camera_/Move/Modify/ Freeze camera angle during the camera movement.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'TheTacticalView->cameraModFreezeAngle(); during next camera move, the camera angle stays
    fixed.

    '
  source: ''
  dispatch: ScriptActions.cpp:6671
  gotchas:
  - Modifies the next pending camera move only.
  notes: ''
- name: CAMERA_MOD_FREEZE_TIME
  id: 21
  internal_name: CAMERA_MOD_FREEZE_TIME
  ui_name: Camera_/Move/Modify/ Freeze time during the camera movement.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Calls TheTacticalView->cameraModFreezeTime(); during the next moveCameraTo/MoveAlongWaypointPath,
    game time pauses.

    '
  source: ''
  dispatch: ScriptActions.cpp:6668
  gotchas:
  - Has effect only on a subsequent camera-movement action; otherwise no-op.
  notes: ''
- name: CAMERA_MOD_LOOK_TOWARD
  id: 32
  internal_name: CAMERA_MOD_LOOK_TOWARD
  ui_name: Camera_/Modify/Move/Camera look toward point while moving.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  behavior: 'doModCameraLookToward sets a per-frame look-toward target during the next camera move.

    '
  source: ScriptActions.cpp:859
  dispatch: ScriptActions.cpp:6644
  gotchas: []
  notes: ''
- name: CAMERA_MOD_SET_FINAL_PITCH
  id: 27
  internal_name: CAMERA_MOD_SET_FINAL_PITCH
  ui_name: Camera_/Move/Modify/Set Final pitch for camera movement.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - PERCENT
  - PERCENT
  behavior: 'TheTacticalView->cameraModFinalPitch(pitch, easeIn, easeOut) sets the pitch the next camera
    move should end with.

    '
  source: ''
  dispatch: ScriptActions.cpp:6677
  gotchas:
  - Modifies the next pending camera move only.
  notes: ''
- name: CAMERA_MOD_SET_FINAL_SPEED_MULTIPLIER
  id: 29
  internal_name: CAMERA_MOD_SET_FINAL_SPEED_MULTIPLIER
  ui_name: '{Compatibility}_/Camera/Modify/Final visual game time for camera movement.'
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'TheTacticalView->cameraModFinalTimeMultiplier(int) sets a final visual speed for end of next
    camera movement.

    '
  source: ''
  dispatch: ScriptActions.cpp:6680
  gotchas:
  - Marked '{Compatibility}'.
  notes: ''
- name: CAMERA_MOD_SET_FINAL_ZOOM
  id: 26
  internal_name: CAMERA_MOD_SET_FINAL_ZOOM
  ui_name: Camera_/Move/Modify/Set Final zoom for camera movement.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - PERCENT
  - PERCENT
  behavior: 'TheTacticalView->cameraModFinalZoom(zoom, easeIn, easeOut) sets the zoom the next camera
    move should end with.

    '
  source: ''
  dispatch: ScriptActions.cpp:6674
  gotchas:
  - Modifies the next pending camera move only.
  notes: ''
- name: CAMERA_MOD_SET_ROLLING_AVERAGE
  id: 30
  internal_name: CAMERA_MOD_SET_ROLLING_AVERAGE
  ui_name: Camera_/Move/Modify/ Number of frames to average movements.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'TheTacticalView->cameraModRollingAverage(N) smooths the next camera move by averaging the
    last N frames of position/angle.

    '
  source: ''
  dispatch: ScriptActions.cpp:6683
  gotchas: []
  notes: ''
- name: CAMERA_MOTION_BLUR
  id: 133
  internal_name: CAMERA_MOTION_BLUR
  ui_name: Camera_/Fade Effects/Motion blur zoom.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  - BOOLEAN
  behavior: 'doCameraMotionBlur enables a motion-blur zoom effect (in or out).

    '
  source: ScriptActions.cpp:3023
  dispatch: ScriptActions.cpp:7102
  gotchas: []
  notes: ''
- name: CAMERA_MOTION_BLUR_END_FOLLOW
  id: 136
  internal_name: CAMERA_MOTION_BLUR_END_FOLLOW
  ui_name: Camera_/Fade Effects/End motion blur as the camera moves.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraMotionBlurEndFollow turns off the follow-style motion blur.

    '
  source: ''
  dispatch: ScriptActions.cpp:7112
  gotchas: []
  notes: ''
- name: CAMERA_MOTION_BLUR_FOLLOW
  id: 135
  internal_name: CAMERA_MOTION_BLUR_FOLLOW
  ui_name: Camera_/Fade Effects/Start motion blur as the camera moves.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'doCameraMotionBlurFollow turns on persistent motion blur as the camera moves.

    '
  source: ''
  dispatch: ScriptActions.cpp:7108
  gotchas:
  - Template only assigns m_parameters[1] but numParameters=1, so the parameter at index 0 is never assigned.
    Likely buggy in the editor; use with caution.
  notes: ''
- name: CAMERA_MOTION_BLUR_JUMP
  id: 134
  internal_name: CAMERA_MOTION_BLUR_JUMP
  ui_name: Camera_/Fade Effects/Motion blur zoom with jump cut.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - BOOLEAN
  behavior: 'doCameraMotionBlurJump performs a motion-blur cut to the named waypoint.

    '
  source: ScriptActions.cpp:2980
  dispatch: ScriptActions.cpp:7105
  gotchas: []
  notes: ''
- name: CAMERA_MOVE_HOME
  id: 68
  internal_name: CAMERA_MOVE_HOME
  ui_name: Camera_/Move/Move the camera to the home position.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraMoveHome scrolls the camera to the side''s home waypoint (Player_1_Start, etc.).

    '
  source: ScriptActions.cpp:2349
  dispatch: ScriptActions.cpp:6842
  gotchas: []
  notes: ''
- name: CAMERA_SET_AUDIBLE_DISTANCE
  id: 140
  internal_name: CAMERA_SET_AUDIBLE_DISTANCE
  ui_name: Camera_/Sounds/Set the audible distance for camera-up shots.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doCameraSetAudibleDistance sets the audible distance multiplier used during cinematic camera
    shots.

    '
  source: ScriptActions.cpp:3930
  dispatch: ScriptActions.cpp:7125
  gotchas: []
  notes: ''
- name: CAMERA_SET_DEFAULT
  id: 173
  internal_name: CAMERA_SET_DEFAULT
  ui_name: Camera_/ Set default camera.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - REAL
  behavior: 'doCameraSetDefault overrides the default camera pitch, angle, and height for the map.

    '
  source: ScriptActions.cpp:4609
  dispatch: ScriptActions.cpp:7266
  gotchas: []
  notes: ''
- name: CAMERA_STOP_FOLLOW
  id: 132
  internal_name: CAMERA_STOP_FOLLOW
  ui_name: Camera_/Move/Stop following any units.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doStopCameraFollowUnit detaches the camera from any follow target.

    '
  source: ScriptActions.cpp:482
  dispatch: ScriptActions.cpp:6638
  gotchas: []
  notes: ''
- name: CAMERA_STOP_TETHER_NAMED
  id: 172
  internal_name: CAMERA_STOP_TETHER_NAMED
  ui_name: Camera_/ Stop tether to any units.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doCameraStopTetherNamed releases any tether.

    '
  source: ScriptActions.cpp:4601
  dispatch: ScriptActions.cpp:7262
  gotchas: []
  notes: ''
- name: CAMERA_TETHER_NAMED
  id: 171
  internal_name: CAMERA_TETHER_NAMED
  ui_name: Camera_/ Tether camera to a specific unit.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  - REAL
  behavior: 'doCameraTetherNamed attaches the camera to the named unit with a max-play radius (param3).

    '
  source: ScriptActions.cpp:4585
  dispatch: ScriptActions.cpp:7258
  gotchas: []
  notes: ''
- name: MOVE_CAMERA_ALONG_WAYPOINT_PATH
  id: 17
  internal_name: MOVE_CAMERA_ALONG_WAYPOINT_PATH
  ui_name: Camera_/Move/Move along a waypoint path.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doMoveCameraAlongWaypointPath moves the camera along the waypoint chain starting at the given
    waypoint, with timing and easing.

    '
  source: ScriptActions.cpp:959
  dispatch: ScriptActions.cpp:6650
  gotchas: []
  notes: ''
- name: MOVE_CAMERA_TO
  id: 14
  internal_name: MOVE_CAMERA_TO
  ui_name: Camera_/Move/Move the camera to a location.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doMoveCameraTo eases the tactical camera to a waypoint over a duration, with shutter, ease-in,
    and ease-out parameters.

    '
  source: ScriptActions.cpp:803
  dispatch: ScriptActions.cpp:6623
  gotchas: []
  notes: ''
- name: MOVE_CAMERA_TO_SELECTION
  id: 35
  internal_name: MOVE_CAMERA_TO_SELECTION
  ui_name: Camera_/Move/Modify/ End movement at selected unit.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doModCameraMoveToSelection ends the in-progress camera move at the locally-selected unit''s
    position.

    '
  source: ScriptActions.cpp:887
  dispatch: ScriptActions.cpp:6665
  gotchas:
  - Acts on the local client's selection; in multiplayer, only that client sees the result.
  notes: ''
- name: PITCH_CAMERA
  id: 118
  internal_name: PITCH_CAMERA
  ui_name: Camera_/Adjust/Change the camera pitch.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doPitchCamera changes the camera''s pitch over a duration with ease-in/ease-out.

    '
  source: ScriptActions.cpp:825
  dispatch: ScriptActions.cpp:6632
  gotchas: []
  notes: ''
- name: RESET_CAMERA
  id: 19
  internal_name: RESET_CAMERA
  ui_name: Camera_/Move/ Reset to the default view.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - REAL
  behavior: 'doResetCamera returns the tactical camera to a default position centered on the named waypoint.

    '
  source: ScriptActions.cpp:916
  dispatch: ScriptActions.cpp:6662
  gotchas: []
  notes: ''
- name: RESIZE_VIEW_GUARDBAND
  id: 327
  internal_name: RESIZE_VIEW_GUARDBAND
  ui_name: Map_/ Resize view guardband.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  behavior: 'doResizeViewGuardband enlarges the off-screen ''still onscreen for big objects'' margin in
    world units.

    '
  source: ScriptActions.cpp:6480
  dispatch: ScriptActions.cpp:7681
  gotchas: []
  notes: ''
- name: ROTATE_CAMERA
  id: 18
  internal_name: ROTATE_CAMERA
  ui_name: Camera_/Rotate/ Rotate around the current viewpoint.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doRotateCamera rotates the camera around the current focus point a number of times over the
    given duration.

    '
  source: ScriptActions.cpp:930
  dispatch: ScriptActions.cpp:6653
  gotchas: []
  notes: ''
- name: SCREEN_SHAKE
  id: 210
  internal_name: SCREEN_SHAKE
  ui_name: Camera_/ Shake Screen.
  untested_label: false
  obsolete: false
  params:
  - SHAKE_INTENSITY
  behavior: 'doScreenShake triggers a camera shake of the given intensity preset.

    '
  source: ScriptActions.cpp:5140
  dispatch: ScriptActions.cpp:7410
  gotchas: []
  notes: ''
- name: SETUP_CAMERA
  id: 114
  internal_name: SETUP_CAMERA
  ui_name: Camera_/Adjust/Set up the camera.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - REAL
  - WAYPOINT
  behavior: 'doSetupCamera positions the tactical camera at a waypoint with explicit zoom, pitch, and
    look-toward target without easing (instant).

    '
  source: ScriptActions.cpp:842
  dispatch: ScriptActions.cpp:6626
  gotchas:
  - Designed for cinematic intros; using mid-mission may snap-cut the camera.
  notes: ''
- name: SET_CAVE_INDEX
  id: 224
  internal_name: SET_CAVE_INDEX
  ui_name: Unit_/ Set Cave connectivity index.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - INT
  behavior: 'doSetCaveIndex changes the network index of the named Cave; only takes effect when the named
    cave and target index are both empty.

    '
  source: ScriptActions.cpp:5175
  dispatch: ScriptActions.cpp:7419
  gotchas:
  - Applies only to objects with the CaveContain behavior.
  notes: ''
- name: ZOOM_CAMERA
  id: 117
  internal_name: ZOOM_CAMERA
  ui_name: Camera_/Adjust/Change the camera zoom.
  untested_label: false
  obsolete: false
  params:
  - REAL
  - REAL
  - REAL
  - REAL
  behavior: 'doZoomCamera changes the camera''s zoom over a duration with ease-in/ease-out.

    '
  source: ScriptActions.cpp:817
  dispatch: ScriptActions.cpp:6629
  gotchas: []
  notes: ''
```

### Audio — music / sound / speech / dialog

```yaml
- name: AUDIO_OVERRIDE_VOLUME_TYPE
  id: 220
  internal_name: AUDIO_OVERRIDE_VOLUME_TYPE
  ui_name: Multimedia_/ Sound Events -- override volume -- type.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  - REAL
  behavior: 'doSoundOverrideVolume sets the named sound type''s volume to a percentage (0-100).

    '
  source: ScriptActions.cpp:5232
  dispatch: ScriptActions.cpp:7447
  gotchas: []
  notes: ''
- name: AUDIO_RESTORE_VOLUME_ALL_TYPE
  id: 222
  internal_name: AUDIO_RESTORE_VOLUME_ALL_TYPE
  ui_name: Multimedia_/ Sound Events -- restore volume -- all.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSoundOverrideVolume(empty, -100) restores volume for all types.

    '
  source: ScriptActions.cpp:5232
  dispatch: ScriptActions.cpp:7453
  gotchas: []
  notes: ''
- name: AUDIO_RESTORE_VOLUME_TYPE
  id: 221
  internal_name: AUDIO_RESTORE_VOLUME_TYPE
  ui_name: Multimedia_/ Sound Events -- restore volume -- type.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'doSoundOverrideVolume(name, -100) restores normal volume for that type.

    '
  source: ScriptActions.cpp:5232
  dispatch: ScriptActions.cpp:7450
  gotchas: []
  notes: ''
- name: DISABLE_OBJECT_SOUND
  id: 336
  internal_name: DISABLE_OBJECT_SOUND
  ui_name: Multimedia_/Sound Effect/Disable object's ambient sound
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doEnableObjectSound(name, false) disables or kills the object''s ambient sound.

    '
  source: ScriptActions.cpp:376
  dispatch: ScriptActions.cpp:7701
  gotchas: []
  notes: ''
- name: ENABLE_OBJECT_SOUND
  id: 335
  internal_name: ENABLE_OBJECT_SOUND
  ui_name: Multimedia_/Sound Effect/Enable object's ambient sound
  untested_label: false
  obsolete: false
  params:
  - UNIT
  behavior: 'doEnableObjectSound(name, true) enables/triggers the object''s ambient (or one-shot ''ambient'')
    sound.

    '
  source: ScriptActions.cpp:376
  dispatch: ScriptActions.cpp:7697
  gotchas: []
  notes: ''
- name: EVA_SET_ENABLED_DISABLED
  id: 293
  internal_name: EVA_SET_ENABLED_DISABLED
  ui_name: Scripting_/ Enable or Disable EVA.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doEvaEnabledDisabled toggles whether EVA voice messages will be processed.

    '
  source: ScriptActions.cpp:6167
  dispatch: ScriptActions.cpp:7579
  gotchas: []
  notes: ''
- name: MOVIE_PLAY_FULLSCREEN
  id: 80
  internal_name: MOVIE_PLAY_FULLSCREEN
  ui_name: Multimedia_/Movie/Play a movie in fullscreen mode.
  untested_label: false
  obsolete: false
  params:
  - MOVIE
  behavior: 'doMoviePlay plays the named .bik in fullscreen.

    '
  source: ScriptActions.cpp:2781
  dispatch: ScriptActions.cpp:6933
  gotchas: []
  notes: ''
- name: MOVIE_PLAY_RADAR
  id: 81
  internal_name: MOVIE_PLAY_RADAR
  ui_name: Multimedia_/Movie/Play a movie in the radar.
  untested_label: false
  obsolete: false
  params:
  - MOVIE
  behavior: 'doMoviePlay plays the named .bik in the radar window.

    '
  source: ScriptActions.cpp:2789
  dispatch: ScriptActions.cpp:6936
  gotchas: []
  notes: ''
- name: MUSIC_SET_TRACK
  id: 99
  internal_name: MUSIC_SET_TRACK
  ui_name: Multimedia_/Music/Play a music track.
  untested_label: false
  obsolete: false
  params:
  - MUSIC
  - BOOLEAN
  - BOOLEAN
  behavior: 'doMusicSetTrack switches to the named music track with optional fade-out (param2) and fade-in
    (param3).

    '
  source: ScriptActions.cpp:3358
  dispatch: ScriptActions.cpp:7051
  gotchas: []
  notes: ''
- name: MUSIC_SET_VOLUME
  id: 144
  internal_name: MUSIC_SET_VOLUME
  ui_name: Multimedia_/ Set the current music volume.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doMusicSetVolume sets the music channel volume in 0-100 percent.

    '
  source: ScriptActions.cpp:4036
  dispatch: ScriptActions.cpp:7168
  gotchas: []
  notes: ''
- name: PLAY_SOUND_EFFECT
  id: 7
  internal_name: PLAY_SOUND_EFFECT
  ui_name: Multimedia_/Sound Effect/Play sound effect.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'doPlaySoundEffect plays the named sound (UI/world-position-less).

    '
  source: ScriptActions.cpp:348
  dispatch: ScriptActions.cpp:6620
  gotchas: []
  notes: ''
- name: PLAY_SOUND_EFFECT_AT
  id: 11
  internal_name: PLAY_SOUND_EFFECT_AT
  ui_name: Multimedia_/Sound Effect/Play sound effect at waypoint.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  - WAYPOINT
  behavior: 'doPlaySoundEffectAt plays the named sound at the named waypoint''s position.

    '
  source: ScriptActions.cpp:360
  dispatch: ScriptActions.cpp:6695
  gotchas: []
  notes: ''
- name: RESUME_BACKGROUND_SOUNDS
  id: 25
  internal_name: RESUME_BACKGROUND_SOUNDS
  ui_name: Multimedia_/All Sounds/Resume all sounds.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'TheAudio->resumeAudio(AudioAffect_Sound) restores sound channel.

    '
  source: ''
  dispatch: ScriptActions.cpp:6692
  gotchas: []
  notes: ''
- name: SOUND_AMBIENT_PAUSE
  id: 97
  internal_name: SOUND_AMBIENT_PAUSE
  ui_name: Multimedia_/SoundEffects/Pause the ambient sounds.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSoundAmbientPause silences ambient channel.

    '
  source: ScriptActions.cpp:3350
  dispatch: ScriptActions.cpp:7045
  gotchas: []
  notes: ''
- name: SOUND_AMBIENT_RESUME
  id: 98
  internal_name: SOUND_AMBIENT_RESUME
  ui_name: Multimedia_/SoundEffects/Resume the ambient sounds.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSoundAmbientResume restores ambient channel.

    '
  source: ScriptActions.cpp:3350
  dispatch: ScriptActions.cpp:7048
  gotchas: []
  notes: ''
- name: SOUND_DISABLE_TYPE
  id: 217
  internal_name: SOUND_DISABLE_TYPE
  ui_name: Multimedia_/ Sound Events -- disable type.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'doSoundEnableType(name, false) disables the named sound type globally.

    '
  source: ScriptActions.cpp:5212
  dispatch: ScriptActions.cpp:7427
  gotchas: []
  notes: ''
- name: SOUND_ENABLE_ALL
  id: 219
  internal_name: SOUND_ENABLE_ALL
  ui_name: Multimedia_/ Sound Events -- enable all.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSoundEnableType(empty, true) re-enables all sound types.

    '
  source: ScriptActions.cpp:5212
  dispatch: ScriptActions.cpp:7435
  gotchas: []
  notes: ''
- name: SOUND_ENABLE_TYPE
  id: 218
  internal_name: SOUND_ENABLE_TYPE
  ui_name: Multimedia_/ Sound Events -- enable type.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'doSoundEnableType(name, true) re-enables it.

    '
  source: ScriptActions.cpp:5212
  dispatch: ScriptActions.cpp:7431
  gotchas: []
  notes: ''
- name: SOUND_PLAY_NAMED
  id: 82
  internal_name: SOUND_PLAY_NAMED
  ui_name: Multimedia_/Sound Effects/Play a sound as though coming from a specific unit.
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  - UNIT
  behavior: 'doSoundPlayFromNamed plays the named sound positioned at the named unit.

    '
  source: ScriptActions.cpp:2797
  dispatch: ScriptActions.cpp:6939
  gotchas: []
  notes: ''
- name: SOUND_REMOVE_ALL_DISABLED
  id: 320
  internal_name: SOUND_REMOVE_ALL_DISABLED
  ui_name: Multimedia_/ Sound Events -- remove all disabled.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSoundRemoveAllDisabled drops every disabled sound from the active sound channels.

    '
  source: ScriptActions.cpp:5218
  dispatch: ScriptActions.cpp:7439
  gotchas: []
  notes: ''
- name: SOUND_REMOVE_TYPE
  id: 321
  internal_name: SOUND_REMOVE_TYPE
  ui_name: Multimedia_/ Sound Events -- remove type.
  untested_label: false
  obsolete: false
  params:
  - SOUND
  behavior: 'doSoundRemoveType drops one disabled sound type from the active sound channels.

    '
  source: ScriptActions.cpp:5224
  dispatch: ScriptActions.cpp:7443
  gotchas: []
  notes: ''
- name: SOUND_SET_VOLUME
  id: 315
  internal_name: SOUND_SET_VOLUME
  ui_name: Multimedia_/ Set the current sound volume.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doSoundSetVolume sets the sound channel volume in 0-100 percent.

    '
  source: ScriptActions.cpp:4036
  dispatch: ScriptActions.cpp:7172
  gotchas: []
  notes: ''
- name: SPEECH_PLAY
  id: 83
  internal_name: SPEECH_PLAY
  ui_name: Multimedia_/Sound Effects/Play a speech file.
  untested_label: false
  obsolete: false
  params:
  - DIALOG
  - BOOLEAN
  behavior: 'doSpeechPlay plays a localized dialog event; param2 controls whether overlapping speech is
    allowed.

    '
  source: ScriptActions.cpp:2817
  dispatch: ScriptActions.cpp:6942
  gotchas: []
  notes: ''
- name: SPEECH_SET_VOLUME
  id: 316
  internal_name: SPEECH_SET_VOLUME
  ui_name: Multimedia_/ Set the current speech volume.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doSpeechSetVolume sets the speech channel volume in 0-100 percent.

    '
  source: ScriptActions.cpp:4036
  dispatch: ScriptActions.cpp:7176
  gotchas: []
  notes: ''
- name: SUSPEND_BACKGROUND_SOUNDS
  id: 24
  internal_name: SUSPEND_BACKGROUND_SOUNDS
  ui_name: Multimedia_/All Sounds/Suspend all sounds.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'TheAudio->pauseAudio(AudioAffect_Sound) silences sound channel.

    '
  source: ''
  dispatch: ScriptActions.cpp:6689
  gotchas: []
  notes: ''
```

### UI / HUD / radar / display / shroud

```yaml
- name: CAMEO_FLASH
  id: 77
  internal_name: CAMEO_FLASH
  ui_name: User_/Flash/Flash a cameo for a specified amount of time.
  untested_label: false
  obsolete: false
  params:
  - COMMAND_BUTTON
  - INT
  behavior: 'doCameoFlash highlights a UI command-button cameo for the given duration (ms).

    '
  source: ScriptActions.cpp:2670
  dispatch: ScriptActions.cpp:6905
  gotchas: []
  notes: ''
- name: COMMANDBAR_ADD_BUTTON_OBJECTTYPE_SLOT
  id: 308
  internal_name: COMMANDBAR_ADD_BUTTON_OBJECTTYPE_SLOT
  ui_name: Scripting_/ Add a command button to an object type.
  untested_label: false
  obsolete: false
  params:
  - COMMAND_BUTTON
  - OBJECT_TYPE
  - INT
  behavior: 'doAddCommandBarButton adds the named CommandButton in slot N (1-12) on every instance of
    the OBJECT_TYPE.

    '
  source: ScriptActions.cpp:6443
  dispatch: ScriptActions.cpp:7653
  gotchas: []
  notes: ''
- name: COMMANDBAR_REMOVE_BUTTON_OBJECTTYPE
  id: 307
  internal_name: COMMANDBAR_REMOVE_BUTTON_OBJECTTYPE
  ui_name: Scripting_/ Remove a command button from an object type.
  untested_label: false
  obsolete: false
  params:
  - COMMAND_BUTTON
  - OBJECT_TYPE
  behavior: 'doRemoveCommandBarButton removes the named CommandButton from every present and future instance
    of the OBJECT_TYPE.

    '
  source: ScriptActions.cpp:6415
  dispatch: ScriptActions.cpp:7649
  gotchas: []
  notes: ''
- name: DISABLE_BORDER_SHROUD
  id: 317
  internal_name: DISABLE_BORDER_SHROUD
  ui_name: Map_/Shroud or Reveal/Border Shroud is turned off.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDisableBorderShroud removes the off-map shroud border (used in cinematics with oversized
    terrain).

    '
  source: ScriptActions.cpp:3291
  dispatch: ScriptActions.cpp:7039
  gotchas: []
  notes: ''
- name: DISABLE_INPUT
  id: 94
  internal_name: DISABLE_INPUT
  ui_name: User_/Input/User input -- disable.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDisableInput sets a flag blocking mouse and keyboard input.

    '
  source: ScriptActions.cpp:3263
  dispatch: ScriptActions.cpp:7033
  gotchas:
  - Used heavily in cinematics; pair with ENABLE_INPUT or the player will be locked out.
  notes: ''
- name: DISABLE_SCORING
  id: 314
  internal_name: DISABLE_SCORING
  ui_name: Player_/Score/Turn off scoring.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDisableScoring turns off tracking.

    '
  source: ScriptActions.cpp:2893
  dispatch: ScriptActions.cpp:6957
  gotchas: []
  notes: ''
- name: DISABLE_SPECIAL_POWER_DISPLAY
  id: 156
  internal_name: DISABLE_SPECIAL_POWER_DISPLAY
  ui_name: Scripting_/ Special power countdown display -- disable.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDisableSpecialPowerDisplay hides the global special-power countdown HUD.

    '
  source: ScriptActions.cpp:3996
  dispatch: ScriptActions.cpp:7144
  gotchas: []
  notes: ''
- name: DISPLAY_CINEMATIC_TEXT
  id: 215
  internal_name: DISPLAY_CINEMATIC_TEXT
  ui_name: User_/String/Display a cinematic string.
  untested_label: false
  obsolete: false
  params:
  - LOCALIZED_TEXT
  - FONT_NAME
  - INT
  behavior: 'doDisplayCinematicText displays text in the bottom letterbox area with the given font for
    N seconds.

    '
  source: ScriptActions.cpp:2612
  dispatch: ScriptActions.cpp:6887
  gotchas:
  - Used during cinematics; needs CAMERA_LETTERBOX_BEGIN to look right.
  notes: ''
- name: DISPLAY_TEXT
  id: 76
  internal_name: DISPLAY_TEXT
  ui_name: User_/String/Display a string.
  untested_label: false
  obsolete: false
  params:
  - LOCALIZED_TEXT
  behavior: 'doDisplayText shows a localized string in the chat/message log area.

    '
  source: ScriptActions.cpp:2596
  dispatch: ScriptActions.cpp:6884
  gotchas: []
  notes: ''
- name: ENABLE_BORDER_SHROUD
  id: 318
  internal_name: ENABLE_BORDER_SHROUD
  ui_name: Map_/Shroud or Reveal/Border Shroud is turned on.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doEnableBorderShroud restores the off-map shroud border (the default).

    '
  source: ScriptActions.cpp:3291
  dispatch: ScriptActions.cpp:7042
  gotchas: []
  notes: ''
- name: ENABLE_INPUT
  id: 95
  internal_name: ENABLE_INPUT
  ui_name: User_/Input/User input -- enable.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doEnableInput restores user input.

    '
  source: ScriptActions.cpp:3282
  dispatch: ScriptActions.cpp:7036
  gotchas: []
  notes: ''
- name: ENABLE_SCORING
  id: 313
  internal_name: ENABLE_SCORING
  ui_name: Player_/Score/Turn on scoring.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doEnableScoring turns on tracking of kills/units destroyed for the score screen.

    '
  source: ScriptActions.cpp:2893
  dispatch: ScriptActions.cpp:6954
  gotchas: []
  notes: ''
- name: ENABLE_SPECIAL_POWER_DISPLAY
  id: 157
  internal_name: ENABLE_SPECIAL_POWER_DISPLAY
  ui_name: Scripting_/ Special power countdown display -- enable.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doEnableSpecialPowerDisplay shows the global special-power countdown HUD.

    '
  source: ScriptActions.cpp:4004
  dispatch: ScriptActions.cpp:7148
  gotchas: []
  notes: ''
- name: HIDE_COUNTDOWN_TIMER
  id: 161
  internal_name: HIDE_COUNTDOWN_TIMER
  ui_name: Scripting_/ Timer -- hides an individual timer from the user.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  behavior: 'doHideCountdownTimer removes the named timer''s UI.

    '
  source: ScriptActions.cpp:4133
  dispatch: ScriptActions.cpp:7194
  gotchas: []
  notes: ''
- name: HIDE_COUNTER
  id: 237
  internal_name: HIDE_COUNTER
  ui_name: Scripting_/ Counter -- hides an individual counter from the user.
  untested_label: false
  obsolete: false
  params:
  - COUNTER
  behavior: 'doHideCounter removes the named counter''s UI.

    '
  source: ScriptActions.cpp:4117
  dispatch: ScriptActions.cpp:7202
  gotchas: []
  notes: ''
- name: INGAME_POPUP_MESSAGE
  id: 223
  internal_name: INGAME_POPUP_MESSAGE
  ui_name: User_/String/Display Popup Message Box.
  untested_label: false
  obsolete: false
  params:
  - LOCALIZED_TEXT
  - INT
  - INT
  - INT
  - BOOLEAN
  behavior: 'doInGamePopupMessage opens a modal popup at the given screen percentage size; pauses game
    if param4 is true.

    '
  source: ScriptActions.cpp:2604
  dispatch: ScriptActions.cpp:6900
  gotchas: []
  notes: ''
- name: MAP_REVEAL_ALL
  id: 102
  internal_name: MAP_REVEAL_ALL
  ui_name: Map_/Shroud or Reveal/Reveal the entire map for a player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doMapRevealAll uncovers the entire map for the named side, but the reveal can be re-shrouded
    with normal fog rules.

    '
  source: ScriptActions.cpp:3123
  dispatch: ScriptActions.cpp:7006
  gotchas: []
  notes: ''
- name: MAP_REVEAL_ALL_PERM
  id: 229
  internal_name: MAP_REVEAL_ALL_PERM
  ui_name: Map_/Shroud or Reveal/Reveal the entire map permanently for a player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doMapRevealAllPermanent reveals the entire map for the side and prevents re-shrouding.

    '
  source: ScriptActions.cpp:3147
  dispatch: ScriptActions.cpp:7009
  gotchas:
  - Stacks are tracked via per-side permanence counters; pair with MAP_REVEAL_ALL_UNDO_PERM.
  notes: ''
- name: MAP_REVEAL_ALL_UNDO_PERM
  id: 230
  internal_name: MAP_REVEAL_ALL_UNDO_PERM
  ui_name: Map_/Shroud or Reveal/Un-Reveal the entire map permanently for a player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doMapRevealAllUndoPermanent decrements the permanence stack; if called without a matching
    MAP_REVEAL_ALL_PERM, fog will become inconsistent.

    '
  source: ScriptActions.cpp:3147
  dispatch: ScriptActions.cpp:7012
  gotchas:
  - 'UI string warns: ''will mess things up badly if called when there has been no permanent reveal.'''
  notes: ''
- name: MAP_REVEAL_AT_WAYPOINT
  id: 90
  internal_name: MAP_REVEAL_AT_WAYPOINT
  ui_name: Map_/Shroud or Reveal/Reveal map at waypoint -- fog.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - SIDE
  behavior: 'doRevealMapAtWaypoint clears shroud in a circular radius around the named waypoint for the
    given side.

    '
  source: ScriptActions.cpp:3073
  dispatch: ScriptActions.cpp:7000
  gotchas: []
  notes: ''
- name: MAP_REVEAL_PERMANENTLY_AT_WAYPOINT
  id: 289
  internal_name: MAP_REVEAL_PERMANENTLY_AT_WAYPOINT
  ui_name: Map_/ Reveal map at waypoint -- permanently.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - SIDE
  - REVEALNAME
  behavior: 'doRevealMapAtWaypointPermanent reveals a radius around a waypoint for the side and tags the
    reveal with a name; pair with MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT.

    '
  source: ScriptActions.cpp:6153
  dispatch: ScriptActions.cpp:7573
  gotchas: []
  notes: ''
- name: MAP_SHROUD_ALL
  id: 146
  internal_name: MAP_SHROUD_ALL
  ui_name: Map_/Shroud or Reveal/Shroud the entire map for a player.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  behavior: 'doShroudMapForPlayer shrouds the entire map for the side.

    '
  source: ScriptActions.cpp:3177
  dispatch: ScriptActions.cpp:7015
  gotchas: []
  notes: ''
- name: MAP_SHROUD_AT_WAYPOINT
  id: 145
  internal_name: MAP_SHROUD_AT_WAYPOINT
  ui_name: Map_/Shroud or Reveal/Shroud map at waypoint -- add fog.
  untested_label: false
  obsolete: false
  params:
  - WAYPOINT
  - REAL
  - SIDE
  behavior: 'doShroudMapAtWaypoint re-shrouds the map in a radius around the waypoint for the given side.

    '
  source: ScriptActions.cpp:3098
  dispatch: ScriptActions.cpp:7003
  gotchas: []
  notes: ''
- name: MAP_SWITCH_BORDER
  id: 201
  internal_name: MAP_SWITCH_BORDER
  ui_name: Map_/ Change the active boundary.
  untested_label: false
  obsolete: false
  params:
  - BOUNDARY
  behavior: 'doBorderSwitch swaps the active map border (multiple boundaries can be defined).

    '
  source: ScriptActions.cpp:5018
  dispatch: ScriptActions.cpp:7388
  gotchas: []
  notes: ''
- name: MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT
  id: 290
  internal_name: MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT
  ui_name: Map_/ Reveal map at waypoint -- undo permanently.
  untested_label: false
  obsolete: false
  params:
  - REVEALNAME
  behavior: 'doUndoRevealMapAtWaypointPermanent undoes the named reveal.

    '
  source: ScriptActions.cpp:6160
  dispatch: ScriptActions.cpp:7576
  gotchas: []
  notes: ''
- name: RADAR_CREATE_EVENT
  id: 87
  internal_name: RADAR_CREATE_EVENT
  ui_name: Radar_/Create Event/Create a radar event at a specified location.
  untested_label: false
  obsolete: false
  params:
  - COORD3D
  - RADAR_EVENT_TYPE
  behavior: 'doRadarCreateEvent creates a radar ping at the given world coord with the given event type.

    '
  source: ScriptActions.cpp:2916
  dispatch: ScriptActions.cpp:6963
  gotchas: []
  notes: ''
- name: RADAR_DISABLE
  id: 88
  internal_name: RADAR_DISABLE
  ui_name: Radar_/Control/Disable the radar.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doRadarDisable hides the radar (until enabled).

    '
  source: ScriptActions.cpp:2964
  dispatch: ScriptActions.cpp:6976
  gotchas: []
  notes: ''
- name: RADAR_ENABLE
  id: 89
  internal_name: RADAR_ENABLE
  ui_name: Radar_/Control/Enable the radar.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doRadarEnable restores the radar.

    '
  source: ScriptActions.cpp:2972
  dispatch: ScriptActions.cpp:6979
  gotchas: []
  notes: ''
- name: RADAR_FORCE_ENABLE
  id: 208
  internal_name: RADAR_FORCE_ENABLE
  ui_name: Radar_/ Force enable the radar.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doRadarForceEnable forces radar on regardless of player tech (overrides RADAR_DISABLE).

    '
  source: ScriptActions.cpp:5124
  dispatch: ScriptActions.cpp:7402
  gotchas: []
  notes: ''
- name: RADAR_REVERT_TO_NORMAL
  id: 209
  internal_name: RADAR_REVERT_TO_NORMAL
  ui_name: Radar_/ Revert radar to normal behavior.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doRadarRevertNormal lets radar return to normal player-tech-driven behavior.

    '
  source: ScriptActions.cpp:5132
  dispatch: ScriptActions.cpp:7406
  gotchas: []
  notes: ''
- name: REFRESH_RADAR
  id: 170
  internal_name: REFRESH_RADAR
  ui_name: Scripting_/ Refresh radar terrain.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doRadarRefresh forces the radar to recompute terrain bitmap.

    '
  source: ScriptActions.cpp:4576
  dispatch: ScriptActions.cpp:7242
  gotchas: []
  notes: ''
- name: SHOW_MILITARY_CAPTION
  id: 139
  internal_name: SHOW_MILITARY_CAPTION
  ui_name: Scripting_/Briefing/Show military briefing caption.
  untested_label: false
  obsolete: false
  params:
  - TEXT_STRING
  - INT
  behavior: 'doShowMilitaryCaption displays a typewriter-style military briefing caption for N milliseconds.

    '
  source: ScriptActions.cpp:3917
  dispatch: ScriptActions.cpp:7122
  gotchas: []
  notes: ''
- name: SHOW_WEATHER
  id: 342
  internal_name: SHOW_WEATHER
  ui_name: Map/Environment/Show Weather.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doShowWeather toggles the map''s defined weather effects on/off.

    '
  source: ScriptActions.cpp:3893
  dispatch: ScriptActions.cpp:7099
  gotchas: []
  notes: ''
```

### Cinematic / fades / particles / weather / world

```yaml
- name: DRAW_SKYBOX_BEGIN
  id: 127
  internal_name: DRAW_SKYBOX_BEGIN
  ui_name: Camera_/Skybox/Start skybox mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDrawSkyboxBegin enables a sky background for cinematic camera angles.

    '
  source: ScriptActions.cpp:3877
  dispatch: ScriptActions.cpp:7093
  gotchas: []
  notes: ''
- name: DRAW_SKYBOX_END
  id: 128
  internal_name: DRAW_SKYBOX_END
  ui_name: Camera_/Skybox/End skybox mode.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doDrawSkyboxEnd disables the sky background.

    '
  source: ScriptActions.cpp:3877
  dispatch: ScriptActions.cpp:7096
  gotchas: []
  notes: ''
- name: FREEZE_TIME
  id: 137
  internal_name: FREEZE_TIME
  ui_name: Scripting_/Time/Freeze time.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doFreezeTime pauses the simulation timestep (UI/cinematic still runs).

    '
  source: ScriptActions.cpp:3901
  dispatch: ScriptActions.cpp:7116
  gotchas: []
  notes: ''
- name: IDLE_ALL_UNITS
  id: 246
  internal_name: IDLE_ALL_UNITS
  ui_name: Scripting_/Idle or Restart/Idle all units for all players.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doIdleAllUnits issues idle to every unit on every team for every player.

    '
  source: ScriptActions.cpp:3302
  dispatch: ScriptActions.cpp:7027
  gotchas: []
  notes: ''
- name: OVERSIZE_TERRAIN
  id: 120
  internal_name: OVERSIZE_TERRAIN
  ui_name: Camera_/Terrain/Oversize the terrain.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'doOversizeTheTerrain extends rendered terrain N tiles past the playable border, useful for
    cinematics; 0 resets.

    '
  source: ScriptActions.cpp:833
  dispatch: ScriptActions.cpp:6641
  gotchas: []
  notes: ''
- name: RESET_INFANTRY_LIGHTING_OVERRIDE
  id: 325
  internal_name: RESET_INFANTRY_LIGHTING_OVERRIDE
  ui_name: Map_/Environment/Infantry Lighting - Reset.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doSetInfantryLightingOverride(-1.0f) reverts to GameData.ini defaults.

    '
  source: ScriptActions.cpp:201
  dispatch: ScriptActions.cpp:6701
  gotchas: []
  notes: ''
- name: SET_INFANTRY_LIGHTING_OVERRIDE
  id: 324
  internal_name: SET_INFANTRY_LIGHTING_OVERRIDE
  ui_name: Map_/Environment/Infantry Lighting - Set.
  untested_label: false
  obsolete: false
  params:
  - REAL
  behavior: 'doSetInfantryLightingOverride sets a global multiplier for infantry diffuse lighting (used
    in close-up cinematics).

    '
  source: ScriptActions.cpp:201
  dispatch: ScriptActions.cpp:6698
  gotchas: []
  notes: ''
- name: SET_TREE_SWAY
  id: 100
  internal_name: SET_TREE_SWAY
  ui_name: Map_/Environment/Set wind sway amount and direction.
  untested_label: false
  obsolete: false
  params:
  - ANGLE
  - ANGLE
  - ANGLE
  - INT
  - REAL
  behavior: 'ScriptEngine::setSway updates the global tree-sway parameters (direction, magnitudes, period
    frames, randomness).

    '
  source: ScriptEngine.cpp:6406
  dispatch: ScriptEngine.cpp:7635
  gotchas: []
  notes: ''
- name: UNFREEZE_TIME
  id: 138
  internal_name: UNFREEZE_TIME
  ui_name: Scripting_/Time/Unfreeze time.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doUnfreezeTime resumes the simulation.

    '
  source: ScriptActions.cpp:3909
  dispatch: ScriptActions.cpp:7119
  gotchas: []
  notes: ''
- name: WATER_CHANGE_HEIGHT
  id: 197
  internal_name: WATER_CHANGE_HEIGHT
  ui_name: Map_/ Adjust water height to a new level
  untested_label: false
  obsolete: false
  params:
  - TRIGGER_AREA
  - REAL
  behavior: 'doWaterChangeHeight instantly sets water altitude inside the trigger area.

    '
  source: ScriptActions.cpp:4993
  dispatch: ScriptActions.cpp:7379
  gotchas: []
  notes: ''
- name: WATER_CHANGE_HEIGHT_OVER_TIME
  id: 200
  internal_name: WATER_CHANGE_HEIGHT_OVER_TIME
  ui_name: Map_/ Adjust water height to a new level with damage over time
  untested_label: false
  obsolete: false
  params:
  - TRIGGER_AREA
  - REAL
  - REAL
  - REAL
  behavior: 'doWaterChangeHeightOverTime ramps water altitude over time and applies damage rate to objects
    in the trigger area.

    '
  source: ScriptActions.cpp:5006
  dispatch: ScriptActions.cpp:7383
  gotchas: []
  notes: ''
```

### Game logic / victory / defeat

```yaml
- name: DEFEAT
  id: 4
  internal_name: DEFEAT
  ui_name: User_/ Announce loss
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Calls doDefeat(); registers a defeat for the local player and ends the match.

    '
  source: ScriptActions.cpp:234
  dispatch: ScriptActions.cpp:6710
  gotchas:
  - Two templates registered; the multiplayer one wins.
  notes: ''
- name: LOCALDEFEAT
  id: 295
  internal_name: LOCALDEFEAT
  ui_name: Multiplayer_/ Announce local defeat.
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doLocalDefeat shows the ''Game Over'' window for the local player only (other players continue
    in multiplayer).

    '
  source: ScriptActions.cpp:258
  dispatch: ScriptActions.cpp:6713
  gotchas: []
  notes: ''
- name: QUICKVICTORY
  id: 323
  internal_name: QUICKVICTORY
  ui_name: User_/ Announce quick win
  untested_label: false
  obsolete: false
  params: []
  behavior: 'doQuickVictory ends the map in victory immediately without the usual victory screen flow.

    '
  source: ScriptActions.cpp:188
  dispatch: ScriptActions.cpp:6704
  gotchas: []
  notes: ''
- name: VICTORY
  id: 3
  internal_name: VICTORY
  ui_name: User_/ Announce win
  untested_label: false
  obsolete: false
  params: []
  behavior: 'Calls doVictory()/registers a victory event for the local player; ends the match in victory.

    '
  source: ScriptActions.cpp:210
  dispatch: ScriptActions.cpp:6707
  gotchas:
  - Two templates registered ('User_/ Announce win' and 'Multiplayer_/ Announce victory.'); the second
    one wins, so this is multiplayer-style victory ending the game with the 'Victorious' window.
  notes: ''
```

### Engine / options / runtime

```yaml
- name: OPTIONS_SET_DRAWICON_UI_MODE
  id: 296
  internal_name: OPTIONS_SET_DRAWICON_UI_MODE
  ui_name: Scripting_/ Enable or Disable Draw-icon UI.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doSetDrawIconUIMode enables/disables drawing of all emoticons.

    '
  source: ScriptActions.cpp:6179
  dispatch: ScriptActions.cpp:7585
  gotchas:
  - Local-only client setting.
  notes: ''
- name: OPTIONS_SET_OCCLUSION_MODE
  id: 294
  internal_name: OPTIONS_SET_OCCLUSION_MODE
  ui_name: Scripting_/ Enable or Disable Occlusion (Drawing Behind Buildings).
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doSetOcclusionMode toggles the ''see-through buildings'' visualization for the local client.

    '
  source: ScriptActions.cpp:6173
  dispatch: ScriptActions.cpp:7582
  gotchas:
  - Local-only setting; persists into the user's options.
  notes: ''
- name: OPTIONS_SET_PARTICLE_CAP_MODE
  id: 297
  internal_name: OPTIONS_SET_PARTICLE_CAP_MODE
  ui_name: Scripting_/ Enable or Disable Particle Cap.
  untested_label: false
  obsolete: false
  params:
  - BOOLEAN
  behavior: 'doSetDynamicLODMode enables/disables the particle cap.

    '
  source: ScriptActions.cpp:6185
  dispatch: ScriptActions.cpp:7613
  gotchas:
  - Local-only client setting.
  notes: ''
- name: SET_BASE_CONSTRUCTION_SPEED
  id: 44
  internal_name: SET_BASE_CONSTRUCTION_SPEED
  ui_name: Player_/AI/Set the delay between building teams.
  untested_label: false
  obsolete: false
  params:
  - SIDE
  - INT
  behavior: 'doSetBaseConstructionSpeed sets the AI player''s delay (in seconds) between attempts to build
    the next team.

    '
  source: ''
  dispatch: ScriptActions.cpp:6743
  gotchas: []
  notes: ''
- name: SET_FPS_LIMIT
  id: 143
  internal_name: SET_FPS_LIMIT
  ui_name: Scripting_/ Set max frames per second.
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'doSetFPSLimit caps the game''s max FPS; 0 reverts to the engine default.

    '
  source: ''
  dispatch: ScriptActions.cpp:7131
  gotchas: []
  notes: ''
- name: SET_STOPPING_DISTANCE
  id: 141
  internal_name: SET_STOPPING_DISTANCE
  ui_name: Team_/Move/Set stopping distance for each unit's current locomotor.
  untested_label: false
  obsolete: false
  params:
  - TEAM
  - REAL
  behavior: 'doSetStoppingDistance sets every team member''s locomotor stopping distance.

    '
  source: ScriptActions.cpp:3938
  dispatch: ScriptActions.cpp:7128
  gotchas: []
  notes: ''
- name: SET_TRAIN_HELD
  id: 333
  internal_name: SET_TRAIN_HELD
  ui_name: Unit/ Set a train to stay at a station. TRUE = stay. FALSE = go-ahead.
  untested_label: false
  obsolete: false
  params:
  - UNIT
  - BOOLEAN
  behavior: 'doNamedSetTrainHeld pins/unpins a train at its current station (TRUE = stay, FALSE = depart).

    '
  source: ScriptActions.cpp:6523
  dispatch: ScriptActions.cpp:7693
  gotchas: []
  notes: ''
- name: SET_VISUAL_SPEED_MULTIPLIER
  id: 22
  internal_name: SET_VISUAL_SPEED_MULTIPLIER
  ui_name: '{Compatibility}_/Multimedia/Modify visual game time.'
  untested_label: false
  obsolete: false
  params:
  - INT
  behavior: 'TheTacticalView->setTimeMultiplier(N) drops or replays frames so visual playback runs at
    N times normal speed.

    '
  source: ''
  dispatch: ScriptActions.cpp:6686
  gotchas:
  - Affects rendering cadence only; the simulation tick is unchanged. Marked '{Compatibility}' in the
    UI.
  notes: ''
```
