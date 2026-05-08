# Generals Zero Hour SCB scripting language reference

**A practical, source-grounded guide to the conditions, actions, parameters, and team-template
fields used inside `.scb` files** (`SkirmishScripts.scb`, `MultiplayerScripts.scb`, the script
chunks of `.map` files). Generated from the `GeneralsMD/Code/GameEngine` source. Sibling file
[`scb-language-llm.md`](./scb-language-llm.md) carries the same data in a denser
machine-readable form.

> **How to use this doc:** read [Big-picture concepts](#big-picture-concepts) first.
> When authoring scripts, look up primitives by name in the categorized tables below. The
> behavior text reflects the engine implementation as of the current source — UI labels and
> intuition can mislead. Each entry cites the source file and line so you can verify.

## Big-picture concepts

### `.scb` is a chunked binary format

A `.scb` is a CkMp-magic chunked binary file: a symbol table at the head, then a sequence of
typed chunks (`PlayerScriptsList`, `ScriptsPlayers`, `ScriptTeams`, `WaypointsList`, ...).
Each `ScriptList` chunk in `PlayerScriptsList` corresponds positionally to a player slot in
the `ScriptsPlayers` chunk. Inside a `ScriptList` you have `Script` and `ScriptGroup` chunks.
A `Script` chunk carries `OrCondition` children (each containing `Condition` chunks AND'd
together) plus `ScriptAction` and `ScriptActionFalse` children that fire on true / false.

### Conditions and Actions are dual-keyed

Every `Condition` and `ScriptAction` chunk stores BOTH:
1. an `int` enum value (e.g. `60` for `TEAM_HUNT`)
2. a `NameKey` (the symbol-table id of the internal name string, e.g. `"TEAM_HUNT"`)

On load, if the int doesn't resolve to a primitive whose internal name matches the NameKey,
the engine **rebinds by name**: it scans the template list for a primitive whose internal
name matches and uses that. **This means external authors can write `int=0` plus the right
name and rely on rebinding** — but only if the name is spelled correctly. A typo turns the
chunk into `NO_OP` (action) or `CONDITION_FALSE` (condition) at load time, with only a debug
warning.

### Parameter types are passive but their wire format is special

A `Parameter` carries `paramType` (an `int` enum) plus either `(int, real, string)` for most
types or `(x, y, z)` for `COORD3D` (id `16`). The `paramType` value is just a tag; the engine
evaluates parameters based on which slot the consuming primitive reads. In particular, the
UI parameter type label can disagree with what the engine actually compares against (see
[Common traps](#common-traps)).

### Special tokens

Several literal strings inside SIDE / TEAM parameters are interpreted as special references:

- `<This Player>` — the script's currently-evaluating player
- `<Local Player>` — the human at the keyboard
- `<This Player's Enemy>` — `Player::getCurrentEnemy()` of the current player; falls back to
  the first PLAYER_HUMAN if no AI target acquired yet (re-evaluated every call, never cached)
- `<This Team>` — the team that triggered the script

### Skirmish AI duplicates and qualifies scripts at game start

When a skirmish AI player starts, the engine takes the `ScriptList` whose `playerName`
matches the player's faction's `Side =` value, **duplicates** it, and appends the player's
start-position index to every script name and to every reference into those scripts (team
production conditions, on-create scripts, all `teamGenericScriptHookN` fields). Two AIs of
the same faction therefore have independent, suffix-qualified copies. The qualifier is
appended for SIDE/TEAM/SCRIPT/COUNTER/FLAG/SCRIPT_SUBROUTINE parameters where appropriate
(see `Parameter::qualify` in `Scripts.cpp`).

### `teamProductionCondition` failure is silent and permanent

If the script named in `teamProductionCondition` can't be found at evaluation time, the
team's `m_productionConditionAlwaysFalse` flag is set and the team is **disabled for the
rest of the match** with no in-game indication. Likewise teams whose `teamOwner` doesn't
resolve to a known skirmish side at parse time are **silently dropped** by `ParseTeamsDataChunk`.

## Common traps

These are bugs/footguns to watch out for when authoring or editing `.scb` files. Each is
anchored in the engine source so you can verify.

### Faction comparison uses side strings, not template names

**`SKIRMISH_PLAYER_FACTION` compares against `Player::getSide()`**, not against the
PlayerTemplate's `FactionFoo` name. Pass `"China"` / `"ChinaTankGeneral"` etc., not
`"FactionChina"`. The UI parameter is labeled `FACTION_NAME` which suggests otherwise.
(`ScriptConditions.cpp:2194`)

### Teams whose owner doesn't resolve get silently dropped

When `.scb` files are parsed, **`ParseTeamsDataChunk` calls `findSkirmishSideInfo(teamOwner)`
and silently discards any team whose owner can't be matched** to an existing skirmish side's
`playerName`. The skirmish-side `playerName` strings come from the `ScriptsPlayers` chunk
of the same `.scb` file (`"SkirmishChina"`, `"SkirmishChinaNukeGeneral"`, etc.). Authoring
a team with an `teamOwner` not present in `ScriptsPlayers` will look fine on disk and produce
no in-game effect. (`SidesList.cpp:460-477`)

### Missing production-condition script permanently disables the team

If `teamProductionCondition` names a script that `findScriptByName` cannot resolve, the
team's `m_productionConditionAlwaysFalse` flag is set and the team is **dead for the rest
of the match** with no in-game indication. Same fate if the resolved script's `m_easy` /
`m_normal` / `m_hard` flag doesn't match the player's difficulty. The flag is sticky — once
set, the engine never retries. (`Team.cpp:1171-1207`)

### Skirmish duplication qualifies SOME parameter types but not others

When the AI clones a player's script list at game start, it appends the player's
`m_mpStartIndex` (e.g. `"1"`) to every script name and to certain referenced strings. The
qualifier is appended for these parameter types only:

- `SIDE` (when the string equals `qualTemplatePlayerName`, replaces with the runtime player
  name; otherwise no change)
- `TEAM` (skipped if the value is `<This Team>`)
- `SCRIPT`, `SCRIPT_SUBROUTINE`
- `COUNTER`, `FLAG`

Everything else is NOT qualified — including `OBJECT_TYPE`, `ATTACK_PRIORITY_SET`,
`FACTION_NAME`, `WAYPOINT`, `TRIGGER_AREA`, etc. So attack-priority-set names like `"USA
Tank Priority"` live in a global namespace shared by all AI players, while script names
like `"_CHINA_4TH_WAVE_H"` get per-player suffixes. (`Scripts.cpp:1790-1813`)

### COORD3D wire format is unique

**`COORD3D` parameter (`paramType == 16`) has a different wire format** from every other
parameter type: 3 floats, no int/real/string. External writers must special-case it.
(`Scripts.cpp:2076`)

### Parameter::ReadParameter silently rewrites some strings

At load time the engine rewrites:
- `OBJECT_TYPE`: `Fundamentalist*` → `GLA*`
- `UPGRADE`: `Upgrade_AmericaRangerCaptureBuilding`, `Upgrade_ChinaRedguardCaptureBuilding`,
  `Upgrade_GLARebelCaptureBuilding` → `Upgrade_InfantryCaptureBuilding`
- `OBJECT_STATUS`: looked up as `ObjectStatusMaskType` and re-stored
- `KIND_OF_PARAM`: `MISSILE` → `SMALL_MISSILE`; legacy `CRUSHER`/`CRUSHABLE`/`OVERLAPPABLE`
  → `OBSTACLE`

A pure round-trip read+write of a file containing any of these will **not** be byte-identical.
The scbedit tool's round-trip test files don't currently contain these, but a different file
might. (`Scripts.cpp:2125-2165`)

### The COORD3D parameter type ID is 16, not 13

Earlier versions of the Python `scb_parse.py` tool had this wrong; type 13 is
`SCRIPT_SUBROUTINE`. (`Scripts.h:740`)

### Empty OrCondition chunks evaluate to true

The outer-OR loop short-circuits through with `andTerm = true` when there are no AND
sub-conditions. Useful for an always-eligible production condition; surprising if you
expected a no-conditions block to never fire. (`ScriptEngine.cpp:7596-7610`)

### Counters and flags self-modify on first read

`COUNTER` and `FLAG` parameters allocate lazily on first read and write the resolved index
back into the parameter via `friend_setInt`. Usually invisible; relevant if you read a
freshly modified script and try to compare bytes.

### Action / Condition rebind by name on load

Both `Condition` and `ScriptAction` chunks store the int enum value AND a NameKey. On load,
if the enum value's template name doesn't match the NameKey, the engine searches all
templates by name and rebinds. So **writing `int=0` with the correct `internal_name` works**
— but a misspelled name silently demotes to `NO_OP` (action) or `CONDITION_FALSE` (condition).
Only a debug log warns. (`Scripts.cpp:1660-1684, 2418-2442`)

## Team lifecycle and where actions run

Understanding when each script fires is essential when authoring AI behavior. The order:

1. **Production-condition evaluation** (every tick when the AI considers production):
   `Team::evaluateProductionCondition` looks up the script named in `teamProductionCondition`
   via `findScriptByName` and evaluates its conditions only. The team is buildable iff the
   conditions return true AND the script's difficulty flag matches AND `teamMaxInstances`
   isn't reached AND the AI has a factory + money. The production-condition script's
   ACTIONS are NOT run here.

2. **Production selection** (`AIPlayer::selectTeamToBuild`): among all eligible teams,
   the engine picks the highest-`teamProductionPriority` team. Ties broken randomly.
   Reinforcement of existing damaged teams can pre-empt new builds at the same priority.

3. **Team creation** (`TeamFactory::createInactiveTeam`): when the queued team's units
   actually spawn, the engine runs:
   - **If `teamExecutesActionsOnCreate=true`**: the production-condition script's
     ACTIONS run with `<This Team>` resolving to the new team. (`Team.cpp:343-358`)
   - The string named in `teamOnCreateScript` is treated as a subroutine and called with
     `<This Team>` set. (`Team.cpp:705`)
   - Each `teamGenericScriptHookN` (N=0..15) is resolved to a script and queued for
     periodic execution while the team exists. (`Team.cpp:921-933`)

4. **Per-tick team scripts**: `teamOnIdleScript`, `teamEnemySightedScript`,
   `teamAllClearScript`, `teamOnUnitDestroyedScript`, `teamOnDestroyedScript` fire on
   their respective events.

So if you want a team to "do X on spawn", you have three places to wire it:

- Set `teamExecutesActionsOnCreate=true` and put the actions in the `teamProductionCondition`
  script (vanilla pattern for many wave teams).
- Set `teamOnCreateScript` to a separate subroutine script with the actions.
- Use a `teamGenericScriptHookN` for periodic / event-driven follow-up behavior (vanilla
  uses these for "apply attack priority set", "send to combat zone", etc.).

## Authoring patterns

### Pattern: production gated on enemy faction

```yaml
# Script "_VS_USA_GATE", isSubroutine=true, easy=normal=hard=true
OrCondition:
  Condition: SKIRMISH_PLAYER_FACTION(<This Player's Enemy>, "America")
  Condition: SKIRMISH_PLAYER_FACTION(<This Player's Enemy>, "AmericaSuperWeaponGeneral")
  Condition: SKIRMISH_PLAYER_FACTION(<This Player's Enemy>, "AmericaLaserGeneral")
  Condition: SKIRMISH_PLAYER_FACTION(<This Player's Enemy>, "AmericaAirForceGeneral")
# Team:
teamOwner: <one of the SkirmishFoo names actually present in ScriptsPlayers>
teamProductionCondition: "_VS_USA_GATE"
```

Note: pass the side string (`"America"`), not the template name (`"FactionAmerica"`).

### Pattern: attack-priority set + applied to team

```yaml
# Script "Setup My Anti-Air Priorities", isOneShot=true, all difficulties
# OrCondition: empty (always-true)
# Actions:
SET_ATTACK_PRIORITY_THING("My Anti-Air", "AuroraBomber", 100)
SET_ATTACK_PRIORITY_THING("My Anti-Air", "AmericaJetRaptor", 100)
SET_ATTACK_PRIORITY_THING("My Anti-Air", "AmericaJetComanche", 80)

# Script "_OnCreate Anti-Air Hunter", isSubroutine=true
# OrCondition: empty
# Actions:
TEAM_APPLY_ATTACK_PRIORITY_SET(<This Team>, "My Anti-Air")
TEAM_HUNT(<This Team>)

# Team:
teamOnCreateScript: "_OnCreate Anti-Air Hunter"
```

Attack-priority set names are NOT qualified, so this set is shared across any AI player who
references it.

### Pattern: one-shot setup at game start

A `Script` chunk with `isOneShot=true` + `isActive=true` + an empty `OrCondition` runs once
on the first frame. Useful for registering attack-priority sets, initializing counters/flags,
or kicking off a chain of timed events.

### Pattern: timer-gated wave

Vanilla wave teams use a separate one-shot script that fires `SET_TIMER`, then production
conditions like `_CHINA_4TH_WAVE_H` use `TIMER_EXPIRED` against that timer name. Difficulty
gating is via the script's `m_easy`/`m_normal`/`m_hard` flags rather than per-condition
checks.

### Pattern: gate behaviour to Tactical AI only (fork-only)

The GeneralsZulu fork adds `PLAYER_IS_TACTICAL_AI(SIDE)`. A Tactical AI player runs at
DIFFICULTY_HARD, so it inherits every `diff=H` script automatically. To branch *only* for
Tactical AI without affecting classic Brutal AI, AND a `PLAYER_IS_TACTICAL_AI(<This Player>)`
into the script's existing OrCondition:

```
OrCondition (any-of):
  AND-of:                                              # only true when BOTH match
    PLAYER_IS_TACTICAL_AI(<This Player>)
    SKIRMISH_PLAYER_FACTION(<This Player's Enemy>, "China")
```

Useful for opt-in features that a player queueing against a regular Brutal AI shouldn't see.

> **Fork-only conditions:** the Go-side helper file `engine_consts.go` lists numeric ids for
> conditions and actions that aren't in vanilla. The engine rebinds by NameKey on load, so
> writing `int=0` + the right `internal_name` works for any primitive that exists in the
> running engine, fork-or-not.


## SCB chunk types

Each entry is the on-disk container; sub-chunks listed in body.

### `ScriptsPlayers`

- **body:**
  > int  numDicts (only present in version >= 2)
  > int  numNames
  > repeat numNames times:
  >   AsciiString playerName
  >   Dict        sideDict      (only when numDicts != 0)
- **parser:** ParsePlayersDataChunk  (Source/GameLogic/Map/SidesList.cpp:435)
- **writer:** <inline in skirmish-script writer; primary writer is in the World Builder save path>
- **notes:**
  > Caps at MAX_PLAYER_COUNT entries; extras are silently skipped. Player names
  > are stored into a static array static_readPlayerNames so the subsequent
  > PlayerScriptsList reader can match scripts to player slots by index.
- **source:** SidesList.cpp:435-452

### `ScriptTeams`

- **body:**
  > Sequence of Dict entries (one per team), read until end-of-chunk via
  > file.readDict() in a loop.
- **parser:** ParseTeamsDataChunk  (Source/GameLogic/Map/SidesList.cpp:460)
- **writer:** SidesList::WriteSidesDataChunk's team loop (SidesList.cpp:372-376; emitted as part of the SidesList chunk, not a standalone ScriptTeams chunk in the main map; in skirmish .scb the same dict layout is used)
- **notes:**
  > Each dict's teamOwner is checked against findSkirmishSideInfo(player); if
  > no matching side exists, the team dict is *silently dropped*. This is the
  > primary failure mode where a skirmish team disappears: its owner doesn't
  > match any active skirmish side at parse time.
- **source:** SidesList.cpp:460-477

### `PlayerScriptsList`

- **body:**
  > Container chunk. Children are zero or more ScriptList chunks (one per
  > player slot, in player-slot order).
- **parser:** ScriptList::ParseScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:525)
- **writer:** ScriptList::WriteScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:574)
- **notes:**
  > Reader uses a static buffer s_readLists[MAX_PLAYER_COUNT] indexed by the
  > order the child ScriptList chunks appear; getReadScripts() drains it.
  > SidesList correlates these by index against either the side list (full map)
  > or the player-name array populated by ScriptsPlayers (skirmish .scb).
- **source:** Scripts.cpp:525-548, Scripts.cpp:574-586

### `ScriptList`

- **body:**
  > Container chunk. Child chunks are: 'Script' (top-level scripts) and
  > 'ScriptGroup' (groups of scripts), in any order.
- **parser:** ScriptList::ParseScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:611)
- **writer:** ScriptList::WriteScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:596)
- **notes:**
  > A new ScriptList instance is created per ScriptList chunk; the index in
  > pInfo->numLists determines which player slot the list belongs to.
- **source:** Scripts.cpp:611-623, Scripts.cpp:596-601

### `ScriptGroup`

- **body:**
  > AsciiString groupName
  > byte        isGroupActive
  > byte        isGroupSubroutine    (only present in K_SCRIPT_GROUP_DATA_VERSION_2)
  > children:   zero or more 'Script' child chunks
- **parser:** ScriptGroup::ParseGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:877)
- **writer:** ScriptGroup::WriteGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:854)
- **notes:**
  > Parser reads version-2 fields conditionally; older files lack
  > isGroupSubroutine and default it to false (constructor default).
  > Each parsed group is appended via ScriptList::addGroup(AT_END).
- **source:** Scripts.cpp:854-892

### `Script`

- **body:**
  > AsciiString scriptName
  > AsciiString comment
  > AsciiString conditionComment
  > AsciiString actionComment
  > byte        isActive
  > byte        isOneShot
  > byte        easy
  > byte        normal
  > byte        hard
  > byte        isSubroutine
  > int         delayEvaluationSeconds
  > children:   zero or more 'OrCondition' child chunks (combined via OR)
  >             zero or more 'ScriptAction' child chunks (run on TRUE)
  >             zero or more 'ScriptActionFalse' child chunks (run on FALSE)
- **parser:** Script::ParseScript  (Source/GameLogic/ScriptEngine/Scripts.cpp:1232) via Script::ParseScriptFromListDataChunk (top-level) or Script::ParseScriptFromGroupDataChunk (inside a ScriptGroup)
- **writer:** Script::WriteScriptDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1201)
- **notes:**
  > The same Script chunk format is used both at the ScriptList top-level and
  > inside a ScriptGroup; they are distinguished only by which parent registered
  > the parser (ParseScriptFromListDataChunk vs ParseScriptFromGroupDataChunk).
- **source:** Scripts.cpp:1201-1290

### `OrCondition`

- **body:** children: zero or more 'Condition' child chunks (combined via AND)
- **parser:** OrCondition::ParseOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1433)
- **writer:** OrCondition::WriteOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1414)
- **notes:**
  > Each OrCondition chunk represents one disjunct of the script's condition.
  > Multiple OrCondition chunks at the Script level are OR'd together; the
  > Conditions inside a single OrCondition are AND'd together (CNF inverted).
  > The script is "true" if any one OrCondition is true.
- **source:** Scripts.cpp:1414-1449

### `Condition`

- **body:**
  > int      conditionType (Condition::ConditionType enum)
  > NameKey  internalNameKey  (only present in K_SCRIPT_CONDITION_VERSION_4+)
  > int      numParms
  > repeat numParms: Parameter chunk-body  (NOT a sub-chunk; inline payload)
- **parser:** Condition::ParseConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1654)
- **writer:** Condition::WriteConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1625)
- **notes:**
  > On read, if the int conditionType doesn't match the saved NameKey, the
  > parser searches the ConditionTemplate table for the NameKey and rewrites
  > the type. If neither matches, the condition is forced to CONDITION_FALSE
  > with numParms=0. Pre-VERSION_2 condition files for certain types get an
  > auto-injected SURFACES_ALLOWED=3 parameter (see ParameterChangesVer2 in
  > ParseConditionDataChunk).
  > Parameter wire format: each parameter is read inline by Parameter::ReadParameter.
- **source:** Scripts.cpp:1625-1700

### `ScriptAction`

- **body:**
  > int      actionType (ScriptAction::ScriptActionType enum)
  > NameKey  internalNameKey  (only present in K_SCRIPT_ACTION_VERSION_2+)
  > int      numParms
  > repeat numParms: Parameter chunk-body  (inline)
- **parser:** ScriptAction::ParseActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2587) calls into ScriptAction::ParseAction (Scripts.cpp:2411)
- **writer:** ScriptAction::WriteActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2381)
- **notes:**
  > Same NameKey-rematch logic as Condition: actionType is rewritten if the
  > NameKey doesn't match the int value. Many "heal old files" fixups live in
  > ParseAction (Scripts.cpp:2462-2568): default-injecting SIDE parameters for
  > SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST, MAP_REVEAL_*, BOOLEAN for
  > TEAM_FOLLOW_WAYPOINTS/SPEECH_PLAY/CAMERA_LOOK_TOWARD_WAYPOINT, AI_MOOD
  > upgrades for NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE, REAL/PERCENT defaults
  > for camera actions, etc. If the final numParms doesn't match the
  > ActionTemplate's expected count, the action is forced to NO_OP with
  > numParms=0.
- **source:** Scripts.cpp:2381-2578, Scripts.cpp:2587-2609

### `ScriptActionFalse`

- **body:**
  > Identical body to ScriptAction (int actionType, NameKey, int numParms,
  > inline parameters).
- **parser:** ScriptAction::ParseActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2648) shares ScriptAction::ParseAction (Scripts.cpp:2411)
- **writer:** ScriptAction::WriteActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2618)
- **notes:**
  > Distinguished from ScriptAction only by the chunk *name* — the body
  > format is identical. Parsed actions are appended to the script's
  > m_actionFalse list (run when the OrCondition list evaluates to false).
  > The same heal-old-files fixups apply (because both go through ParseAction).
- **source:** Scripts.cpp:2618-2665

## Special tokens

Strings interpreted as references at evaluation time.

### `<This Player>`

- **resolves_to:**
  > The player owning the script that is currently executing
  > (ScriptEngine::getCurrentPlayer()). For map scripts this is the side they
  > were authored under; for skirmish-AI duplicated scripts this is the
  > duplicated AI side.
- **param_types:** SIDE
- **source:** Scripts.h:42, ScriptEngine.cpp:5833
- **gotchas:** Cached as a player-mask in the parameter's int slot on first resolution; the cache survives for the parameter's lifetime, so if getCurrentPlayer drifts (e.g. due to script reentry), the cached mask is stale until the parameter is reconstructed.

### `<Local Player>`

- **resolves_to:**
  > ThePlayerList->getLocalPlayer() — the human player viewing the screen.
  > In Generals Challenge contexts, the literal string 'ThePlayer' is *also*
  > interpreted as <Local Player> (per the comment about designers having
  > referenced ThePlayer in challenge maps).
- **param_types:** SIDE
- **source:** Scripts.h:43, ScriptEngine.cpp:5829
- **gotchas:** In non-Challenge contexts, 'ThePlayer' is treated as a literal player name (see findPlayerWithNameKey fall-through), not as Local Player.

### `<This Player's Enemy>`

- **resolves_to:**
  > The current AI's targeted enemy (Player::getCurrentEnemy()). If unset,
  > falls back to the first PLAYER_HUMAN player in ThePlayerList that is *not*
  > the dummy 'ThePlayer' (in Generals Challenge contexts, the dummy is skipped).
- **param_types:** SIDE
- **source:** Scripts.h:48, ScriptEngine.cpp:5836, ScriptEngine.cpp:5800-5821
- **gotchas:** Re-evaluated every call (no int-mask cache) because the AI's target enemy can change at runtime — see ScriptConditions.cpp:181., Returns null with a DEBUG_CRASH('No enemy found') when there is no current player at all (rare, but happens during shutdown).

### `ThePlayer`

- **resolves_to:**
  > String literal "ThePlayer". In Generals Challenge contexts, treated as
  > <Local Player>. Otherwise resolved via the normal NAMEKEY path: a player
  > named 'ThePlayer' (used as a designer placeholder in some campaign maps).
- **param_types:** SIDE
- **source:** Scripts.h:45, ScriptEngine.cpp:5829, ScriptEngine.cpp:5808
- **gotchas:** In Generals Challenge maps, ThePlayer becomes the dummy player slot; the enemy-resolution code (getSkirmishEnemyPlayer) explicitly skips this dummy when picking an enemy fallback.

### `teamThePlayer`

- **resolves_to:**
  > Default team name for the 'ThePlayer' player slot — i.e., the team named
  > 'team' + the player's name. Not a runtime token but a convention used by
  > SidesList::isPlayerDefaultTeam to detect player-default teams.
- **param_types:** TEAM
- **source:** Scripts.h:46, SidesList.cpp:566
- **gotchas:** Pure naming convention — there is no special-case in getTeamNamed for this string.

### `<This Team>`

- **resolves_to:**
  > The team the currently-executing script is running on (the calling Team).
  > Resolved per-call via ScriptEngine::getTeamNamed.
- **param_types:** TEAM
- **source:** Scripts.h:36
- **gotchas:** Parameter::qualify special-cases <This Team> and does *not* append the skirmish qualifier; all other team names get qualified for skirmish duplication.

### `<Any Team>`

- **resolves_to:**
  > Wildcard meaning 'any team' in conditions/actions that support it.
  > Interpretation is per-condition; getTeamNamed itself does not return a
  > sentinel for this string.
- **param_types:** TEAM
- **source:** Scripts.h:37
- **gotchas:** Whether a particular condition honors <Any Team> is action-by-action; check the individual evaluator.

### `<This Object>`

- **resolves_to:**
  > The object the currently-executing script is operating on (the unit
  > parameter that triggered the script).
- **param_types:** UNIT
- **source:** Scripts.h:39

### `<Any Object>`

- **resolves_to:** Wildcard meaning 'any object' in conditions/actions that support it.
- **param_types:** UNIT, OBJECT_TYPE
- **source:** Scripts.h:40

### `Water Grid`

- **resolves_to:**
  > Sentinel string identifying the global water grid as a target/object
  > (used by water-related actions and reveal/shroud helpers).
- **param_types:** TEXT_STRING, OBJECT_TYPE
- **source:** Scripts.h:50

### `Center / Flank / Backdoor / Special`

