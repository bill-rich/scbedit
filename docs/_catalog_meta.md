# Catalog: Supporting Layers of the Generals/ZH Scripting Language

Source roots referenced below are relative to:
`GeneralsMD/Code/GameEngine/`

---

## Section 1: ParameterType enum

Source of truth: `Include/GameLogic/Scripts.h:722-776`. Wire format and qualify
behavior live in `Source/GameLogic/ScriptEngine/Scripts.cpp` (`Parameter::WriteParameter`,
`Parameter::ReadParameter`, `Parameter::qualify`). The `storage` field below names the
on-disk slot the value uses; for COORD3D the wire skips int/real/string and writes
three reals instead. All other types write the same triple (int, real, string),
even when only one slot is meaningful.

```yaml
- name: INT
  id: 0
  storage: int
  semantic: |
    Plain signed integer. Used wherever a count, ID, or generic numeric is needed
    (timer counts, object counts, mission-attempt counts, etc.).
  qualify: false
  source: Scripts.h:724
  gotchas: []

- name: REAL
  id: 1
  storage: real
  semantic: |
    32-bit IEEE float. Generic real number (rates, multipliers, percentages
    expressed as 0..1, etc.).
  qualify: false
  source: Scripts.h:725
  gotchas: []

- name: SCRIPT
  id: 2
  storage: string
  semantic: |
    Name of any script (subroutine or trigger). Resolved by
    ScriptEngine::findScriptByName at use-time. Used for hooks like
    teamProductionCondition, generic team script hooks, "Run Script Sequentially",
    etc.
  qualify: true
  source: Scripts.h:726, Scripts.cpp:1807
  gotchas:
    - "Qualifier suffix is appended on skirmish-AI duplication so per-faction copies of the same script can coexist."
    - "If lookup fails after qualification, the dependent feature (e.g. team production gate) is disabled silently."

- name: TEAM
  id: 3
  storage: string
  semantic: |
    Name of a team template (TeamPrototype). Resolved via
    ScriptEngine::getTeamNamed. Special string <This Team> means the team that the
    enclosing script is running on (resolved per-call, not qualified).
  qualify: true                    # except when value == "<This Team>"
  source: Scripts.h:727, Scripts.cpp:1802
  gotchas:
    - "The literal string <This Team> is preserved across qualify; everything else gets the suffix appended."
    - "Skirmish-built teams are duplicated with a qualifier suffix per AI faction; references must match the qualified name to resolve."

- name: COUNTER
  id: 4
  storage: string
  semantic: |
    Counter name. Counters are a per-side AsciiString-keyed integer table managed
    by the script engine. The string is the lookup key; the runtime value lives in
    a separate table on the player.
  qualify: true
  source: Scripts.h:728, Scripts.cpp:1808
  gotchas:
    - "Qualified per-faction in skirmish so <faction>'s 'wave_counter' doesn't collide."

- name: FLAG
  id: 5
  storage: string
  semantic: |
    Flag name (boolean variable). Same shape as COUNTER but stores a boolean.
  qualify: true
  source: Scripts.h:729, Scripts.cpp:1809
  gotchas:
    - "Qualified per-faction in skirmish."

- name: COMPARISON
  id: 6
  storage: int
  semantic: |
    One of: LESS_THAN(0), LESS_EQUAL(1), EQUAL(2), GREATER_EQUAL(3), GREATER(4),
    NOT_EQUAL(5). Used by every condition that is a numeric compare
    (PLAYER_HAS_CREDITS, COUNTER, etc.).
  qualify: false
  source: Scripts.h:730, Scripts.h:779-786
  gotchas: []

- name: WAYPOINT
  id: 7
  storage: string
  semantic: |
    Name of a single waypoint defined on the map. Resolved against
    TerrainLogic's waypoint list.
  qualify: false
  source: Scripts.h:731
  gotchas:
    - "Special skirmish waypoint name strings ('Center', 'Flank', 'Backdoor', 'Special') are used by skirmish scripts; see Scripts.h:53-56."

- name: BOOLEAN
  id: 8
  storage: int
  semantic: |
    0 or 1. Stored in the int slot.
  qualify: false
  source: Scripts.h:732
  gotchas: []

- name: TRIGGER_AREA
  id: 9
  storage: string
  semantic: |
    Name of a polygon trigger. Resolved via TerrainLogic; skirmish-aware lookup
    via ScriptEngine::getQualifiedTriggerAreaByName handles the special tokens
    [Skirmish]MyInnerPerimeter, MyOuterPerimeter, EnemyInnerPerimeter,
    EnemyOuterPerimeter, which expand to InnerPerimeterN/OuterPerimeterN where N
    is the player's MP start index + 1.
  qualify: false
  source: Scripts.h:733, ScriptEngine.cpp:5906
  gotchas:
    - "[Skirmish]EnemyXxx tokens silently return null if no current enemy is set."

- name: TEXT_STRING
  id: 10
  storage: string
  semantic: |
    Generic free-text string. Not localized; used for debug messages, internal
    keys, etc.
  qualify: false
  source: Scripts.h:734
  gotchas: []

- name: SIDE
  id: 11
  storage: string
  semantic: |
    Reference to a player slot. Resolved by
    ScriptEngine::getPlayerFromAsciiString. Accepts literal player slot names
    (e.g. "PlyrChina", "SkirmishChinaNukeGeneral") plus the special tokens
    <This Player>, <Local Player>, <This Player's Enemy>, ThePlayer (in Generals
    Challenge contexts only). The resolved Player's mask is cached in the int
    slot of the parameter on first lookup, except for <This Player's Enemy>
    which is recomputed each call (because the AI's target enemy changes).
  qualify: true                    # qualify special-cases SIDE: see ScriptConditions
  source: ScriptConditions.cpp:170, ScriptEngine.cpp:5826, Scripts.cpp:1795
  gotchas:
    - "playerFromParam stores 0xFFFF0000 in the int slot when resolution fails; on the next call this non-zero value short-circuits getPlayerFromMask which returns null, so the failure persists silently."
    - "<This Player's Enemy> is *not* cached and is re-resolved every evaluation."
    - "Qualify behaviour: appends qualifier and tests equality against playerTemplateName; only rewrites the string if the qualified form matches the duplicating template's expected name."

- name: SOUND
  id: 12
  storage: string
  semantic: |
    Audio cue name. Looked up against the sound system at play-time.
  qualify: false
  source: Scripts.h:736
  gotchas: []

- name: SCRIPT_SUBROUTINE
  id: 13
  storage: string
  semantic: |
    Name of a subroutine script (a Script with isSubroutine=true). Resolved
    via ScriptEngine::findScriptByName; called via ExecuteSubroutineActions.
  qualify: true
  source: Scripts.h:737, Scripts.cpp:1810
  gotchas:
    - "Qualified per-faction in skirmish."
    - "Calling a non-subroutine script via this parameter is undefined / will crash assertions in debug."

- name: UNIT
  id: 14
  storage: string
  semantic: |
    Name of a specific named unit (object instance) on the map. Resolved via
    ScriptEngine::getUnitNamed. Supports the special token <This Object>.
  qualify: false
  source: Scripts.h:738
  gotchas:
    - "didUnitExist(name) tells you whether this unit ever existed; useful for distinguishing 'destroyed' from 'never spawned'."

- name: OBJECT_TYPE
  id: 15
  storage: string
  semantic: |
    Name of a ThingTemplate. ReadParameter rewrites strings starting with
    'Fundamentalist' to start with 'GLA' for backward compatibility with
    pre-release map files.
  qualify: false
  source: Scripts.h:739, Scripts.cpp:2126
  gotchas:
    - "'Fundamentalist*' rename happens at read time; saved files always use 'GLA*'."

- name: COORD3D
  id: 16
  storage: coord3d
  semantic: |
    A 3D world position (x,y,z). Wire format is *not* the standard
    int/real/string triple; it is three reals (x,y,z) in that order. Use
    getCoord3D / setCoord3D, never getInt/getString.
  qualify: false
  source: Scripts.h:740, Scripts.cpp:2090, Scripts.cpp:2112
  gotchas:
    - "If you read/write COORD3D with the int+real+string code path the file will be corrupt."

- name: ANGLE
  id: 17
  storage: real
  semantic: |
    Angle in radians. Display layer multiplies by 180/PI for UI (degrees).
  qualify: false
  source: Scripts.h:741
  gotchas: []

- name: TEAM_STATE
  id: 18
  storage: string
  semantic: |
    Name of a TeamState (string, e.g. 'IDLE', 'COMBAT'). Compared verbatim against
    Team::getState() / setState().
  qualify: false
  source: Scripts.h:742
  gotchas:
    - "States are not validated at parse-time; a typo silently never matches."

- name: RELATION
  id: 19
  storage: int
  semantic: |
    Diplomatic relation enum: REL_ENEMY=ENEMIES, REL_NEUTRAL=NEUTRAL,
    REL_FRIEND=ALLIES (values come from GameCommon.h).
  qualify: false
  source: Scripts.h:743, Scripts.h:788-792
  gotchas: []

- name: AI_MOOD
  id: 20
  storage: int
  semantic: |
    AttitudeType: ATTITUDE_SLEEP, ATTITUDE_PASSIVE, ATTITUDE_NORMAL,
    ATTITUDE_ALERT, ATTITUDE_AGGRESSIVE.
  qualify: false
  source: Scripts.h:744
  gotchas:
    - "ParseAction has a heal-old-files path that converts a stray INT in NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE to AI_MOOD on read."

- name: DIALOG
  id: 21
  storage: string
  semantic: |
    Speech / dialog cue name; resolved via TheAudio->getSpeech-like path.
  qualify: false
  source: Scripts.h:745
  gotchas: []

- name: MUSIC
  id: 22
  storage: string
  semantic: |
    Music track name; resolved via TheAudio->getTrack.
  qualify: false
  source: Scripts.h:746
  gotchas: []

- name: MOVIE
  id: 23
  storage: string
  semantic: |
    Movie / video clip name; resolved via the movie subsystem (open/load).
  qualify: false
  source: Scripts.h:747
  gotchas: []

- name: WAYPOINT_PATH
  id: 24
  storage: string
  semantic: |
    Name of a waypoint-path (waypoint label).  Followed by units/teams via the
    waypoint follower path.
  qualify: false
  source: Scripts.h:748
  gotchas: []

- name: LOCALIZED_TEXT
  id: 25
  storage: string
  semantic: |
    Key into the localization (.csf/.str) string table. The runtime looks up the
    UnicodeString via the localized text manager.
  qualify: false
  source: Scripts.h:749
  gotchas:
    - "Distinct from TEXT_STRING which is raw, non-localized."

- name: BRIDGE
  id: 26
  storage: string
  semantic: |
    Name of a bridge object (looked up via ScriptEngine::getUnitNamed). Used by
    bridge-broken / bridge-repaired conditions.
  qualify: false
  source: Scripts.h:750, ScriptConditions.cpp:264
  gotchas: []

- name: KIND_OF_PARAM
  id: 27
  storage: int                    # but transmitted via the string slot too
  semantic: |
    A KindOfType enum value. On write, the int is round-tripped through
    KindOfMaskType::getNameFromSingleBit so the string slot carries the symbolic
    name. On read, the string is looked up against the KindOf bit-name table to
    reconstruct the int.
  qualify: false
  source: Scripts.h:751, Scripts.cpp:2086, Scripts.cpp:2165
  gotchas:
    - "Read-side hard-fails (DEBUG_CRASH + throw ERROR_BUG) if the string is not in the KindOf table."
    - "Legacy names CRUSHER, CRUSHABLE, OVERLAPPABLE all silently rewrite to OBSTACLE; MISSILE rewrites to SMALL_MISSILE."

- name: ATTACK_PRIORITY_SET
  id: 28
  storage: string
  semantic: |
    Name of an attack priority set defined in INI. Looked up by the
    AttackPriorityInfo system.
  qualify: false
  source: Scripts.h:752
  gotchas: []

- name: RADAR_EVENT_TYPE
  id: 29
  storage: int
  semantic: |
    RadarEventType: RADAR_EVENT_CONSTRUCTION, _UPGRADE, _UNDER_ATTACK,
    _INFORMATION, _INFILTRATION. RADAR_EVENT_INVALID treated as bug.
  qualify: false
  source: Scripts.h:753
  gotchas: []

- name: SPECIAL_POWER
  id: 30
  storage: string
  semantic: |
    SpecialPowerTemplate name (e.g. 'SuperweaponMissileStrike'). Resolved against
    the SpecialPowerStore.
  qualify: false
  source: Scripts.h:754
  gotchas: []

- name: SCIENCE
  id: 31
  storage: string
  semantic: |
    ScienceType name (general/faction/'buzzword'). Resolved via ScienceStore.
    Used for general's promotions & faction-specific abilities.
  qualify: false
  source: Scripts.h:755
  gotchas: []

- name: UPGRADE
  id: 32
  storage: string
  semantic: |
    UpgradeTemplate name. ReadParameter rewrites three obsolete capture-building
    upgrades (Upgrade_AmericaRangerCaptureBuilding,
    Upgrade_ChinaRedguardCaptureBuilding, Upgrade_GLARebelCaptureBuilding) to
    Upgrade_InfantryCaptureBuilding for backward compat.
  qualify: false
  source: Scripts.h:756, Scripts.cpp:2141
  gotchas:
    - "Three named upgrades are silently rewritten on read."

- name: COMMANDBUTTON_ABILITY
  id: 33
  storage: int
  semantic: |
    1..12 index into the object's command set buttons. Identifies which button
    on the unit's command UI to fire.
  qualify: false
  source: Scripts.h:757
  gotchas: []

- name: BOUNDARY
  id: 34
  storage: int
  semantic: |
    Index into the map's boundary list (multi-map boundaries feature). UI shows
    the boundary's color name.
  qualify: false
  source: Scripts.h:758
  gotchas: []

- name: BUILDABLE
  id: 35
  storage: int
  semantic: |
    BuildableStatus enum (BSTATUS_YES, BSTATUS_NO, BSTATUS_ONLY_BY_AI, ...). Used
    to gate whether a particular object type is buildable.
  qualify: false
  source: Scripts.h:759
  gotchas: []

- name: SURFACES_ALLOWED
  id: 36
  storage: int
  semantic: |
    Surface mask: 1=ground, 2=air, 3=air+ground. Comment in Scripts.h above the
    Surfaces[] table.
  qualify: false
  source: Scripts.h:760, Scripts.h:90-94
  gotchas:
    - "Older scripts (CONDITION_VERSION < 2) for certain conditions had this missing; ParseConditionDataChunk auto-appends a SURFACES_ALLOWED=3 parameter."

- name: SHAKE_INTENSITY
  id: 37
  storage: int
  semantic: |
    View::CameraShakeType. Comment in Scripts.h notes this must stay in sync
    with the View enum.
  qualify: false
  source: Scripts.h:761
  gotchas: []

- name: COMMAND_BUTTON
  id: 38
  storage: string
  semantic: |
    Name of a CommandButton from INI. Used by actions that fire a specific
    button on a unit/team by name.
  qualify: false
  source: Scripts.h:762
  gotchas: []

- name: FONT_NAME
  id: 39
  storage: string
  semantic: |
    Name of a font registered with the GameWindow font system. Used by HUD/
    in-game-text actions.
  qualify: false
  source: Scripts.h:763
  gotchas: []

- name: OBJECT_STATUS
  id: 40
  storage: string                  # plus an internal ObjectStatusMaskType slot
  semantic: |
    String name of an ObjectStatus bit. ReadParameter looks the string up in the
    ObjectStatusMaskType bit-name table and stores a MAKE_OBJECT_STATUS_MASK
    in the parameter's m_objectStatus field. Use Parameter::getStatus() at
    runtime, not getString/getInt.
  qualify: false
  source: Scripts.h:764, Scripts.cpp:2152
  gotchas:
    - "If the string is not found in the table, m_objectStatus stays unset (no DEBUG_CRASH); the script will silently fail to match anything."

- name: COMMANDBUTTON_ALL_ABILITIES
  id: 41
  storage: string
  semantic: |
    Name of a command button representing 'all abilities' style multi-button
    references. (Distinct from COMMANDBUTTON_ABILITY which is a 1..12 index.)
  qualify: false
  source: Scripts.h:765
  gotchas: []

- name: SKIRMISH_WAYPOINT_PATH
  id: 42
  storage: string
  semantic: |
    Name of a predefined skirmish waypoint path (e.g. 'Center', 'Flank',
    'Backdoor', 'Special'). Resolved per-player against the player's MP start
    index.
  qualify: false
  source: Scripts.h:766
  gotchas: []

- name: COLOR
  id: 43
  storage: int
  semantic: |
    ARGB color packed into a 32-bit int. UI extracts (m_int>>16)&0xff,
    (m_int>>8)&0xff, m_int&0xff for R/G/B.
  qualify: false
  source: Scripts.h:767, Scripts.cpp:1979
  gotchas: []

- name: EMOTICON
  id: 44
  storage: string
  semantic: |
    Name of an emoticon (animated overhead icon).
  qualify: false
  source: Scripts.h:768
  gotchas: []

- name: OBJECT_PANEL_FLAG
  id: 45
  storage: string
  semantic: |
    Name of one of the Object panel flags (TheObjectFlagsNames table). Used by
    actions like changeObjectPanelFlagForSingleObject.
  qualify: false
  source: Scripts.h:769, Scripts.cpp:2667
  gotchas:
    - "Adding to TheObjectFlagsNames also requires updating ScriptActions::changeObjectPanelFlagForSingleObject; comment at top of that function."

- name: FACTION_NAME
  id: 46
  storage: string
  semantic: |
    Generic faction name string ('GLA', 'America', 'China', 'Munkee', etc.).
    Used by skirmish scripts to scope actions to a faction.
  qualify: false
  source: Scripts.h:770
  gotchas: []

- name: OBJECT_TYPE_LIST
  id: 47
  storage: string
  semantic: |
    Name of an ObjectTypes list (managed by ScriptEngine::getObjectTypes).
    objectTypesFromParam looks up the named list and copies its entries into the
    out parameter; if no list of that name exists, the string itself is treated
    as a single object type.
  qualify: false
  source: Scripts.h:771, ScriptConditions.cpp:196
  gotchas:
    - "Fall-through: if the named list does not exist the parameter is interpreted as a literal single ObjectType name, no warning."

- name: REVEALNAME
  id: 48
  storage: string
  semantic: |
    Name of a reveal/look-event identifier; used to associate reveal/shroud
    actions with later undo actions referring to the same name.
  qualify: false
  source: Scripts.h:772
  gotchas: []

- name: SCIENCE_AVAILABILITY
  id: 49
  storage: string
  semantic: |
    Name of a ScienceAvailability bucket: 'Available', 'Disabled', 'Hidden',
    etc. Used by player-science-availability actions.
  qualify: false
  source: Scripts.h:773
  gotchas: []

- name: LEFT_OR_RIGHT
  id: 50
  storage: int
  semantic: |
    Evac direction enum: EVAC_BURST_FROM_CENTER (0), EVAC_TO_LEFT (1),
    EVAC_TO_RIGHT (2).
  qualify: false
  source: Scripts.h:774, Scripts.cpp:1958
  gotchas: []

- name: PERCENT
  id: 51
  storage: real
  semantic: |
    Percentage as a 0..1 real (UI multiplies by 100 for display).
  qualify: false
  source: Scripts.h:775
  gotchas:
    - "ParseAction heal-paths inject default PERCENT=0 parameters when older files have CAMERA_MOD_SET_FINAL_ZOOM/PITCH with only 1 parameter."
```

