#!/usr/bin/env python3
"""
Read the three _catalog_*.md intermediates and produce two final docs:

  scb-language.md     — human-friendly reference
  scb-language-llm.md — dense YAML-preserving reference for LLM consumption

Both docs share the same source data; only the formatting differs.
"""

from __future__ import annotations

import re
import sys
import yaml
from pathlib import Path

DOCS = Path(__file__).resolve().parent
CATALOG_CONDITIONS = DOCS / "_catalog_conditions.md"
CATALOG_ACTIONS = DOCS / "_catalog_actions.md"
CATALOG_META = DOCS / "_catalog_meta.md"

OUT_HUMAN = DOCS / "scb-language.md"
OUT_LLM = DOCS / "scb-language-llm.md"


# ----------------------------------------------------------------------
# Catalog loading
# ----------------------------------------------------------------------
YAML_BLOCK = re.compile(r"```yaml\s*\n(.*?)\n```", re.DOTALL)


def load_yaml_block(path: Path) -> list:
    """Parse a catalog file's YAML body. Accepts:
    - a single fenced ```yaml ... ``` block whose body is a list, or
    - an unfenced YAML body with a top-level mapping containing a single list value
      (e.g. `actions:` or `conditions:`).
    """
    text = path.read_text()
    m = YAML_BLOCK.search(text)
    if m:
        data = yaml.safe_load(m.group(1))
    else:
        # Strip the leading markdown header line(s) and parse the rest as YAML.
        body_lines = []
        in_body = False
        for line in text.splitlines():
            if not in_body:
                if line.startswith("# ") or not line.strip():
                    continue
                in_body = True
            body_lines.append(line)
        data = yaml.safe_load("\n".join(body_lines))
    if isinstance(data, list):
        return data
    if isinstance(data, dict):
        # Unwrap a single-key wrapper like {actions: [...]}.
        for v in data.values():
            if isinstance(v, list):
                return v
    sys.exit(f"could not extract list-of-entries from {path}")


_FIELD_LINE = re.compile(
    r"^(?P<indent>\s+)(?P<key>\w+):\s+(?P<val>(?![|>\[\{])\S.*)$"
)


def _force_quote_yaml(text: str) -> str:
    """Quote scalar values whose unquoted form trips PyYAML.

    Operates per line: lines that look like `  key: <plain scalar>` get the value
    rewritten to single-quoted form when the value contains characters that
    would otherwise turn a plain scalar into something exotic (parens, commas,
    embedded colons, leading-or-trailing whitespace, etc.). Block scalars
    (`|`, `>`, `[`, `{`, already-quoted) are left alone.
    """
    out = []
    for raw in text.splitlines():
        m = _FIELD_LINE.match(raw)
        if not m:
            out.append(raw)
            continue
        val = m.group("val").rstrip()
        # If the value already parses cleanly as YAML on its own, leave it.
        try:
            yaml.safe_load(val)
            out.append(raw)
            continue
        except Exception:
            pass
        # Single-quote the value, escaping embedded single quotes.
        val_q = val.replace("'", "''")
        out.append(f"{m.group('indent')}{m.group('key')}: '{val_q}'")
    return "\n".join(out) + "\n"


def load_meta_sections(path: Path) -> dict:
    """The meta catalog is one file with multiple yaml blocks (one per section).
    Return a dict keyed by '## <section header>' text."""
    text = path.read_text()
    sections: dict[str, list] = {}
    cur_header = None
    for line in text.splitlines(keepends=True):
        if line.startswith("## "):
            cur_header = line[3:].strip()
            sections.setdefault(cur_header, [])
        elif cur_header is not None:
            sections[cur_header] = sections.get(cur_header, []) + [line]
    parsed: dict[str, list] = {}
    for header, body_lines in sections.items():
        body = "".join(body_lines)
        m = YAML_BLOCK.search(body)
        if not m:
            continue
        try:
            data = yaml.safe_load(m.group(1))
        except yaml.YAMLError:
            data = yaml.safe_load(_force_quote_yaml(m.group(1)))
        if isinstance(data, list):
            parsed[header] = data
    return parsed