- **resolves_to:**
  > Predefined skirmish waypoint *path* names. Each AI start position has a
  > Center, Flank, Backdoor, and Special path defined for skirmish scripts to
  > reference, resolved per-player against the MP start index.
- **param_types:** SKIRMISH_WAYPOINT_PATH, WAYPOINT_PATH
- **source:** Scripts.h:53-56

### `Home Base / Any Supply Depot`

- **resolves_to:**
  > Predefined skirmish 'area' identifiers used by skirmish AI to refer
  > abstractly to the player's home base and to any supply depot, respectively.
- **param_types:** TEXT_STRING
- **source:** Scripts.h:59-60

### `[Skirmish]MyInnerPerimeter / [Skirmish]MyOuterPerimeter / [Skirmish]EnemyOuterPerimeter / [Skirmish]EnemyInnerPerimeter`

- **resolves_to:**
  > Skirmish trigger-area names. ScriptEngine::getQualifiedTriggerAreaByName
  > expands these to InnerPerimeterN / OuterPerimeterN where N is the relevant
  > player's MP start index + 1.
- **param_types:** TRIGGER_AREA
- **source:** Scripts.h:63-66, ScriptEngine.cpp:5908-5934
- **gotchas:** [Skirmish]EnemyXxx returns a perimeter named '...-1' if no current enemy is set (then TerrainLogic returns null, and a !!!WARNING!!! is appended to the debug log).

## Parameter types

Engine `ParameterType` enum. The `id` is what gets written to disk in a parameter's `paramType` field.

### `INT` _id 0_

- **storage:** int
- **semantic:**
  > Plain signed integer. Used wherever a count, ID, or generic numeric is needed
  > (timer counts, object counts, mission-attempt counts, etc.).
- **source:** Scripts.h:724

### `REAL` _id 1_

- **id:** 1
- **storage:** real
- **semantic:**
  > 32-bit IEEE float. Generic real number (rates, multipliers, percentages
  > expressed as 0..1, etc.).
- **source:** Scripts.h:725

### `SCRIPT` _id 2_

- **id:** 2
- **storage:** string
- **semantic:**
  > Name of any script (subroutine or trigger). Resolved by
  > ScriptEngine::findScriptByName at use-time. Used for hooks like
  > teamProductionCondition, generic team script hooks, "Run Script Sequentially",
  > etc.
- **qualify:** True
- **source:** Scripts.h:726, Scripts.cpp:1807
- **gotchas:** Qualifier suffix is appended on skirmish-AI duplication so per-faction copies of the same script can coexist., If lookup fails after qualification, the dependent feature (e.g. team production gate) is disabled silently.

### `TEAM` _id 3_

- **id:** 3
- **storage:** string
- **semantic:**
  > Name of a team template (TeamPrototype). Resolved via
  > ScriptEngine::getTeamNamed. Special string <This Team> means the team that the
  > enclosing script is running on (resolved per-call, not qualified).
- **qualify:** True
- **source:** Scripts.h:727, Scripts.cpp:1802
- **gotchas:** The literal string <This Team> is preserved across qualify; everything else gets the suffix appended., Skirmish-built teams are duplicated with a qualifier suffix per AI faction; references must match the qualified name to resolve.

### `COUNTER` _id 4_

- **id:** 4
- **storage:** string
- **semantic:**
  > Counter name. Counters are a per-side AsciiString-keyed integer table managed
  > by the script engine. The string is the lookup key; the runtime value lives in
  > a separate table on the player.
- **qualify:** True
- **source:** Scripts.h:728, Scripts.cpp:1808
- **gotchas:** Qualified per-faction in skirmish so <faction>'s 'wave_counter' doesn't collide.

### `FLAG` _id 5_

- **id:** 5
- **storage:** string
- **semantic:** Flag name (boolean variable). Same shape as COUNTER but stores a boolean.
- **qualify:** True
- **source:** Scripts.h:729, Scripts.cpp:1809
- **gotchas:** Qualified per-faction in skirmish.

### `COMPARISON` _id 6_

- **id:** 6
- **storage:** int
- **semantic:**
  > One of: LESS_THAN(0), LESS_EQUAL(1), EQUAL(2), GREATER_EQUAL(3), GREATER(4),
  > NOT_EQUAL(5). Used by every condition that is a numeric compare
  > (PLAYER_HAS_CREDITS, COUNTER, etc.).
- **source:** Scripts.h:730, Scripts.h:779-786

### `WAYPOINT` _id 7_

- **id:** 7
- **storage:** string
- **semantic:**
  > Name of a single waypoint defined on the map. Resolved against
  > TerrainLogic's waypoint list.
- **source:** Scripts.h:731
- **gotchas:** Special skirmish waypoint name strings ('Center', 'Flank', 'Backdoor', 'Special') are used by skirmish scripts; see Scripts.h:53-56.

### `BOOLEAN` _id 8_

- **id:** 8
- **storage:** int
- **semantic:** 0 or 1. Stored in the int slot.
- **source:** Scripts.h:732

### `TRIGGER_AREA` _id 9_

- **id:** 9
- **storage:** string
- **semantic:**
  > Name of a polygon trigger. Resolved via TerrainLogic; skirmish-aware lookup
  > via ScriptEngine::getQualifiedTriggerAreaByName handles the special tokens
  > [Skirmish]MyInnerPerimeter, MyOuterPerimeter, EnemyInnerPerimeter,
  > EnemyOuterPerimeter, which expand to InnerPerimeterN/OuterPerimeterN where N
  > is the player's MP start index + 1.
- **source:** Scripts.h:733, ScriptEngine.cpp:5906
- **gotchas:** [Skirmish]EnemyXxx tokens silently return null if no current enemy is set.

### `TEXT_STRING` _id 10_

- **id:** 10
- **storage:** string
- **semantic:**
  > Generic free-text string. Not localized; used for debug messages, internal
  > keys, etc.
- **source:** Scripts.h:734

### `SIDE` _id 11_

- **id:** 11
- **storage:** string
- **semantic:**
  > Reference to a player slot. Resolved by
  > ScriptEngine::getPlayerFromAsciiString. Accepts literal player slot names
  > (e.g. "PlyrChina", "SkirmishChinaNukeGeneral") plus the special tokens
  > <This Player>, <Local Player>, <This Player's Enemy>, ThePlayer (in Generals
  > Challenge contexts only). The resolved Player's mask is cached in the int
  > slot of the parameter on first lookup, except for <This Player's Enemy>
  > which is recomputed each call (because the AI's target enemy changes).
- **qualify:** True
- **source:** ScriptConditions.cpp:170, ScriptEngine.cpp:5826, Scripts.cpp:1795
- **gotchas:** playerFromParam stores 0xFFFF0000 in the int slot when resolution fails; on the next call this non-zero value short-circuits getPlayerFromMask which returns null, so the failure persists silently., <This Player's Enemy> is *not* cached and is re-resolved every evaluation., Qualify behaviour: appends qualifier and tests equality against playerTemplateName; only rewrites the string if the qualified form matches the duplicating template's expected name.

### `SOUND` _id 12_

- **id:** 12
- **storage:** string
- **semantic:** Audio cue name. Looked up against the sound system at play-time.
- **source:** Scripts.h:736

### `SCRIPT_SUBROUTINE` _id 13_

- **id:** 13
- **storage:** string
- **semantic:**
  > Name of a subroutine script (a Script with isSubroutine=true). Resolved
  > via ScriptEngine::findScriptByName; called via ExecuteSubroutineActions.
- **qualify:** True
- **source:** Scripts.h:737, Scripts.cpp:1810
- **gotchas:** Qualified per-faction in skirmish., Calling a non-subroutine script via this parameter is undefined / will crash assertions in debug.

### `UNIT` _id 14_

- **id:** 14
- **storage:** string
- **semantic:**
  > Name of a specific named unit (object instance) on the map. Resolved via
  > ScriptEngine::getUnitNamed. Supports the special token <This Object>.
- **source:** Scripts.h:738
- **gotchas:** didUnitExist(name) tells you whether this unit ever existed; useful for distinguishing 'destroyed' from 'never spawned'.

### `OBJECT_TYPE` _id 15_

- **id:** 15
- **storage:** string
- **semantic:**
  > Name of a ThingTemplate. ReadParameter rewrites strings starting with
  > 'Fundamentalist' to start with 'GLA' for backward compatibility with
  > pre-release map files.
- **source:** Scripts.h:739, Scripts.cpp:2126
- **gotchas:** 'Fundamentalist*' rename happens at read time; saved files always use 'GLA*'.

### `COORD3D` _id 16_

- **id:** 16
- **storage:** coord3d
- **semantic:**
  > A 3D world position (x,y,z). Wire format is *not* the standard
  > int/real/string triple; it is three reals (x,y,z) in that order. Use
  > getCoord3D / setCoord3D, never getInt/getString.
- **source:** Scripts.h:740, Scripts.cpp:2090, Scripts.cpp:2112
- **gotchas:** If you read/write COORD3D with the int+real+string code path the file will be corrupt.

### `ANGLE` _id 17_

- **id:** 17
- **storage:** real
- **semantic:** Angle in radians. Display layer multiplies by 180/PI for UI (degrees).
- **source:** Scripts.h:741

### `TEAM_STATE` _id 18_

- **id:** 18
- **storage:** string
- **semantic:**
  > Name of a TeamState (string, e.g. 'IDLE', 'COMBAT'). Compared verbatim against
  > Team::getState() / setState().
- **source:** Scripts.h:742
- **gotchas:** States are not validated at parse-time; a typo silently never matches.

### `RELATION` _id 19_

- **id:** 19
- **storage:** int
- **semantic:**
  > Diplomatic relation enum: REL_ENEMY=ENEMIES, REL_NEUTRAL=NEUTRAL,
  > REL_FRIEND=ALLIES (values come from GameCommon.h).
- **source:** Scripts.h:743, Scripts.h:788-792

### `AI_MOOD` _id 20_

- **id:** 20
- **storage:** int
- **semantic:**
  > AttitudeType: ATTITUDE_SLEEP, ATTITUDE_PASSIVE, ATTITUDE_NORMAL,
  > ATTITUDE_ALERT, ATTITUDE_AGGRESSIVE.
- **source:** Scripts.h:744
- **gotchas:** ParseAction has a heal-old-files path that converts a stray INT in NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE to AI_MOOD on read.

### `DIALOG` _id 21_

- **id:** 21
- **storage:** string
- **semantic:** Speech / dialog cue name; resolved via TheAudio->getSpeech-like path.
- **source:** Scripts.h:745

### `MUSIC` _id 22_

- **id:** 22
- **storage:** string
- **semantic:** Music track name; resolved via TheAudio->getTrack.
- **source:** Scripts.h:746

### `MOVIE` _id 23_

- **id:** 23
- **storage:** string
- **semantic:** Movie / video clip name; resolved via the movie subsystem (open/load).
- **source:** Scripts.h:747

### `WAYPOINT_PATH` _id 24_

- **id:** 24
- **storage:** string
- **semantic:**
  > Name of a waypoint-path (waypoint label).  Followed by units/teams via the
  > waypoint follower path.
- **source:** Scripts.h:748

### `LOCALIZED_TEXT` _id 25_

- **id:** 25
- **storage:** string
- **semantic:**
  > Key into the localization (.csf/.str) string table. The runtime looks up the
  > UnicodeString via the localized text manager.
- **source:** Scripts.h:749
- **gotchas:** Distinct from TEXT_STRING which is raw, non-localized.

### `BRIDGE` _id 26_

- **id:** 26
- **storage:** string
- **semantic:**
  > Name of a bridge object (looked up via ScriptEngine::getUnitNamed). Used by
  > bridge-broken / bridge-repaired conditions.
- **source:** Scripts.h:750, ScriptConditions.cpp:264

### `KIND_OF_PARAM` _id 27_

- **id:** 27
- **storage:** int
- **semantic:**
  > A KindOfType enum value. On write, the int is round-tripped through
  > KindOfMaskType::getNameFromSingleBit so the string slot carries the symbolic
  > name. On read, the string is looked up against the KindOf bit-name table to
  > reconstruct the int.
- **source:** Scripts.h:751, Scripts.cpp:2086, Scripts.cpp:2165
- **gotchas:** Read-side hard-fails (DEBUG_CRASH + throw ERROR_BUG) if the string is not in the KindOf table., Legacy names CRUSHER, CRUSHABLE, OVERLAPPABLE all silently rewrite to OBSTACLE; MISSILE rewrites to SMALL_MISSILE.

### `ATTACK_PRIORITY_SET` _id 28_

- **id:** 28
- **storage:** string
- **semantic:**
  > Name of an attack priority set defined in INI. Looked up by the
  > AttackPriorityInfo system.
- **source:** Scripts.h:752

### `RADAR_EVENT_TYPE` _id 29_

- **id:** 29
- **storage:** int
- **semantic:**
  > RadarEventType: RADAR_EVENT_CONSTRUCTION, _UPGRADE, _UNDER_ATTACK,
  > _INFORMATION, _INFILTRATION. RADAR_EVENT_INVALID treated as bug.
- **source:** Scripts.h:753

### `SPECIAL_POWER` _id 30_

- **id:** 30
- **storage:** string
- **semantic:**
  > SpecialPowerTemplate name (e.g. 'SuperweaponMissileStrike'). Resolved against
  > the SpecialPowerStore.
- **source:** Scripts.h:754

### `SCIENCE` _id 31_

- **id:** 31
- **storage:** string
- **semantic:**
  > ScienceType name (general/faction/'buzzword'). Resolved via ScienceStore.
  > Used for general's promotions & faction-specific abilities.
- **source:** Scripts.h:755

### `UPGRADE` _id 32_

- **id:** 32
- **storage:** string
- **semantic:**
  > UpgradeTemplate name. ReadParameter rewrites three obsolete capture-building
  > upgrades (Upgrade_AmericaRangerCaptureBuilding,
  > Upgrade_ChinaRedguardCaptureBuilding, Upgrade_GLARebelCaptureBuilding) to
  > Upgrade_InfantryCaptureBuilding for backward compat.
- **source:** Scripts.h:756, Scripts.cpp:2141
- **gotchas:** Three named upgrades are silently rewritten on read.

### `COMMANDBUTTON_ABILITY` _id 33_

- **id:** 33
- **storage:** int
- **semantic:**
  > 1..12 index into the object's command set buttons. Identifies which button
  > on the unit's command UI to fire.
- **source:** Scripts.h:757

### `BOUNDARY` _id 34_

- **id:** 34
- **storage:** int
- **semantic:**
  > Index into the map's boundary list (multi-map boundaries feature). UI shows
  > the boundary's color name.
- **source:** Scripts.h:758

### `BUILDABLE` _id 35_

- **id:** 35
- **storage:** int
- **semantic:**
  > BuildableStatus enum (BSTATUS_YES, BSTATUS_NO, BSTATUS_ONLY_BY_AI, ...). Used
  > to gate whether a particular object type is buildable.
- **source:** Scripts.h:759

### `SURFACES_ALLOWED` _id 36_

- **id:** 36
- **storage:** int
- **semantic:**
  > Surface mask: 1=ground, 2=air, 3=air+ground. Comment in Scripts.h above the
  > Surfaces[] table.
- **source:** Scripts.h:760, Scripts.h:90-94
- **gotchas:** Older scripts (CONDITION_VERSION < 2) for certain conditions had this missing; ParseConditionDataChunk auto-appends a SURFACES_ALLOWED=3 parameter.

### `SHAKE_INTENSITY` _id 37_

- **id:** 37
- **storage:** int
- **semantic:**
  > View::CameraShakeType. Comment in Scripts.h notes this must stay in sync
  > with the View enum.
- **source:** Scripts.h:761

### `COMMAND_BUTTON` _id 38_

- **id:** 38
- **storage:** string
- **semantic:**
  > Name of a CommandButton from INI. Used by actions that fire a specific
  > button on a unit/team by name.
- **source:** Scripts.h:762

### `FONT_NAME` _id 39_

- **id:** 39
- **storage:** string
- **semantic:**
  > Name of a font registered with the GameWindow font system. Used by HUD/
  > in-game-text actions.
- **source:** Scripts.h:763

### `OBJECT_STATUS` _id 40_

- **id:** 40
- **storage:** string
- **semantic:**
  > String name of an ObjectStatus bit. ReadParameter looks the string up in the
  > ObjectStatusMaskType bit-name table and stores a MAKE_OBJECT_STATUS_MASK
  > in the parameter's m_objectStatus field. Use Parameter::getStatus() at
  > runtime, not getString/getInt.
- **source:** Scripts.h:764, Scripts.cpp:2152
- **gotchas:** If the string is not found in the table, m_objectStatus stays unset (no DEBUG_CRASH); the script will silently fail to match anything.

### `COMMANDBUTTON_ALL_ABILITIES` _id 41_

- **id:** 41
- **storage:** string
- **semantic:**
  > Name of a command button representing 'all abilities' style multi-button
  > references. (Distinct from COMMANDBUTTON_ABILITY which is a 1..12 index.)
- **source:** Scripts.h:765

### `SKIRMISH_WAYPOINT_PATH` _id 42_

- **id:** 42
- **storage:** string
- **semantic:**
  > Name of a predefined skirmish waypoint path (e.g. 'Center', 'Flank',
  > 'Backdoor', 'Special'). Resolved per-player against the player's MP start
  > index.
- **source:** Scripts.h:766

### `COLOR` _id 43_

- **id:** 43
- **storage:** int
- **semantic:**
  > ARGB color packed into a 32-bit int. UI extracts (m_int>>16)&0xff,
  > (m_int>>8)&0xff, m_int&0xff for R/G/B.
- **source:** Scripts.h:767, Scripts.cpp:1979

### `EMOTICON` _id 44_

- **id:** 44
- **storage:** string
- **semantic:** Name of an emoticon (animated overhead icon).
- **source:** Scripts.h:768

### `OBJECT_PANEL_FLAG` _id 45_

- **id:** 45
- **storage:** string
- **semantic:**
  > Name of one of the Object panel flags (TheObjectFlagsNames table). Used by
  > actions like changeObjectPanelFlagForSingleObject.
- **source:** Scripts.h:769, Scripts.cpp:2667
- **gotchas:** Adding to TheObjectFlagsNames also requires updating ScriptActions::changeObjectPanelFlagForSingleObject; comment at top of that function.

### `FACTION_NAME` _id 46_

- **id:** 46
- **storage:** string
- **semantic:**
  > Generic faction name string ('GLA', 'America', 'China', 'Munkee', etc.).
  > Used by skirmish scripts to scope actions to a faction.
- **source:** Scripts.h:770

### `OBJECT_TYPE_LIST` _id 47_

- **id:** 47
- **storage:** string
- **semantic:**
  > Name of an ObjectTypes list (managed by ScriptEngine::getObjectTypes).
  > objectTypesFromParam looks up the named list and copies its entries into the
  > out parameter; if no list of that name exists, the string itself is treated
  > as a single object type.
- **source:** Scripts.h:771, ScriptConditions.cpp:196
- **gotchas:** Fall-through: if the named list does not exist the parameter is interpreted as a literal single ObjectType name, no warning.

### `REVEALNAME` _id 48_

- **id:** 48
- **storage:** string
- **semantic:**
  > Name of a reveal/look-event identifier; used to associate reveal/shroud
  > actions with later undo actions referring to the same name.
- **source:** Scripts.h:772

### `SCIENCE_AVAILABILITY` _id 49_

- **id:** 49
- **storage:** string
- **semantic:**
  > Name of a ScienceAvailability bucket: 'Available', 'Disabled', 'Hidden',
  > etc. Used by player-science-availability actions.
- **source:** Scripts.h:773

### `LEFT_OR_RIGHT` _id 50_

- **id:** 50
- **storage:** int
- **semantic:**
  > Evac direction enum: EVAC_BURST_FROM_CENTER (0), EVAC_TO_LEFT (1),
  > EVAC_TO_RIGHT (2).
- **source:** Scripts.h:774, Scripts.cpp:1958

### `PERCENT` _id 51_

- **id:** 51
- **storage:** real
- **semantic:** Percentage as a 0..1 real (UI multiplies by 100 for display).
- **source:** Scripts.h:775
- **gotchas:** ParseAction heal-paths inject default PERCENT=0 parameters when older files have CAMERA_MOD_SET_FINAL_ZOOM/PITCH with only 1 parameter.

## Team template (dict) fields

Keys that appear in a team's dict inside the `ScriptTeams` chunk.

### `teamName`

- **type:** string
- **storage_field:** <SidesList m_teamrec entry name>
- **semantic:**
  > Unique name of the team template within the map. Used as the key for all
  > team references (teamProductionCondition, TEAM parameters, getTeamNamed).
- **consumed_by:** Team.cpp:226, SidesList.cpp:465
- **gotchas:** Skirmish duplication appends a qualifier; the dict-level name is the un-qualified template name.

### `teamOwner`

- **type:** string
- **storage_field:** <TeamPrototype m_owningPlayer lookup key>
- **semantic:**
  > Name of the owning player slot. Must match a SidesInfo playerName. In skirmish
  > mode, ParseTeamsDataChunk silently drops teams whose owner doesn't resolve.
- **consumed_by:** Team.cpp:227, SidesList.cpp:466
- **gotchas:** Skirmish: teams with unknown owners are dropped at parse-time without a warning to the user.

### `teamIsSingleton`

- **type:** bool
- **storage_field:** TeamPrototype::TEAM_SINGLETON flag
- **semantic:** If true, only one Team instance is ever produced from this prototype.
- **consumed_by:** Team.cpp:228, Team.cpp:813

### `teamHome`

- **type:** string
- **storage_field:** m_homeLocation (resolved via waypoint lookup) + m_hasHomeLocation
- **default:** "" (m_hasHomeLocation=false)
- **semantic:**
  > Name of a waypoint that defines the team's home location. Resolved at
  > construction by walking TheTerrainLogic->getFirstWaypoint() until a
  > name match is found.
- **consumed_by:** Team.cpp:692
- **gotchas:** If the named waypoint doesn't exist, m_hasHomeLocation silently stays false; the team has no home base anchor.

### `teamUnitType1..teamUnitType7`

- **type:** string
- **storage_field:** m_unitsInfo[0..6].unitThingName
- **default:** "" (slot is skipped if max<=0 or key absent)
- **semantic:**
  > ThingTemplate name for the i-th unit slot in the team composition.
  > Up to 7 distinct unit types per team; m_numUnitsInfo counts how many
  > slots are populated.
- **consumed_by:** Team.cpp:624 (and Type2..7 at +10 line steps)
- **gotchas:** Slot is only stored when *both* the type exists *and* MaxCount>0.

### `teamUnitMinCount1..teamUnitMinCount7`

- **type:** int
- **storage_field:** m_unitsInfo[0..6].minUnits
- **semantic:**
  > Minimum count of this unit type required for the team to be considered
  > 'full enough' to deploy.
- **consumed_by:** Team.cpp:622

### `teamUnitMaxCount1..teamUnitMaxCount7`

- **type:** int
- **storage_field:** m_unitsInfo[0..6].maxUnits
- **semantic:**
  > Maximum count for the slot. If max<=0 the entire slot (type+min+max) is
  > discarded at construction.
- **consumed_by:** Team.cpp:623
- **gotchas:** max<=0 is the on/off switch for the slot; setting max=0 drops it entirely.

### `teamOnCreateScript`

- **type:** string
- **storage_field:** m_scriptOnCreate
- **semantic:**
  > Subroutine script run when the team is created. Resolved via
  > findScriptByName at execution time. If teamExecutesActionsOnCreate=true,
  > the production-condition script's actions also fire here.
- **consumed_by:** Team.cpp:705

### `teamIsAIRecruitable`

- **type:** bool
- **storage_field:** m_isAIRecruitable
- **semantic:**
  > If true, the AI may pull idle units from this team to fill other recruiting
  > teams.
- **consumed_by:** Team.cpp:706

### `teamIsBaseDefense`

- **type:** bool
- **storage_field:** m_isBaseDefense
- **default:** false (whatever Dict::getBool returns when missing)
- **semantic:**
  > Marks the team as a base-defense team; AIPlayer treats these specially
  > in production priority and target assignment.
- **consumed_by:** Team.cpp:710

### `teamIsPerimeterDefense`

- **type:** bool
- **storage_field:** m_isPerimeterDefense
- **semantic:** Perimeter-defense flag; complements teamIsBaseDefense for outer-ring units.
- **consumed_by:** Team.cpp:711

### `teamAutoReinforce`

- **type:** bool
- **storage_field:** m_automaticallyReinforce
- **semantic:**
  > If true, AIPlayer will keep producing replacement units to bring the team
  > back up to its declared composition (see AIPlayer.cpp:1569).
- **consumed_by:** Team.cpp:712, AIPlayer.cpp:1569

### `teamAggressiveness`

- **type:** int
- **storage_field:** m_initialTeamAttitude
- **default:** ATTITUDE_NORMAL
- **semantic:**
  > Initial AttitudeType for newly-spawned units in the team:
  > ATTITUDE_SLEEP=0, PASSIVE=1, NORMAL=2, ALERT=3, AGGRESSIVE=4.
- **consumed_by:** Team.cpp:714
- **gotchas:** If the key is absent, the constructor explicitly sets ATTITUDE_NORMAL — *not* whatever raw 0 the dict returns.

### `teamTransportsReturn`

- **type:** bool
- **storage_field:** m_transportsReturn
- **semantic:**
  > After delivering reinforcements, the transport returns home rather than
  > being abandoned.
- **consumed_by:** Team.cpp:720

### `teamAvoidThreats`

- **type:** bool
- **storage_field:** m_avoidThreats
- **semantic:** Path-planning hint: prefer routes that avoid known enemy threats.
- **consumed_by:** Team.cpp:721

### `teamAttackCommonTarget`

- **type:** bool
- **storage_field:** m_attackCommonTarget
- **semantic:**
  > All units in the team focus-fire the same target (rather than independent
  > targeting).
- **consumed_by:** Team.cpp:723

### `teamMaxInstances`

- **type:** int
- **storage_field:** m_maxInstances
- **semantic:**
  > Hard cap on simultaneously-alive Team instances of this prototype.
  > AIPlayer.cpp:1515 refuses to build a new instance if countTeamInstancesAlive
  > has already hit this number.
- **consumed_by:** Team.cpp:725, AIPlayer.cpp:1515
- **gotchas:** 0 means 'no instances allowed' as written, but the AI counts >= so this effectively blocks all production. Most maps set this to 1 or higher.

### `teamOnIdleScript`

- **type:** string
- **storage_field:** m_scriptOnIdle
- **semantic:** Subroutine script invoked once a team becomes idle (no orders).
- **consumed_by:** Team.cpp:727

### `teamInitialIdleFrames`

- **type:** int
- **storage_field:** m_initialIdleFrames
- **semantic:**
  > Number of game logic frames after team creation before the on-idle script
  > can fire. AIPlayer.cpp:3539 short-circuits the idle handler when this is
  > less than 1.
- **consumed_by:** Team.cpp:728, AIPlayer.cpp:3539

### `teamEnemySightedScript`

- **type:** string
- **storage_field:** m_scriptOnEnemySighted
- **semantic:** Subroutine script invoked when any team member detects an enemy.
- **consumed_by:** Team.cpp:729

### `teamAllClearScript`

- **type:** string
- **storage_field:** m_scriptOnAllClear
- **semantic:**
  > Subroutine script invoked when an enemy-sighted state transitions back to
  > no-enemies-visible.
- **consumed_by:** Team.cpp:730

### `teamOnDestroyedScript`

- **type:** string
- **storage_field:** m_scriptOnDestroyed
- **semantic:**
  > Subroutine script invoked when the team's destruction threshold is reached
  > (see teamDestroyedThreshold).
- **consumed_by:** Team.cpp:731

### `teamDestroyedThreshold`

- **type:** real
- **storage_field:** m_destroyedThreshold
- **semantic:**
  > Fraction of the team that must die before teamOnDestroyedScript fires
  > (e.g. 0.5 = 50%). Comparison is done in Team::isTeamDestroyed.
- **consumed_by:** Team.cpp:732

### `teamOnUnitDestroyedScript`

- **type:** string
- **storage_field:** m_scriptOnUnitDestroyed
- **semantic:**
  > Subroutine script invoked every time a single team member is destroyed
  > (independent of the threshold script).
- **consumed_by:** Team.cpp:733

### `teamProductionPriority`

- **type:** int
- **storage_field:** m_productionPriority (mutable)
- **semantic:**
  > Selection weight when AIPlayer chooses which team to build next. Higher
  > is preferred. Mutated at runtime by success/failure deltas.
- **consumed_by:** Team.cpp:735, AIPlayer.cpp:1569, AIPlayer.cpp:1681, AIPlayer.cpp:1707
- **gotchas:** This field is mutable and changes at runtime; the on-disk value is only the starting point.

### `teamProductionPrioritySuccessIncrease`

- **type:** int
- **storage_field:** m_productionPrioritySuccessIncrease
- **semantic:**
  > Amount added to m_productionPriority each time the team successfully
  > completes its objective (TeamPrototype::increaseAIPriorityForSuccess).
- **consumed_by:** Team.cpp:736, Team.cpp:945

### `teamProductionPriorityFailureDecrease`

- **type:** int
- **storage_field:** m_productionPriorityFailureDecrease
- **semantic:** Amount subtracted from m_productionPriority on team destruction / failure.
- **consumed_by:** Team.cpp:737

### `teamProductionCondition`

- **type:** string
- **storage_field:** m_productionCondition (template) + m_productionConditionScript (resolved)
- **semantic:**
  > Name of a script whose OrCondition list gates whether the team is buildable.
  > The script is resolved via TheScriptEngine->findScriptByName the first time
  > the team is checked for production. The script's m_easy/m_normal/m_hard
  > flags must include the player's difficulty for the team to qualify; if the
  > flags exclude the current difficulty the team is disabled permanently
  > (m_productionConditionAlwaysFalse=true).
- **consumed_by:** Team.cpp:740, Team.cpp:1154, Team.cpp:1176, AIPlayer.cpp:344, AIPlayer.cpp:355
- **gotchas:** If the named script can't be resolved, m_productionConditionAlwaysFalse is set and the team is permanently disabled., If teamExecutesActionsOnCreate=true, the production-condition script's *actions* also run when the team is created., Each evaluation can be delayed by Script::getDelayEvalSeconds; cached via getFrameToEvaluate.

### `teamExecutesActionsOnCreate`

- **type:** bool
- **storage_field:** m_executeActions
- **semantic:**
  > If true, the production-condition script's actions are executed when a team
  > instance is created (in addition to gating production via its conditions).
- **consumed_by:** Team.cpp:741, AIPlayer.cpp:2539, AIPlayer.cpp:2798, AIPlayer.cpp:2905

### `teamGenericScriptHook0..teamGenericScriptHook15`

- **type:** string
- **storage_field:** m_teamGenericScripts[0..MAX_GENERIC_SCRIPTS-1]
- **default:** "" (each)
- **semantic:**
  > Up to MAX_GENERIC_SCRIPTS named subroutine scripts associated with this
  > team. The name is built at parse time as 'teamGenericScriptHook' + i.
  > Each named script is resolved (and duplicated) lazily via
  > TeamPrototype::getGenericScript on first request.
- **consumed_by:** Team.cpp:746, Team.cpp:921
- **gotchas:** If the named script doesn't resolve, a DEBUG_CRASH fires but the team continues with a null slot.

### `teamTransport`

- **type:** string
- **storage_field:** m_transportUnitType
- **semantic:**
  > ThingTemplate of the transport used to deliver this team's units (cargo
  > plane, helicopter, APC, etc.).