---

## Section 2: Team dict fields

Source of truth: `Source/Common/RTS/Team.cpp:616-761` —
`TeamTemplateInfo::TeamTemplateInfo(Dict *d)` and the surrounding code in the
same file. Wellknown keys defined in `Include/Common/WellKnownKeys.h:65-441`.
Some keys (teamName, teamOwner, teamIsSingleton) are read by the SidesList /
Team factory above the TeamTemplateInfo level, not by TeamTemplateInfo itself,
but are still part of the team dict on disk.

```yaml
- key: teamName
  type: string
  storage_field: <SidesList m_teamrec entry name>
  default: ""
  semantic: |
    Unique name of the team template within the map. Used as the key for all
    team references (teamProductionCondition, TEAM parameters, getTeamNamed).
  consumed_by: Team.cpp:226, SidesList.cpp:465
  gotchas:
    - "Skirmish duplication appends a qualifier; the dict-level name is the un-qualified template name."

- key: teamOwner
  type: string
  storage_field: <TeamPrototype m_owningPlayer lookup key>
  default: ""
  semantic: |
    Name of the owning player slot. Must match a SidesInfo playerName. In skirmish
    mode, ParseTeamsDataChunk silently drops teams whose owner doesn't resolve.
  consumed_by: Team.cpp:227, SidesList.cpp:466
  gotchas:
    - "Skirmish: teams with unknown owners are dropped at parse-time without a warning to the user."

- key: teamIsSingleton
  type: bool
  storage_field: TeamPrototype::TEAM_SINGLETON flag
  default: false
  semantic: |
    If true, only one Team instance is ever produced from this prototype.
  consumed_by: Team.cpp:228, Team.cpp:813
  gotchas: []

- key: teamHome
  type: string
  storage_field: m_homeLocation (resolved via waypoint lookup) + m_hasHomeLocation
  default: "" (m_hasHomeLocation=false)
  semantic: |
    Name of a waypoint that defines the team's home location. Resolved at
    construction by walking TheTerrainLogic->getFirstWaypoint() until a
    name match is found.
  consumed_by: Team.cpp:692
  gotchas:
    - "If the named waypoint doesn't exist, m_hasHomeLocation silently stays false; the team has no home base anchor."

- key: teamUnitType1..teamUnitType7
  type: string
  storage_field: m_unitsInfo[0..6].unitThingName
  default: "" (slot is skipped if max<=0 or key absent)
  semantic: |
    ThingTemplate name for the i-th unit slot in the team composition.
    Up to 7 distinct unit types per team; m_numUnitsInfo counts how many
    slots are populated.
  consumed_by: Team.cpp:624 (and Type2..7 at +10 line steps)
  gotchas:
    - "Slot is only stored when *both* the type exists *and* MaxCount>0."

- key: teamUnitMinCount1..teamUnitMinCount7
  type: int
  storage_field: m_unitsInfo[0..6].minUnits
  default: 0
  semantic: |
    Minimum count of this unit type required for the team to be considered
    'full enough' to deploy.
  consumed_by: Team.cpp:622
  gotchas: []

- key: teamUnitMaxCount1..teamUnitMaxCount7
  type: int
  storage_field: m_unitsInfo[0..6].maxUnits
  default: 0
  semantic: |
    Maximum count for the slot. If max<=0 the entire slot (type+min+max) is
    discarded at construction.
  consumed_by: Team.cpp:623
  gotchas:
    - "max<=0 is the on/off switch for the slot; setting max=0 drops it entirely."

- key: teamOnCreateScript
  type: string
  storage_field: m_scriptOnCreate
  default: ""
  semantic: |
    Subroutine script run when the team is created. Resolved via
    findScriptByName at execution time. If teamExecutesActionsOnCreate=true,
    the production-condition script's actions also fire here.
  consumed_by: Team.cpp:705
  gotchas: []

- key: teamIsAIRecruitable
  type: bool
  storage_field: m_isAIRecruitable
  default: false                  # explicitly forced to false if key missing
  semantic: |
    If true, the AI may pull idle units from this team to fill other recruiting
    teams.
  consumed_by: Team.cpp:706
  gotchas: []

- key: teamIsBaseDefense
  type: bool
  storage_field: m_isBaseDefense
  default: false (whatever Dict::getBool returns when missing)
  semantic: |
    Marks the team as a base-defense team; AIPlayer treats these specially
    in production priority and target assignment.
  consumed_by: Team.cpp:710
  gotchas: []

- key: teamIsPerimeterDefense
  type: bool
  storage_field: m_isPerimeterDefense
  default: false
  semantic: |
    Perimeter-defense flag; complements teamIsBaseDefense for outer-ring units.
  consumed_by: Team.cpp:711
  gotchas: []

- key: teamAutoReinforce
  type: bool
  storage_field: m_automaticallyReinforce
  default: false
  semantic: |
    If true, AIPlayer will keep producing replacement units to bring the team
    back up to its declared composition (see AIPlayer.cpp:1569).
  consumed_by: Team.cpp:712, AIPlayer.cpp:1569
  gotchas: []

- key: teamAggressiveness
  type: int                       # cast to AttitudeType
  storage_field: m_initialTeamAttitude
  default: ATTITUDE_NORMAL
  semantic: |
    Initial AttitudeType for newly-spawned units in the team:
    ATTITUDE_SLEEP=0, PASSIVE=1, NORMAL=2, ALERT=3, AGGRESSIVE=4.
  consumed_by: Team.cpp:714
  gotchas:
    - "If the key is absent, the constructor explicitly sets ATTITUDE_NORMAL — *not* whatever raw 0 the dict returns."

- key: teamTransportsReturn
  type: bool
  storage_field: m_transportsReturn
  default: false
  semantic: |
    After delivering reinforcements, the transport returns home rather than
    being abandoned.
  consumed_by: Team.cpp:720
  gotchas: []

- key: teamAvoidThreats
  type: bool
  storage_field: m_avoidThreats
  default: false
  semantic: |
    Path-planning hint: prefer routes that avoid known enemy threats.
  consumed_by: Team.cpp:721
  gotchas: []

- key: teamAttackCommonTarget
  type: bool
  storage_field: m_attackCommonTarget
  default: false
  semantic: |
    All units in the team focus-fire the same target (rather than independent
    targeting).
  consumed_by: Team.cpp:723
  gotchas: []

- key: teamMaxInstances
  type: int
  storage_field: m_maxInstances
  default: 0
  semantic: |
    Hard cap on simultaneously-alive Team instances of this prototype.
    AIPlayer.cpp:1515 refuses to build a new instance if countTeamInstancesAlive
    has already hit this number.
  consumed_by: Team.cpp:725, AIPlayer.cpp:1515
  gotchas:
    - "0 means 'no instances allowed' as written, but the AI counts >= so this effectively blocks all production. Most maps set this to 1 or higher."

- key: teamOnIdleScript
  type: string
  storage_field: m_scriptOnIdle
  default: ""
  semantic: |
    Subroutine script invoked once a team becomes idle (no orders).
  consumed_by: Team.cpp:727
  gotchas: []

- key: teamInitialIdleFrames
  type: int
  storage_field: m_initialIdleFrames
  default: 0
  semantic: |
    Number of game logic frames after team creation before the on-idle script
    can fire. AIPlayer.cpp:3539 short-circuits the idle handler when this is
    less than 1.
  consumed_by: Team.cpp:728, AIPlayer.cpp:3539
  gotchas: []

- key: teamEnemySightedScript
  type: string
  storage_field: m_scriptOnEnemySighted
  default: ""
  semantic: |
    Subroutine script invoked when any team member detects an enemy.
  consumed_by: Team.cpp:729
  gotchas: []

- key: teamAllClearScript
  type: string
  storage_field: m_scriptOnAllClear
  default: ""
  semantic: |
    Subroutine script invoked when an enemy-sighted state transitions back to
    no-enemies-visible.
  consumed_by: Team.cpp:730
  gotchas: []

- key: teamOnDestroyedScript
  type: string
  storage_field: m_scriptOnDestroyed
  default: ""
  semantic: |
    Subroutine script invoked when the team's destruction threshold is reached
    (see teamDestroyedThreshold).
  consumed_by: Team.cpp:731
  gotchas: []

- key: teamDestroyedThreshold
  type: real
  storage_field: m_destroyedThreshold
  default: 0.0
  semantic: |
    Fraction of the team that must die before teamOnDestroyedScript fires
    (e.g. 0.5 = 50%). Comparison is done in Team::isTeamDestroyed.
  consumed_by: Team.cpp:732
  gotchas: []

- key: teamOnUnitDestroyedScript
  type: string
  storage_field: m_scriptOnUnitDestroyed
  default: ""
  semantic: |
    Subroutine script invoked every time a single team member is destroyed
    (independent of the threshold script).
  consumed_by: Team.cpp:733
  gotchas: []

- key: teamProductionPriority
  type: int
  storage_field: m_productionPriority (mutable)
  default: 0
  semantic: |
    Selection weight when AIPlayer chooses which team to build next. Higher
    is preferred. Mutated at runtime by success/failure deltas.
  consumed_by: Team.cpp:735, AIPlayer.cpp:1569, AIPlayer.cpp:1681, AIPlayer.cpp:1707
  gotchas:
    - "This field is mutable and changes at runtime; the on-disk value is only the starting point."

- key: teamProductionPrioritySuccessIncrease
  type: int
  storage_field: m_productionPrioritySuccessIncrease
  default: 0
  semantic: |
    Amount added to m_productionPriority each time the team successfully
    completes its objective (TeamPrototype::increaseAIPriorityForSuccess).
  consumed_by: Team.cpp:736, Team.cpp:945
  gotchas: []

- key: teamProductionPriorityFailureDecrease
  type: int
  storage_field: m_productionPriorityFailureDecrease
  default: 0
  semantic: |
    Amount subtracted from m_productionPriority on team destruction / failure.
  consumed_by: Team.cpp:737
  gotchas: []

- key: teamProductionCondition
  type: string                    # name of a Script
  storage_field: m_productionCondition (template) + m_productionConditionScript (resolved)
  default: ""
  semantic: |
    Name of a script whose OrCondition list gates whether the team is buildable.
    The script is resolved via TheScriptEngine->findScriptByName the first time
    the team is checked for production. The script's m_easy/m_normal/m_hard
    flags must include the player's difficulty for the team to qualify; if the
    flags exclude the current difficulty the team is disabled permanently
    (m_productionConditionAlwaysFalse=true).
  consumed_by: Team.cpp:740, Team.cpp:1154, Team.cpp:1176, AIPlayer.cpp:344, AIPlayer.cpp:355
  gotchas:
    - "If the named script can't be resolved, m_productionConditionAlwaysFalse is set and the team is permanently disabled."
    - "If teamExecutesActionsOnCreate=true, the production-condition script's *actions* also run when the team is created."
    - "Each evaluation can be delayed by Script::getDelayEvalSeconds; cached via getFrameToEvaluate."

- key: teamExecutesActionsOnCreate
  type: bool
  storage_field: m_executeActions
  default: false
  semantic: |
    If true, the production-condition script's actions are executed when a team
    instance is created (in addition to gating production via its conditions).
  consumed_by: Team.cpp:741, AIPlayer.cpp:2539, AIPlayer.cpp:2798, AIPlayer.cpp:2905
  gotchas: []

- key: teamGenericScriptHook0..teamGenericScriptHook15
  type: string
  storage_field: m_teamGenericScripts[0..MAX_GENERIC_SCRIPTS-1]
  default: "" (each)
  semantic: |
    Up to MAX_GENERIC_SCRIPTS named subroutine scripts associated with this
    team. The name is built at parse time as 'teamGenericScriptHook' + i.
    Each named script is resolved (and duplicated) lazily via
    TeamPrototype::getGenericScript on first request.
  consumed_by: Team.cpp:746, Team.cpp:921
  gotchas:
    - "If the named script doesn't resolve, a DEBUG_CRASH fires but the team continues with a null slot."

- key: teamTransport
  type: string                    # ThingTemplate name
  storage_field: m_transportUnitType
  default: ""
  semantic: |
    ThingTemplate of the transport used to deliver this team's units (cargo
    plane, helicopter, APC, etc.).
  consumed_by: Team.cpp:756
  gotchas: []

- key: teamTransportsExit
  type: bool
  storage_field: m_transportsExit
  default: false
  semantic: |
    If true, the transport unloads its passengers and then leaves the map.
  consumed_by: Team.cpp:757
  gotchas: []

- key: teamStartsFull
  type: bool
  storage_field: m_teamStartsFull
  default: false
  semantic: |
    If true, the team is spawned at full strength rather than being slowly
    produced.
  consumed_by: Team.cpp:758
  gotchas: []

- key: teamReinforcementOrigin
  type: string                    # waypoint name
  storage_field: m_startReinforceWaypoint
  default: ""
  semantic: |
    Waypoint where the transport spawns to deliver this team.
  consumed_by: Team.cpp:759
  gotchas: []

- key: teamVeterancy
  type: int                       # cast to VeterancyLevel
  storage_field: m_veterancy
  default: 0 (REGULAR)
  semantic: |
    VeterancyLevel applied to all spawned units of this team.
  consumed_by: Team.cpp:760
  gotchas: []

- key: teamDescription
  type: string
  storage_field: <not stored on TeamTemplateInfo>
  default: ""
  semantic: |
    UI-only description shown in WorldBuilder. Defined in WellKnownKeys.h
    (DEFINE_KEY(teamDescription)) but not read by the TeamTemplateInfo
    constructor.
  consumed_by: WorldBuilder UI only
  gotchas:
    - "Persisted in the dict but ignored at runtime; safe to omit."
```