# ----------------------------------------------------------------------
# Categorization (prefix-based, first match wins)
# ----------------------------------------------------------------------
COND_BUCKETS: list[tuple[str, str]] = [
    ("Trivial / always", r"^(CONDITION_TRUE|CONDITION_FALSE)$"),
    ("Obsolete / no-op", r"^(OBSOLETE_SCRIPT|DEFUNCT_)"),
    ("Counters, flags, timers", r"^(COUNTER|FLAG|TIMER_EXPIRED)$"),
    ("Audio / video / speech / music", r"^(MUSIC_TRACK_HAS_COMPLETED|VIDEO_HAS_COMPLETED|SPEECH_HAS_COMPLETED|HAS_FINISHED_AUDIO|HAS_FINISHED_SPEECH|HAS_FINISHED_VIDEO|VIDEO|VIEW)$"),
    ("Camera / cinematic", r"^(CAMERA_MOVEMENT_FINISHED)"),
    ("Player resources / power", r"^PLAYER_(HAS_CREDITS|HAS_POWER|HAS_NO_POWER|POWER_|EXCESS_POWER)"),
    ("Player units / structures", r"^(PLAYER_HAS_OBJECT|PLAYER_HAS_COMPARISON|PLAYER_HAS_N|PLAYER_LOST_OBJECT|BUILT_BY_PLAYER|PLAYER_BUILT_|PLAYER_ALL_DESTROYED|PLAYER_DESTROYED|PLAYER_HAS_LOST|PLAYER_HAS_UNITS|PLAYER_ALL_BUILDFACILITIES|BUILDING_ENTERED_BY_PLAYER)"),
    ("Player science / upgrades", r"^(PLAYER_ACQUIRED_SCIENCE|PLAYER_BUILT_UPGRADE|PLAYER_HAS_SCIENCEPURCHASEPOINTS|PLAYER_CAN_PURCHASE_SCIENCE|PLAYER_SCIENCE_AVAILABILITY|PLAYER_HAS_UPGRADE)"),
    ("Player special powers", r"^(PLAYER_TRIGGERED_SPECIAL_POWER|PLAYER_COMPLETED_SPECIAL_POWER|PLAYER_MIDWAY_SPECIAL_POWER|PLAYER_PRECLICKED|PLAYER_SPECIAL_POWER|PLAYER_HAS_PURCHASED)"),
    ("Player identity / mode", r"^PLAYER_IS_"),
    ("Skirmish-specific", r"^SKIRMISH_"),
    ("Team unit / state", r"^(TEAM_HAS_UNITS|TEAM_DESTROYED|TEAM_SOME_HAVE_OBJECT|TEAM_STATE_IS|TEAM_ALL_HAVE|TEAM_ALL_HAS_OBJECT_STATUS|TEAM_OWNED_BY_PLAYER|TEAM_CREATED|TEAM_DISCOVERED|TEAM_REACHED_WAYPOINTS_END|TEAM_COMPLETED_SEQUENTIAL_EXECUTION|TEAM_ATTACKED_BY)"),
    ("Team location", r"^TEAM_(INSIDE_AREA|OUTSIDE_AREA|ENTERED_AREA|EXITED_AREA)"),
    ("Team / unit health & damage", r"^(UNIT_HEALTH|TEAM_DAMAGED|TEAM_RECEIVED_DAMAGE|UNIT_HAS_OBJECT_STATUS|UNIT_EMPTIED|UNIT_COMPLETED_SEQUENTIAL_EXECUTION)"),
    ("Sight / detection", r"^(ENEMY_SIGHTED|TYPE_SIGHTED)"),
    ("Named unit / building", r"^NAMED_"),
    ("Bridges / supply / world events", r"^(BRIDGE_|SUPPLY_SOURCE_)"),
    ("Map / world / area", r"^(MAP_REVEALED|UNIT_IN_AREA|MISSION|REACH_LOCATION|START_POSITION_IS)"),
    ("Multiplayer / victory", r"^MULTIPLAYER_"),
    ("Misc", r".*"),
]