- **consumed_by:** Team.cpp:756

### `teamTransportsExit`

- **type:** bool
- **storage_field:** m_transportsExit
- **semantic:** If true, the transport unloads its passengers and then leaves the map.
- **consumed_by:** Team.cpp:757

### `teamStartsFull`

- **type:** bool
- **storage_field:** m_teamStartsFull
- **semantic:**
  > If true, the team is spawned at full strength rather than being slowly
  > produced.
- **consumed_by:** Team.cpp:758

### `teamReinforcementOrigin`

- **type:** string
- **storage_field:** m_startReinforceWaypoint
- **semantic:** Waypoint where the transport spawns to deliver this team.
- **consumed_by:** Team.cpp:759

### `teamVeterancy`

- **type:** int
- **storage_field:** m_veterancy
- **default:** 0 (REGULAR)
- **semantic:** VeterancyLevel applied to all spawned units of this team.
- **consumed_by:** Team.cpp:760

### `teamDescription`

- **type:** string
- **storage_field:** <not stored on TeamTemplateInfo>
- **semantic:**
  > UI-only description shown in WorldBuilder. Defined in WellKnownKeys.h
  > (DEFINE_KEY(teamDescription)) but not read by the TeamTemplateInfo
  > constructor.
- **consumed_by:** WorldBuilder UI only
- **gotchas:** Persisted in the dict but ignored at runtime; safe to omit.

## Conditions

### Trivial / always

#### `CONDITION_FALSE` `()` _id 0_

Always returns false. Handled directly in ScriptEngine::evaluateCondition (not the
ScriptConditions dispatcher).

_impl: `ScriptEngine.cpp:7058`_

#### `CONDITION_TRUE` `()` _id 3_

Always returns true. Handled directly in ScriptEngine::evaluateCondition (not the
ScriptConditions dispatcher).

_impl: `ScriptEngine.cpp:7059`_

### Obsolete / no-op

#### `DEFUNCT_PLAYER_SELECTED_GENERAL` `()` _id 66_ — OBSOLETE / no engine handler

Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.
No template is registered.


**Gotchas:**
- Marked 'no longer in use' in Scripts.h.

_impl: `ScriptConditions.cpp:2871` · dispatch: `ScriptConditions.cpp:2869`_

#### `DEFUNCT_PLAYER_SELECTED_GENERAL_FROM_NAMED` `()` _id 67_ — OBSOLETE / no engine handler

Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.
No template is registered.


**Gotchas:**
- Marked 'no longer in use' in Scripts.h.

_impl: `ScriptConditions.cpp:2871` · dispatch: `ScriptConditions.cpp:2870`_

#### `OBSOLETE_SCRIPT_1` `()` _id 58_ — OBSOLETE / no engine handler

No template registered, no engine handler. Falls through to the default branch and
evaluates as false.


**Gotchas:**
- Marked obsolete in Scripts.h.

_dispatch: `ScriptConditions.cpp:2727`_

#### `OBSOLETE_SCRIPT_2` `()` _id 59_ — OBSOLETE / no engine handler

No template registered, no engine handler. Falls through to the default branch and
evaluates as false.


**Gotchas:**
- Marked obsolete in Scripts.h.

_dispatch: `ScriptConditions.cpp:2727`_

### Counters, flags, timers

#### `COUNTER` `(COUNTER, COMPARISON, INT)` _id 1_

Looks up (and lazily allocates) a script counter by name (param 0). Compares the counter's
integer value to param 2 using the comparison operator (param 1: <, <=, ==, >=, >, !=).
Param 0 is mutated in-place: when the cached integer index is 0, allocateCounter() is
called and the resolved index is written back via friend_setInt.


**Gotchas:**
- Counter index is cached/written back into the parameter on first evaluation.

_impl: `ScriptEngine.cpp:6333` · dispatch: `ScriptEngine.cpp:7060`_

#### `FLAG` `(FLAG, BOOLEAN)` _id 2_

Looks up (and lazily allocates) a script flag by name (param 0). Returns true if the flag's
bool value equals param 1's bool value, OR if the flag's name is present in the engine's
pending UI-interactions list (m_uiInteractions). Param 0 is mutated in-place to cache
the allocated flag index on first call.


**Gotchas:**
- Returns true when the flag name is in the UI interactions queue, even if values do not match.
- Flag index cached/written back into the parameter on first evaluation.

_impl: `ScriptEngine.cpp:6455` · dispatch: `ScriptEngine.cpp:7061`_

#### `TIMER_EXPIRED` `(COUNTER)` _id 4_

Looks up (and lazily allocates) a counter by name (param 0). Returns false if the counter
is not flagged as a countdown timer (i.e. the timer was never started by a Set Timer
action). Otherwise returns true when the counter's value is < 1 (timers decrement to -1).


**Gotchas:**
- Returns false until a corresponding Set Timer action runs (isCountdownTimer must be true).
- Counter index is cached/written back into the parameter on first evaluation.

_impl: `ScriptEngine.cpp:6712` · dispatch: `ScriptEngine.cpp:7062`_

### Audio / video / speech / music

#### `HAS_FINISHED_AUDIO` `(SOUND)` _id 49_

Returns TheScriptEngine->isAudioComplete(name, true). Latch is consumed on read.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1455` · dispatch: `ScriptConditions.cpp:2845`_

#### `HAS_FINISHED_SPEECH` `(DIALOG)` _id 48_

Returns TheScriptEngine->isSpeechComplete(name, true). Latch is consumed on read.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1447` · dispatch: `ScriptConditions.cpp:2843`_

#### `HAS_FINISHED_VIDEO` `(MOVIE)` _id 47_

Returns TheScriptEngine->isVideoComplete(name, true). The 'true' arg consumes the latched
completion event so subsequent calls return false until the video plays again.


**Gotchas:**
- Latch is consumed on read; only the first script that checks each completion sees true.

_impl: `ScriptConditions.cpp:1439` · dispatch: `ScriptConditions.cpp:2841`_

#### `MUSIC_TRACK_HAS_COMPLETED` `(MUSIC, INT)` _id 103_

Returns TheAudio->hasMusicTrackCompleted(name, count). The UI string warns this script
must only be used to start other music; using it to drive arbitrary logic breaks replays.


**Gotchas:**
- Per the UI string, using this for anything other than chaining music breaks replay determinism.

_impl: `ScriptConditions.cpp:2684` · dispatch: `ScriptConditions.cpp:2969`_

### Camera / cinematic

#### `CAMERA_MOVEMENT_FINISHED` `()` _id 9_

Returns TheTacticalView->isCameraMovementFinished(). Inline in the dispatcher; no separate
evaluator function.

_impl: `ScriptConditions.cpp:2751` · dispatch: `ScriptConditions.cpp:2750`_

### Player resources / power

#### `PLAYER_EXCESS_POWER_COMPARE_VALUE` `(SIDE, COMPARISON, INT)` _id 83_

Compares (Energy::getProduction() - Energy::getConsumption()) (in kilowatts) to INT
using the COMPARISON operator.

_impl: `ScriptConditions.cpp:1875` · dispatch: `ScriptConditions.cpp:2909`_

#### `PLAYER_HAS_CREDITS` `(INT, COMPARISON, SIDE)` _id 26_

Compares param 0 (INT) to Player::getMoney()->countMoney(), using the param 1 operator.
Note the comparison is "INT [op] credits" (param0 is the LHS, money is the RHS), the
opposite of how the UI string reads.
Returns false if the Player or Money object is missing OR if the player's countMoney() == 0
(early-exit due to the truthy check on getMoney()).


**Gotchas:**
- Direction of comparison is INT [op] money, not money [op] INT.
- Returns false when player has exactly 0 credits, regardless of comparison and INT, due to the 'pPlayer->getMoney()' truthiness check on a Money*.

_impl: `ScriptConditions.cpp:968` · dispatch: `ScriptConditions.cpp:2776`_

#### `PLAYER_HAS_NO_POWER` `(SIDE)` _id 46_

Returns the negation of evaluatePlayerHasPower(). Note: a missing player makes
PlayerHasPower return false, so PLAYER_HAS_NO_POWER returns true for non-existent players.


**Gotchas:**
- Non-existent player evaluates as 'no power' = true.

_impl: `ScriptConditions.cpp:2816` · dispatch: `ScriptConditions.cpp:2815`_

#### `PLAYER_HAS_POWER` `(SIDE)` _id 33_

Returns Energy::hasSufficientPower() for the resolved player. False if player or Energy
object is missing.

_impl: `ScriptConditions.cpp:1304` · dispatch: `ScriptConditions.cpp:2813`_

#### `PLAYER_POWER_COMPARE_PERCENT` `(SIDE, COMPARISON, INT)` _id 82_

Compares Player::getEnergy()->getEnergySupplyRatio() (a Real) against INT/100.0 using
the COMPARISON operator.


**Gotchas:**
- Floating-point equality (== / !=) on power ratio is unreliable.

_impl: `ScriptConditions.cpp:1853` · dispatch: `ScriptConditions.cpp:2906`_

### Player units / structures

#### `BUILDING_ENTERED_BY_PLAYER` `(SIDE, UNIT)` _id 50_

Resolves the named building's ContainModule, reads the most recent player mask of whoever
last entered (getPlayerWhoEntered), and compares to the SIDE param's player mask.


**Gotchas:**
- Tracks only the most recent enterer's mask; if a different player enters afterwards the condition no longer fires for the original.

_impl: `ScriptConditions.cpp:993` · dispatch: `ScriptConditions.cpp:2786`_

#### `BUILT_BY_PLAYER` `(OBJECT_TYPE, SIDE)` _id 23_

Counts current units of the given OBJECT_TYPE (single template or list) owned by the
SIDE player. Returns true if the count is non-zero. Caches the result in the Condition's
customData/customFrame and re-uses it as long as TheScriptEngine->getFrameObjectCountChanged
has not advanced.


**Gotchas:**
- Reads the live count of currently-owned units; does NOT track lifetime built count. A unit destroyed before the script runs counts as 'never built'.
- Sticky cache by frame; expects the engine's frameObjectCountChanged to advance when objects are added/removed.

_impl: `ScriptConditions.cpp:873` · dispatch: `ScriptConditions.cpp:2770`_

#### `PLAYER_ALL_BUILDFACILITIES_DESTROYED` `(SIDE)` _id 6_

Resolves the SIDE param to a Player. Returns true if Player::hasAnyBuildFacility() is false.
A non-existent player returns true.


**Gotchas:**
- Non-existent player returns true.

_impl: `ScriptConditions.cpp:232` · dispatch: `ScriptConditions.cpp:2732`_

#### `PLAYER_ALL_DESTROYED` `(SIDE)` _id 5_

Resolves the SIDE param to a Player. Returns true if Player::hasAnyObjects() is false
(player owns nothing). A non-existent player is treated as "all destroyed" -> true.


**Gotchas:**
- Non-existent player returns true.

_impl: `ScriptConditions.cpp:220` · dispatch: `ScriptConditions.cpp:2730`_

#### `PLAYER_BUILT_UPGRADE` `(SIDE, UPGRADE)` _id 68_

Returns TheScriptEngine->isUpgradeComplete(playerIndex, upgradeName, true, INVALID_ID).
Latch consumed on read.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1538` · dispatch: `ScriptConditions.cpp:2873`_

#### `PLAYER_BUILT_UPGRADE_FROM_NAMED` `(SIDE, UPGRADE, UNIT)` _id 69_

Resolves the source unit (returns false if missing) and returns isUpgradeComplete bound
to that source's ObjectID. Latch consumed on read.


**Gotchas:**
- Returns false if the source unit is gone.
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1538` · dispatch: `ScriptConditions.cpp:2875`_

#### `PLAYER_DESTROYED_N_BUILDINGS_PLAYER` `(SIDE, INT, SIDE)` _id 70_ — OBSOLETE / no engine handler

Stub: only verifies that both players resolve, then returns FALSE. The implementation
contains a TODO; the comparison and counting are never performed.


**Gotchas:**
- Always returns false; never actually counts destroyed buildings.

_impl: `ScriptConditions.cpp:1949` · dispatch: `ScriptConditions.cpp:2879`_

#### `PLAYER_HAS_COMPARISON_UNIT_KIND_IN_TRIGGER_AREA` `(SIDE, COMPARISON, INT, KIND_OF_PARAM, TRIGGER_AREA)` _id 74_

Same logic as the unit-type variant but tested via Object::isKindOf(KindOfType). No
KINDOF_CRATE special case (dead/INERT objects are skipped unconditionally). The cache
handling has a quirk: setCustomData(frame) is used at the end (overwriting the truthy
1/-1 sentinel with the frame number), so subsequent cache reads compare against frame
numbers and effectively recompute every call.


**Gotchas:**
- Cache is broken in this evaluator: customData is overwritten with a frame number rather than 1/-1, so the early-out path almost never hits.

_impl: `ScriptConditions.cpp:529` · dispatch: `ScriptConditions.cpp:2892`_

#### `PLAYER_HAS_COMPARISON_UNIT_TYPE_IN_TRIGGER_AREA` `(SIDE, COMPARISON, INT, OBJECT_TYPE, TRIGGER_AREA)` _id 73_

Counts the player's units of the matching type that are inside the trigger area, skipping
effectively-dead and KINDOF_INERT (but counting KINDOF_CRATE even if "dead"). Compares
count to INT using COMPARISON. Result is sticky-cached on the Condition until any of the
player's teams reports didEnterOrExit, or frameObjectCountChanged advances. Dispatcher
asserts >= 5 parameters or returns false.


**Gotchas:**
- Crates count even when dead; other dead-or-INERT objects do not.
- Sticky cache; relies on Team didEnterOrExit and frameObjectCountChanged for invalidation.

_impl: `ScriptConditions.cpp:436` · dispatch: `ScriptConditions.cpp:2881`_

#### `PLAYER_HAS_N_OR_FEWER_BUILDINGS` `(SIDE, INT)` _id 32_

Returns true when INT >= Player::countBuildings() (i.e. player has <= N buildings).
The dispatcher passes the parameters in reversed order (param 1 then param 0), which the
function expects.


**Gotchas:**
- countBuildings() includes ALL of the player's buildings (no MP-victory filter); for a faction-only count, use PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS.

_impl: `ScriptConditions.cpp:1275` · dispatch: `ScriptConditions.cpp:2809`_

#### `PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS` `(SIDE, INT)` _id 78_

Counts the player's objects matching kind mask {KINDOF_MP_COUNT_FOR_VICTORY, KINDOF_STRUCTURE}
(i.e. faction buildings that count for victory) and returns true when INT >= count.

_impl: `ScriptConditions.cpp:1288` · dispatch: `ScriptConditions.cpp:2811`_

#### `PLAYER_HAS_OBJECT_COMPARISON` `(SIDE, COMPARISON, INT, OBJECT_TYPE)` _id 57_

Counts the player's currently-owned objects of the given type (single template or list)
via Player::countObjectsByThingTemplate, and compares the count to INT using COMPARISON.
Caches the result in Condition customData/customFrame; re-uses the cache when no objects
have been added/removed (frameObjectCountChanged unchanged).


**Gotchas:**
- Sticky cache by frame; if the engine fails to bump frameObjectCountChanged, the cached value persists.

_impl: `ScriptConditions.cpp:1776` · dispatch: `ScriptConditions.cpp:2877`_

#### `PLAYER_LOST_OBJECT_TYPE` `(SIDE, OBJECT_TYPE)` _id 104_

Counts the SIDE player's currently owned + recently destroyed objects of the given type
(the 'true' flag to countObjectsByThingTemplate includes destroyed). Compares with the
last-known count cached in TheScriptEngine->getObjectCount(playerIndex, typeName); if
they differ, updates the cache and returns true iff the new sum is LESS than the prior
cached count (i.e. a unit just left existence).


**Gotchas:**
- MUTATES engine state: writes back the new count to TheScriptEngine->setObjectCount.
- Edge-triggered: only true on the evaluation that first observes the count drop.
- Multiple scripts watching the same player+type race: the first to evaluate updates the cache and the second sees no change.

_impl: `ScriptConditions.cpp:2691` · dispatch: `ScriptConditions.cpp:2981`_

### Player science / upgrades

#### `PLAYER_ACQUIRED_SCIENCE` `(SIDE, SCIENCE)` _id 100_

Resolves SCIENCE by internal name; returns false if invalid. Otherwise
TheScriptEngine->isScienceAcquired(playerIndex, science, true) consumes any latched
just-acquired event (the latch returns true once after the science is purchased).


**Gotchas:**
- Latch is consumed on read (only first reader sees the acquire event).

_impl: `ScriptConditions.cpp:1563` · dispatch: `ScriptConditions.cpp:2861`_

#### `PLAYER_CAN_PURCHASE_SCIENCE` `(SIDE, SCIENCE)` _id 102_

Returns Player::isCapableOfPurchasingScience(science) (verifies prereqs and points).

_impl: `ScriptConditions.cpp:1579` · dispatch: `ScriptConditions.cpp:2863`_

#### `PLAYER_HAS_SCIENCEPURCHASEPOINTS` `(SIDE, INT)` _id 101_

Returns Player::getSciencePurchasePoints() >= INT.

_impl: `ScriptConditions.cpp:1595` · dispatch: `ScriptConditions.cpp:2865`_

### Player special powers

#### `PLAYER_COMPLETED_SPECIAL_POWER` `(SIDE, SPECIAL_POWER)` _id 61_

Returns TheScriptEngine->isSpecialPowerComplete(playerIndex, name, true, INVALID_ID).
Latch consumed on read.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1513` · dispatch: `ScriptConditions.cpp:2857`_

#### `PLAYER_COMPLETED_SPECIAL_POWER_FROM_NAMED` `(SIDE, SPECIAL_POWER, UNIT)` _id 64_

Same as PLAYER_COMPLETED_SPECIAL_POWER but matched to a specific source ObjectID; returns
false if the unit is gone.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1513` · dispatch: `ScriptConditions.cpp:2859`_

#### `PLAYER_MIDWAY_SPECIAL_POWER` `(SIDE, SPECIAL_POWER)` _id 62_

Returns TheScriptEngine->isSpecialPowerMidway(playerIndex, name, true, INVALID_ID).
Latch consumed on read.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1488` · dispatch: `ScriptConditions.cpp:2853`_

#### `PLAYER_MIDWAY_SPECIAL_POWER_FROM_NAMED` `(SIDE, SPECIAL_POWER, UNIT)` _id 65_

Same as PLAYER_MIDWAY_SPECIAL_POWER but matched to a specific source ObjectID.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1488` · dispatch: `ScriptConditions.cpp:2855`_

#### `PLAYER_TRIGGERED_SPECIAL_POWER` `(SIDE, SPECIAL_POWER)` _id 60_

Returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, specialPowerName, true,
INVALID_ID). The 'true' consumes the latched event. No source-unit constraint.


**Gotchas:**
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1463` · dispatch: `ScriptConditions.cpp:2849`_

#### `PLAYER_TRIGGERED_SPECIAL_POWER_FROM_NAMED` `(SIDE, SPECIAL_POWER, UNIT)` _id 63_

Resolves the named source unit; if the unit no longer exists returns false. Otherwise
returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, name, true, sourceObjectID).


**Gotchas:**
- Returns false if the source unit is dead/missing.
- Latch is consumed on read.

_impl: `ScriptConditions.cpp:1463` · dispatch: `ScriptConditions.cpp:2851`_

### Player identity / mode

#### `PLAYER_IS_TACTICAL_AI` `(SIDE)` _id 109_

Resolves the SIDE param to a Player and returns Player::isTacticalAIPlayer(). True only
when the player's lobby slot was SLOT_TACTICAL_AI; false for human, classic Brutal AI,
Easy/Medium AI, or any other slot type. A Tactical AI player additionally has
DIFFICULTY_HARD set, so any script gated on diff=H also runs for them - use this
condition to differentiate Tactical-AI behaviour from regular Brutal AI behaviour.


**Gotchas:**
- Fork-only: added by GeneralsZulu, not present in vanilla EA Generals/ZH source.
- Tactical AI players also satisfy diff=H gating, so existing Hard scripts run unchanged.

_impl: `ScriptConditions.cpp:1631` · dispatch: `ScriptConditions.cpp:2870`_

### Skirmish-specific

#### `SKIRMISH_COMMAND_BUTTON_READY_ALL` `(SIDE, TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 89_

Iterates members of the named TEAM (the SIDE param is ignored). For each member that
actually possesses the command button's special power (or upgrade), tests
CommandButton::isReady(obj). Returns true only if every applicable member is ready
(returns true on an empty/skipped team since allReady is the default).


**Gotchas:**
- SIDE parameter is unused in the implementation.
- Vacuously true if no team members have the ability.

_impl: `ScriptConditions.cpp:2289` · dispatch: `ScriptConditions.cpp:2936`_

#### `SKIRMISH_COMMAND_BUTTON_READY_PARTIAL` `(SIDE, TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 90_

Same iteration as the ALL variant but returns true on the first member where
CommandButton::isReady is true. Returns false if no qualifying member is ready.


**Gotchas:**
- SIDE parameter is unused.

_impl: `ScriptConditions.cpp:2289` · dispatch: `ScriptConditions.cpp:2939`_

#### `SKIRMISH_NAMED_AREA_EXIST` `(SIDE, TRIGGER_AREA)` _id 95_

Returns true if TheScriptEngine->getQualifiedTriggerAreaByName(name) is non-null. The
SIDE param is ignored.


**Gotchas:**
- SIDE parameter is unused.

_impl: `ScriptConditions.cpp:2485` · dispatch: `ScriptConditions.cpp:2954`_

#### `SKIRMISH_PLAYER_FACTION` `(SIDE, FACTION_NAME)` _id 86_ — UI marked untested

Resolves the SIDE param to a Player and returns true if Player::getSide() == FACTION_NAME
string. Player::getSide() returns the PlayerTemplate's "Side =" line value (e.g. "China",
"ChinaTankGeneral"), NOT the "FactionFoo" template name. The FACTION_NAME parameter
label is misleading.