---

## Section 3: Special tokens

These angle-bracketed strings are first-class tokens recognized by various
resolution paths: SIDE (player) and TEAM resolution, plus a few unit/team
self-references. The defines live in `Include/GameLogic/Scripts.h:36-50`.
Player-token resolution flows through
`ScriptEngine::getPlayerFromAsciiString` (`Source/GameLogic/ScriptEngine/ScriptEngine.cpp:5826`).

```yaml
- token: <This Player>
  resolves_to: |
    The player owning the script that is currently executing
    (ScriptEngine::getCurrentPlayer()). For map scripts this is the side they
    were authored under; for skirmish-AI duplicated scripts this is the
    duplicated AI side.
  param_types: [SIDE]
  source: Scripts.h:42, ScriptEngine.cpp:5833
  gotchas:
    - "Cached as a player-mask in the parameter's int slot on first resolution; the cache survives for the parameter's lifetime, so if getCurrentPlayer drifts (e.g. due to script reentry), the cached mask is stale until the parameter is reconstructed."

- token: <Local Player>
  resolves_to: |
    ThePlayerList->getLocalPlayer() — the human player viewing the screen.
    In Generals Challenge contexts, the literal string 'ThePlayer' is *also*
    interpreted as <Local Player> (per the comment about designers having
    referenced ThePlayer in challenge maps).
  param_types: [SIDE]
  source: Scripts.h:43, ScriptEngine.cpp:5829
  gotchas:
    - "In non-Challenge contexts, 'ThePlayer' is treated as a literal player name (see findPlayerWithNameKey fall-through), not as Local Player."

- token: <This Player's Enemy>
  resolves_to: |
    The current AI's targeted enemy (Player::getCurrentEnemy()). If unset,
    falls back to the first PLAYER_HUMAN player in ThePlayerList that is *not*
    the dummy 'ThePlayer' (in Generals Challenge contexts, the dummy is skipped).
  param_types: [SIDE]
  source: Scripts.h:48, ScriptEngine.cpp:5836, ScriptEngine.cpp:5800-5821
  gotchas:
    - "Re-evaluated every call (no int-mask cache) because the AI's target enemy can change at runtime — see ScriptConditions.cpp:181."
    - "Returns null with a DEBUG_CRASH('No enemy found') when there is no current player at all (rare, but happens during shutdown)."

- token: ThePlayer
  resolves_to: |
    String literal "ThePlayer". In Generals Challenge contexts, treated as
    <Local Player>. Otherwise resolved via the normal NAMEKEY path: a player
    named 'ThePlayer' (used as a designer placeholder in some campaign maps).
  param_types: [SIDE]
  source: Scripts.h:45, ScriptEngine.cpp:5829, ScriptEngine.cpp:5808
  gotchas:
    - "In Generals Challenge maps, ThePlayer becomes the dummy player slot; the enemy-resolution code (getSkirmishEnemyPlayer) explicitly skips this dummy when picking an enemy fallback."

- token: teamThePlayer
  resolves_to: |
    Default team name for the 'ThePlayer' player slot — i.e., the team named
    'team' + the player's name. Not a runtime token but a convention used by
    SidesList::isPlayerDefaultTeam to detect player-default teams.
  param_types: [TEAM]
  source: Scripts.h:46, SidesList.cpp:566
  gotchas:
    - "Pure naming convention — there is no special-case in getTeamNamed for this string."

- token: <This Team>
  resolves_to: |
    The team the currently-executing script is running on (the calling Team).
    Resolved per-call via ScriptEngine::getTeamNamed.
  param_types: [TEAM]
  source: Scripts.h:36
  gotchas:
    - "Parameter::qualify special-cases <This Team> and does *not* append the skirmish qualifier; all other team names get qualified for skirmish duplication."

- token: <Any Team>
  resolves_to: |
    Wildcard meaning 'any team' in conditions/actions that support it.
    Interpretation is per-condition; getTeamNamed itself does not return a
    sentinel for this string.
  param_types: [TEAM]
  source: Scripts.h:37
  gotchas:
    - "Whether a particular condition honors <Any Team> is action-by-action; check the individual evaluator."

- token: <This Object>
  resolves_to: |
    The object the currently-executing script is operating on (the unit
    parameter that triggered the script).
  param_types: [UNIT]
  source: Scripts.h:39
  gotchas: []

- token: <Any Object>
  resolves_to: |
    Wildcard meaning 'any object' in conditions/actions that support it.
  param_types: [UNIT, OBJECT_TYPE]
  source: Scripts.h:40
  gotchas: []

- token: Water Grid
  resolves_to: |
    Sentinel string identifying the global water grid as a target/object
    (used by water-related actions and reveal/shroud helpers).
  param_types: [TEXT_STRING, OBJECT_TYPE]
  source: Scripts.h:50
  gotchas: []

- token: Center / Flank / Backdoor / Special
  resolves_to: |
    Predefined skirmish waypoint *path* names. Each AI start position has a
    Center, Flank, Backdoor, and Special path defined for skirmish scripts to
    reference, resolved per-player against the MP start index.
  param_types: [SKIRMISH_WAYPOINT_PATH, WAYPOINT_PATH]
  source: Scripts.h:53-56
  gotchas: []

- token: Home Base / Any Supply Depot
  resolves_to: |
    Predefined skirmish 'area' identifiers used by skirmish AI to refer
    abstractly to the player's home base and to any supply depot, respectively.
  param_types: [TEXT_STRING]
  source: Scripts.h:59-60
  gotchas: []

- token: "[Skirmish]MyInnerPerimeter / [Skirmish]MyOuterPerimeter / [Skirmish]EnemyOuterPerimeter / [Skirmish]EnemyInnerPerimeter"
  resolves_to: |
    Skirmish trigger-area names. ScriptEngine::getQualifiedTriggerAreaByName
    expands these to InnerPerimeterN / OuterPerimeterN where N is the relevant
    player's MP start index + 1.
  param_types: [TRIGGER_AREA]
  source: Scripts.h:63-66, ScriptEngine.cpp:5908-5934
  gotchas:
    - "[Skirmish]EnemyXxx returns a perimeter named '...-1' if no current enemy is set (then TerrainLogic returns null, and a !!!WARNING!!! is appended to the debug log)."
```