ACTION_BUCKETS: list[tuple[str, str]] = [
    ("Trivial / NO_OP / debug", r"^(NO_OP|DEBUG_|CRC_|EVAL)"),
    ("Scripts / control flow", r"^(CALL_SUBROUTINE|ENABLE_SCRIPT|DISABLE_SCRIPT|EXECUTE_SCRIPT|RUN_SCRIPT_FOR|TEAM_EXECUTE_SEQUENTIAL_SCRIPT|TEAM_STOP_SEQUENTIAL_SCRIPT|UNIT_EXECUTE_SEQUENTIAL_SCRIPT|UNIT_STOP_SEQUENTIAL_SCRIPT|SCRIPTING_OVERRIDE)"),
    ("Timers / counters / flags", r"^(SET_TIMER|SET_RANDOM(_MSEC)?_TIMER|SET_MILLISECOND_TIMER|STOP_TIMER|RESTART_TIMER|SET_FLAG|SET_COUNTER|INCREMENT_COUNTER|DECREMENT_COUNTER|TIMER_|ADD_TO_MSEC_TIMER|SUB_FROM_MSEC_TIMER|DISPLAY_COUNTDOWN_TIMER|DISPLAY_COUNTER|ENABLE_COUNTDOWN_TIMER|DISABLE_COUNTDOWN_TIMER)"),
    ("Player money / supply", r"^(PLAYER_GIVE_MONEY|PLAYER_TAKE_MONEY|PLAYER_SET_MONEY|PLAYER_SELL|SUPPLY_|RESUME_SUPPLY_TRUCKING|WAREHOUSE_)"),
    ("Player upgrades / science / tech", r"^(PLAYER_GRANT_UPGRADE|PLAYER_REMOVE_UPGRADE|PLAYER_ADD_SCIENCE|PLAYER_GRANT_SCIENCE|PLAYER_PURCHASE_SCIENCE|PLAYER_ADD_SKILLPOINTS|PLAYER_DECREMENT|PLAYER_ENABLE_UNIT|PLAYER_ENABLE_BASE|PLAYER_DISABLE_UNIT|PLAYER_DISABLE_BASE|PLAYER_SCIENCE|PLAYER_SELECT_SKILLSET|PLAYER_ADD_RANKLEVEL|PLAYER_SET_RANKLEVEL|PLAYER_AFFECT_RECEIVING_EXPERIENCE|TECHTREE_)"),
    ("Player factories / production / state", r"^(PLAYER_ENABLE_FACTORIES|PLAYER_DISABLE_FACTORIES|PLAYER_GARRISON_ALL_BUILDINGS|PLAYER_EXIT_ALL_BUILDINGS|PLAYER_KILL|PLAYER_BUILD|PLAYER_REPAIR|PLAYER_AUTO|PLAYER_HUNT|PLAYER_DEFEAT|PLAYER_TRANSFER|PLAYER_CHEAP|PLAYER_RELATION|PLAYER_RELATES_PLAYER|PLAYER_(WIN|LOSE)|PLAYER_SET_OVERRIDE_RELATION|PLAYER_REMOVE_OVERRIDE_RELATION|PLAYER_EXCLUDE_FROM_SCORE_SCREEN|PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS)"),
    ("AI player", r"^(AI_PLAYER|AI_BUILD)"),
    ("Skirmish-specific", r"^SKIRMISH_"),
    ("Team production / queueing", r"^(BUILD_TEAM|RECRUIT_TEAM|TEAM_AVAILABLE_FOR_RECRUITMENT|TEAM_DECREASE_PRIORITY|TEAM_INCREASE_PRIORITY)"),
    ("Team behavior — attack & hunt", r"^(TEAM_HUNT|TEAM_ATTACK|TEAM_FOLLOW|TEAM_USE_COMMANDBUTTON_ABILITY|TEAM_PARTIAL_USE|TEAM_ALL_USE|TEAM_HUNT_WITH|TEAM_PANIC)"),
    ("Team behavior — move & path", r"^(TEAM_MOVE_|TEAM_FOLLOW_WAYPOINTS|TEAM_PATROL|TEAM_GUARD|TEAM_WANDER|TEAM_FACE_|MOVE_TEAM_TO|TEAM_ENTER_NAMED|TEAM_WAIT_FOR_NOT_CONTAINED)"),
    ("Team behavior — state & control", r"^(TEAM_SET_STATE|TEAM_SET_ATTITUDE|TEAM_SET_OVERRIDE|TEAM_STOP|TEAM_EXIT_ALL|TEAM_MERGE|TEAM_GARRISON|TEAM_CAPTURE|TEAM_LOAD_TRANSPORTS|TEAM_LIBERATE|TEAM_GATHER|TEAM_DELETE|TEAM_TRANSFER|TEAM_SET_OWNER|TEAM_SET_AGGRESSIVENESS|TEAM_SET_REPULSOR|TEAM_SET_STEALTH_ENABLED|TEAM_SET_BOOBYTRAPPED|TEAM_SET_UNMANNED_STATUS|TEAM_REMOVE_(ALL_)?OVERRIDE_RELATION|TEAM_KILL|TEAM_AFFECT_OBJECT_PANEL_FLAGS|TEAM_COLLECT_NEARBY|TEAM_IDLE|TEAM_SPIN_FOR|TEAM_FLASH|TEAM_SET_EMOTICON|TEAM_CREATE_RADAR_EVENT)"),
    ("Attack priorities", r"^(SET_ATTACK_PRIORITY_THING|SET_ATTACK_PRIORITY_KIND_OF|SET_DEFAULT_ATTACK_PRIORITY|TEAM_APPLY_ATTACK_PRIORITY_SET|CHOOSE_VICTIM)"),
    ("Object spawn / kill / damage", r"^(NAMED_KILL|NAMED_SPAWN|NAMED_DAMAGE|UNIT_KILL|UNIT_SPAWN|CREATE_OBJECT|CREATE_REINFORCEMENT|CREATE_NAMED_ON_TEAM|CREATE_UNNAMED_ON_TEAM|SPAWN_|DAMAGE_MEMBERS_OF_TEAM|DELETE_ALL_UNMANNED|UNIT_DESTROY_ALL_CONTAINED)"),
    ("Object behavior — single (NAMED_*)", r"^(NAMED_SET|NAMED_FOLLOW|NAMED_HUNT|NAMED_ATTACK|NAMED_GARRISON|NAMED_CAPTURE|NAMED_FIRE|NAMED_USE_|NAMED_GUARD|NAMED_MOVE|NAMED_DELETE|NAMED_FACE|NAMED_OVERRIDE|NAMED_APPLY|NAMED_DISCONNECT|NAMED_DISARM|NAMED_DESTROY|NAMED_ENTER_NAMED|NAMED_EXIT_|NAMED_FLASH|NAMED_RECEIVE_UPGRADE|NAMED_TRANSFER_OWNERSHIP|NAMED_CUSTOM_COLOR|NAMED_HIDE_SPECIAL_POWER|NAMED_SHOW_SPECIAL_POWER|NAMED_(START|STOP|ADD)_SPECIAL_POWER_COUNTDOWN|NAMED_STOP|MOVE_NAMED_UNIT_TO|EXIT_SPECIFIC_BUILDING)"),
    ("Object behavior — UNIT_* / OBJECT_*", r"^(UNIT_(SET|MOVE|GUARD|IDLE|AFFECT|FIRE|USE|FACE)|OBJECT_(ALLOW|CREATE_RADAR_EVENT|FORCE_SELECT))"),
    ("Object lists / type lists", r"^(OBJECTLIST_|OBJECT_LIST_|OBJECT_TYPE_LIST)"),
    ("Camera / view", r"^(CAMERA_|MOVE_CAMERA|ZOOM_CAMERA|ROTATE_CAMERA|PITCH_CAMERA|RESET_CAMERA|FOLLOW_CAMERA|SETUP_CAMERA|VIEW|RESIZE_VIEW|SHAKE|SCREEN_SHAKE|SET_CAVE_INDEX)"),
    ("Audio — music / sound / speech / dialog", r"^(MUSIC|SOUND|PLAY_(MOVIE|SOUND)|MOVIE|DIALOG|SPEECH|EVA_|EMOTICON|RADIO_RANT|VOX_|SOUND_PLAY|RESUME_MUSIC|RESUME_SOUND|RESUME_BACKGROUND_SOUNDS|SUSPEND_BACKGROUND_SOUNDS|AUDIO_|DISABLE_OBJECT_SOUND|ENABLE_OBJECT_SOUND)"),
    ("UI / HUD / radar / display / shroud", r"^(UI_|RADAR_|MAP_|HUD_|HEADLINE|SHOW_|HIDE_|FLAG_OBJECT|MENU|MISSION_|HEALPACK|REVEAL_MAP|SHROUD|UNSHROUD|SET_RANK|SCORE|TUTORIAL|MISSILE_LOCKED|TEXT_DEBUG|DISPLAY_TEXT|DISPLAY_CINEMATIC_TEXT|DISABLE_INPUT|ENABLE_INPUT|DISABLE_BORDER_SHROUD|ENABLE_BORDER_SHROUD|DISABLE_SCORING|ENABLE_SCORING|DISABLE_SPECIAL_POWER_DISPLAY|ENABLE_SPECIAL_POWER_DISPLAY|REFRESH_RADAR|INGAME_POPUP_MESSAGE|CAMEO_FLASH|COMMANDBAR_)"),
    ("Cinematic / fades / particles / weather / world", r"^(WEATHER|TINT|FADE|FLASH|GENERATE_PARTICLE|CINEMATIC|FREEZE_TIME|UNFREEZE_TIME|LETTER_BOX|END_LETTERBOX|GENERATE|DRAW_SKYBOX|RESET_INFANTRY_LIGHTING|SET_INFANTRY_LIGHTING|WATER_|OVERSIZE_TERRAIN|SET_TREE_SWAY|IDLE_ALL_UNITS)"),
    ("Game logic / victory / defeat", r"^(VICTORY|DEFEAT|END_GAME|QUIT|MULTIPLAYER|GAME_|LOCALDEFEAT|QUICKVICTORY)"),
    ("Engine / options / runtime", r"^(SET_FPS_LIMIT|SET_VISUAL_SPEED_MULTIPLIER|SET_BASE_CONSTRUCTION_SPEED|SET_TRAIN_HELD|SET_STOPPING_DISTANCE|OPTIONS_SET)"),
    ("Misc", r".*"),
]