**Gotchas:**
- Compare against side strings (China, ChinaTankGeneral, ...), not template names (FactionChina).
- UI says 'untested'.

_impl: `ScriptConditions.cpp:2194` · dispatch: `ScriptConditions.cpp:2927`_

#### `SKIRMISH_PLAYER_HAS_BEEN_ATTACKED_BY_PLAYER` `(SIDE, SIDE)` _id 97_

Returns Player::getAttackedBy(otherPlayerIndex) for the first SIDE param (victim) tested
against the second SIDE (attacker).


**Gotchas:**
- Reads a sticky 'has been attacked' flag on Player; once it is true it remains so.

_impl: `ScriptConditions.cpp:2611` · dispatch: `ScriptConditions.cpp:2960`_

#### `SKIRMISH_PLAYER_HAS_COMPARISON_CAPTURED_UNITS` `(SIDE, COMPARISON, INT)` _id 94_

Counts the SIDE player's objects with Object::isCaptured() == true and compares to INT.

_impl: `ScriptConditions.cpp:2439` · dispatch: `ScriptConditions.cpp:2951`_

#### `SKIRMISH_PLAYER_HAS_COMPARISON_GARRISONED` `(SIDE, COMPARISON, INT)` _id 93_

Counts the SIDE player's objects whose ContainModule isGarrisonable() && containCount > 0
(garrisoned buildings) and compares to INT.

_impl: `ScriptConditions.cpp:2388` · dispatch: `ScriptConditions.cpp:2948`_

#### `SKIRMISH_PLAYER_HAS_DISCOVERED_PLAYER` `(SIDE, SIDE)` _id 99_

Iterates every object owned by the FIRST SIDE param (the discovered player) and returns
true if any of those objects has shroud status CLEAR or PARTIAL_CLEAR for the SECOND
SIDE (the discoverer).


**Gotchas:**
- Parameter ordering: first SIDE = the OWNER of the units being checked, second SIDE = the OBSERVER. The function body iterates the first player's objects and tests visibility to the second.

_impl: `ScriptConditions.cpp:2644` · dispatch: `ScriptConditions.cpp:2966`_

#### `SKIRMISH_PLAYER_HAS_PREREQUISITE_TO_BUILD` `(SIDE, OBJECT_TYPE)` _id 92_

Returns ObjectTypes::canBuildAny(player), i.e. true if the SIDE player satisfies the
prerequisites for any of the templates in the OBJECT_TYPE param (single type or list).

_impl: `ScriptConditions.cpp:2374` · dispatch: `ScriptConditions.cpp:2945`_

#### `SKIRMISH_PLAYER_HAS_UNITS_IN_AREA` `(SIDE, TRIGGER_AREA)` _id 96_

Counts the SIDE player's living, non-INERT, non-PROJECTILE objects inside the trigger.
Returns true iff count > 0. Result is sticky-cached on the Condition; cache is
invalidated if any of the player's teams report didEnterOrExit OR
frameObjectCountChanged advanced past the cached frame.

_impl: `ScriptConditions.cpp:2492` · dispatch: `ScriptConditions.cpp:2957`_

#### `SKIRMISH_PLAYER_IS_OUTSIDE_AREA` `(SIDE, TRIGGER_AREA)` _id 98_

Returns the negation of evaluateSkirmishPlayerHasUnitsInArea (after preflight checks for
a valid player and trigger). If either the player or the trigger is missing, returns
FALSE (NOT TRUE).


**Gotchas:**
- Missing player/trigger returns false instead of true; is not a strict negation.
- Shares cache state with SKIRMISH_PLAYER_HAS_UNITS_IN_AREA via the Condition object.

_impl: `ScriptConditions.cpp:2627` · dispatch: `ScriptConditions.cpp:2963`_

#### `SKIRMISH_SPECIAL_POWER_READY` `(SIDE, SPECIAL_POWER)` _id 84_

Iterates every object owned by the SIDE player; for any object that has a SpecialPowerModule
matching the named special power AND can use it (canUseSpecialPower), returns true if its
cooldown is ready. Otherwise records the earliest readyFrame across all candidates back
into the SPECIAL_POWER param via friend_setInt and short-circuits future calls until the
current game frame reaches that frame. If the named SpecialPowerTemplate doesn't exist
the param is set to -1 (permanent false).


**Gotchas:**
- MUTATES the SPECIAL_POWER parameter (writes a frame number or -1 in place of the original int).
- Skips objects under construction or disabled.

_impl: `ScriptConditions.cpp:1898` · dispatch: `ScriptConditions.cpp:2912`_

#### `SKIRMISH_SUPPLIES_VALUE_WITHIN_DISTANCE` `(SIDE, REAL, TRIGGER_AREA, REAL)` _id 87_

Around the trigger's center+radius (extended by REAL distance), iterates structures with
SupplyWarehouseDockUpdate that are neutral or affiliated with the SIDE player. Computes
box value (player->getSupplyBoxValue() * boxesStored) per warehouse and tracks the max.
Returns true if maxValue > the second REAL param (compareToValue).


**Gotchas:**
- Only warehouses with SupplyWarehouseDockUpdate are counted; supply piles outside that module are ignored.

_impl: `ScriptConditions.cpp:2205` · dispatch: `ScriptConditions.cpp:2930`_

#### `SKIRMISH_TECH_BUILDING_WITHIN_DISTANCE` `(SIDE, REAL, TRIGGER_AREA)` _id 88_

Sticky-cached check: returns true if any KINDOF_TECH_BUILDING within the trigger's
radius+REAL is allied to the SIDE player and not owned by them. Once it returns
true/false, the cached value is reused indefinitely (no frame-based invalidation).


**Gotchas:**
- Once cached, the result NEVER reevaluates for the lifetime of the Condition (per author comment, intended for one-shot checks).

_impl: `ScriptConditions.cpp:2253` · dispatch: `ScriptConditions.cpp:2933`_

#### `SKIRMISH_UNOWNED_FACTION_UNIT_EXISTS` `(SIDE, COMPARISON, INT)` _id 91_

Counts objects on the NEUTRAL player that are DISABLED_UNMANNED (i.e. abandoned faction
units) and compares the count to INT using COMPARISON. SIDE parameter is unused.


**Gotchas:**
- SIDE parameter is unused; it's always the neutral player.
- Counts only units flagged DISABLED_UNMANNED, not generic neutral-owned units.

_impl: `ScriptConditions.cpp:2327` · dispatch: `ScriptConditions.cpp:2942`_

#### `SKIRMISH_VALUE_IN_AREA` `(SIDE, COMPARISON, INT, TRIGGER_AREA)` _id 85_

Sums build-cost of all the SIDE player's living, non-INERT objects inside the trigger,
and compares the sum to INT using COMPARISON. Caches the result on the Condition; cache
invalidates if any team didEnterOrExit OR frameObjectCountChanged differs from the
cached frame.


**Gotchas:**
- Cache invalidation uses '!=' on frameObjectCountChanged (unlike sibling functions which use '>'); this still invalidates on each change.

_impl: `ScriptConditions.cpp:2108` · dispatch: `ScriptConditions.cpp:2924`_

### Team unit / state

#### `TEAM_ALL_HAS_OBJECT_STATUS` `(TEAM, OBJECT_STATUS)` _id 80_

Returns true if every member of the named team has the requested status bits. False if
the team doesn't exist or any member lacks the status.


**Gotchas:**
- An empty team returns true (vacuous all-quantifier).

_impl: `ScriptConditions.cpp:2070` · dispatch: `ScriptConditions.cpp:2918`_

#### `TEAM_ATTACKED_BY_OBJECTTYPE` `(TEAM, OBJECT_TYPE)` _id 20_

Iterates all members of the named team; for each, tests the lastDamageInfo source against
the OBJECT_TYPE param (single type or list). Returns true on first match. Returns false
if no team member has a matching last damage source.


**Gotchas:**
- Each member only contributes its single most-recent damage event.

_impl: `ScriptConditions.cpp:731` · dispatch: `ScriptConditions.cpp:2764`_

#### `TEAM_ATTACKED_BY_PLAYER` `(TEAM, SIDE)` _id 22_

Iterates team members; for each, looks up the lastDamageInfo source ObjectID, finds that
Object's controlling player, and compares with the SIDE param. Returns true on first match.
Skips members with no lastDamageInfo or whose source object is gone.


**Gotchas:**
- Does NOT use the recorded sourcePlayerMask fallback (only the source ObjectID), so attackers that are now dead may be missed.

_impl: `ScriptConditions.cpp:833` · dispatch: `ScriptConditions.cpp:2768`_

#### `TEAM_COMPLETED_SEQUENTIAL_EXECUTION` `()` _id 72_ — OBSOLETE / no engine handler

No template registered, no engine handler. Falls through to dispatcher default and
evaluates as false.

_dispatch: `ScriptConditions.cpp:2727`_

#### `TEAM_CREATED` `(TEAM)` _id 25_

Returns Team::isCreated() for the named team. False if no such team.

_impl: `ScriptConditions.cpp:928` · dispatch: `ScriptConditions.cpp:2774`_

#### `TEAM_DESTROYED` `(TEAM)` _id 8_

Resolves team by name and returns true when Team::hasAnyObjects() is false. Non-existent
team returns false (NOT true, contrary to the player variant).


**Gotchas:**
- Non-existent team returns false (asymmetric vs. PLAYER_ALL_DESTROYED).

_impl: `ScriptConditions.cpp:244` · dispatch: `ScriptConditions.cpp:2738`_

#### `TEAM_DISCOVERED` `(TEAM, SIDE)` _id 28_

Iterates team members; returns true if any member is visible to the SIDE player using the
same held/stealth/shroud rules as NAMED_DISCOVERED.

_impl: `ScriptConditions.cpp:1184` · dispatch: `ScriptConditions.cpp:2784`_

#### `TEAM_HAS_UNITS` `(TEAM)` _id 10_

Special-case for the magic name "<This Team>": returns whether the calling team has units.
Otherwise iterates all team-prototype instances by name and returns true if any instance
has units. Returns false if no matching prototype exists.


**Gotchas:**
- Honors <This Team>; iterates all instances of the named team prototype.

_impl: `ScriptConditions.cpp:356` · dispatch: `ScriptConditions.cpp:2748`_

#### `TEAM_OWNED_BY_PLAYER` `(TEAM, SIDE)` _id 31_

Returns true iff Team::getControllingPlayer() equals the resolved SIDE Player.

_impl: `ScriptConditions.cpp:1256` · dispatch: `ScriptConditions.cpp:2807`_

#### `TEAM_REACHED_WAYPOINTS_END` `(TEAM, WAYPOINT_PATH)` _id 35_

Returns true if ANY team member's AIUpdate has completed a waypoint whose path label
matches the param. Comment notes this exploits group pathfinding (the leader is usually
enough).

_impl: `ScriptConditions.cpp:1348` · dispatch: `ScriptConditions.cpp:2819`_

#### `TEAM_SOME_HAVE_OBJECT_STATUS` `(TEAM, OBJECT_STATUS)` _id 81_

Returns true if any member of the named team has the requested status bits.

_impl: `ScriptConditions.cpp:2070` · dispatch: `ScriptConditions.cpp:2921`_

#### `TEAM_STATE_IS` `(TEAM, TEAM_STATE)` _id 11_

Resolves team by name; returns true if Team::getState() (an AsciiString set by team-state
actions) equals param 1's string. Non-existent team returns false.

_impl: `ScriptConditions.cpp:610` · dispatch: `ScriptConditions.cpp:2752`_

#### `TEAM_STATE_IS_NOT` `(TEAM, TEAM_STATE)` _id 12_

Resolves team by name; returns true if Team::getState() does NOT equal the param string.
Non-existent team returns false (so a missing team is reported as "neither in nor not in"
a state).


**Gotchas:**
- Non-existent team returns false (NOT true), so this is not a strict negation of TEAM_STATE_IS.

_impl: `ScriptConditions.cpp:626` · dispatch: `ScriptConditions.cpp:2754`_

### Team location

#### `TEAM_ENTERED_AREA_ENTIRELY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 39_

Returns Team::didAllEnter(trigger, surfacesMask).


**Gotchas:**
- Edge-triggered.

_impl: `ScriptConditions.cpp:1676` · dispatch: `ScriptConditions.cpp:2827`_

#### `TEAM_ENTERED_AREA_PARTIALLY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 40_

Returns Team::didPartialEnter(trigger, surfacesMask) (at least one team member just entered).


**Gotchas:**
- Edge-triggered.

_impl: `ScriptConditions.cpp:1695` · dispatch: `ScriptConditions.cpp:2829`_

#### `TEAM_EXITED_AREA_ENTIRELY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 41_

Returns Team::didAllExit(trigger, surfacesMask).


**Gotchas:**
- Edge-triggered.

_impl: `ScriptConditions.cpp:1714` · dispatch: `ScriptConditions.cpp:2831`_

#### `TEAM_EXITED_AREA_PARTIALLY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 42_

Returns Team::didPartialExit(trigger, surfacesMask).


**Gotchas:**
- Edge-triggered.

_impl: `ScriptConditions.cpp:1733` · dispatch: `ScriptConditions.cpp:2833`_

#### `TEAM_INSIDE_AREA_ENTIRELY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 17_

Returns Team::allInside(trigger, surfacesMask). False if team or trigger is missing.

_impl: `ScriptConditions.cpp:650` · dispatch: `ScriptConditions.cpp:2758`_

#### `TEAM_INSIDE_AREA_PARTIALLY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 7_

Resolves team and PolygonTrigger by name. Returns true if Team::someInsideSomeOutside or
Team::allInside report any team member inside the trigger, filtered by the surfaces mask
(param 2: ground/air/etc bits). Returns false if the trigger or team is missing.

_impl: `ScriptConditions.cpp:394` · dispatch: `ScriptConditions.cpp:2734`_

#### `TEAM_OUTSIDE_AREA_ENTIRELY` `(TEAM, TRIGGER_AREA, SURFACES_ALLOWED)` _id 18_

Returns true iff neither evaluateTeamInsideAreaEntirely nor evaluateTeamInsideAreaPartially
is true (i.e. zero matching members are inside).


**Gotchas:**
- If the team or trigger does not exist, both inner checks return false, so this returns true.

_impl: `ScriptConditions.cpp:670` · dispatch: `ScriptConditions.cpp:2760`_

### Team / unit health & damage

#### `UNIT_COMPLETED_SEQUENTIAL_EXECUTION` `()` _id 71_ — OBSOLETE / no engine handler

No template registered, no engine handler. Falls through to dispatcher default and
evaluates as false.

_dispatch: `ScriptConditions.cpp:2727`_

#### `UNIT_EMPTIED` `(UNIT)` _id 75_

Per-unit transport tracker: stores a TransportStatus record per ObjectID with the previous
frame's container count. Returns true exactly when, on the previous frame, the count was
>0 and on the current frame it is 0 (and previous frame == frame-1). Otherwise updates
the record and returns false.


**Gotchas:**
- Edge-triggered on the exact frame the transport reaches zero; one frame of latency required after spawn before the tracker can fire.

_impl: `ScriptConditions.cpp:1965` · dispatch: `ScriptConditions.cpp:2903`_

#### `UNIT_HAS_OBJECT_STATUS` `(UNIT, OBJECT_STATUS)` _id 79_

Returns Object::getStatusBits().testForAny(statusMask) for the named unit. False if the
unit doesn't exist.

_impl: `ScriptConditions.cpp:2059` · dispatch: `ScriptConditions.cpp:2915`_

#### `UNIT_HEALTH` `(UNIT, COMPARISON, INT)` _id 52_

Computes curHealth*100/initialHealth (rounded) and compares with INT using the COMPARISON
operator. False if the unit or BodyModule does not exist.

_impl: `ScriptConditions.cpp:940` · dispatch: `ScriptConditions.cpp:2847`_

### Sight / detection

#### `ENEMY_SIGHTED` `(UNIT, RELATION, SIDE)` _id 51_

Iterates objects within the named unit's vision range using PartitionManager, with filters
for relationship (friend/neutral/enemy per RELATION param), alive, not stealthed (unless
detected/disguised), and on-map. Returns true if any of those objects' controlling player
matches the SIDE param. The dispatcher requires at least 3 parameters or returns false.


**Gotchas:**
- 'ENEMY_SIGHTED' is a misnomer; the RELATION param can also be friendly or neutral.

_impl: `ScriptConditions.cpp:1045` · dispatch: `ScriptConditions.cpp:2788`_

#### `TYPE_SIGHTED` `(UNIT, OBJECT_TYPE, SIDE)` _id 76_

Iterates objects in the named unit's vision range filtered for alive, not-stealthed
(unless detected/disguised), and on-map. Returns true if any visible object is owned by
SIDE and its template name is in the OBJECT_TYPE param (single type or list).

_impl: `ScriptConditions.cpp:1106` · dispatch: `ScriptConditions.cpp:2799`_

### Named unit / building

#### `NAMED_ATTACKED_BY_OBJECTTYPE` `(UNIT, OBJECT_TYPE)` _id 19_

Looks at the named unit's BodyModule lastDamageInfo. If the damage record's source
ThingTemplate is set, tests it against the OBJECT_TYPE param (which can be a single type
or a named ObjectType list). Falls back to looking up the source ObjectID and checking
its template name when m_sourceTemplate is null. Returns false if no damage info exists.


**Gotchas:**
- Only checks the most recent damage source; there is no history.

_impl: `ScriptConditions.cpp:679` · dispatch: `ScriptConditions.cpp:2762`_

#### `NAMED_ATTACKED_BY_PLAYER` `(UNIT, SIDE)` _id 21_

Examines the unit's lastDamageInfo. Resolves the source player by either the recorded
sourcePlayerMask or the source ObjectID's controlling player, and compares to the SIDE
param resolved via playerFromParam. Returns true on match.


**Gotchas:**
- Variable name 'victimPlayer' inside the function is misleading: it actually holds the SUSPECTED ATTACKER (the SIDE parameter), not the victim.

_impl: `ScriptConditions.cpp:795` · dispatch: `ScriptConditions.cpp:2766`_

#### `NAMED_BUILDING_IS_EMPTY` `(UNIT)` _id 77_

Returns true if the named building has a ContainModule and getContainCount()==0.
Returns false if the building does not exist or has no ContainModule.

_impl: `ScriptConditions.cpp:1024` · dispatch: `ScriptConditions.cpp:2801`_

#### `NAMED_CREATED` `(UNIT)` _id 24_

Returns true if TheScriptEngine->getUnitNamed(name) is non-null. Per a TODO in the source,
this is implemented as "exists" rather than true creation, so a unit that has been
destroyed will go back to false.


**Gotchas:**
- Equivalent to 'unit exists right now', NOT a one-shot creation event.

_impl: `ScriptConditions.cpp:918` · dispatch: `ScriptConditions.cpp:2772`_

#### `NAMED_DESTROYED` `(UNIT)` _id 15_

Looks up the unit by name. If found, returns Object::isEffectivelyDead(). If not found
but the engine's didUnitExist tracker says it once existed, returns true. Otherwise false
(unit never existed).


**Gotchas:**
- Returns false until the named unit has actually been spawned.

_impl: `ScriptConditions.cpp:290` · dispatch: `ScriptConditions.cpp:2740`_

#### `NAMED_DISCOVERED` `(UNIT, SIDE)` _id 27_

For the named unit, returns false if the unit is held (DISABLED_HELD) or stealthed (without
being detected/disguised). Otherwise returns true if Object::getShroudedStatus(playerIndex)
is OBJECTSHROUD_CLEAR or OBJECTSHROUD_PARTIAL_CLEAR for the SIDE player.

_impl: `ScriptConditions.cpp:1152` · dispatch: `ScriptConditions.cpp:2782`_

#### `NAMED_DYING` `(UNIT)` _id 55_

Returns Object::isEffectivelyDead() while the unit still exists. If the unit is gone but
the engine remembers it ever existed, returns false (already finished dying). If never
seen, returns false.

_impl: `ScriptConditions.cpp:321` · dispatch: `ScriptConditions.cpp:2742`_

#### `NAMED_ENTERED_AREA` `(UNIT, TRIGGER_AREA)` _id 37_

Returns Object::didEnter(trigger): true on the frame the unit's per-frame enter flag is
set for that polygon. KINDOF_INERT objects are skipped (return false).


**Gotchas:**
- Edge-triggered: only true while the engine still considers the object as having just entered.

_impl: `ScriptConditions.cpp:1634` · dispatch: `ScriptConditions.cpp:2823`_

#### `NAMED_EXITED_AREA` `(UNIT, TRIGGER_AREA)` _id 38_

Returns Object::didExit(trigger): true on the frame the unit's per-frame exit flag is set.


**Gotchas:**
- Edge-triggered.

_impl: `ScriptConditions.cpp:1657` · dispatch: `ScriptConditions.cpp:2825`_

#### `NAMED_HAS_FREE_CONTAINER_SLOTS` `(UNIT)` _id 108_

Returns true if the named unit has a ContainModule with current count < max capacity.
False otherwise (no unit, no container, or container full).

_impl: `ScriptConditions.cpp:1609` · dispatch: `ScriptConditions.cpp:2867`_

#### `NAMED_INSIDE_AREA` `(UNIT, TRIGGER_AREA)` _id 13_

Resolves the unit by name. Returns PolygonTrigger::pointInTrigger using the unit's current
position. Returns false if the unit or trigger does not exist.


**Gotchas:**
- Two templates are registered for NAMED_INSIDE_AREA in ScriptEngine.cpp (lines 4214 and 4306); the second overwrites the first. Only the second (Unit_/ Unit inside an area.) survives.

_impl: `ScriptConditions.cpp:413` · dispatch: `ScriptConditions.cpp:2736`_

#### `NAMED_NOT_DESTROYED` `(UNIT)` _id 16_

Returns true only if the named unit currently exists AND !Object::isEffectivelyDead().
Returns false in every other case (never existed, already gone, or dying).

_impl: `ScriptConditions.cpp:307` · dispatch: `ScriptConditions.cpp:2746`_

#### `NAMED_OUTSIDE_AREA` `(UNIT, TRIGGER_AREA)` _id 14_

Returns the boolean negation of evaluateNamedInsideArea (see NAMED_INSIDE_AREA). Note:
if the unit is missing this still returns true (because the inside check returns false
on missing unit and this negates it).


**Gotchas:**
- A missing/dead unit reports true (it is 'outside' all areas).

_impl: `ScriptConditions.cpp:641` · dispatch: `ScriptConditions.cpp:2756`_

#### `NAMED_OWNED_BY_PLAYER` `(UNIT, SIDE)` _id 30_

Resolves the unit and the player; returns true iff Object::getControllingPlayer() equals
the resolved Player.

_impl: `ScriptConditions.cpp:1237` · dispatch: `ScriptConditions.cpp:2805`_

#### `NAMED_REACHED_WAYPOINTS_END` `(UNIT, WAYPOINT_PATH)` _id 34_

Looks at the unit's AIUpdate "completed waypoint" pointer. Returns true if any of the
waypoint's three path labels matches the WAYPOINT_PATH param string.


**Gotchas:**
- Requires the unit to have an AIUpdate that records a completed waypoint; non-AI units never satisfy this.

_impl: `ScriptConditions.cpp:1321` · dispatch: `ScriptConditions.cpp:2817`_

#### `NAMED_SELECTED` `(UNIT)` _id 36_

In single-player only: returns true if the named unit is in TheInGameUI selected drawables.
Always returns false in multiplayer. Result is cached in the Condition's customData/
customFrame and reused while TheInGameUI->getFrameSelectionChanged hasn't advanced.


**Gotchas:**
- Hard-coded to false in any multiplayer session.
- Sticky-cached on the condition object.

_impl: `ScriptConditions.cpp:1392` · dispatch: `ScriptConditions.cpp:2821`_

#### `NAMED_TOTALLY_DEAD` `(UNIT)` _id 56_

Returns true only if the unit no longer exists AND the engine has it in didUnitExist
(it was once spawned).

_impl: `ScriptConditions.cpp:339` · dispatch: `ScriptConditions.cpp:2744`_

### Bridges / supply / world events

#### `BRIDGE_BROKEN` `(BRIDGE)` _id 54_

Early-returns false if no bridge damage states changed. Otherwise returns
TheTerrainLogic->isBridgeBroken(obj).

_impl: `ScriptConditions.cpp:258` · dispatch: `ScriptConditions.cpp:2780`_

#### `BRIDGE_REPAIRED` `(BRIDGE)` _id 53_

Early-returns false if no bridge damage states changed this update. Otherwise looks up
the named bridge object and returns TheTerrainLogic->isBridgeRepaired(obj).

_impl: `ScriptConditions.cpp:274` · dispatch: `ScriptConditions.cpp:2778`_

#### `SUPPLY_SOURCE_ATTACKED` `(SIDE)` _id 106_

Returns Player::isSupplySourceAttacked() for the resolved player.

_impl: `ScriptConditions.cpp:2589` · dispatch: `ScriptConditions.cpp:2975`_