---

## Section 4: SCB chunk types

The `.scb`/`.map` files use the EA "CHUNKY" format: each chunk has a name, a
version, and a length, plus child chunks. The root parser is
`SidesList::ParseSidesDataChunk`; for skirmish-only `.scb` files, the
top-level parsers in `SidesList::prepareForMP_or_Skirmish` register
PlayerScriptsList, ScriptsPlayers, and ScriptTeams directly. Below, the
*parser* column lists the bool-returning `Parse<X>DataChunk` registered
with the chunk reader, and the *writer* column lists the corresponding
writer.

```yaml
- chunk: ScriptsPlayers
  body: |
    int  numDicts (only present in version >= 2)
    int  numNames
    repeat numNames times:
      AsciiString playerName
      Dict        sideDict      (only when numDicts != 0)
  parser: ParsePlayersDataChunk  (Source/GameLogic/Map/SidesList.cpp:435)
  writer: <inline in skirmish-script writer; primary writer is in the World Builder save path>
  notes: |
    Caps at MAX_PLAYER_COUNT entries; extras are silently skipped. Player names
    are stored into a static array static_readPlayerNames so the subsequent
    PlayerScriptsList reader can match scripts to player slots by index.
  source: SidesList.cpp:435-452

- chunk: ScriptTeams
  body: |
    Sequence of Dict entries (one per team), read until end-of-chunk via
    file.readDict() in a loop.
  parser: ParseTeamsDataChunk  (Source/GameLogic/Map/SidesList.cpp:460)
  writer: SidesList::WriteSidesDataChunk's team loop (SidesList.cpp:372-376; emitted as part of the SidesList chunk, not a standalone ScriptTeams chunk in the main map; in skirmish .scb the same dict layout is used)
  notes: |
    Each dict's teamOwner is checked against findSkirmishSideInfo(player); if
    no matching side exists, the team dict is *silently dropped*. This is the
    primary failure mode where a skirmish team disappears: its owner doesn't
    match any active skirmish side at parse time.
  source: SidesList.cpp:460-477

- chunk: PlayerScriptsList
  body: |
    Container chunk. Children are zero or more ScriptList chunks (one per
    player slot, in player-slot order).
  parser: ScriptList::ParseScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:525)
  writer: ScriptList::WriteScriptsDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:574)
  notes: |
    Reader uses a static buffer s_readLists[MAX_PLAYER_COUNT] indexed by the
    order the child ScriptList chunks appear; getReadScripts() drains it.
    SidesList correlates these by index against either the side list (full map)
    or the player-name array populated by ScriptsPlayers (skirmish .scb).
  source: Scripts.cpp:525-548, Scripts.cpp:574-586

- chunk: ScriptList
  body: |
    Container chunk. Child chunks are: 'Script' (top-level scripts) and
    'ScriptGroup' (groups of scripts), in any order.
  parser: ScriptList::ParseScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:611)
  writer: ScriptList::WriteScriptListDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:596)
  notes: |
    A new ScriptList instance is created per ScriptList chunk; the index in
    pInfo->numLists determines which player slot the list belongs to.
  source: Scripts.cpp:611-623, Scripts.cpp:596-601

- chunk: ScriptGroup
  body: |
    AsciiString groupName
    byte        isGroupActive
    byte        isGroupSubroutine    (only present in K_SCRIPT_GROUP_DATA_VERSION_2)
    children:   zero or more 'Script' child chunks
  parser: ScriptGroup::ParseGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:877)
  writer: ScriptGroup::WriteGroupDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:854)
  notes: |
    Parser reads version-2 fields conditionally; older files lack
    isGroupSubroutine and default it to false (constructor default).
    Each parsed group is appended via ScriptList::addGroup(AT_END).
  source: Scripts.cpp:854-892

- chunk: Script
  body: |
    AsciiString scriptName
    AsciiString comment
    AsciiString conditionComment
    AsciiString actionComment
    byte        isActive
    byte        isOneShot
    byte        easy
    byte        normal
    byte        hard
    byte        isSubroutine
    int         delayEvaluationSeconds
    children:   zero or more 'OrCondition' child chunks (combined via OR)
                zero or more 'ScriptAction' child chunks (run on TRUE)
                zero or more 'ScriptActionFalse' child chunks (run on FALSE)
  parser: Script::ParseScript  (Source/GameLogic/ScriptEngine/Scripts.cpp:1232)
          via Script::ParseScriptFromListDataChunk (top-level) or
              Script::ParseScriptFromGroupDataChunk (inside a ScriptGroup)
  writer: Script::WriteScriptDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1201)
  notes: |
    The same Script chunk format is used both at the ScriptList top-level and
    inside a ScriptGroup; they are distinguished only by which parent registered
    the parser (ParseScriptFromListDataChunk vs ParseScriptFromGroupDataChunk).
  source: Scripts.cpp:1201-1290

- chunk: OrCondition
  body: |
    children: zero or more 'Condition' child chunks (combined via AND)
  parser: OrCondition::ParseOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1433)
  writer: OrCondition::WriteOrConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1414)
  notes: |
    Each OrCondition chunk represents one disjunct of the script's condition.
    Multiple OrCondition chunks at the Script level are OR'd together; the
    Conditions inside a single OrCondition are AND'd together (CNF inverted).
    The script is "true" if any one OrCondition is true.
  source: Scripts.cpp:1414-1449

- chunk: Condition
  body: |
    int      conditionType (Condition::ConditionType enum)
    NameKey  internalNameKey  (only present in K_SCRIPT_CONDITION_VERSION_4+)
    int      numParms
    repeat numParms: Parameter chunk-body  (NOT a sub-chunk; inline payload)
  parser: Condition::ParseConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1654)
  writer: Condition::WriteConditionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:1625)
  notes: |
    On read, if the int conditionType doesn't match the saved NameKey, the
    parser searches the ConditionTemplate table for the NameKey and rewrites
    the type. If neither matches, the condition is forced to CONDITION_FALSE
    with numParms=0. Pre-VERSION_2 condition files for certain types get an
    auto-injected SURFACES_ALLOWED=3 parameter (see ParameterChangesVer2 in
    ParseConditionDataChunk).
    Parameter wire format: each parameter is read inline by Parameter::ReadParameter.
  source: Scripts.cpp:1625-1700

- chunk: ScriptAction
  body: |
    int      actionType (ScriptAction::ScriptActionType enum)
    NameKey  internalNameKey  (only present in K_SCRIPT_ACTION_VERSION_2+)
    int      numParms
    repeat numParms: Parameter chunk-body  (inline)
  parser: ScriptAction::ParseActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2587)
          calls into ScriptAction::ParseAction (Scripts.cpp:2411)
  writer: ScriptAction::WriteActionDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2381)
  notes: |
    Same NameKey-rematch logic as Condition: actionType is rewritten if the
    NameKey doesn't match the int value. Many "heal old files" fixups live in
    ParseAction (Scripts.cpp:2462-2568): default-injecting SIDE parameters for
    SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST, MAP_REVEAL_*, BOOLEAN for
    TEAM_FOLLOW_WAYPOINTS/SPEECH_PLAY/CAMERA_LOOK_TOWARD_WAYPOINT, AI_MOOD
    upgrades for NAMED_SET_ATTITUDE/TEAM_SET_ATTITUDE, REAL/PERCENT defaults
    for camera actions, etc. If the final numParms doesn't match the
    ActionTemplate's expected count, the action is forced to NO_OP with
    numParms=0.
  source: Scripts.cpp:2381-2578, Scripts.cpp:2587-2609

- chunk: ScriptActionFalse
  body: |
    Identical body to ScriptAction (int actionType, NameKey, int numParms,
    inline parameters).
  parser: ScriptAction::ParseActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2648)
          shares ScriptAction::ParseAction (Scripts.cpp:2411)
  writer: ScriptAction::WriteActionFalseDataChunk  (Source/GameLogic/ScriptEngine/Scripts.cpp:2618)
  notes: |
    Distinguished from ScriptAction only by the chunk *name* — the body
    format is identical. Parsed actions are appended to the script's
    m_actionFalse list (run when the OrCondition list evaluates to false).
    The same heal-old-files fixups apply (because both go through ParseAction).
  source: Scripts.cpp:2618-2665
```