def categorize(entries: list[dict], buckets: list[tuple[str, str]]) -> dict[str, list[dict]]:
    out: dict[str, list[dict]] = {label: [] for label, _ in buckets}
    for e in entries:
        name = e.get("name", "")
        for label, pat in buckets:
            if re.match(pat, name):
                out[label].append(e)
                break
    for label in list(out):
        out[label].sort(key=lambda x: x.get("name", ""))
    return out


# ----------------------------------------------------------------------
# Rendering — human doc
# ----------------------------------------------------------------------
def fmt_params(entry: dict) -> str:
    params = entry.get("params") or []
    if not params:
        return "()"
    return "(" + ", ".join(params) + ")"


def fmt_human_entry(e: dict) -> list[str]:
    lines: list[str] = []
    name = e.get("name", "?")
    eid = e.get("id", "?")
    sig = fmt_params(e)
    flags = []
    if e.get("untested_label"):
        flags.append("UI marked untested")
    if e.get("obsolete"):
        flags.append("OBSOLETE / no engine handler")
    flag_str = f" — {' · '.join(flags)}" if flags else ""
    lines.append(f"#### `{name}` `{sig}` _id {eid}_{flag_str}\n")
    behavior = (e.get("behavior") or "").rstrip()
    if behavior:
        lines.append(behavior + "\n")
    gotchas = e.get("gotchas") or []
    if gotchas:
        lines.append("")
        lines.append("**Gotchas:**")
        for g in gotchas:
            lines.append(f"- {g}")
        lines.append("")
    src = e.get("source")
    disp = e.get("dispatch")
    refs = []
    if src:
        refs.append(f"impl: `{src}`")
    if disp and disp != src:
        refs.append(f"dispatch: `{disp}`")
    if refs:
        lines.append("_" + " · ".join(refs) + "_\n")
    return lines