#### `SUPPLY_SOURCE_SAFE` `(SIDE, INT)` _id 105_

Throttled check (every 2*LOGICFRAMES_PER_SECOND): returns Player::isSupplySourceSafe(INT)
where INT is the minimum required supplies. The result is sticky-cached on the
Condition's customData/customFrame between evaluations.


**Gotchas:**
- Result lags behavior by up to 2 seconds (throttle).

_impl: `ScriptConditions.cpp:2567` · dispatch: `ScriptConditions.cpp:2972`_

### Map / world / area

#### `MISSION_ATTEMPTS` `(SIDE, COMPARISON, INT)` _id 29_ — OBSOLETE / no engine handler

Stub: the function body just returns false. Effectively unimplemented.


**Gotchas:**
- Always returns false.

_impl: `ScriptConditions.cpp:1228` · dispatch: `ScriptConditions.cpp:2803`_

#### `START_POSITION_IS` `(SIDE, INT)` _id 107_

Returns true if Player::getMpStartIndex() == (INT - 1). The script-author-facing values
are 1-based (1, 2, 3 ...) but Player stores them 0-based.


**Gotchas:**
- INT param is 1-based externally; subtract 1 internally.

_impl: `ScriptConditions.cpp:2599` · dispatch: `ScriptConditions.cpp:2978`_

### Multiplayer / victory

#### `MULTIPLAYER_ALLIED_DEFEAT` `()` _id 44_

Returns TheVictoryConditions->isLocalAlliedDefeat().

_impl: `ScriptConditions.cpp:1760` · dispatch: `ScriptConditions.cpp:2837`_

#### `MULTIPLAYER_ALLIED_VICTORY` `()` _id 43_

Returns TheVictoryConditions->isLocalAlliedVictory().

_impl: `ScriptConditions.cpp:1752` · dispatch: `ScriptConditions.cpp:2835`_

#### `MULTIPLAYER_PLAYER_DEFEAT` `()` _id 45_

Returns isLocalDefeat() && !isLocalAlliedDefeat() (the local player is out but their
alliance still has someone alive).

_impl: `ScriptConditions.cpp:1768` · dispatch: `ScriptConditions.cpp:2839`_

## Script actions

### Trivial / NO_OP / debug

#### `DEBUG_CRASH_BOX` `(TEXT_STRING)` _id 216_

Debug-only: in internal/debug builds shows a crash dialog with the message; in retail it's a no-op.


**Gotchas:**
- UI name marked '{INTERNAL}'; intended for engine bring-up only.

_dispatch: `ScriptActions.cpp:6891`_

#### `DEBUG_MESSAGE_BOX` `(TEXT_STRING)` _id 0_

Calls doDebugMessage(text, pause=true). In debug builds opens a modal message box; in release builds it's a no-op (DEBUG_LOG only).


**Gotchas:**
- Debug-only output; safe in shipping but produces nothing visible.

_impl: `ScriptActions.cpp:340` · dispatch: `ScriptActions.cpp:6549`_

#### `DEBUG_STRING` `(TEXT_STRING)` _id 101_

Calls doDebugMessage(text, pause=false). Logs to console in debug builds; effectively a no-op in release builds.

_impl: `ScriptActions.cpp:340` · dispatch: `ScriptActions.cpp:6552`_

#### `NO_OP` `()` _id 5_

Does nothing (explicit no-op case in ScriptEngine::executeActions).

_dispatch: `ScriptEngine.cpp:7663`_

### Scripts / control flow

#### `CALL_SUBROUTINE` `(SCRIPT_SUBROUTINE)` _id 10_

ScriptEngine::callSubroutine evaluates the named subroutine script's actions immediately, inline, regardless of the subroutine's own conditions.


**Gotchas:**
- Subroutines must be flagged isSubroutine=true in the editor; otherwise they auto-run via the main loop too.

_impl: `ScriptEngine.cpp:6847` · dispatch: `ScriptEngine.cpp:7649`_

#### `DISABLE_SCRIPT` `(SCRIPT)` _id 9_

ScriptEngine::disableScript flips a script's m_isActive flag off by name.

_impl: `ScriptEngine.cpp:6831` · dispatch: `ScriptEngine.cpp:7648`_

#### `ENABLE_SCRIPT` `(SCRIPT)` _id 8_

ScriptEngine::enableScript flips a script's m_isActive flag on by name.


**Gotchas:**
- No-op if the named script doesn't exist.

_impl: `ScriptEngine.cpp:6815` · dispatch: `ScriptEngine.cpp:7647`_

#### `SCRIPTING_OVERRIDE_HULK_LIFETIME` `(REAL)` _id 302_

doOverrideHulkLifetime overrides the global vehicle-hulk lifetime in seconds; negative reverts to default.

_impl: `ScriptActions.cpp:6191` · dispatch: `ScriptActions.cpp:7617`_

#### `TEAM_EXECUTE_SEQUENTIAL_SCRIPT` `(TEAM, SCRIPT)` _id 190_

doTeamStartSequentialScript binds the script to the team.

_impl: `ScriptActions.cpp:4851` · dispatch: `ScriptActions.cpp:7351`_

#### `TEAM_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING` `(TEAM, SCRIPT, INT)` _id 191_

doTeamStartSequentialScript with looping count; 0 means forever.

_impl: `ScriptActions.cpp:4851` · dispatch: `ScriptActions.cpp:7355`_

#### `TEAM_STOP_SEQUENTIAL_SCRIPT` `(TEAM)` _id 192_

doTeamStopSequentialScript cancels the team's current sequential script.

_impl: `ScriptActions.cpp:4889` · dispatch: `ScriptActions.cpp:7359`_

#### `UNIT_EXECUTE_SEQUENTIAL_SCRIPT` `(UNIT, SCRIPT)` _id 187_

doUnitStartSequentialScript binds the named script to the named unit; its actions execute one per frame, advancing only when the prior action's wait condition (e.g. wait-for-not-contained) clears.


**Gotchas:**
- Sequential scripts are how the game implements 'do A, then wait, then do B' chains. Param 'loops' is 0 == once.

_impl: `ScriptActions.cpp:4764` · dispatch: `ScriptActions.cpp:7339`_

#### `UNIT_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING` `(UNIT, SCRIPT, INT)` _id 188_

doUnitStartSequentialScript with param2-1 loop count; 0 means forever.

_impl: `ScriptActions.cpp:4764` · dispatch: `ScriptActions.cpp:7343`_

#### `UNIT_STOP_SEQUENTIAL_SCRIPT` `(UNIT)` _id 189_

doUnitStopSequentialScript cancels the unit's current sequential script.

_impl: `ScriptActions.cpp:4789` · dispatch: `ScriptActions.cpp:7347`_

### Timers / counters / flags

#### `ADD_TO_MSEC_TIMER` `(REAL, COUNTER)` _id 151_

ScriptEngine::adjustTimer(action, ms=true, add=true) adds N seconds to the named timer.

_impl: `ScriptEngine.cpp:6791` · dispatch: `ScriptEngine.cpp:7645`_

#### `DECREMENT_COUNTER` `(INT, COUNTER)` _id 16_

ScriptEngine::subCounter subtracts the integer from the named counter.

_impl: `ScriptEngine.cpp:6440` · dispatch: `ScriptEngine.cpp:7637`_

#### `DISABLE_COUNTDOWN_TIMER_DISPLAY` `()` _id 163_

doDisableCountdownTimerDisplay hides the timer-display HUD.

_impl: `ScriptActions.cpp:4141` · dispatch: `ScriptActions.cpp:7206`_

#### `DISPLAY_COUNTDOWN_TIMER` `(COUNTER, LOCALIZED_TEXT)` _id 160_

doDisplayCountdownTimer creates an on-screen counter UI showing the named timer with localized label text.

_impl: `ScriptActions.cpp:4125` · dispatch: `ScriptActions.cpp:7190`_

#### `DISPLAY_COUNTER` `(COUNTER, LOCALIZED_TEXT)` _id 236_

doDisplayCounter creates an on-screen counter UI for the named counter with a localized label.

_impl: `ScriptActions.cpp:4109` · dispatch: `ScriptActions.cpp:7198`_

#### `ENABLE_COUNTDOWN_TIMER_DISPLAY` `()` _id 162_

doEnableCountdownTimerDisplay shows the timer-display HUD.

_impl: `ScriptActions.cpp:4149` · dispatch: `ScriptActions.cpp:7210`_

#### `INCREMENT_COUNTER` `(INT, COUNTER)` _id 15_

ScriptEngine::addCounter adds the integer parameter to the named counter.

_impl: `ScriptEngine.cpp:6425` · dispatch: `ScriptEngine.cpp:7636`_

#### `RESTART_TIMER` `(COUNTER)` _id 150_

ScriptEngine::restartTimer resumes a previously stopped timer from its remembered value.

_impl: `ScriptEngine.cpp:6775` · dispatch: `ScriptEngine.cpp:7640`_

#### `SET_COUNTER` `(COUNTER, INT)` _id 2_

Sets the named counter to the integer parameter via ScriptEngine::setCounter.

_impl: `ScriptEngine.cpp:6357` · dispatch: `ScriptEngine.cpp:7634`_

#### `SET_FLAG` `(FLAG, BOOLEAN)` _id 1_

Sets the named script flag to the boolean parameter via ScriptEngine::setFlag.

_impl: `ScriptEngine.cpp:6484` · dispatch: `ScriptEngine.cpp:7638`_

#### `SET_MILLISECOND_TIMER` `(COUNTER, REAL)` _id 20_

ScriptEngine::setTimer with millisecondTimer=true; expires after the given seconds.

_impl: `ScriptEngine.cpp:6732` · dispatch: `ScriptEngine.cpp:7642`_

#### `SET_RANDOM_MSEC_TIMER` `(COUNTER, REAL, REAL)` _id 148_

ScriptEngine::setTimer with millisecondTimer=true, random=true; expires uniformly between min and max seconds.

_impl: `ScriptEngine.cpp:6732` · dispatch: `ScriptEngine.cpp:7644`_

#### `SET_RANDOM_TIMER` `(COUNTER, INT, INT)` _id 147_

ScriptEngine::setTimer with random=true; expires uniformly between min and max frame counts.

_impl: `ScriptEngine.cpp:6732` · dispatch: `ScriptEngine.cpp:7643`_

#### `SET_TIMER` `(COUNTER, INT)` _id 6_

Calls ScriptEngine::setTimer(action, millisecondTimer=false, random=false). Starts a frame-based countdown timer with the given expiry frame count.

_impl: `ScriptEngine.cpp:6732` · dispatch: `ScriptEngine.cpp:7641`_

#### `STOP_TIMER` `(COUNTER)` _id 149_

ScriptEngine::pauseTimer freezes the named timer at its current value.

_impl: `ScriptEngine.cpp:6761` · dispatch: `ScriptEngine.cpp:7639`_

#### `SUB_FROM_MSEC_TIMER` `(REAL, COUNTER)` _id 152_

ScriptEngine::adjustTimer(action, ms=true, add=false) subtracts N seconds.

_impl: `ScriptEngine.cpp:6791` · dispatch: `ScriptEngine.cpp:7646`_

### Player money / supply

#### `PLAYER_GIVE_MONEY` `(SIDE, INT)` _id 155_

doPlayerGiveMoney adds (or subtracts, with negative N) cash to the side.

_impl: `ScriptActions.cpp:4088` · dispatch: `ScriptActions.cpp:7186`_

#### `PLAYER_SELL_EVERYTHING` `(SIDE)` _id 61_

doPlayerSellEverything sells all of the side's structures, refunding cash per Sellable behavior.

_impl: `ScriptActions.cpp:2238` · dispatch: `ScriptActions.cpp:6818`_

#### `PLAYER_SET_MONEY` `(SIDE, INT)` _id 154_

doPlayerSetMoney sets the side's cash to N.

_impl: `ScriptActions.cpp:4069` · dispatch: `ScriptActions.cpp:7183`_

#### `RESUME_SUPPLY_TRUCKING` `()` _id 247_

doResumeSupplyTrucking unsticks idle Supply Trucks and resumes their default supply route.

_impl: `ScriptActions.cpp:3326` · dispatch: `ScriptActions.cpp:7030`_

#### `WAREHOUSE_SET_VALUE` `(UNIT, INT)` _id 212_

doSetWarehouseValue sets the cash worth held inside the named Supply Warehouse.

_impl: `ScriptActions.cpp:5193` · dispatch: `ScriptActions.cpp:7423`_

### Player upgrades / science / tech

#### `PLAYER_ADD_RANKLEVEL` `(SIDE, INT)` _id 273_

doPlayerAddRankLevels adjusts the side's General rank by N (can be negative).

_impl: `ScriptActions.cpp:6038` · dispatch: `ScriptActions.cpp:7543`_

#### `PLAYER_ADD_SKILLPOINTS` `(SIDE, INT)` _id 272_

doPlayerAddSkillPoints adjusts the side's General skill points by N (can be negative).

_impl: `ScriptActions.cpp:6029` · dispatch: `ScriptActions.cpp:7540`_

#### `PLAYER_AFFECT_RECEIVING_EXPERIENCE` `(SIDE, REAL)` _id 310_

doAffectSkillPointsModifier multiplies the rate at which the side accumulates General experience (0.0 disables, 1.0 normal).

_impl: `ScriptActions.cpp:6467` · dispatch: `ScriptActions.cpp:7665`_

#### `PLAYER_DISABLE_BASE_CONSTRUCTION` `(SIDE)` _id 62_

doPlayerDisableBaseConstruction sets the side's m_canBuildBase=false; dozers can't place new buildings.

_impl: `ScriptActions.cpp:2251` · dispatch: `ScriptActions.cpp:6821`_

#### `PLAYER_DISABLE_UNIT_CONSTRUCTION` `(SIDE)` _id 64_

doPlayerDisableUnitConstruction sets the side's m_canBuildUnits=false; factories accept no new orders.

_impl: `ScriptActions.cpp:2277` · dispatch: `ScriptActions.cpp:6827`_

#### `PLAYER_ENABLE_BASE_CONSTRUCTION` `(SIDE)` _id 65_

doPlayerEnableBaseConstruction sets the side's m_canBuildBase=true.

_impl: `ScriptActions.cpp:2290` · dispatch: `ScriptActions.cpp:6830`_

#### `PLAYER_ENABLE_UNIT_CONSTRUCTION` `(SIDE)` _id 67_

doPlayerEnableUnitConstruction sets the side's m_canBuildUnits=true.

_impl: `ScriptActions.cpp:2335` · dispatch: `ScriptActions.cpp:6839`_

#### `PLAYER_GRANT_SCIENCE` `(SIDE, SCIENCE)` _id 276_

doPlayerGrantScience grants the named Science to the side, ignoring point cost and prereqs.

_impl: `ScriptActions.cpp:6063` · dispatch: `ScriptActions.cpp:7552`_

#### `PLAYER_PURCHASE_SCIENCE` `(SIDE, SCIENCE)` _id 277_

doPlayerPurchaseScience attempts the standard purchase: only succeeds if prereqs and points are satisfied.

_impl: `ScriptActions.cpp:6075` · dispatch: `ScriptActions.cpp:7555`_

#### `PLAYER_SCIENCE_AVAILABILITY` `(SIDE, SCIENCE, SCIENCE_AVAILABILITY)` _id 298_

doPlayerSetScienceAvailability sets a per-side per-Science availability flag (Available, Disabled, Hidden).

_impl: `ScriptActions.cpp:6087` · dispatch: `ScriptActions.cpp:7558`_

#### `PLAYER_SELECT_SKILLSET` `(SIDE, INT)` _id 301_

doAffectPlayerSkillset switches the AI side's General skillset/loadout to the numbered preset (1-5).

_impl: `ScriptActions.cpp:6369` · dispatch: `ScriptActions.cpp:7645`_

#### `PLAYER_SET_RANKLEVEL` `(SIDE, INT)` _id 274_

doPlayerSetRankLevel sets the side's General rank to N exactly.

_impl: `ScriptActions.cpp:6047` · dispatch: `ScriptActions.cpp:7546`_

#### `PLAYER_SET_RANKLEVELLIMIT` `(INT)` _id 275_

doMapSetRankLevelLimit sets the maximum allowed rank for the current map.

_impl: `ScriptActions.cpp:6056` · dispatch: `ScriptActions.cpp:7549`_

#### `TECHTREE_MODIFY_BUILDABILITY_OBJECT` `(OBJECT_TYPE, BUILDABLE)` _id 211_

doModifyBuildableStatus changes whether a specific OBJECT_TYPE is buildable (Yes / No / Only).

_impl: `ScriptActions.cpp:5149` · dispatch: `ScriptActions.cpp:7414`_

### Player factories / production / state

#### `PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS` `(SIDE, TEAM)` _id 271_

doCreateTeamFromCapturedUnits collects every unit captured by the side into the named team template.

_impl: `ScriptActions.cpp:6019` · dispatch: `ScriptActions.cpp:7537`_

#### `PLAYER_DISABLE_FACTORIES` `(SIDE, OBJECT_TYPE)` _id 63_

doPlayerDisableFactories disables one specific OBJECT_TYPE factory for the side; queues are cancelled.

_impl: `ScriptActions.cpp:2264` · dispatch: `ScriptActions.cpp:6824`_

#### `PLAYER_ENABLE_FACTORIES` `(SIDE, OBJECT_TYPE)` _id 66_

doPlayerEnableFactories re-enables one specific OBJECT_TYPE factory for the side.

_impl: `ScriptActions.cpp:2304` · dispatch: `ScriptActions.cpp:6833`_

#### `PLAYER_EXCLUDE_FROM_SCORE_SCREEN` `(SIDE)` _id 311_

doPlayerExcludeFromScoreScreen omits the side from the post-game score screen.


**Gotchas:**
- Used in campaign for non-player entities.

_dispatch: `ScriptActions.cpp:6951`_

#### `PLAYER_EXIT_ALL_BUILDINGS` `(SIDE)` _id 111_

doPlayerExitAllBuildings empties every garrisoned building owned by the side.

_impl: `ScriptActions.cpp:3824` · dispatch: `ScriptActions.cpp:7078`_

#### `PLAYER_GARRISON_ALL_BUILDINGS` `(SIDE)` _id 110_

doPlayerGarrisonAllBuildings fills as many garrisonable buildings as the side has eligible units for.

_impl: `ScriptActions.cpp:3810` · dispatch: `ScriptActions.cpp:7075`_

#### `PLAYER_HUNT` `(SIDE)` _id 96_

doPlayerHunt sets every team owned by the side to AI_HUNT.

_impl: `ScriptActions.cpp:2225` · dispatch: `ScriptActions.cpp:6815`_

#### `PLAYER_KILL` `(SIDE)` _id 75_

doPlayerKill applies lethal damage to all of the side's units and structures.

_impl: `ScriptActions.cpp:2583` · dispatch: `ScriptActions.cpp:6881`_

#### `PLAYER_RELATES_PLAYER` `(SIDE, SIDE, RELATION)` _id 86_

doPlayerRelatesPlayer sets the diplomacy relationship between two sides (ENEMIES/NEUTRAL/ALLIES).

_dispatch: `ScriptActions.cpp:6960`_

#### `PLAYER_REMOVE_OVERRIDE_RELATION_TO_TEAM` `(SIDE, TEAM)` _id 186_

doPlayerRemoveOverrideRelationToTeam clears that override.

_impl: `ScriptActions.cpp:4716` · dispatch: `ScriptActions.cpp:7302`_

#### `PLAYER_REPAIR_NAMED_STRUCTURE` `(SIDE, UNIT)` _id 253_

doPlayerRepairNamedStructure dispatches a Dozer of the side to repair the named building/bridge.

_impl: `ScriptActions.cpp:2317` · dispatch: `ScriptActions.cpp:6836`_

#### `PLAYER_SET_OVERRIDE_RELATION_TO_TEAM` `(SIDE, TEAM, RELATION)` _id 185_

doPlayerSetOverrideRelationToTeam overrides the player-vs-team diplomacy.

_impl: `ScriptActions.cpp:4704` · dispatch: `ScriptActions.cpp:7296`_

#### `PLAYER_TRANSFER_OWNERSHIP_PLAYER` `(SIDE, SIDE)` _id 84_

doTransferOwnershipFromPlayerToPlayer reassigns every unit/building of side A to side B.

_impl: `ScriptActions.cpp:2844` · dispatch: `ScriptActions.cpp:6945`_

### AI player

#### `AI_PLAYER_BUILD_SUPPLY_CENTER` `(SIDE, OBJECT_TYPE, INT)` _id 285_

doBuildSupplyCenter tells the AI side to build the given supply-center OBJECT_TYPE near a supply pile holding at least N resources.

_impl: `ScriptActions.cpp:1106` · dispatch: `ScriptActions.cpp:6596`_

#### `AI_PLAYER_BUILD_TYPE_NEAREST_TEAM` `(SIDE, OBJECT_TYPE, TEAM)` _id 343_

doBuildObjectNearestTeam tells the AI side to build the given OBJECT_TYPE near the indicated team (typically a defensive structure near a base).

_impl: `ScriptActions.cpp:1117` · dispatch: `ScriptActions.cpp:6599`_

#### `AI_PLAYER_BUILD_UPGRADE` `(SIDE, UPGRADE)` _id 286_

doBuildUpgrade tells the AI side to research the named upgrade.

_impl: `ScriptActions.cpp:1130` · dispatch: `ScriptActions.cpp:6602`_

### Skirmish-specific

#### `SKIRMISH_ATTACK_NEAREST_GROUP_WITH_VALUE` `(TEAM, COMPARISON, INT)` _id 257_

doSkirmishAttackNearestGroupWithValue tells the team to attack the nearest enemy group whose total cash value matches the COMPARISON/INT condition (LESS, EQUAL, GREATER, etc.).


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:5448` · dispatch: `ScriptActions.cpp:7478`_

#### `SKIRMISH_BUILD_BASE_DEFENSE_FLANK` `()` _id 254_

doBuildBaseDefense(true) queues one additional perimeter defense at the flank.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1142` · dispatch: `ScriptActions.cpp:6608`_

#### `SKIRMISH_BUILD_BASE_DEFENSE_FRONT` `()` _id 250_

doBuildBaseDefense(false) queues one additional perimeter defense at the AI's front position.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1142` · dispatch: `ScriptActions.cpp:6605`_

#### `SKIRMISH_BUILD_BUILDING` `(OBJECT_TYPE)` _id 244_

doBuildBuilding queues a single building of the given OBJECT_TYPE for the AI controlling player; placement is chosen by skirmish base layout heuristics.


**Gotchas:**
- Skirmish-specific: only meaningful for AI players in skirmish/multiplayer.

_impl: `ScriptActions.cpp:1094` · dispatch: `ScriptActions.cpp:6593`_

#### `SKIRMISH_BUILD_STRUCTURE_FLANK` `(OBJECT_TYPE)` _id 256_

doBuildBaseStructure(name, true) queues a structure at the flank.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1154` · dispatch: `ScriptActions.cpp:6614`_

#### `SKIRMISH_BUILD_STRUCTURE_FRONT` `(OBJECT_TYPE)` _id 255_

doBuildBaseStructure(name, false) queues a structure of the given OBJECT_TYPE at the AI's front.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1154` · dispatch: `ScriptActions.cpp:6611`_

#### `SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST` `(SIDE, SPECIAL_POWER)` _id 251_

doSkirmishFireSpecialPowerAtMostCost fires the named special power at the enemy's highest-cost concentration of structures and units.


**Gotchas:**
- Skirmish only; AI-only.

_impl: `ScriptActions.cpp:4231` · dispatch: `ScriptActions.cpp:7234`_

#### `SKIRMISH_FOLLOW_APPROACH_PATH` `(TEAM, SKIRMISH_WAYPOINT_PATH, BOOLEAN)` _id 245_

doTeamFollowSkirmishApproachPath orders the team along a faction approach path defined in the map's skirmish setup.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1700` · dispatch: `ScriptActions.cpp:6581`_

#### `SKIRMISH_MOVE_TO_APPROACH_PATH` `(TEAM, SKIRMISH_WAYPOINT_PATH)` _id 249_

doTeamMoveToSkirmishApproachPath moves the team to the start of the named approach path.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:1767` · dispatch: `ScriptActions.cpp:6586`_

#### `SKIRMISH_PERFORM_COMMANDBUTTON_ON_MOST_VALUABLE_OBJECT` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, REAL, BOOLEAN)` _id 258_

doSkirmishCommandButtonOnMostValuable orders the team to use the command button on the most expensive enemy within the radius; param4 picks 'all valid sources' vs 'first only'.


**Gotchas:**
- Skirmish only.

_impl: `ScriptActions.cpp:5481` · dispatch: `ScriptActions.cpp:7482`_

#### `SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_ALL` `(SIDE, TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 259_

Stays on the current sequential-script step until every team member's command button is ready.


**Gotchas:**
- Hits DEBUG_CRASH if executed outside a sequential script context (ScriptActions.cpp:7488).

_dispatch: `ScriptActions.cpp:7486`_

#### `SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_PARTIAL` `(SIDE, TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 260_

Stays on the current sequential-script step until at least one team member's command button is ready.


**Gotchas:**
- Hits DEBUG_CRASH outside a sequential script (ScriptActions.cpp:7493).

_dispatch: `ScriptActions.cpp:7491`_

### Team production / queueing

#### `BUILD_TEAM` `(TEAM)` _id 69_

doBuildTeam tells the team's controlling player's AI to start building this team's units (queueing them at appropriate factories) and execute its on-build script when done.

_impl: `ScriptActions.cpp:2357` · dispatch: `ScriptActions.cpp:6845`_

#### `RECRUIT_TEAM` `(TEAM, REAL)` _id 177_

doRecruitTeam attempts to staff the named team template with already-existing recruitable units within param2 distance.

_impl: `ScriptActions.cpp:2371` · dispatch: `ScriptActions.cpp:6617`_

#### `TEAM_AVAILABLE_FOR_RECRUITMENT` `(TEAM, BOOLEAN)` _id 91_

doTeamAvailableForRecruitment sets each team member's AI to allow (or forbid) being recruited into other teams via TEAM_COLLECT_NEARBY_FOR_TEAM.

_impl: `ScriptActions.cpp:3201` · dispatch: `ScriptActions.cpp:7018`_