def render_human_section(title: str, intro: str, buckets: dict[str, list[dict]]) -> list[str]:
    out: list[str] = [f"## {title}\n"]
    if intro:
        out.append(intro.rstrip() + "\n")
    for bucket_label, entries in buckets.items():
        if not entries:
            continue
        out.append(f"### {bucket_label}\n")
        for e in entries:
            out.extend(fmt_human_entry(e))
    return out


def render_meta_section_human(title: str, entries: list[dict], key_field: str, intro: str) -> list[str]:
    out = [f"## {title}\n"]
    if intro:
        out.append(intro.rstrip() + "\n")
    for e in entries:
        key = e.get(key_field) or e.get("name") or e.get("token") or e.get("chunk") or "?"
        eid = e.get("id")
        head = f"### `{key}`"
        if eid is not None:
            head += f" _id {eid}_"
        out.append(head + "\n")
        # Render every field (other than the key itself) as labeled lines.
        for field, value in e.items():
            if field == key_field:
                continue
            if value is None or value == "" or value == [] or value == False:
                continue
            if isinstance(value, list):
                if all(isinstance(v, str) for v in value):
                    out.append(f"- **{field}:** {', '.join(value)}")
                else:
                    out.append(f"- **{field}:**")
                    for v in value:
                        out.append(f"  - {v}")
            else:
                v = str(value).rstrip()
                if "\n" in v:
                    out.append(f"- **{field}:**")
                    for line in v.splitlines():
                        out.append(f"  > {line}")
                else:
                    out.append(f"- **{field}:** {v}")
        out.append("")
    return out


HUMAN_PREAMBLE = """\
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

"""


LLM_PREAMBLE = """\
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

"""


# ----------------------------------------------------------------------
# Rendering — LLM doc
# ----------------------------------------------------------------------
def yaml_dump_block(entries: list[dict]) -> str:
    return "```yaml\n" + yaml.safe_dump(entries, sort_keys=False, default_flow_style=False, allow_unicode=True, width=100) + "```\n"


def render_llm_section(title: str, intro: str, buckets: dict[str, list[dict]]) -> list[str]:
    out: list[str] = [f"## {title}\n"]
    if intro:
        out.append(intro.rstrip() + "\n")
    for label, entries in buckets.items():
        if not entries:
            continue
        out.append(f"### {label}\n")
        out.append(yaml_dump_block(entries))
    return out


def render_llm_meta(title: str, entries: list[dict], intro: str) -> list[str]:
    out = [f"## {title}\n"]
    if intro:
        out.append(intro.rstrip() + "\n")
    out.append(yaml_dump_block(entries))
    return out


# ----------------------------------------------------------------------
# Main
# ----------------------------------------------------------------------
def main() -> int:
    conditions = load_yaml_block(CATALOG_CONDITIONS)
    actions = load_yaml_block(CATALOG_ACTIONS)
    meta = load_meta_sections(CATALOG_META)

    # Match meta section names; tolerate the "Section N: " prefix the agent used.
    def find_meta(name: str) -> list[dict]:
        for k, v in meta.items():
            if name.lower() in k.lower():
                return v
        return []

    params = find_meta("ParameterType")
    team_fields = find_meta("Team dict") or find_meta("Team template")
    tokens = find_meta("Special tokens")
    chunk_types = find_meta("SCB chunk")

    cond_buckets = categorize(conditions, COND_BUCKETS)
    act_buckets = categorize(actions, ACTION_BUCKETS)

    # ---- human doc ----
    human: list[str] = [HUMAN_PREAMBLE]

    human.extend(render_meta_section_human(
        "SCB chunk types", chunk_types, "chunk",
        "Each entry is the on-disk container; sub-chunks listed in body."))

    human.extend(render_meta_section_human(
        "Special tokens", tokens, "token",
        "Strings interpreted as references at evaluation time."))

    human.extend(render_meta_section_human(
        "Parameter types", params, "name",
        "Engine `ParameterType` enum. The `id` is what gets written to disk in a parameter's `paramType` field."))

    human.extend(render_meta_section_human(
        "Team template (dict) fields", team_fields, "key",
        "Keys that appear in a team's dict inside the `ScriptTeams` chunk."))

    human.extend(render_human_section("Conditions", "", cond_buckets))
    human.extend(render_human_section("Script actions", "", act_buckets))

    OUT_HUMAN.write_text("\n".join(human))

    # ---- llm doc ----
    llm: list[str] = [LLM_PREAMBLE]
    llm.extend(render_llm_meta("SCB chunk types", chunk_types, ""))
    llm.extend(render_llm_meta("Special tokens", tokens, ""))
    llm.extend(render_llm_meta("Parameter types", params, ""))
    llm.extend(render_llm_meta("Team template (dict) fields", team_fields, ""))
    llm.extend(render_llm_section("Conditions", "Grouped by category for findability; entries within a group are alphabetical.", cond_buckets))
    llm.extend(render_llm_section("Script actions", "Grouped by category; entries within a group are alphabetical.", act_buckets))

    OUT_LLM.write_text("\n".join(llm))

    print(f"wrote {OUT_HUMAN}: {OUT_HUMAN.stat().st_size} bytes")
    print(f"wrote {OUT_LLM}: {OUT_LLM.stat().st_size} bytes")

    # Diagnostic: any uncategorized fell into "Misc"; warn if that's a lot.
    misc_c = len(cond_buckets.get("Misc", []))
    misc_a = len(act_buckets.get("Misc", []))
    print(f"Misc bucket: {misc_c} conditions, {misc_a} actions")
    return 0


if __name__ == "__main__":
    sys.exit(main())