#### `TEAM_DECREASE_PRIORITY` `(TEAM)` _id 235_

doTeamDecreasePriority subtracts the team's FailurePriorityDecrease from its current AI priority.

_impl: `ScriptActions.cpp:2481` · dispatch: `ScriptActions.cpp:6869`_

#### `TEAM_INCREASE_PRIORITY` `(TEAM)` _id 234_

doTeamIncreasePriority adds the team's SuccessPriorityIncrease (from team template) to its current AI priority.

_impl: `ScriptActions.cpp:2459` · dispatch: `ScriptActions.cpp:6866`_

### Team behavior — attack & hunt

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NAMED` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, UNIT)` _id 262_

doTeamUseCommandButtonOnNamed: every team member fires the command button at the named target.

_impl: `ScriptActions.cpp:5548` · dispatch: `ScriptActions.cpp:7510`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING` `(TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 266_

doTeamUseCommandButtonOnNearestBuilding: each member targets the nearest enemy building.

_impl: `ScriptActions.cpp:5744` · dispatch: `ScriptActions.cpp:7522`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING_CLASS` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, KIND_OF_PARAM)` _id 267_

doTeamUseCommandButtonOnNearestBuildingClass: each member targets the nearest enemy building matching the KindOf flag.

_impl: `ScriptActions.cpp:5795` · dispatch: `ScriptActions.cpp:7525`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_UNIT` `(TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 263_

doTeamUseCommandButtonOnNearestEnemy: each member targets its nearest enemy unit.

_impl: `ScriptActions.cpp:5591` · dispatch: `ScriptActions.cpp:7513`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_GARRISONED_BUILDING` `(TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 264_

doTeamUseCommandButtonOnNearestGarrisonedBuilding: each member targets the nearest enemy garrisoned building.

_impl: `ScriptActions.cpp:5641` · dispatch: `ScriptActions.cpp:7516`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_KINDOF` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, KIND_OF_PARAM)` _id 265_

doTeamUseCommandButtonOnNearestKindof: each member targets the nearest enemy matching the KindOf flag.

_impl: `ScriptActions.cpp:5693` · dispatch: `ScriptActions.cpp:7519`_

#### `TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_OBJECTTYPE` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, OBJECT_TYPE)` _id 268_

doTeamUseCommandButtonOnNearestObjectType: each member targets the nearest object of the given type.

_impl: `ScriptActions.cpp:5847` · dispatch: `ScriptActions.cpp:7528`_

#### `TEAM_ATTACK_AREA` `(TEAM, TRIGGER_AREA)` _id 49_

doTeamAttackArea orders the team to attack anything in the named trigger area.

_impl: `ScriptActions.cpp:1415` · dispatch: `ScriptActions.cpp:6764`_

#### `TEAM_ATTACK_NAMED` `(TEAM, UNIT)` _id 50_

doTeamAttackNamed orders the team to attack a specific named unit.

_impl: `ScriptActions.cpp:1446` · dispatch: `ScriptActions.cpp:6767`_

#### `TEAM_ATTACK_TEAM` `(TEAM, TEAM)` _id 33_

doTeamAttackTeam orders teamA to attack any visible member of teamB. Implementation looks up both teams and issues an AI attack-object command.

_impl: `ScriptActions.cpp:1038` · dispatch: `ScriptActions.cpp:6724`_

#### `TEAM_FOLLOW_WAYPOINTS` `(TEAM, WAYPOINT_PATH, BOOLEAN)` _id 36_

doTeamFollowWaypoints orders the team to follow the waypoint path starting at the given waypoint; param2 controls 'as a team' (move together) vs individually.

_impl: `ScriptActions.cpp:1819` · dispatch: `ScriptActions.cpp:6567`_

#### `TEAM_FOLLOW_WAYPOINTS_EXACT` `(TEAM, WAYPOINT_PATH, BOOLEAN)` _id 281_

doTeamFollowWaypointsExact orders the team to follow the waypoint chain hitting each point precisely (no smoothing).

_impl: `ScriptActions.cpp:1870` · dispatch: `ScriptActions.cpp:6572`_

#### `TEAM_HUNT` `(TEAM)` _id 60_

doTeamHunt sets the team's AI to AI_HUNT, causing all units to roam toward and engage enemies. Uses the team's installed attack priority set if any.


**Gotchas:**
- Without a TEAM_APPLY_ATTACK_PRIORITY_SET, hunt picks the nearest enemy.

_impl: `ScriptActions.cpp:2055` · dispatch: `ScriptActions.cpp:6809`_

#### `TEAM_HUNT_WITH_COMMAND_BUTTON` `(TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 278_

doTeamHuntWithCommandButton sets the team to AI_HUNT, but uses the given command button (special weapon/ability) when engaging.

_impl: `ScriptActions.cpp:2076` · dispatch: `ScriptActions.cpp:6812`_

#### `TEAM_PANIC` `(TEAM, WAYPOINT_PATH)` _id 113_

doTeamPanic sets the team to PANIC along a waypoint path; units run with the panic-flee animation.

_impl: `ScriptActions.cpp:2527` · dispatch: `ScriptActions.cpp:6872`_

#### `TEAM_PARTIAL_USE_COMMANDBUTTON` `(REAL, TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 269_

doTeamPartialUseCommandButton: a percentage (param0) of team members fire the named command button on themselves.

_impl: `ScriptActions.cpp:5947` · dispatch: `ScriptActions.cpp:7531`_

#### `TEAM_USE_COMMANDBUTTON_ABILITY` `(TEAM, COMMANDBUTTON_ALL_ABILITIES)` _id 241_

doTeamUseCommandButtonAbility fires every team member's command button without a target.

_impl: `ScriptActions.cpp:4462` · dispatch: `ScriptActions.cpp:7327`_

#### `TEAM_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, WAYPOINT)` _id 239_

doTeamUseCommandButtonAbilityAtWaypoint orders every team member to fire the command button at a waypoint position.

_impl: `ScriptActions.cpp:4532` · dispatch: `ScriptActions.cpp:7335`_

#### `TEAM_USE_COMMANDBUTTON_ABILITY_ON_NAMED` `(TEAM, COMMANDBUTTON_ALL_ABILITIES, UNIT)` _id 238_

doTeamUseCommandButtonAbilityOnNamed orders every team member to fire the command button at a named target.

_impl: `ScriptActions.cpp:4494` · dispatch: `ScriptActions.cpp:7331`_

### Team behavior — move & path

#### `MOVE_TEAM_TO` `(TEAM, WAYPOINT)` _id 13_

doMoveToWaypoint orders every team member to move to the named waypoint via AI guard/move command.

_impl: `ScriptActions.cpp:410` · dispatch: `ScriptActions.cpp:6558`_

#### `TEAM_ENTER_NAMED` `(TEAM, UNIT)` _id 53_

doTeamEnterNamed orders every team member to enter transport unit B.

_impl: `ScriptActions.cpp:1559` · dispatch: `ScriptActions.cpp:6776`_

#### `TEAM_FACE_NAMED` `(TEAM, UNIT)` _id 305_

doTeamFaceNamed has every team member rotate to face the unit.

_impl: `ScriptActions.cpp:6285` · dispatch: `ScriptActions.cpp:7629`_

#### `TEAM_FACE_WAYPOINT` `(TEAM, WAYPOINT)` _id 306_

doTeamFaceWaypoint has every team member rotate to face the waypoint.

_impl: `ScriptActions.cpp:6314` · dispatch: `ScriptActions.cpp:7633`_

#### `TEAM_GUARD` `(TEAM)` _id 58_

doTeamGuard puts the team into AIGuard at the team's current location.

_impl: `ScriptActions.cpp:1942` · dispatch: `ScriptActions.cpp:6794`_

#### `TEAM_GUARD_AREA` `(TEAM, TRIGGER_AREA)` _id 204_

doTeamGuardArea orders the team to AIGuard the polygon trigger area.

_impl: `ScriptActions.cpp:2013` · dispatch: `ScriptActions.cpp:6803`_

#### `TEAM_GUARD_FOR_FRAMECOUNT` `(TEAM, INT)` _id 195_

Aliases doTeamIdleForFramecount in the dispatch (note: same impl as TEAM_IDLE_FOR_FRAMECOUNT, despite the name).


**Gotchas:**
- Bug or design quirk: dispatcher calls doTeamIdleForFramecount for both TEAM_GUARD_FOR_FRAMECOUNT and TEAM_IDLE_FOR_FRAMECOUNT (ScriptActions.cpp:7372 and 7376). Effectively, neither truly 'guards'.

_impl: `ScriptActions.cpp:4967` · dispatch: `ScriptActions.cpp:7371`_

#### `TEAM_GUARD_IN_TUNNEL_NETWORK` `(TEAM)` _id 322_

doTeamGuardInTunnelNetwork has the team enter the nearest tunnel network and guard from inside.

_impl: `ScriptActions.cpp:6396` · dispatch: `ScriptActions.cpp:7677`_

#### `TEAM_GUARD_OBJECT` `(TEAM, UNIT)` _id 203_

doTeamGuardObject orders the team to AIGuard the named unit (will follow if it moves).

_impl: `ScriptActions.cpp:1990` · dispatch: `ScriptActions.cpp:6800`_

#### `TEAM_GUARD_POSITION` `(TEAM, WAYPOINT)` _id 202_

doTeamGuardPosition orders the team to AIGuard at the given waypoint.

_impl: `ScriptActions.cpp:1965` · dispatch: `ScriptActions.cpp:6797`_

#### `TEAM_GUARD_SUPPLY_CENTER` `(TEAM, INT)` _id 312_

doGuardSupplyCenter has the team guard the closest supply pile that holds at least N resources, switching to a newly attacked pile if needed.


**Gotchas:**
- Skirmish-flavored; intended for AI sides.

_impl: `ScriptActions.cpp:6381` · dispatch: `ScriptActions.cpp:7669`_

#### `TEAM_MOVE_TOWARDS_NEAREST_OBJECT_TYPE` `(TEAM, OBJECT_TYPE, TRIGGER_AREA)` _id 228_

doMoveTeamTowardsNearest is per-member: each unit in the team moves toward its own nearest match.

_impl: `ScriptActions.cpp:5327` · dispatch: `ScriptActions.cpp:7470`_

#### `TEAM_WAIT_FOR_NOT_CONTAINED_ALL` `(TEAM)` _id 279_

Holds the sequential-script step until every team member is no longer contained.


**Gotchas:**
- Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7498).

_dispatch: `ScriptActions.cpp:7496`_

#### `TEAM_WAIT_FOR_NOT_CONTAINED_PARTIAL` `(TEAM)` _id 280_

Holds the sequential-script step until at least one team member is no longer contained.


**Gotchas:**
- Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7503).

_dispatch: `ScriptActions.cpp:7501`_

#### `TEAM_WANDER` `(TEAM, WAYPOINT_PATH)` _id 112_

doTeamWander sets the team to WANDER along the named waypoint path; AI picks any waypoint, then a random next neighbor.

_impl: `ScriptActions.cpp:2430` · dispatch: `ScriptActions.cpp:6860`_

#### `TEAM_WANDER_IN_PLACE` `(TEAM)` _id 233_

doTeamWanderInPlace sets the team to wander randomly within a small radius of their current location.

_impl: `ScriptActions.cpp:2503` · dispatch: `ScriptActions.cpp:6863`_

### Team behavior — state & control

#### `TEAM_AFFECT_OBJECT_PANEL_FLAGS` `(TEAM, OBJECT_PANEL_FLAG, BOOLEAN)` _id 300_

doAffectObjectPanelFlagsTeam does it for every team member.

_impl: `ScriptActions.cpp:6354` · dispatch: `ScriptActions.cpp:7641`_

#### `TEAM_CAPTURE_NEAREST_UNOWNED_FACTION_UNIT` `(TEAM)` _id 270_

doTeamCaptureNearestUnownedFactionUnit: each team member tries to capture (Jarmen-Kell-style) the nearest unowned faction unit (vehicle whose pilot has been killed).

_impl: `ScriptActions.cpp:5986` · dispatch: `ScriptActions.cpp:7534`_

#### `TEAM_COLLECT_NEARBY_FOR_TEAM` `(TEAM)` _id 92_

doTeamCollectNearbyForTeam absorbs nearby recruitable, idle units of the same player into this team.

_impl: `ScriptActions.cpp:3214` · dispatch: `ScriptActions.cpp:7021`_

#### `TEAM_CREATE_RADAR_EVENT` `(TEAM, RADAR_EVENT_TYPE)` _id 214_

doTeamCreateRadarEvent creates a radar event at the team's centroid.

_impl: `ScriptActions.cpp:2943` · dispatch: `ScriptActions.cpp:6973`_

#### `TEAM_DELETE` `(TEAM)` _id 72_

doTeamDelete removes every (alive or dead) member of the team.

_impl: `ScriptActions.cpp:2416` · dispatch: `ScriptActions.cpp:6854`_

#### `TEAM_DELETE_LIVING` `(TEAM)` _id 326_

doTeamDeleteLiving removes only living members of the team (preserves death events for dead members).

_impl: `ScriptActions.cpp:2416` · dispatch: `ScriptActions.cpp:6857`_

#### `TEAM_EXIT_ALL` `(TEAM)` _id 55_

doTeamExitAll has every transport/structure in the team unload its passengers.

_impl: `ScriptActions.cpp:1604` · dispatch: `ScriptActions.cpp:6782`_

#### `TEAM_EXIT_ALL_BUILDINGS` `(TEAM)` _id 106_

doTeamExitAllBuildings has every team member leave its current building.

_impl: `ScriptActions.cpp:3516` · dispatch: `ScriptActions.cpp:7063`_

#### `TEAM_FLASH` `(TEAM, INT)` _id 79_

doTeamFlash flashes every team member's selection ring for N seconds.

_impl: `ScriptActions.cpp:2748` · dispatch: `ScriptActions.cpp:6911`_

#### `TEAM_FLASH_WHITE` `(TEAM, INT)` _id 243_

doTeamFlashWhite flashes every team member white for N seconds.

_impl: `ScriptActions.cpp:2748` · dispatch: `ScriptActions.cpp:6926`_

#### `TEAM_GARRISON_NEAREST_BUILDING` `(TEAM)` _id 105_

doTeamGarrisonNearestBuilding has the team garrison whichever empty garrisonable building is closest.

_impl: `ScriptActions.cpp:3447` · dispatch: `ScriptActions.cpp:7060`_

#### `TEAM_GARRISON_SPECIFIC_BUILDING` `(TEAM, UNIT)` _id 103_

doTeamGarrisonSpecificBuilding orders the team into the named building.

_impl: `ScriptActions.cpp:3378` · dispatch: `ScriptActions.cpp:7054`_

#### `TEAM_IDLE_FOR_FRAMECOUNT` `(TEAM, INT)` _id 196_

doTeamIdleForFramecount inserts an idle-N-frames step for the team.

_impl: `ScriptActions.cpp:4967` · dispatch: `ScriptActions.cpp:7375`_

#### `TEAM_KILL` `(TEAM)` _id 74_

doTeamKill applies lethal damage to every team member.

_impl: `ScriptActions.cpp:2569` · dispatch: `ScriptActions.cpp:6878`_

#### `TEAM_LOAD_TRANSPORTS` `(TEAM)` _id 51_

doTeamLoadTransports tells transports/passengers in the team to auto-pair and load.

_impl: `ScriptActions.cpp:1476` · dispatch: `ScriptActions.cpp:6770`_

#### `TEAM_MERGE_INTO_TEAM` `(TEAM, TEAM)` _id 93_

doTeamMergeIntoTeam moves all members of team A into team B; team A is dissolved.

_impl: `ScriptActions.cpp:3222` · dispatch: `ScriptActions.cpp:7024`_

#### `TEAM_REMOVE_ALL_OVERRIDE_RELATIONS` `(TEAM)` _id 180_

doTeamRemoveAllOverrideRelations clears every override on the team.

_impl: `ScriptActions.cpp:4752` · dispatch: `ScriptActions.cpp:7281`_

#### `TEAM_REMOVE_OVERRIDE_RELATION_TO_PLAYER` `(TEAM, SIDE)` _id 184_

doTeamRemoveOverrideRelationToPlayer clears that override.

_impl: `ScriptActions.cpp:4740` · dispatch: `ScriptActions.cpp:7291`_

#### `TEAM_REMOVE_OVERRIDE_RELATION_TO_TEAM` `(TEAM, TEAM)` _id 179_

doTeamRemoveOverrideRelationToTeam clears one specific override.

_impl: `ScriptActions.cpp:4692` · dispatch: `ScriptActions.cpp:7276`_

#### `TEAM_SET_ATTITUDE` `(TEAM, AI_MOOD)` _id 46_

doTeamSetAttitude sets each team member's AIAttitude.

_dispatch: `ScriptActions.cpp:6749`_

#### `TEAM_SET_BOOBYTRAPPED` `(OBJECT_TYPE, TEAM)` _id 341_

doTeamSetBoobytrapped attaches the boobytrap to every team member.

_impl: `ScriptActions.cpp:3750` · dispatch: `ScriptActions.cpp:6997`_

#### `TEAM_SET_EMOTICON` `(TEAM, EMOTICON, REAL)` _id 283_

doTeamEmoticon places the named emoticon over each team member's head; param2 < 0 means permanent, > 0 means duration in seconds.

_impl: `ScriptActions.cpp:6105` · dispatch: `ScriptActions.cpp:7561`_

#### `TEAM_SET_OVERRIDE_RELATION_TO_PLAYER` `(TEAM, SIDE, RELATION)` _id 183_

doTeamSetOverrideRelationToPlayer overrides the team-vs-player diplomacy.

_impl: `ScriptActions.cpp:4728` · dispatch: `ScriptActions.cpp:7285`_

#### `TEAM_SET_OVERRIDE_RELATION_TO_TEAM` `(TEAM, TEAM, RELATION)` _id 178_

doTeamSetOverrideRelationToTeam temporarily overrides the team-vs-team diplomacy.

_impl: `ScriptActions.cpp:4680` · dispatch: `ScriptActions.cpp:7270`_

#### `TEAM_SET_REPULSOR` `(TEAM, BOOLEAN)` _id 232_

doTeamSetRepulsor toggles REPULSOR on every team member.

_impl: `ScriptActions.cpp:1339` · dispatch: `ScriptActions.cpp:6755`_

#### `TEAM_SET_STATE` `(TEAM, TEAM_STATE)` _id 37_

doSetTeamState sets a team's custom state string used by team-state conditions.

_impl: `ScriptActions.cpp:490` · dispatch: `ScriptActions.cpp:6564`_

#### `TEAM_SET_STEALTH_ENABLED` `(TEAM, BOOLEAN)` _id 292_

doTeamSetStealthEnabled does the same for every team member.

_impl: `ScriptActions.cpp:3654` · dispatch: `ScriptActions.cpp:6985`_

#### `TEAM_SET_UNMANNED_STATUS` `(TEAM)` _id 339_

doTeamSetUnmanned does the same for every team member.

_impl: `ScriptActions.cpp:3690` · dispatch: `ScriptActions.cpp:6991`_

#### `TEAM_SPIN_FOR_FRAMECOUNT` `(TEAM, INT)` _id 261_

doTeamSpinForFramecount holds the team on its current task for at least N frames before letting the AI pick a new task.

_impl: `ScriptActions.cpp:5535` · dispatch: `ScriptActions.cpp:7506`_

#### `TEAM_STOP` `(TEAM)` _id 175_

doTeamStop interrupts every team member's AI command.

_impl: `ScriptActions.cpp:4641` · dispatch: `ScriptActions.cpp:7250`_

#### `TEAM_STOP_AND_DISBAND` `(TEAM)` _id 176_

doTeamStop with disband=true: stops every team member and merges them into the controlling player's default team, marking them recruitable.

_impl: `ScriptActions.cpp:4641` · dispatch: `ScriptActions.cpp:7254`_

#### `TEAM_TRANSFER_TO_PLAYER` `(TEAM, SIDE)` _id 153_

doTeamTransferToPlayer reassigns every unit in team A to side B while keeping team membership intact.

_impl: `ScriptActions.cpp:4051` · dispatch: `ScriptActions.cpp:7180`_

### Attack priorities

#### `CHOOSE_VICTIM_ALWAYS_USES_NORMAL` `(BOOLEAN)` _id 329_

doChooseVictimAlwaysUsesNormal forces ChooseVictim AI logic to ignore the difficulty setting and always behave as Normal.

_impl: `ScriptActions.cpp:6515` · dispatch: `ScriptActions.cpp:7689`_

#### `SET_ATTACK_PRIORITY_KIND_OF` `(ATTACK_PRIORITY_SET, KIND_OF_PARAM, INT)` _id 130_

ScriptEngine::setPriorityKind sets priority for everything matching a KindOf flag (INFANTRY, VEHICLE, etc.).

_impl: `ScriptEngine.cpp:6623` · dispatch: `ScriptEngine.cpp:7660`_

#### `SET_ATTACK_PRIORITY_THING` `(ATTACK_PRIORITY_SET, OBJECT_TYPE, INT)` _id 129_

ScriptEngine::setPriorityThing finds (or creates) the named priority set and sets the priority of the given OBJECT_TYPE within it to the given int.


**Gotchas:**
- Building a set is independent of applying it; combine with NAMED_APPLY_ATTACK_PRIORITY_SET / TEAM_APPLY_ATTACK_PRIORITY_SET to take effect.

_impl: `ScriptEngine.cpp:6547` · dispatch: `ScriptEngine.cpp:7659`_

#### `SET_DEFAULT_ATTACK_PRIORITY` `(ATTACK_PRIORITY_SET, INT)` _id 131_

ScriptEngine::setPriorityDefault sets the fall-through default priority for objects not otherwise enumerated in the set.

_impl: `ScriptEngine.cpp:6647` · dispatch: `ScriptEngine.cpp:7661`_

#### `TEAM_APPLY_ATTACK_PRIORITY_SET` `(TEAM, ATTACK_PRIORITY_SET)` _id 43_

doTeamApplyAttackPrioritySet binds the given AttackPrioritySet to every member of the team.


**Gotchas:**
- Same dependency on prior priority-set construction; without configured priorities the set defaults to all-zero.

_dispatch: `ScriptActions.cpp:6740`_

### Object spawn / kill / damage

#### `CREATE_NAMED_ON_TEAM_AT_WAYPOINT` `(UNIT, OBJECT_TYPE, TEAM, WAYPOINT)` _id 40_

doCreateNamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team at the named waypoint, naming the unit so future scripts can reference it.

_dispatch: `ScriptActions.cpp:6730`_

#### `CREATE_OBJECT` `(OBJECT_TYPE, TEAM, COORD3D, ANGLE)` _id 23_

doCreateObject (sub-overload) instantiates an OBJECT_TYPE on the given team at a coord with an angle.


**Gotchas:**
- Used by both CREATE_OBJECT and UNIT_SPAWN_NAMED_LOCATION_ORIENTATION; CREATE_OBJECT does not name the unit.

_impl: `ScriptActions.cpp:972` · dispatch: `ScriptActions.cpp:6716`_

#### `CREATE_REINFORCEMENT_TEAM` `(TEAM, WAYPOINT)` _id 34_

doCreateReinforcements builds a team from its template and spawns it at the named waypoint, then begins its 'on create' script.


**Gotchas:**
- Spawns the team's full unit list immediately; if the waypoint is occupied or fogged, behavior may be unpredictable.

_impl: `ScriptActions.cpp:502` · dispatch: `ScriptActions.cpp:6590`_

#### `CREATE_UNNAMED_ON_TEAM_AT_WAYPOINT` `(OBJECT_TYPE, TEAM, WAYPOINT)` _id 41_

doCreateUnnamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team at the named waypoint without a name.

_dispatch: `ScriptActions.cpp:6733`_

#### `DAMAGE_MEMBERS_OF_TEAM` `(TEAM, REAL)` _id 12_

doDamageTeamMembers applies the given damage amount to every unit in the team. Pass -1 for instant kill.


**Gotchas:**
- Damage type is UNRESISTABLE (bypasses armor).

_impl: `ScriptActions.cpp:397` · dispatch: `ScriptActions.cpp:6555`_

#### `DELETE_ALL_UNMANNED` `()` _id 328_

deleteAllUnmanned removes every unmanned (sniped) vehicle on the map.

_impl: `ScriptActions.cpp:6490` · dispatch: `ScriptActions.cpp:7685`_

#### `NAMED_DAMAGE` `(UNIT, INT)` _id 70_

doNamedDamage applies UNRESISTABLE damage of the given amount to the named unit.

_impl: `ScriptActions.cpp:2385` · dispatch: `ScriptActions.cpp:6848`_

#### `NAMED_KILL` `(UNIT)` _id 73_

doNamedKill applies lethal damage to the named unit, triggering normal death sequence (explosion, kill credit).

_impl: `ScriptActions.cpp:2556` · dispatch: `ScriptActions.cpp:6875`_

#### `UNIT_DESTROY_ALL_CONTAINED` `(UNIT, INT)` _id 207_

doDestroyAllContained kills every passenger inside the named transport/structure (without destroying the container).

_impl: `ScriptActions.cpp:5105` · dispatch: `ScriptActions.cpp:7398`_

#### `UNIT_SPAWN_NAMED_LOCATION_ORIENTATION` `(UNIT, OBJECT_TYPE, TEAM, COORD3D, ANGLE)` _id 309_

doCreateObject (overload) spawns a named unit of OBJECT_TYPE on the named team at an explicit Coord3D and angle.

_impl: `ScriptActions.cpp:972` · dispatch: `ScriptActions.cpp:7657`_

### Object behavior — single (NAMED_*)

#### `EXIT_SPECIFIC_BUILDING` `(UNIT)` _id 104_

doExitSpecificBuilding empties the named building of all garrisoned units.

_impl: `ScriptActions.cpp:3416` · dispatch: `ScriptActions.cpp:7057`_

#### `MOVE_NAMED_UNIT_TO` `(UNIT, WAYPOINT)` _id 38_

doNamedMoveToWaypoint orders the named unit to move to the named waypoint via AI move command.

_impl: `ScriptActions.cpp:438` · dispatch: `ScriptActions.cpp:6561`_

#### `NAMED_ADD_SPECIAL_POWER_COUNTDOWN` `(UNIT, SPECIAL_POWER, INT)` _id 167_

doNamedAddSpecialPowerCountdown adds (or subtracts) N seconds from the named unit's special-power cooldown.

_impl: `ScriptActions.cpp:4192` · dispatch: `ScriptActions.cpp:7226`_

#### `NAMED_APPLY_ATTACK_PRIORITY_SET` `(UNIT, ATTACK_PRIORITY_SET)` _id 42_

doNamedApplyAttackPrioritySet binds the given AttackPrioritySet to the named unit's AI; subsequent attack-target selection consults it.


**Gotchas:**
- The set must have been defined first via SET_ATTACK_PRIORITY_THING / SET_ATTACK_PRIORITY_KIND_OF / SET_DEFAULT_ATTACK_PRIORITY.

_dispatch: `ScriptActions.cpp:6737`_

#### `NAMED_ATTACK_AREA` `(UNIT, TRIGGER_AREA)` _id 47_

doNamedAttackArea orders the named unit to attack any enemy inside the named TriggerArea polygon.

_impl: `ScriptActions.cpp:1364` · dispatch: `ScriptActions.cpp:6758`_

#### `NAMED_ATTACK_NAMED` `(UNIT, UNIT)` _id 39_

Implemented inline (case 6727) via doNamedAttackNamed; orders unit A to attack object B.

_impl: `ScriptActions.cpp:1066` · dispatch: `ScriptActions.cpp:6727`_

#### `NAMED_ATTACK_TEAM` `(UNIT, TEAM)` _id 48_

doNamedAttackTeam orders the named unit to attack the given team's members.

_impl: `ScriptActions.cpp:1390` · dispatch: `ScriptActions.cpp:6761`_

#### `NAMED_CUSTOM_COLOR` `(UNIT, COLOR)` _id 248_

doNamedCustomColor overrides the named unit's faction-color tint with a custom RGB color (still uses faction model).


**Gotchas:**
- Used for cinematics where two units of the same faction need to look distinct.

_impl: `ScriptActions.cpp:2697` · dispatch: `ScriptActions.cpp:6921`_

#### `NAMED_DELETE` `(UNIT)` _id 71_

doNamedDelete removes the named unit from the world without explosion or score event.

_impl: `ScriptActions.cpp:2403` · dispatch: `ScriptActions.cpp:6851`_

#### `NAMED_ENTER_NAMED` `(UNIT, UNIT)` _id 52_

doNamedEnterNamed orders unit A to enter transport unit B.

_impl: `ScriptActions.cpp:1535` · dispatch: `ScriptActions.cpp:6773`_

#### `NAMED_EXIT_ALL` `(UNIT)` _id 54_

doNamedExitAll orders the named transport to unload all riders.

_impl: `ScriptActions.cpp:1584` · dispatch: `ScriptActions.cpp:6779`_

#### `NAMED_EXIT_BUILDING` `(UNIT)` _id 109_

doNamedExitBuilding orders the named unit out of whatever building contains it.

_impl: `ScriptActions.cpp:3791` · dispatch: `ScriptActions.cpp:7072`_

#### `NAMED_FACE_NAMED` `(UNIT, UNIT)` _id 303_

doNamedFaceNamed orders the unit to rotate to face another unit (no movement).

_impl: `ScriptActions.cpp:6243` · dispatch: `ScriptActions.cpp:7621`_

#### `NAMED_FACE_WAYPOINT` `(UNIT, WAYPOINT)` _id 304_

doNamedFaceWaypoint rotates to face the waypoint.

_impl: `ScriptActions.cpp:6264` · dispatch: `ScriptActions.cpp:7625`_

#### `NAMED_FIRE_SPECIAL_POWER_AT_NAMED` `(UNIT, SPECIAL_POWER, UNIT)` _id 169_

doNamedFireSpecialPowerAtNamed fires the named unit's specified SpecialPower at another named unit.

_impl: `ScriptActions.cpp:4306` · dispatch: `ScriptActions.cpp:7238`_

#### `NAMED_FIRE_SPECIAL_POWER_AT_WAYPOINT` `(UNIT, SPECIAL_POWER, WAYPOINT)` _id 168_

doNamedFireSpecialPowerAtWaypoint fires the named unit's specified SpecialPower at the named waypoint location.

_impl: `ScriptActions.cpp:4210` · dispatch: `ScriptActions.cpp:7230`_

#### `NAMED_FIRE_WEAPON_FOLLOWING_WAYPOINT_PATH` `(UNIT, WAYPOINT_PATH)` _id 182_

doNamedFireWeaponFollowingWaypointPath fires a waypoint-following weapon (e.g. Particle Cannon beam) along the path.

_impl: `ScriptActions.cpp:4806` · dispatch: `ScriptActions.cpp:7307`_

#### `NAMED_FLASH` `(UNIT, INT)` _id 78_

doNamedFlash flashes a unit's selection ring for N seconds.

_impl: `ScriptActions.cpp:2711` · dispatch: `ScriptActions.cpp:6908`_

#### `NAMED_FLASH_WHITE` `(UNIT, INT)` _id 242_

doNamedFlashWhite flashes the unit white for N seconds (different visual from NAMED_FLASH).

_impl: `ScriptActions.cpp:2711` · dispatch: `ScriptActions.cpp:6914`_

#### `NAMED_FOLLOW_WAYPOINTS` `(UNIT, WAYPOINT_PATH)` _id 56_

doNamedFollowWaypoints orders the named unit onto the waypoint chain.

_impl: `ScriptActions.cpp:1646` · dispatch: `ScriptActions.cpp:6788`_

#### `NAMED_FOLLOW_WAYPOINTS_EXACT` `(UNIT, WAYPOINT_PATH)` _id 282_

doNamedFollowWaypointsExact orders the named unit to follow the chain exactly.

_impl: `ScriptActions.cpp:1673` · dispatch: `ScriptActions.cpp:6577`_

#### `NAMED_GARRISON_NEAREST_BUILDING` `(UNIT)` _id 108_

doNamedGarrisonNearestBuilding orders the named unit into the closest garrisonable building.

_impl: `ScriptActions.cpp:3578` · dispatch: `ScriptActions.cpp:7069`_

#### `NAMED_GARRISON_SPECIFIC_BUILDING` `(UNIT, UNIT)` _id 107_

doNamedGarrisonSpecificBuilding orders unit A to garrison building B.

_impl: `ScriptActions.cpp:3542` · dispatch: `ScriptActions.cpp:7066`_

#### `NAMED_GUARD` `(UNIT)` _id 57_

doNamedGuard puts the named unit into AIGuard at its current location.

_impl: `ScriptActions.cpp:1921` · dispatch: `ScriptActions.cpp:6791`_

#### `NAMED_HIDE_SPECIAL_POWER_DISPLAY` `(UNIT)` _id 158_

doNamedHideSpecialPowerDisplay hides the per-object countdown for the named unit.

_impl: `ScriptActions.cpp:4012` · dispatch: `ScriptActions.cpp:7152`_

#### `NAMED_HUNT` `(UNIT)` _id 59_

doNamedHunt sets the named unit to AI_HUNT, actively roaming for and engaging visible enemies.

_impl: `ScriptActions.cpp:2036` · dispatch: `ScriptActions.cpp:6806`_

#### `NAMED_RECEIVE_UPGRADE` `()` _id 252_

doUnitReceiveUpgrade applies the named upgrade to the named unit (sets its UpgradeMask bit and triggers any UpgradeMux behavior).


**Gotchas:**
- No template registered: action exists only as a dispatch case (ScriptActions.cpp:7474). Designer-only / programmer convenience; does not appear in the script editor's UI.

_impl: `ScriptActions.cpp:5428` · dispatch: `ScriptActions.cpp:7474`_

#### `NAMED_SET_ATTITUDE` `(UNIT, AI_MOOD)` _id 45_

doNamedSetAttitude sets the AIAttitude (NORMAL, AGGRESSIVE, ALERT, etc.) on the named unit's AI.

_dispatch: `ScriptActions.cpp:6746`_

#### `NAMED_SET_BOOBYTRAPPED` `(OBJECT_TYPE, UNIT)` _id 340_

doNamedSetBoobytrapped attaches a boobytrap of the given OBJECT_TYPE to the named unit.

_impl: `ScriptActions.cpp:3718` · dispatch: `ScriptActions.cpp:6994`_

#### `NAMED_SET_EMOTICON` `(UNIT, EMOTICON, REAL)` _id 284_

doNamedEmoticon places the emoticon over the named unit; same duration semantics.

_impl: `ScriptActions.cpp:6129` · dispatch: `ScriptActions.cpp:7564`_

#### `NAMED_SET_EVAC_LEFT_OR_RIGHT` `(UNIT, LEFT_OR_RIGHT)` _id 334_

doNamedSetEvacSide sets which side (LEFT or RIGHT) garrisoned riders exit from the named container.

_impl: `ScriptActions.cpp:1625` · dispatch: `ScriptActions.cpp:6785`_

#### `NAMED_SET_HELD` `(UNIT, BOOLEAN)` _id 225_

doNamedSetHeld sets the unit's HELD bit; HELD units ignore physics, gravity, locomotors, and AI movement.

_impl: `ScriptActions.cpp:3964` · dispatch: `ScriptActions.cpp:7164`_

#### `NAMED_SET_REPULSOR` `(UNIT, BOOLEAN)` _id 231_

doNamedSetRepulsor toggles the unit's REPULSOR flag; civilians flee from repulsor units.

_impl: `ScriptActions.cpp:1327` · dispatch: `ScriptActions.cpp:6752`_

#### `NAMED_SET_SPECIAL_POWER_COUNTDOWN` `(UNIT, SPECIAL_POWER, INT)` _id 166_

doNamedSetSpecialPowerCountdown sets the remaining time on the named unit's special-power cooldown to N seconds.

_impl: `ScriptActions.cpp:4174` · dispatch: `ScriptActions.cpp:7222`_

#### `NAMED_SET_STEALTH_ENABLED` `(UNIT, BOOLEAN)` _id 291_

doNamedSetStealthEnabled enables/disables the unit's StealthUpdate behavior.

_impl: `ScriptActions.cpp:3642` · dispatch: `ScriptActions.cpp:6982`_

#### `NAMED_SET_STOPPING_DISTANCE` `(UNIT, REAL)` _id 142_

doNamedSetStoppingDistance sets the named unit's locomotor stopping distance.

_impl: `ScriptActions.cpp:3976` · dispatch: `ScriptActions.cpp:7160`_

#### `NAMED_SET_TOPPLE_DIRECTION` `(UNIT, COORD3D)` _id 226_

doSetToppleDirection biases the named topple-able object (e.g. tree, lamppost) to fall in the given Coord3D direction when destroyed.

_impl: `ScriptActions.cpp:5240` · dispatch: `ScriptActions.cpp:7457`_

#### `NAMED_SET_UNMANNED_STATUS` `(UNIT)` _id 338_

doNamedSetUnmanned changes the named unit's manned/unmanned bit (snipeable vehicle becomes unmanned, etc.).

_impl: `ScriptActions.cpp:3675` · dispatch: `ScriptActions.cpp:6988`_

#### `NAMED_SHOW_SPECIAL_POWER_DISPLAY` `(UNIT)` _id 159_

doNamedShowSpecialPowerDisplay shows the per-object countdown for the named unit.

_impl: `ScriptActions.cpp:4024` · dispatch: `ScriptActions.cpp:7156`_

#### `NAMED_START_SPECIAL_POWER_COUNTDOWN` `(UNIT, SPECIAL_POWER)` _id 165_

doNamedStartSpecialPowerCountdown resumes a paused special-power cooldown.

_impl: `ScriptActions.cpp:4157` · dispatch: `ScriptActions.cpp:7218`_

#### `NAMED_STOP` `(UNIT)` _id 174_

doNamedStop interrupts the named unit's current AI command (issues an AIidle).

_impl: `ScriptActions.cpp:4623` · dispatch: `ScriptActions.cpp:7246`_

#### `NAMED_STOP_SPECIAL_POWER_COUNTDOWN` `(UNIT, SPECIAL_POWER)` _id 164_

doNamedStopSpecialPowerCountdown pauses the named unit's special-power cooldown.

_impl: `ScriptActions.cpp:4157` · dispatch: `ScriptActions.cpp:7214`_

#### `NAMED_TRANSFER_OWNERSHIP_PLAYER` `(UNIT, SIDE)` _id 85_

doNamedTransferOwnership changes the named unit's controlling player.

_impl: `ScriptActions.cpp:2859` · dispatch: `ScriptActions.cpp:6948`_

#### `NAMED_USE_COMMANDBUTTON_ABILITY` `(UNIT, COMMANDBUTTON_ABILITY)` _id 240_

doNamedUseCommandButtonAbility fires the named unit's command button without a target.

_impl: `ScriptActions.cpp:4322` · dispatch: `ScriptActions.cpp:7311`_

#### `NAMED_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT` `(UNIT, COMMANDBUTTON_ABILITY, WAYPOINT)` _id 199_

doNamedUseCommandButtonAbilityAtWaypoint fires the command button at a waypoint location.

_impl: `ScriptActions.cpp:4389` · dispatch: `ScriptActions.cpp:7319`_

#### `NAMED_USE_COMMANDBUTTON_ABILITY_ON_NAMED` `(UNIT, COMMANDBUTTON_ABILITY, UNIT)` _id 198_

doNamedUseCommandButtonAbilityOnNamed fires the named unit's specified command button targeted at another named unit.

_impl: `ScriptActions.cpp:4355` · dispatch: `ScriptActions.cpp:7315`_

#### `NAMED_USE_COMMANDBUTTON_ABILITY_USING_WAYPOINT_PATH` `(UNIT, COMMANDBUTTON_ABILITY, WAYPOINT_PATH)` _id 337_

doNamedUseCommandButtonAbilityUsingWaypointPath fires a named unit's command button (e.g. Particle Cannon, A10) along a waypoint path.

_impl: `ScriptActions.cpp:4423` · dispatch: `ScriptActions.cpp:7323`_

### Object behavior — UNIT_* / OBJECT_*

#### `OBJECT_ALLOW_BONUSES` `(BOOLEAN)` _id 319_

doEnableOrDisableObjectDifficultyBonuses toggles whether difficulty-based bonuses are applied to AI units.

_impl: `ScriptActions.cpp:6501` · dispatch: `ScriptActions.cpp:7673`_

#### `OBJECT_CREATE_RADAR_EVENT` `(UNIT, RADAR_EVENT_TYPE)` _id 213_

doObjectCreateRadarEvent creates a radar event at the named object's position.

_impl: `ScriptActions.cpp:2924` · dispatch: `ScriptActions.cpp:6970`_

#### `OBJECT_FORCE_SELECT` `(TEAM, OBJECT_TYPE, BOOLEAN, DIALOG)` _id 205_

doForceObjectSelection selects the first matching object on the team's roster on the local client, optionally centering the camera and playing a dialog/voice cue.


**Gotchas:**
- Local-only: only the local player's screen is affected; in network multiplayer this can desync the UI experience.

_impl: `ScriptActions.cpp:5054` · dispatch: `ScriptActions.cpp:7392`_

#### `UNIT_AFFECT_OBJECT_PANEL_FLAGS` `(UNIT, OBJECT_PANEL_FLAG, BOOLEAN)` _id 299_

doAffectObjectPanelFlagsUnit sets/clears one of the unit's object-panel flags (e.g. CanDriveAvailable).

_impl: `ScriptActions.cpp:6343` · dispatch: `ScriptActions.cpp:7637`_

#### `UNIT_GUARD_FOR_FRAMECOUNT` `(UNIT, INT)` _id 193_

doUnitGuardForFramecount inserts a guard-N-frames step (used inside sequential scripts).

_impl: `ScriptActions.cpp:4903` · dispatch: `ScriptActions.cpp:7363`_

#### `UNIT_IDLE_FOR_FRAMECOUNT` `(UNIT, INT)` _id 194_

doUnitIdleForFramecount inserts an idle-N-frames step.

_impl: `ScriptActions.cpp:4924` · dispatch: `ScriptActions.cpp:7367`_

#### `UNIT_MOVE_TOWARDS_NEAREST_OBJECT_TYPE` `(UNIT, OBJECT_TYPE, TRIGGER_AREA)` _id 227_

doMoveUnitTowardsNearest moves the named unit toward the nearest instance of OBJECT_TYPE within the named trigger area.

_impl: `ScriptActions.cpp:5248` · dispatch: `ScriptActions.cpp:7466`_

### Object lists / type lists

#### `OBJECTLIST_ADDOBJECTTYPE` `(OBJECT_TYPE_LIST, OBJECT_TYPE)` _id 287_

doObjectTypeListMaintenance(name, type, true) appends the OBJECT_TYPE to the named runtime list (used by 'PLAYER_HAS_N_OR_FEWER_TYPE_LIST' conditions).

_impl: `ScriptActions.cpp:6147` · dispatch: `ScriptActions.cpp:7567`_

#### `OBJECTLIST_REMOVEOBJECTTYPE` `(OBJECT_TYPE_LIST, OBJECT_TYPE)` _id 288_

doObjectTypeListMaintenance(name, type, false) removes the OBJECT_TYPE.

_impl: `ScriptActions.cpp:6147` · dispatch: `ScriptActions.cpp:7570`_

### Camera / view

#### `CAMERA_ADD_SHAKER_AT` `(WAYPOINT, REAL, REAL, REAL)` _id 332_

doC3CameraShake produces a localized camera shake centered at a waypoint with amplitude, duration, and radius parameters.

_impl: `ScriptActions.cpp:6227` · dispatch: `ScriptActions.cpp:7602`_

#### `CAMERA_BW_MODE_BEGIN` `(INT)` _id 125_

doCameraBWModeBegin starts black-and-white post-process; param1 = frames to fade in.

_impl: `ScriptActions.cpp:3855` · dispatch: `ScriptActions.cpp:7087`_

#### `CAMERA_BW_MODE_END` `()` _id 126_

doCameraBWModeEnd ends black-and-white post-process; param1 = frames to fade out.

_impl: `ScriptActions.cpp:3855` · dispatch: `ScriptActions.cpp:7090`_

#### `CAMERA_DISABLE_SLAVE_MODE` `()` _id 331_

doC3CameraDisableSlaveMode releases the 3DSMax camera playback.

_impl: `ScriptActions.cpp:6219` · dispatch: `ScriptActions.cpp:7597`_

#### `CAMERA_ENABLE_SLAVE_MODE` `(TEXT_STRING, TEXT_STRING)` _id 330_

doC3CameraEnableSlaveMode plays back a 3DSMax-authored camera animation matching the given thing/bone names.


**Gotchas:**
- Used in cinematic-grade scripted scenes only.

_impl: `ScriptActions.cpp:6209` · dispatch: `ScriptActions.cpp:7588`_

#### `CAMERA_FADE_ADD` `(REAL, REAL, INT, INT, INT)` _id 121_

ScriptEngine::setFade with FADE_ADD; fades from value A to value B over up/hold/down frames using additive blend toward white.

_dispatch: `ScriptEngine.cpp:7652`_

#### `CAMERA_FADE_MULTIPLY` `(REAL, REAL, INT, INT, INT)` _id 124_

Same as above with FADE_MULTIPLY (multiply toward black).


**Gotchas:**
- Template registered twice (line 1080 and again at 3557, second registration is empty/incomplete); first registration's parameters are used.

_dispatch: `ScriptEngine.cpp:7655`_

#### `CAMERA_FADE_SATURATE` `(REAL, REAL, INT, INT, INT)` _id 123_

Same as above with FADE_SATURATE (saturation push).

_dispatch: `ScriptEngine.cpp:7654`_

#### `CAMERA_FADE_SUBTRACT` `(REAL, REAL, INT, INT, INT)` _id 122_

Same as above with FADE_SUBTRACT (toward black).

_dispatch: `ScriptEngine.cpp:7653`_

#### `CAMERA_FOLLOW_NAMED` `(UNIT, BOOLEAN)` _id 119_

doCameraFollowNamed makes the tactical camera track the named unit; param2 snaps-to immediately if true.

_impl: `ScriptActions.cpp:466` · dispatch: `ScriptActions.cpp:6635`_

#### `CAMERA_LETTERBOX_BEGIN` `()` _id 115_

doCameraLetterboxBegin enables top/bottom letterbox bars and hides the in-game UI.

_impl: `ScriptActions.cpp:3838` · dispatch: `ScriptActions.cpp:7081`_

#### `CAMERA_LETTERBOX_END` `()` _id 116_

doCameraLetterboxEnd reverses the above.

_impl: `ScriptActions.cpp:3838` · dispatch: `ScriptActions.cpp:7084`_

#### `CAMERA_LOOK_TOWARD_OBJECT` `(UNIT, REAL, REAL, REAL, REAL)` _id 181_

doRotateCameraTowardObject rotates the camera to face the named unit over a duration.

_impl: `ScriptActions.cpp:938` · dispatch: `ScriptActions.cpp:6656`_

#### `CAMERA_LOOK_TOWARD_WAYPOINT` `(WAYPOINT, REAL, REAL, REAL, BOOLEAN)` _id 206_

doRotateCameraTowardWaypoint rotates the camera toward the named waypoint over the given duration; param4 controls reverse rotation.

_impl: `ScriptActions.cpp:949` · dispatch: `ScriptActions.cpp:6659`_

#### `CAMERA_MOD_FINAL_LOOK_TOWARD` `(WAYPOINT)` _id 31_

doModCameraFinalLookToward causes the camera to look toward the given waypoint at the end of the next camera move.


**Gotchas:**
- Marked '{Compatibility}'.

_impl: `ScriptActions.cpp:873` · dispatch: `ScriptActions.cpp:6647`_

#### `CAMERA_MOD_FREEZE_ANGLE` `()` _id 28_

TheTacticalView->cameraModFreezeAngle(); during next camera move, the camera angle stays fixed.


**Gotchas:**
- Modifies the next pending camera move only.

_dispatch: `ScriptActions.cpp:6671`_

#### `CAMERA_MOD_FREEZE_TIME` `()` _id 21_

Calls TheTacticalView->cameraModFreezeTime(); during the next moveCameraTo/MoveAlongWaypointPath, game time pauses.


**Gotchas:**
- Has effect only on a subsequent camera-movement action; otherwise no-op.

_dispatch: `ScriptActions.cpp:6668`_

#### `CAMERA_MOD_LOOK_TOWARD` `(WAYPOINT)` _id 32_

doModCameraLookToward sets a per-frame look-toward target during the next camera move.

_impl: `ScriptActions.cpp:859` · dispatch: `ScriptActions.cpp:6644`_

#### `CAMERA_MOD_SET_FINAL_PITCH` `(REAL, PERCENT, PERCENT)` _id 27_

TheTacticalView->cameraModFinalPitch(pitch, easeIn, easeOut) sets the pitch the next camera move should end with.


**Gotchas:**
- Modifies the next pending camera move only.

_dispatch: `ScriptActions.cpp:6677`_

#### `CAMERA_MOD_SET_FINAL_SPEED_MULTIPLIER` `(INT)` _id 29_

TheTacticalView->cameraModFinalTimeMultiplier(int) sets a final visual speed for end of next camera movement.


**Gotchas:**
- Marked '{Compatibility}'.

_dispatch: `ScriptActions.cpp:6680`_

#### `CAMERA_MOD_SET_FINAL_ZOOM` `(REAL, PERCENT, PERCENT)` _id 26_

TheTacticalView->cameraModFinalZoom(zoom, easeIn, easeOut) sets the zoom the next camera move should end with.


**Gotchas:**
- Modifies the next pending camera move only.

_dispatch: `ScriptActions.cpp:6674`_

#### `CAMERA_MOD_SET_ROLLING_AVERAGE` `(INT)` _id 30_

TheTacticalView->cameraModRollingAverage(N) smooths the next camera move by averaging the last N frames of position/angle.

_dispatch: `ScriptActions.cpp:6683`_

#### `CAMERA_MOTION_BLUR` `(BOOLEAN, BOOLEAN)` _id 133_

doCameraMotionBlur enables a motion-blur zoom effect (in or out).

_impl: `ScriptActions.cpp:3023` · dispatch: `ScriptActions.cpp:7102`_

#### `CAMERA_MOTION_BLUR_END_FOLLOW` `()` _id 136_

doCameraMotionBlurEndFollow turns off the follow-style motion blur.

_dispatch: `ScriptActions.cpp:7112`_

#### `CAMERA_MOTION_BLUR_FOLLOW` `(INT)` _id 135_

doCameraMotionBlurFollow turns on persistent motion blur as the camera moves.


**Gotchas:**
- Template only assigns m_parameters[1] but numParameters=1, so the parameter at index 0 is never assigned. Likely buggy in the editor; use with caution.

_dispatch: `ScriptActions.cpp:7108`_

#### `CAMERA_MOTION_BLUR_JUMP` `(WAYPOINT, BOOLEAN)` _id 134_

doCameraMotionBlurJump performs a motion-blur cut to the named waypoint.

_impl: `ScriptActions.cpp:2980` · dispatch: `ScriptActions.cpp:7105`_

#### `CAMERA_MOVE_HOME` `()` _id 68_

doCameraMoveHome scrolls the camera to the side's home waypoint (Player_1_Start, etc.).

_impl: `ScriptActions.cpp:2349` · dispatch: `ScriptActions.cpp:6842`_

#### `CAMERA_SET_AUDIBLE_DISTANCE` `(REAL)` _id 140_

doCameraSetAudibleDistance sets the audible distance multiplier used during cinematic camera shots.

_impl: `ScriptActions.cpp:3930` · dispatch: `ScriptActions.cpp:7125`_

#### `CAMERA_SET_DEFAULT` `(REAL, REAL, REAL)` _id 173_

doCameraSetDefault overrides the default camera pitch, angle, and height for the map.

_impl: `ScriptActions.cpp:4609` · dispatch: `ScriptActions.cpp:7266`_

#### `CAMERA_STOP_FOLLOW` `()` _id 132_

doStopCameraFollowUnit detaches the camera from any follow target.

_impl: `ScriptActions.cpp:482` · dispatch: `ScriptActions.cpp:6638`_

#### `CAMERA_STOP_TETHER_NAMED` `()` _id 172_

doCameraStopTetherNamed releases any tether.

_impl: `ScriptActions.cpp:4601` · dispatch: `ScriptActions.cpp:7262`_

#### `CAMERA_TETHER_NAMED` `(UNIT, BOOLEAN, REAL)` _id 171_

doCameraTetherNamed attaches the camera to the named unit with a max-play radius (param3).

_impl: `ScriptActions.cpp:4585` · dispatch: `ScriptActions.cpp:7258`_

#### `MOVE_CAMERA_ALONG_WAYPOINT_PATH` `(WAYPOINT, REAL, REAL, REAL, REAL)` _id 17_

doMoveCameraAlongWaypointPath moves the camera along the waypoint chain starting at the given waypoint, with timing and easing.

_impl: `ScriptActions.cpp:959` · dispatch: `ScriptActions.cpp:6650`_

#### `MOVE_CAMERA_TO` `(WAYPOINT, REAL, REAL, REAL, REAL)` _id 14_

doMoveCameraTo eases the tactical camera to a waypoint over a duration, with shutter, ease-in, and ease-out parameters.

_impl: `ScriptActions.cpp:803` · dispatch: `ScriptActions.cpp:6623`_

#### `MOVE_CAMERA_TO_SELECTION` `()` _id 35_

doModCameraMoveToSelection ends the in-progress camera move at the locally-selected unit's position.


**Gotchas:**
- Acts on the local client's selection; in multiplayer, only that client sees the result.

_impl: `ScriptActions.cpp:887` · dispatch: `ScriptActions.cpp:6665`_

#### `PITCH_CAMERA` `(REAL, REAL, REAL, REAL)` _id 118_

doPitchCamera changes the camera's pitch over a duration with ease-in/ease-out.

_impl: `ScriptActions.cpp:825` · dispatch: `ScriptActions.cpp:6632`_

#### `RESET_CAMERA` `(WAYPOINT, REAL, REAL, REAL)` _id 19_

doResetCamera returns the tactical camera to a default position centered on the named waypoint.

_impl: `ScriptActions.cpp:916` · dispatch: `ScriptActions.cpp:6662`_

#### `RESIZE_VIEW_GUARDBAND` `(REAL, REAL)` _id 327_

doResizeViewGuardband enlarges the off-screen 'still onscreen for big objects' margin in world units.

_impl: `ScriptActions.cpp:6480` · dispatch: `ScriptActions.cpp:7681`_

#### `ROTATE_CAMERA` `(REAL, REAL, REAL, REAL)` _id 18_

doRotateCamera rotates the camera around the current focus point a number of times over the given duration.

_impl: `ScriptActions.cpp:930` · dispatch: `ScriptActions.cpp:6653`_

#### `SCREEN_SHAKE` `(SHAKE_INTENSITY)` _id 210_

doScreenShake triggers a camera shake of the given intensity preset.

_impl: `ScriptActions.cpp:5140` · dispatch: `ScriptActions.cpp:7410`_

#### `SETUP_CAMERA` `(WAYPOINT, REAL, REAL, WAYPOINT)` _id 114_

doSetupCamera positions the tactical camera at a waypoint with explicit zoom, pitch, and look-toward target without easing (instant).


**Gotchas:**
- Designed for cinematic intros; using mid-mission may snap-cut the camera.

_impl: `ScriptActions.cpp:842` · dispatch: `ScriptActions.cpp:6626`_

#### `SET_CAVE_INDEX` `(UNIT, INT)` _id 224_

doSetCaveIndex changes the network index of the named Cave; only takes effect when the named cave and target index are both empty.


**Gotchas:**
- Applies only to objects with the CaveContain behavior.

_impl: `ScriptActions.cpp:5175` · dispatch: `ScriptActions.cpp:7419`_

#### `ZOOM_CAMERA` `(REAL, REAL, REAL, REAL)` _id 117_

doZoomCamera changes the camera's zoom over a duration with ease-in/ease-out.

_impl: `ScriptActions.cpp:817` · dispatch: `ScriptActions.cpp:6629`_

### Audio — music / sound / speech / dialog

#### `AUDIO_OVERRIDE_VOLUME_TYPE` `(SOUND, REAL)` _id 220_

doSoundOverrideVolume sets the named sound type's volume to a percentage (0-100).

_impl: `ScriptActions.cpp:5232` · dispatch: `ScriptActions.cpp:7447`_

#### `AUDIO_RESTORE_VOLUME_ALL_TYPE` `()` _id 222_

doSoundOverrideVolume(empty, -100) restores volume for all types.

_impl: `ScriptActions.cpp:5232` · dispatch: `ScriptActions.cpp:7453`_

#### `AUDIO_RESTORE_VOLUME_TYPE` `(SOUND)` _id 221_

doSoundOverrideVolume(name, -100) restores normal volume for that type.

_impl: `ScriptActions.cpp:5232` · dispatch: `ScriptActions.cpp:7450`_

#### `DISABLE_OBJECT_SOUND` `(UNIT)` _id 336_

doEnableObjectSound(name, false) disables or kills the object's ambient sound.

_impl: `ScriptActions.cpp:376` · dispatch: `ScriptActions.cpp:7701`_

#### `ENABLE_OBJECT_SOUND` `(UNIT)` _id 335_

doEnableObjectSound(name, true) enables/triggers the object's ambient (or one-shot 'ambient') sound.

_impl: `ScriptActions.cpp:376` · dispatch: `ScriptActions.cpp:7697`_

#### `EVA_SET_ENABLED_DISABLED` `(BOOLEAN)` _id 293_

doEvaEnabledDisabled toggles whether EVA voice messages will be processed.

_impl: `ScriptActions.cpp:6167` · dispatch: `ScriptActions.cpp:7579`_

#### `MOVIE_PLAY_FULLSCREEN` `(MOVIE)` _id 80_

doMoviePlay plays the named .bik in fullscreen.

_impl: `ScriptActions.cpp:2781` · dispatch: `ScriptActions.cpp:6933`_

#### `MOVIE_PLAY_RADAR` `(MOVIE)` _id 81_

doMoviePlay plays the named .bik in the radar window.

_impl: `ScriptActions.cpp:2789` · dispatch: `ScriptActions.cpp:6936`_

#### `MUSIC_SET_TRACK` `(MUSIC, BOOLEAN, BOOLEAN)` _id 99_

doMusicSetTrack switches to the named music track with optional fade-out (param2) and fade-in (param3).

_impl: `ScriptActions.cpp:3358` · dispatch: `ScriptActions.cpp:7051`_

#### `MUSIC_SET_VOLUME` `(REAL)` _id 144_

doMusicSetVolume sets the music channel volume in 0-100 percent.

_impl: `ScriptActions.cpp:4036` · dispatch: `ScriptActions.cpp:7168`_

#### `PLAY_SOUND_EFFECT` `(SOUND)` _id 7_

doPlaySoundEffect plays the named sound (UI/world-position-less).

_impl: `ScriptActions.cpp:348` · dispatch: `ScriptActions.cpp:6620`_

#### `PLAY_SOUND_EFFECT_AT` `(SOUND, WAYPOINT)` _id 11_

doPlaySoundEffectAt plays the named sound at the named waypoint's position.

_impl: `ScriptActions.cpp:360` · dispatch: `ScriptActions.cpp:6695`_

#### `RESUME_BACKGROUND_SOUNDS` `()` _id 25_

TheAudio->resumeAudio(AudioAffect_Sound) restores sound channel.

_dispatch: `ScriptActions.cpp:6692`_

#### `SOUND_AMBIENT_PAUSE` `()` _id 97_

doSoundAmbientPause silences ambient channel.

_impl: `ScriptActions.cpp:3350` · dispatch: `ScriptActions.cpp:7045`_

#### `SOUND_AMBIENT_RESUME` `()` _id 98_

doSoundAmbientResume restores ambient channel.

_impl: `ScriptActions.cpp:3350` · dispatch: `ScriptActions.cpp:7048`_

#### `SOUND_DISABLE_TYPE` `(SOUND)` _id 217_

doSoundEnableType(name, false) disables the named sound type globally.

_impl: `ScriptActions.cpp:5212` · dispatch: `ScriptActions.cpp:7427`_

#### `SOUND_ENABLE_ALL` `()` _id 219_

doSoundEnableType(empty, true) re-enables all sound types.

_impl: `ScriptActions.cpp:5212` · dispatch: `ScriptActions.cpp:7435`_

#### `SOUND_ENABLE_TYPE` `(SOUND)` _id 218_

doSoundEnableType(name, true) re-enables it.

_impl: `ScriptActions.cpp:5212` · dispatch: `ScriptActions.cpp:7431`_

#### `SOUND_PLAY_NAMED` `(TEXT_STRING, UNIT)` _id 82_

doSoundPlayFromNamed plays the named sound positioned at the named unit.

_impl: `ScriptActions.cpp:2797` · dispatch: `ScriptActions.cpp:6939`_

#### `SOUND_REMOVE_ALL_DISABLED` `()` _id 320_

doSoundRemoveAllDisabled drops every disabled sound from the active sound channels.

_impl: `ScriptActions.cpp:5218` · dispatch: `ScriptActions.cpp:7439`_

#### `SOUND_REMOVE_TYPE` `(SOUND)` _id 321_

doSoundRemoveType drops one disabled sound type from the active sound channels.

_impl: `ScriptActions.cpp:5224` · dispatch: `ScriptActions.cpp:7443`_

#### `SOUND_SET_VOLUME` `(REAL)` _id 315_

doSoundSetVolume sets the sound channel volume in 0-100 percent.

_impl: `ScriptActions.cpp:4036` · dispatch: `ScriptActions.cpp:7172`_

#### `SPEECH_PLAY` `(DIALOG, BOOLEAN)` _id 83_

doSpeechPlay plays a localized dialog event; param2 controls whether overlapping speech is allowed.

_impl: `ScriptActions.cpp:2817` · dispatch: `ScriptActions.cpp:6942`_

#### `SPEECH_SET_VOLUME` `(REAL)` _id 316_

doSpeechSetVolume sets the speech channel volume in 0-100 percent.

_impl: `ScriptActions.cpp:4036` · dispatch: `ScriptActions.cpp:7176`_

#### `SUSPEND_BACKGROUND_SOUNDS` `()` _id 24_

TheAudio->pauseAudio(AudioAffect_Sound) silences sound channel.

_dispatch: `ScriptActions.cpp:6689`_

### UI / HUD / radar / display / shroud

#### `CAMEO_FLASH` `(COMMAND_BUTTON, INT)` _id 77_

doCameoFlash highlights a UI command-button cameo for the given duration (ms).

_impl: `ScriptActions.cpp:2670` · dispatch: `ScriptActions.cpp:6905`_

#### `COMMANDBAR_ADD_BUTTON_OBJECTTYPE_SLOT` `(COMMAND_BUTTON, OBJECT_TYPE, INT)` _id 308_

doAddCommandBarButton adds the named CommandButton in slot N (1-12) on every instance of the OBJECT_TYPE.

_impl: `ScriptActions.cpp:6443` · dispatch: `ScriptActions.cpp:7653`_

#### `COMMANDBAR_REMOVE_BUTTON_OBJECTTYPE` `(COMMAND_BUTTON, OBJECT_TYPE)` _id 307_

doRemoveCommandBarButton removes the named CommandButton from every present and future instance of the OBJECT_TYPE.

_impl: `ScriptActions.cpp:6415` · dispatch: `ScriptActions.cpp:7649`_

#### `DISABLE_BORDER_SHROUD` `()` _id 317_

doDisableBorderShroud removes the off-map shroud border (used in cinematics with oversized terrain).

_impl: `ScriptActions.cpp:3291` · dispatch: `ScriptActions.cpp:7039`_

#### `DISABLE_INPUT` `()` _id 94_

doDisableInput sets a flag blocking mouse and keyboard input.


**Gotchas:**
- Used heavily in cinematics; pair with ENABLE_INPUT or the player will be locked out.

_impl: `ScriptActions.cpp:3263` · dispatch: `ScriptActions.cpp:7033`_

#### `DISABLE_SCORING` `()` _id 314_

doDisableScoring turns off tracking.

_impl: `ScriptActions.cpp:2893` · dispatch: `ScriptActions.cpp:6957`_

#### `DISABLE_SPECIAL_POWER_DISPLAY` `()` _id 156_

doDisableSpecialPowerDisplay hides the global special-power countdown HUD.

_impl: `ScriptActions.cpp:3996` · dispatch: `ScriptActions.cpp:7144`_

#### `DISPLAY_CINEMATIC_TEXT` `(LOCALIZED_TEXT, FONT_NAME, INT)` _id 215_

doDisplayCinematicText displays text in the bottom letterbox area with the given font for N seconds.


**Gotchas:**
- Used during cinematics; needs CAMERA_LETTERBOX_BEGIN to look right.

_impl: `ScriptActions.cpp:2612` · dispatch: `ScriptActions.cpp:6887`_

#### `DISPLAY_TEXT` `(LOCALIZED_TEXT)` _id 76_

doDisplayText shows a localized string in the chat/message log area.

_impl: `ScriptActions.cpp:2596` · dispatch: `ScriptActions.cpp:6884`_

#### `ENABLE_BORDER_SHROUD` `()` _id 318_

doEnableBorderShroud restores the off-map shroud border (the default).

_impl: `ScriptActions.cpp:3291` · dispatch: `ScriptActions.cpp:7042`_

#### `ENABLE_INPUT` `()` _id 95_

doEnableInput restores user input.

_impl: `ScriptActions.cpp:3282` · dispatch: `ScriptActions.cpp:7036`_

#### `ENABLE_SCORING` `()` _id 313_

doEnableScoring turns on tracking of kills/units destroyed for the score screen.

_impl: `ScriptActions.cpp:2893` · dispatch: `ScriptActions.cpp:6954`_

#### `ENABLE_SPECIAL_POWER_DISPLAY` `()` _id 157_

doEnableSpecialPowerDisplay shows the global special-power countdown HUD.

_impl: `ScriptActions.cpp:4004` · dispatch: `ScriptActions.cpp:7148`_

#### `HIDE_COUNTDOWN_TIMER` `(COUNTER)` _id 161_

doHideCountdownTimer removes the named timer's UI.

_impl: `ScriptActions.cpp:4133` · dispatch: `ScriptActions.cpp:7194`_

#### `HIDE_COUNTER` `(COUNTER)` _id 237_

doHideCounter removes the named counter's UI.

_impl: `ScriptActions.cpp:4117` · dispatch: `ScriptActions.cpp:7202`_

#### `INGAME_POPUP_MESSAGE` `(LOCALIZED_TEXT, INT, INT, INT, BOOLEAN)` _id 223_

doInGamePopupMessage opens a modal popup at the given screen percentage size; pauses game if param4 is true.

_impl: `ScriptActions.cpp:2604` · dispatch: `ScriptActions.cpp:6900`_

#### `MAP_REVEAL_ALL` `(SIDE)` _id 102_

doMapRevealAll uncovers the entire map for the named side, but the reveal can be re-shrouded with normal fog rules.

_impl: `ScriptActions.cpp:3123` · dispatch: `ScriptActions.cpp:7006`_

#### `MAP_REVEAL_ALL_PERM` `(SIDE)` _id 229_

doMapRevealAllPermanent reveals the entire map for the side and prevents re-shrouding.


**Gotchas:**
- Stacks are tracked via per-side permanence counters; pair with MAP_REVEAL_ALL_UNDO_PERM.

_impl: `ScriptActions.cpp:3147` · dispatch: `ScriptActions.cpp:7009`_

#### `MAP_REVEAL_ALL_UNDO_PERM` `(SIDE)` _id 230_

doMapRevealAllUndoPermanent decrements the permanence stack; if called without a matching MAP_REVEAL_ALL_PERM, fog will become inconsistent.


**Gotchas:**
- UI string warns: 'will mess things up badly if called when there has been no permanent reveal.'

_impl: `ScriptActions.cpp:3147` · dispatch: `ScriptActions.cpp:7012`_

#### `MAP_REVEAL_AT_WAYPOINT` `(WAYPOINT, REAL, SIDE)` _id 90_

doRevealMapAtWaypoint clears shroud in a circular radius around the named waypoint for the given side.

_impl: `ScriptActions.cpp:3073` · dispatch: `ScriptActions.cpp:7000`_

#### `MAP_REVEAL_PERMANENTLY_AT_WAYPOINT` `(WAYPOINT, REAL, SIDE, REVEALNAME)` _id 289_

doRevealMapAtWaypointPermanent reveals a radius around a waypoint for the side and tags the reveal with a name; pair with MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT.

_impl: `ScriptActions.cpp:6153` · dispatch: `ScriptActions.cpp:7573`_

#### `MAP_SHROUD_ALL` `(SIDE)` _id 146_

doShroudMapForPlayer shrouds the entire map for the side.

_impl: `ScriptActions.cpp:3177` · dispatch: `ScriptActions.cpp:7015`_

#### `MAP_SHROUD_AT_WAYPOINT` `(WAYPOINT, REAL, SIDE)` _id 145_

doShroudMapAtWaypoint re-shrouds the map in a radius around the waypoint for the given side.

_impl: `ScriptActions.cpp:3098` · dispatch: `ScriptActions.cpp:7003`_

#### `MAP_SWITCH_BORDER` `(BOUNDARY)` _id 201_

doBorderSwitch swaps the active map border (multiple boundaries can be defined).

_impl: `ScriptActions.cpp:5018` · dispatch: `ScriptActions.cpp:7388`_

#### `MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT` `(REVEALNAME)` _id 290_

doUndoRevealMapAtWaypointPermanent undoes the named reveal.

_impl: `ScriptActions.cpp:6160` · dispatch: `ScriptActions.cpp:7576`_

#### `RADAR_CREATE_EVENT` `(COORD3D, RADAR_EVENT_TYPE)` _id 87_

doRadarCreateEvent creates a radar ping at the given world coord with the given event type.

_impl: `ScriptActions.cpp:2916` · dispatch: `ScriptActions.cpp:6963`_

#### `RADAR_DISABLE` `()` _id 88_

doRadarDisable hides the radar (until enabled).

_impl: `ScriptActions.cpp:2964` · dispatch: `ScriptActions.cpp:6976`_

#### `RADAR_ENABLE` `()` _id 89_

doRadarEnable restores the radar.

_impl: `ScriptActions.cpp:2972` · dispatch: `ScriptActions.cpp:6979`_

#### `RADAR_FORCE_ENABLE` `()` _id 208_

doRadarForceEnable forces radar on regardless of player tech (overrides RADAR_DISABLE).

_impl: `ScriptActions.cpp:5124` · dispatch: `ScriptActions.cpp:7402`_

#### `RADAR_REVERT_TO_NORMAL` `()` _id 209_

doRadarRevertNormal lets radar return to normal player-tech-driven behavior.

_impl: `ScriptActions.cpp:5132` · dispatch: `ScriptActions.cpp:7406`_

#### `REFRESH_RADAR` `()` _id 170_

doRadarRefresh forces the radar to recompute terrain bitmap.

_impl: `ScriptActions.cpp:4576` · dispatch: `ScriptActions.cpp:7242`_

#### `SHOW_MILITARY_CAPTION` `(TEXT_STRING, INT)` _id 139_

doShowMilitaryCaption displays a typewriter-style military briefing caption for N milliseconds.

_impl: `ScriptActions.cpp:3917` · dispatch: `ScriptActions.cpp:7122`_

#### `SHOW_WEATHER` `(BOOLEAN)` _id 342_

doShowWeather toggles the map's defined weather effects on/off.

_impl: `ScriptActions.cpp:3893` · dispatch: `ScriptActions.cpp:7099`_

### Cinematic / fades / particles / weather / world

#### `DRAW_SKYBOX_BEGIN` `()` _id 127_

doDrawSkyboxBegin enables a sky background for cinematic camera angles.

_impl: `ScriptActions.cpp:3877` · dispatch: `ScriptActions.cpp:7093`_

#### `DRAW_SKYBOX_END` `()` _id 128_

doDrawSkyboxEnd disables the sky background.

_impl: `ScriptActions.cpp:3877` · dispatch: `ScriptActions.cpp:7096`_

#### `FREEZE_TIME` `()` _id 137_

doFreezeTime pauses the simulation timestep (UI/cinematic still runs).

_impl: `ScriptActions.cpp:3901` · dispatch: `ScriptActions.cpp:7116`_

#### `IDLE_ALL_UNITS` `()` _id 246_

doIdleAllUnits issues idle to every unit on every team for every player.

_impl: `ScriptActions.cpp:3302` · dispatch: `ScriptActions.cpp:7027`_

#### `OVERSIZE_TERRAIN` `(INT)` _id 120_

doOversizeTheTerrain extends rendered terrain N tiles past the playable border, useful for cinematics; 0 resets.

_impl: `ScriptActions.cpp:833` · dispatch: `ScriptActions.cpp:6641`_

#### `RESET_INFANTRY_LIGHTING_OVERRIDE` `()` _id 325_

doSetInfantryLightingOverride(-1.0f) reverts to GameData.ini defaults.

_impl: `ScriptActions.cpp:201` · dispatch: `ScriptActions.cpp:6701`_

#### `SET_INFANTRY_LIGHTING_OVERRIDE` `(REAL)` _id 324_

doSetInfantryLightingOverride sets a global multiplier for infantry diffuse lighting (used in close-up cinematics).

_impl: `ScriptActions.cpp:201` · dispatch: `ScriptActions.cpp:6698`_

#### `SET_TREE_SWAY` `(ANGLE, ANGLE, ANGLE, INT, REAL)` _id 100_

ScriptEngine::setSway updates the global tree-sway parameters (direction, magnitudes, period frames, randomness).

_impl: `ScriptEngine.cpp:6406` · dispatch: `ScriptEngine.cpp:7635`_

#### `UNFREEZE_TIME` `()` _id 138_

doUnfreezeTime resumes the simulation.

_impl: `ScriptActions.cpp:3909` · dispatch: `ScriptActions.cpp:7119`_

#### `WATER_CHANGE_HEIGHT` `(TRIGGER_AREA, REAL)` _id 197_

doWaterChangeHeight instantly sets water altitude inside the trigger area.

_impl: `ScriptActions.cpp:4993` · dispatch: `ScriptActions.cpp:7379`_

#### `WATER_CHANGE_HEIGHT_OVER_TIME` `(TRIGGER_AREA, REAL, REAL, REAL)` _id 200_

doWaterChangeHeightOverTime ramps water altitude over time and applies damage rate to objects in the trigger area.

_impl: `ScriptActions.cpp:5006` · dispatch: `ScriptActions.cpp:7383`_

### Game logic / victory / defeat

#### `DEFEAT` `()` _id 4_

Calls doDefeat(); registers a defeat for the local player and ends the match.


**Gotchas:**
- Two templates registered; the multiplayer one wins.

_impl: `ScriptActions.cpp:234` · dispatch: `ScriptActions.cpp:6710`_

#### `LOCALDEFEAT` `()` _id 295_

doLocalDefeat shows the 'Game Over' window for the local player only (other players continue in multiplayer).

_impl: `ScriptActions.cpp:258` · dispatch: `ScriptActions.cpp:6713`_

#### `QUICKVICTORY` `()` _id 323_

doQuickVictory ends the map in victory immediately without the usual victory screen flow.

_impl: `ScriptActions.cpp:188` · dispatch: `ScriptActions.cpp:6704`_

#### `VICTORY` `()` _id 3_

Calls doVictory()/registers a victory event for the local player; ends the match in victory.


**Gotchas:**
- Two templates registered ('User_/ Announce win' and 'Multiplayer_/ Announce victory.'); the second one wins, so this is multiplayer-style victory ending the game with the 'Victorious' window.

_impl: `ScriptActions.cpp:210` · dispatch: `ScriptActions.cpp:6707`_

### Engine / options / runtime

#### `OPTIONS_SET_DRAWICON_UI_MODE` `(BOOLEAN)` _id 296_

doSetDrawIconUIMode enables/disables drawing of all emoticons.


**Gotchas:**
- Local-only client setting.

_impl: `ScriptActions.cpp:6179` · dispatch: `ScriptActions.cpp:7585`_

#### `OPTIONS_SET_OCCLUSION_MODE` `(BOOLEAN)` _id 294_

doSetOcclusionMode toggles the 'see-through buildings' visualization for the local client.


**Gotchas:**
- Local-only setting; persists into the user's options.

_impl: `ScriptActions.cpp:6173` · dispatch: `ScriptActions.cpp:7582`_

#### `OPTIONS_SET_PARTICLE_CAP_MODE` `(BOOLEAN)` _id 297_

doSetDynamicLODMode enables/disables the particle cap.


**Gotchas:**
- Local-only client setting.

_impl: `ScriptActions.cpp:6185` · dispatch: `ScriptActions.cpp:7613`_

#### `SET_BASE_CONSTRUCTION_SPEED` `(SIDE, INT)` _id 44_

doSetBaseConstructionSpeed sets the AI player's delay (in seconds) between attempts to build the next team.

_dispatch: `ScriptActions.cpp:6743`_

#### `SET_FPS_LIMIT` `(INT)` _id 143_

doSetFPSLimit caps the game's max FPS; 0 reverts to the engine default.

_dispatch: `ScriptActions.cpp:7131`_

#### `SET_STOPPING_DISTANCE` `(TEAM, REAL)` _id 141_

doSetStoppingDistance sets every team member's locomotor stopping distance.

_impl: `ScriptActions.cpp:3938` · dispatch: `ScriptActions.cpp:7128`_

#### `SET_TRAIN_HELD` `(UNIT, BOOLEAN)` _id 333_

doNamedSetTrainHeld pins/unpins a train at its current station (TRUE = stay, FALSE = depart).

_impl: `ScriptActions.cpp:6523` · dispatch: `ScriptActions.cpp:7693`_

#### `SET_VISUAL_SPEED_MULTIPLIER` `(INT)` _id 22_

TheTacticalView->setTimeMultiplier(N) drops or replays frames so visual playback runs at N times normal speed.


**Gotchas:**
- Affects rendering cadence only; the simulation tick is unchanged. Marked '{Compatibility}' in the UI.

_dispatch: `ScriptActions.cpp:6686`_
