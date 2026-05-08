# Generated condition catalog (do not edit; regenerate from engine source)

```yaml
- name: CONDITION_FALSE
  id: 0
  internal_name: CONDITION_FALSE
  ui_name: "Scripting_/ False."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Always returns false. Handled directly in ScriptEngine::evaluateCondition (not the
    ScriptConditions dispatcher).
  source: ScriptEngine.cpp:7058
  dispatch: ScriptEngine.cpp:7058
  gotchas: []
  notes: ""

- name: COUNTER
  id: 1
  internal_name: COUNTER
  ui_name: "Scripting_/ Counter compared to a value."
  untested_label: false
  obsolete: false
  params:
    - COUNTER
    - COMPARISON
    - INT
  behavior: |
    Looks up (and lazily allocates) a script counter by name (param 0). Compares the counter's
    integer value to param 2 using the comparison operator (param 1: <, <=, ==, >=, >, !=).
    Param 0 is mutated in-place: when the cached integer index is 0, allocateCounter() is
    called and the resolved index is written back via friend_setInt.
  source: ScriptEngine.cpp:6333  # evaluateCounter
  dispatch: ScriptEngine.cpp:7060
  gotchas:
    - "Counter index is cached/written back into the parameter on first evaluation."
  notes: "Routed by ScriptEngine::evaluateCondition, not ScriptConditions."

- name: FLAG
  id: 2
  internal_name: FLAG
  ui_name: "Scripting_/ Flag compared to a value."
  untested_label: false
  obsolete: false
  params:
    - FLAG
    - BOOLEAN
  behavior: |
    Looks up (and lazily allocates) a script flag by name (param 0). Returns true if the flag's
    bool value equals param 1's bool value, OR if the flag's name is present in the engine's
    pending UI-interactions list (m_uiInteractions). Param 0 is mutated in-place to cache
    the allocated flag index on first call.
  source: ScriptEngine.cpp:6455  # evaluateFlag
  dispatch: ScriptEngine.cpp:7061
  gotchas:
    - "Returns true when the flag name is in the UI interactions queue, even if values do not match."
    - "Flag index cached/written back into the parameter on first evaluation."
  notes: "Routed by ScriptEngine::evaluateCondition, not ScriptConditions."

- name: CONDITION_TRUE
  id: 3
  internal_name: CONDITION_TRUE
  ui_name: "Scripting_/ True."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Always returns true. Handled directly in ScriptEngine::evaluateCondition (not the
    ScriptConditions dispatcher).
  source: ScriptEngine.cpp:7059
  dispatch: ScriptEngine.cpp:7059
  gotchas: []
  notes: ""

- name: TIMER_EXPIRED
  id: 4
  internal_name: TIMER_EXPIRED
  ui_name: "Scripting_/ Timer expired."
  untested_label: false
  obsolete: false
  params:
    - COUNTER
  behavior: |
    Looks up (and lazily allocates) a counter by name (param 0). Returns false if the counter
    is not flagged as a countdown timer (i.e. the timer was never started by a Set Timer
    action). Otherwise returns true when the counter's value is < 1 (timers decrement to -1).
  source: ScriptEngine.cpp:6712  # evaluateTimer
  dispatch: ScriptEngine.cpp:7062
  gotchas:
    - "Returns false until a corresponding Set Timer action runs (isCountdownTimer must be true)."
    - "Counter index is cached/written back into the parameter on first evaluation."
  notes: ""

- name: PLAYER_ALL_DESTROYED
  id: 5
  internal_name: PLAYER_ALL_DESTROYED
  ui_name: "Player_/ All destroyed."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Resolves the SIDE param to a Player. Returns true if Player::hasAnyObjects() is false
    (player owns nothing). A non-existent player is treated as "all destroyed" -> true.
  source: ScriptConditions.cpp:220  # evaluateAllDestroyed
  dispatch: ScriptConditions.cpp:2730
  gotchas:
    - "Non-existent player returns true."
  notes: ""

- name: PLAYER_ALL_BUILDFACILITIES_DESTROYED
  id: 6
  internal_name: PLAYER_ALL_BUILDFACILITIES_DESTROYED
  ui_name: "Player_/ All factories destroyed."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Resolves the SIDE param to a Player. Returns true if Player::hasAnyBuildFacility() is false.
    A non-existent player returns true.
  source: ScriptConditions.cpp:232  # evaluateAllBuildFacilitiesDestroyed
  dispatch: ScriptConditions.cpp:2732
  gotchas:
    - "Non-existent player returns true."
  notes: ""

- name: TEAM_INSIDE_AREA_PARTIALLY
  id: 7
  internal_name: TEAM_INSIDE_AREA_PARTIALLY
  ui_name: "Team_/ Team has units in an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Resolves team and PolygonTrigger by name. Returns true if Team::someInsideSomeOutside or
    Team::allInside report any team member inside the trigger, filtered by the surfaces mask
    (param 2: ground/air/etc bits). Returns false if the trigger or team is missing.
  source: ScriptConditions.cpp:394  # evaluateTeamInsideAreaPartially
  dispatch: ScriptConditions.cpp:2734
  gotchas: []
  notes: ""

- name: TEAM_DESTROYED
  id: 8
  internal_name: TEAM_DESTROYED
  ui_name: "Team_/ Team is destroyed."
  untested_label: false
  obsolete: false
  params:
    - TEAM
  behavior: |
    Resolves team by name and returns true when Team::hasAnyObjects() is false. Non-existent
    team returns false (NOT true, contrary to the player variant).
  source: ScriptConditions.cpp:244  # evaluateIsDestroyed
  dispatch: ScriptConditions.cpp:2738
  gotchas:
    - "Non-existent team returns false (asymmetric vs. PLAYER_ALL_DESTROYED)."
  notes: ""

- name: CAMERA_MOVEMENT_FINISHED
  id: 9
  internal_name: CAMERA_MOVEMENT_FINISHED
  ui_name: "Camera_/ Camera movement finished."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Returns TheTacticalView->isCameraMovementFinished(). Inline in the dispatcher; no separate
    evaluator function.
  source: ScriptConditions.cpp:2751
  dispatch: ScriptConditions.cpp:2750
  gotchas: []
  notes: ""

- name: TEAM_HAS_UNITS
  id: 10
  internal_name: TEAM_HAS_UNITS
  ui_name: "Team_/ Team has units."
  untested_label: false
  obsolete: false
  params:
    - TEAM
  behavior: |
    Special-case for the magic name "<This Team>": returns whether the calling team has units.
    Otherwise iterates all team-prototype instances by name and returns true if any instance
    has units. Returns false if no matching prototype exists.
  source: ScriptConditions.cpp:356  # evaluateHasUnits
  dispatch: ScriptConditions.cpp:2748
  gotchas:
    - "Honors <This Team>; iterates all instances of the named team prototype."
  notes: ""

- name: TEAM_STATE_IS
  id: 11
  internal_name: TEAM_STATE_IS
  ui_name: "Team_/ Team state is."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TEAM_STATE
  behavior: |
    Resolves team by name; returns true if Team::getState() (an AsciiString set by team-state
    actions) equals param 1's string. Non-existent team returns false.
  source: ScriptConditions.cpp:610  # evaluateTeamStateIs
  dispatch: ScriptConditions.cpp:2752
  gotchas: []
  notes: ""

- name: TEAM_STATE_IS_NOT
  id: 12
  internal_name: TEAM_STATE_IS_NOT
  ui_name: "Team_/ Team state is not."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TEAM_STATE
  behavior: |
    Resolves team by name; returns true if Team::getState() does NOT equal the param string.
    Non-existent team returns false (so a missing team is reported as "neither in nor not in"
    a state).
  source: ScriptConditions.cpp:626  # evaluateTeamStateIsNot
  dispatch: ScriptConditions.cpp:2754
  gotchas:
    - "Non-existent team returns false (NOT true), so this is not a strict negation of TEAM_STATE_IS."
  notes: ""

- name: NAMED_INSIDE_AREA
  id: 13
  internal_name: NAMED_INSIDE_AREA
  ui_name: "Unit_/ Unit inside an area."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - TRIGGER_AREA
  behavior: |
    Resolves the unit by name. Returns PolygonTrigger::pointInTrigger using the unit's current
    position. Returns false if the unit or trigger does not exist.
  source: ScriptConditions.cpp:413  # evaluateNamedInsideArea
  dispatch: ScriptConditions.cpp:2736
  gotchas:
    - "Two templates are registered for NAMED_INSIDE_AREA in ScriptEngine.cpp (lines 4214 and 4306); the second overwrites the first. Only the second (Unit_/ Unit inside an area.) survives."
  notes: ""

- name: NAMED_OUTSIDE_AREA
  id: 14
  internal_name: NAMED_OUTSIDE_AREA
  ui_name: "Unit_/ Unit outside an area."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - TRIGGER_AREA
  behavior: |
    Returns the boolean negation of evaluateNamedInsideArea (see NAMED_INSIDE_AREA). Note:
    if the unit is missing this still returns true (because the inside check returns false
    on missing unit and this negates it).
  source: ScriptConditions.cpp:641  # evaluateNamedOutsideArea
  dispatch: ScriptConditions.cpp:2756
  gotchas:
    - "A missing/dead unit reports true (it is 'outside' all areas)."
  notes: ""

- name: NAMED_DESTROYED
  id: 15
  internal_name: NAMED_DESTROYED
  ui_name: "Unit_/ Unit is destroyed."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Looks up the unit by name. If found, returns Object::isEffectivelyDead(). If not found
    but the engine's didUnitExist tracker says it once existed, returns true. Otherwise false
    (unit never existed).
  source: ScriptConditions.cpp:290  # evaluateNamedUnitDestroyed
  dispatch: ScriptConditions.cpp:2740
  gotchas:
    - "Returns false until the named unit has actually been spawned."
  notes: ""

- name: NAMED_NOT_DESTROYED
  id: 16
  internal_name: NAMED_NOT_DESTROYED
  ui_name: "Unit_/ Unit exists and is alive."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns true only if the named unit currently exists AND !Object::isEffectivelyDead().
    Returns false in every other case (never existed, already gone, or dying).
  source: ScriptConditions.cpp:307  # evaluateNamedUnitExists
  dispatch: ScriptConditions.cpp:2746
  gotchas: []
  notes: ""

- name: TEAM_INSIDE_AREA_ENTIRELY
  id: 17
  internal_name: TEAM_INSIDE_AREA_ENTIRELY
  ui_name: "Team_/ Team completely inside an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns Team::allInside(trigger, surfacesMask). False if team or trigger is missing.
  source: ScriptConditions.cpp:650  # evaluateTeamInsideAreaEntirely
  dispatch: ScriptConditions.cpp:2758
  gotchas: []
  notes: ""

- name: TEAM_OUTSIDE_AREA_ENTIRELY
  id: 18
  internal_name: TEAM_OUTSIDE_AREA_ENTIRELY
  ui_name: "Team_/ Team is completely outside an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns true iff neither evaluateTeamInsideAreaEntirely nor evaluateTeamInsideAreaPartially
    is true (i.e. zero matching members are inside).
  source: ScriptConditions.cpp:670  # evaluateTeamOutsideAreaEntirely
  dispatch: ScriptConditions.cpp:2760
  gotchas:
    - "If the team or trigger does not exist, both inner checks return false, so this returns true."
  notes: ""

- name: NAMED_ATTACKED_BY_OBJECTTYPE
  id: 19
  internal_name: NAMED_ATTACKED_BY_OBJECTTYPE
  ui_name: "Unit_/ Unit is attacked by a specific unit type."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - OBJECT_TYPE
  behavior: |
    Looks at the named unit's BodyModule lastDamageInfo. If the damage record's source
    ThingTemplate is set, tests it against the OBJECT_TYPE param (which can be a single type
    or a named ObjectType list). Falls back to looking up the source ObjectID and checking
    its template name when m_sourceTemplate is null. Returns false if no damage info exists.
  source: ScriptConditions.cpp:679  # evaluateNamedAttackedByType
  dispatch: ScriptConditions.cpp:2762
  gotchas:
    - "Only checks the most recent damage source; there is no history."
  notes: ""

- name: TEAM_ATTACKED_BY_OBJECTTYPE
  id: 20
  internal_name: TEAM_ATTACKED_BY_OBJECTTYPE
  ui_name: "Team_/ Team is attacked by a specific unit type."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - OBJECT_TYPE
  behavior: |
    Iterates all members of the named team; for each, tests the lastDamageInfo source against
    the OBJECT_TYPE param (single type or list). Returns true on first match. Returns false
    if no team member has a matching last damage source.
  source: ScriptConditions.cpp:731  # evaluateTeamAttackedByType
  dispatch: ScriptConditions.cpp:2764
  gotchas:
    - "Each member only contributes its single most-recent damage event."
  notes: ""

- name: NAMED_ATTACKED_BY_PLAYER
  id: 21
  internal_name: NAMED_ATTACKED_BY_PLAYER
  ui_name: "Unit_/ Unit has been attacked by a player."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - SIDE
  behavior: |
    Examines the unit's lastDamageInfo. Resolves the source player by either the recorded
    sourcePlayerMask or the source ObjectID's controlling player, and compares to the SIDE
    param resolved via playerFromParam. Returns true on match.
  source: ScriptConditions.cpp:795  # evaluateNamedAttackedByPlayer
  dispatch: ScriptConditions.cpp:2766
  gotchas:
    - "Variable name 'victimPlayer' inside the function is misleading: it actually holds the SUSPECTED ATTACKER (the SIDE parameter), not the victim."
  notes: ""

- name: TEAM_ATTACKED_BY_PLAYER
  id: 22
  internal_name: TEAM_ATTACKED_BY_PLAYER
  ui_name: "Team_/ Team has been attacked by a player."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - SIDE
  behavior: |
    Iterates team members; for each, looks up the lastDamageInfo source ObjectID, finds that
    Object's controlling player, and compares with the SIDE param. Returns true on first match.
    Skips members with no lastDamageInfo or whose source object is gone.
  source: ScriptConditions.cpp:833  # evaluateTeamAttackedByPlayer
  dispatch: ScriptConditions.cpp:2768
  gotchas:
    - "Does NOT use the recorded sourcePlayerMask fallback (only the source ObjectID), so attackers that are now dead may be missed."
  notes: ""

- name: BUILT_BY_PLAYER
  id: 23
  internal_name: BUILT_BY_PLAYER
  ui_name: "Player_/ Player has built an object type."
  untested_label: false
  obsolete: false
  params:
    - OBJECT_TYPE
    - SIDE
  behavior: |
    Counts current units of the given OBJECT_TYPE (single template or list) owned by the
    SIDE player. Returns true if the count is non-zero. Caches the result in the Condition's
    customData/customFrame and re-uses it as long as TheScriptEngine->getFrameObjectCountChanged
    has not advanced.
  source: ScriptConditions.cpp:873  # evaluateBuiltByPlayer
  dispatch: ScriptConditions.cpp:2770
  gotchas:
    - "Reads the live count of currently-owned units; does NOT track lifetime built count. A unit destroyed before the script runs counts as 'never built'."
    - "Sticky cache by frame; expects the engine's frameObjectCountChanged to advance when objects are added/removed."
  notes: ""

- name: NAMED_CREATED
  id: 24
  internal_name: NAMED_CREATED
  ui_name: "Unit_/ Unit has been created."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns true if TheScriptEngine->getUnitNamed(name) is non-null. Per a TODO in the source,
    this is implemented as "exists" rather than true creation, so a unit that has been
    destroyed will go back to false.
  source: ScriptConditions.cpp:918  # evaluateNamedCreated
  dispatch: ScriptConditions.cpp:2772
  gotchas:
    - "Equivalent to 'unit exists right now', NOT a one-shot creation event."
  notes: ""

- name: TEAM_CREATED
  id: 25
  internal_name: TEAM_CREATED
  ui_name: "Team_/ Team has been created."
  untested_label: false
  obsolete: false
  params:
    - TEAM
  behavior: |
    Returns Team::isCreated() for the named team. False if no such team.
  source: ScriptConditions.cpp:928  # evaluateTeamCreated
  dispatch: ScriptConditions.cpp:2774
  gotchas: []
  notes: ""

- name: PLAYER_HAS_CREDITS
  id: 26
  internal_name: PLAYER_HAS_CREDITS
  ui_name: "Player_/ Player has (comparison) to a number of credits."
  untested_label: false
  obsolete: false
  params:
    - INT
    - COMPARISON
    - SIDE
  behavior: |
    Compares param 0 (INT) to Player::getMoney()->countMoney(), using the param 1 operator.
    Note the comparison is "INT [op] credits" (param0 is the LHS, money is the RHS), the
    opposite of how the UI string reads.
    Returns false if the Player or Money object is missing OR if the player's countMoney() == 0
    (early-exit due to the truthy check on getMoney()).
  source: ScriptConditions.cpp:968  # evaluatePlayerHasCredits
  dispatch: ScriptConditions.cpp:2776
  gotchas:
    - "Direction of comparison is INT [op] money, not money [op] INT."
    - "Returns false when player has exactly 0 credits, regardless of comparison and INT, due to the 'pPlayer->getMoney()' truthiness check on a Money*."
  notes: ""

- name: NAMED_DISCOVERED
  id: 27
  internal_name: NAMED_DISCOVERED
  ui_name: "Player_/ Player has discovered a specific unit."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - SIDE
  behavior: |
    For the named unit, returns false if the unit is held (DISABLED_HELD) or stealthed (without
    being detected/disguised). Otherwise returns true if Object::getShroudedStatus(playerIndex)
    is OBJECTSHROUD_CLEAR or OBJECTSHROUD_PARTIAL_CLEAR for the SIDE player.
  source: ScriptConditions.cpp:1152  # evaluateNamedDiscovered
  dispatch: ScriptConditions.cpp:2782
  gotchas: []
  notes: ""

- name: TEAM_DISCOVERED
  id: 28
  internal_name: TEAM_DISCOVERED
  ui_name: "Player_/ Player has discovered a team."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - SIDE
  behavior: |
    Iterates team members; returns true if any member is visible to the SIDE player using the
    same held/stealth/shroud rules as NAMED_DISCOVERED.
  source: ScriptConditions.cpp:1184  # evaluateTeamDiscovered
  dispatch: ScriptConditions.cpp:2784
  gotchas: []
  notes: ""

- name: MISSION_ATTEMPTS
  id: 29
  internal_name: MISSION_ATTEMPTS
  ui_name: "Player_/ Player has attempted the mission a number of times."
  untested_label: false
  obsolete: true
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Stub: the function body just returns false. Effectively unimplemented.
  source: ScriptConditions.cpp:1228  # evaluateMissionAttempts
  dispatch: ScriptConditions.cpp:2803
  gotchas:
    - "Always returns false."
  notes: "Templated and dispatched but the implementation is a stub."

- name: NAMED_OWNED_BY_PLAYER
  id: 30
  internal_name: NAMED_OWNED_BY_PLAYER
  ui_name: "Player_/ Player owns the specific Unit."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - SIDE
  behavior: |
    Resolves the unit and the player; returns true iff Object::getControllingPlayer() equals
    the resolved Player.
  source: ScriptConditions.cpp:1237  # evaluateNamedOwnedByPlayer
  dispatch: ScriptConditions.cpp:2805
  gotchas: []
  notes: ""

- name: TEAM_OWNED_BY_PLAYER
  id: 31
  internal_name: TEAM_OWNED_BY_PLAYER
  ui_name: "Player_/ Player owns a specific team."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - SIDE
  behavior: |
    Returns true iff Team::getControllingPlayer() equals the resolved SIDE Player.
  source: ScriptConditions.cpp:1256  # evaluateTeamOwnedByPlayer
  dispatch: ScriptConditions.cpp:2807
  gotchas: []
  notes: ""

- name: PLAYER_HAS_N_OR_FEWER_BUILDINGS
  id: 32
  internal_name: PLAYER_HAS_N_OR_FEWER_BUILDINGS
  ui_name: "Player_/ Player currently owns N or fewer buildings."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - INT
  behavior: |
    Returns true when INT >= Player::countBuildings() (i.e. player has <= N buildings).
    The dispatcher passes the parameters in reversed order (param 1 then param 0), which the
    function expects.
  source: ScriptConditions.cpp:1275  # evaluatePlayerHasNOrFewerBuildings
  dispatch: ScriptConditions.cpp:2809
  gotchas:
    - "countBuildings() includes ALL of the player's buildings (no MP-victory filter); for a faction-only count, use PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS."
  notes: ""

- name: PLAYER_HAS_POWER
  id: 33
  internal_name: PLAYER_HAS_POWER
  ui_name: "Player_/ Player's base currently has power."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Returns Energy::hasSufficientPower() for the resolved player. False if player or Energy
    object is missing.
  source: ScriptConditions.cpp:1304  # evaluatePlayerHasPower
  dispatch: ScriptConditions.cpp:2813
  gotchas: []
  notes: ""

- name: NAMED_REACHED_WAYPOINTS_END
  id: 34
  internal_name: NAMED_REACHED_WAYPOINTS_END
  ui_name: "Unit_/ Unit has reached the end of a specific waypoint path."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - WAYPOINT_PATH
  behavior: |
    Looks at the unit's AIUpdate "completed waypoint" pointer. Returns true if any of the
    waypoint's three path labels matches the WAYPOINT_PATH param string.
  source: ScriptConditions.cpp:1321  # evaluateNamedReachedWaypointsEnd
  dispatch: ScriptConditions.cpp:2817
  gotchas:
    - "Requires the unit to have an AIUpdate that records a completed waypoint; non-AI units never satisfy this."
  notes: ""

- name: TEAM_REACHED_WAYPOINTS_END
  id: 35
  internal_name: TEAM_REACHED_WAYPOINTS_END
  ui_name: "Team_/ Team has reached the end of a specific waypoint path."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - WAYPOINT_PATH
  behavior: |
    Returns true if ANY team member's AIUpdate has completed a waypoint whose path label
    matches the param. Comment notes this exploits group pathfinding (the leader is usually
    enough).
  source: ScriptConditions.cpp:1348  # evaluateTeamReachedWaypointsEnd
  dispatch: ScriptConditions.cpp:2819
  gotchas: []
  notes: ""

- name: NAMED_SELECTED
  id: 36
  internal_name: NAMED_SELECTED
  ui_name: "Unit_/ Unit currently selected."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    In single-player only: returns true if the named unit is in TheInGameUI selected drawables.
    Always returns false in multiplayer. Result is cached in the Condition's customData/
    customFrame and reused while TheInGameUI->getFrameSelectionChanged hasn't advanced.
  source: ScriptConditions.cpp:1392  # evaluateNamedSelected
  dispatch: ScriptConditions.cpp:2821
  gotchas:
    - "Hard-coded to false in any multiplayer session."
    - "Sticky-cached on the condition object."
  notes: ""

- name: NAMED_ENTERED_AREA
  id: 37
  internal_name: NAMED_ENTERED_AREA
  ui_name: "Unit_/ Unit enters an area."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - TRIGGER_AREA
  behavior: |
    Returns Object::didEnter(trigger): true on the frame the unit's per-frame enter flag is
    set for that polygon. KINDOF_INERT objects are skipped (return false).
  source: ScriptConditions.cpp:1634  # evaluateNamedEnteredArea
  dispatch: ScriptConditions.cpp:2823
  gotchas:
    - "Edge-triggered: only true while the engine still considers the object as having just entered."
  notes: ""

- name: NAMED_EXITED_AREA
  id: 38
  internal_name: NAMED_EXITED_AREA
  ui_name: "Unit_/ Unit exits an area."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - TRIGGER_AREA
  behavior: |
    Returns Object::didExit(trigger): true on the frame the unit's per-frame exit flag is set.
  source: ScriptConditions.cpp:1657  # evaluateNamedExitedArea
  dispatch: ScriptConditions.cpp:2825
  gotchas:
    - "Edge-triggered."
  notes: ""

- name: TEAM_ENTERED_AREA_ENTIRELY
  id: 39
  internal_name: TEAM_ENTERED_AREA_ENTIRELY
  ui_name: "Team_/ Team entirely enters an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns Team::didAllEnter(trigger, surfacesMask).
  source: ScriptConditions.cpp:1676  # evaluateTeamEnteredAreaEntirely
  dispatch: ScriptConditions.cpp:2827
  gotchas:
    - "Edge-triggered."
  notes: ""

- name: TEAM_ENTERED_AREA_PARTIALLY
  id: 40
  internal_name: TEAM_ENTERED_AREA_PARTIALLY
  ui_name: "Team_/ One unit enters an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns Team::didPartialEnter(trigger, surfacesMask) (at least one team member just entered).
  source: ScriptConditions.cpp:1695  # evaluateTeamEnteredAreaPartially
  dispatch: ScriptConditions.cpp:2829
  gotchas:
    - "Edge-triggered."
  notes: ""

- name: TEAM_EXITED_AREA_ENTIRELY
  id: 41
  internal_name: TEAM_EXITED_AREA_ENTIRELY
  ui_name: "Team_/ Team entirely exits an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns Team::didAllExit(trigger, surfacesMask).
  source: ScriptConditions.cpp:1714  # evaluateTeamExitedAreaEntirely
  dispatch: ScriptConditions.cpp:2831
  gotchas:
    - "Edge-triggered."
  notes: ""

- name: TEAM_EXITED_AREA_PARTIALLY
  id: 42
  internal_name: TEAM_EXITED_AREA_PARTIALLY
  ui_name: "Team_/ One unit exits an area."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - TRIGGER_AREA
    - SURFACES_ALLOWED
  behavior: |
    Returns Team::didPartialExit(trigger, surfacesMask).
  source: ScriptConditions.cpp:1733  # evaluateTeamExitedAreaPartially
  dispatch: ScriptConditions.cpp:2833
  gotchas:
    - "Edge-triggered."
  notes: ""

- name: MULTIPLAYER_ALLIED_VICTORY
  id: 43
  internal_name: MULTIPLAYER_ALLIED_VICTORY
  ui_name: "Multiplayer_/ Multiplayer allied victory."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Returns TheVictoryConditions->isLocalAlliedVictory().
  source: ScriptConditions.cpp:1752  # evaluateMultiplayerAlliedVictory
  dispatch: ScriptConditions.cpp:2835
  gotchas: []
  notes: ""

- name: MULTIPLAYER_ALLIED_DEFEAT
  id: 44
  internal_name: MULTIPLAYER_ALLIED_DEFEAT
  ui_name: "Multiplayer_/ Multiplayer allied defeat."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Returns TheVictoryConditions->isLocalAlliedDefeat().
  source: ScriptConditions.cpp:1760  # evaluateMultiplayerAlliedDefeat
  dispatch: ScriptConditions.cpp:2837
  gotchas: []
  notes: ""

- name: MULTIPLAYER_PLAYER_DEFEAT
  id: 45
  internal_name: MULTIPLAYER_PLAYER_DEFEAT
  ui_name: "Multiplayer_/ Multiplayer local player defeat check."
  untested_label: false
  obsolete: false
  params: []
  behavior: |
    Returns isLocalDefeat() && !isLocalAlliedDefeat() (the local player is out but their
    alliance still has someone alive).
  source: ScriptConditions.cpp:1768  # evaluateMultiplayerPlayerDefeat
  dispatch: ScriptConditions.cpp:2839
  gotchas: []
  notes: ""

- name: PLAYER_HAS_NO_POWER
  id: 46
  internal_name: PLAYER_HAS_NO_POWER
  ui_name: "Player_/ Player's base currently has no power."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Returns the negation of evaluatePlayerHasPower(). Note: a missing player makes
    PlayerHasPower return false, so PLAYER_HAS_NO_POWER returns true for non-existent players.
  source: ScriptConditions.cpp:2816
  dispatch: ScriptConditions.cpp:2815
  gotchas:
    - "Non-existent player evaluates as 'no power' = true."
  notes: "Inline in dispatcher; reuses evaluatePlayerHasPower."

- name: HAS_FINISHED_VIDEO
  id: 47
  internal_name: HAS_FINISHED_VIDEO
  ui_name: "Multimedia_/ Video has completed playing."
  untested_label: false
  obsolete: false
  params:
    - MOVIE
  behavior: |
    Returns TheScriptEngine->isVideoComplete(name, true). The 'true' arg consumes the latched
    completion event so subsequent calls return false until the video plays again.
  source: ScriptConditions.cpp:1439  # evaluateVideoHasCompleted
  dispatch: ScriptConditions.cpp:2841
  gotchas:
    - "Latch is consumed on read; only the first script that checks each completion sees true."
  notes: ""

- name: HAS_FINISHED_SPEECH
  id: 48
  internal_name: HAS_FINISHED_SPEECH
  ui_name: "Multimedia_/ Speech has completed playing."
  untested_label: false
  obsolete: false
  params:
    - DIALOG
  behavior: |
    Returns TheScriptEngine->isSpeechComplete(name, true). Latch is consumed on read.
  source: ScriptConditions.cpp:1447  # evaluateSpeechHasCompleted
  dispatch: ScriptConditions.cpp:2843
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: HAS_FINISHED_AUDIO
  id: 49
  internal_name: HAS_FINISHED_AUDIO
  ui_name: "Multimedia_/ Sound has completed playing."
  untested_label: false
  obsolete: false
  params:
    - SOUND
  behavior: |
    Returns TheScriptEngine->isAudioComplete(name, true). Latch is consumed on read.
  source: ScriptConditions.cpp:1455  # evaluateAudioHasCompleted
  dispatch: ScriptConditions.cpp:2845
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: BUILDING_ENTERED_BY_PLAYER
  id: 50
  internal_name: BUILDING_ENTERED_BY_PLAYER
  ui_name: "Player_/ Player has entered a specific building."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - UNIT
  behavior: |
    Resolves the named building's ContainModule, reads the most recent player mask of whoever
    last entered (getPlayerWhoEntered), and compares to the SIDE param's player mask.
  source: ScriptConditions.cpp:993  # evaluateBuildingEntered
  dispatch: ScriptConditions.cpp:2786
  gotchas:
    - "Tracks only the most recent enterer's mask; if a different player enters afterwards the condition no longer fires for the original."
  notes: ""

- name: ENEMY_SIGHTED
  id: 51
  internal_name: ENEMY_SIGHTED
  ui_name: "Unit_/ Unit has sighted a(n) friendly/neutral/enemy unit belonging to a side."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - RELATION
    - SIDE
  behavior: |
    Iterates objects within the named unit's vision range using PartitionManager, with filters
    for relationship (friend/neutral/enemy per RELATION param), alive, not stealthed (unless
    detected/disguised), and on-map. Returns true if any of those objects' controlling player
    matches the SIDE param. The dispatcher requires at least 3 parameters or returns false.
  source: ScriptConditions.cpp:1045  # evaluateEnemySighted
  dispatch: ScriptConditions.cpp:2788
  gotchas:
    - "'ENEMY_SIGHTED' is a misnomer; the RELATION param can also be friendly or neutral."
  notes: ""

- name: UNIT_HEALTH
  id: 52
  internal_name: UNIT_HEALTH
  ui_name: "Unit_/ Unit health % compared to a value."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - COMPARISON
    - INT
  behavior: |
    Computes curHealth*100/initialHealth (rounded) and compares with INT using the COMPARISON
    operator. False if the unit or BodyModule does not exist.
  source: ScriptConditions.cpp:940  # evaluateUnitHealth
  dispatch: ScriptConditions.cpp:2847
  gotchas: []
  notes: ""

- name: BRIDGE_REPAIRED
  id: 53
  internal_name: BRIDGE_REPAIRED
  ui_name: "Unit_/ Bridge is repaired."
  untested_label: false
  obsolete: false
  params:
    - BRIDGE
  behavior: |
    Early-returns false if no bridge damage states changed this update. Otherwise looks up
    the named bridge object and returns TheTerrainLogic->isBridgeRepaired(obj).
  source: ScriptConditions.cpp:274  # evaluateBridgeRepaired
  dispatch: ScriptConditions.cpp:2778
  gotchas: []
  notes: ""

- name: BRIDGE_BROKEN
  id: 54
  internal_name: BRIDGE_BROKEN
  ui_name: "Unit_/ Bridge is broken."
  untested_label: false
  obsolete: false
  params:
    - BRIDGE
  behavior: |
    Early-returns false if no bridge damage states changed. Otherwise returns
    TheTerrainLogic->isBridgeBroken(obj).
  source: ScriptConditions.cpp:258  # evaluateBridgeBroken
  dispatch: ScriptConditions.cpp:2780
  gotchas: []
  notes: ""

- name: NAMED_DYING
  id: 55
  internal_name: NAMED_DYING
  ui_name: "Unit_/ Unit is dying."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns Object::isEffectivelyDead() while the unit still exists. If the unit is gone but
    the engine remembers it ever existed, returns false (already finished dying). If never
    seen, returns false.
  source: ScriptConditions.cpp:321  # evaluateNamedUnitDying
  dispatch: ScriptConditions.cpp:2742
  gotchas: []
  notes: ""

- name: NAMED_TOTALLY_DEAD
  id: 56
  internal_name: NAMED_TOTALLY_DEAD
  ui_name: "Unit_/ Unit is finished dying."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns true only if the unit no longer exists AND the engine has it in didUnitExist
    (it was once spawned).
  source: ScriptConditions.cpp:339  # evaluateNamedUnitTotallyDead
  dispatch: ScriptConditions.cpp:2744
  gotchas: []
  notes: ""

- name: PLAYER_HAS_OBJECT_COMPARISON
  id: 57
  internal_name: PLAYER_HAS_OBJECT_COMPARISON
  ui_name: "Player_/ Player has (comparison) unit type."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
    - OBJECT_TYPE
  behavior: |
    Counts the player's currently-owned objects of the given type (single template or list)
    via Player::countObjectsByThingTemplate, and compares the count to INT using COMPARISON.
    Caches the result in Condition customData/customFrame; re-uses the cache when no objects
    have been added/removed (frameObjectCountChanged unchanged).
  source: ScriptConditions.cpp:1776  # evaluatePlayerUnitCondition
  dispatch: ScriptConditions.cpp:2877
  gotchas:
    - "Sticky cache by frame; if the engine fails to bump frameObjectCountChanged, the cached value persists."
  notes: ""

- name: OBSOLETE_SCRIPT_1
  id: 58
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    No template registered, no engine handler. Falls through to the default branch and
    evaluates as false.
  source: ""
  dispatch: ScriptConditions.cpp:2727  # default
  gotchas:
    - "Marked obsolete in Scripts.h."
  notes: ""

- name: OBSOLETE_SCRIPT_2
  id: 59
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    No template registered, no engine handler. Falls through to the default branch and
    evaluates as false.
  source: ""
  dispatch: ScriptConditions.cpp:2727  # default
  gotchas:
    - "Marked obsolete in Scripts.h."
  notes: ""

- name: PLAYER_TRIGGERED_SPECIAL_POWER
  id: 60
  internal_name: PLAYER_TRIGGERED_SPECIAL_POWER
  ui_name: "Player_/ Player starts using a special power."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
  behavior: |
    Returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, specialPowerName, true,
    INVALID_ID). The 'true' consumes the latched event. No source-unit constraint.
  source: ScriptConditions.cpp:1463  # evaluatePlayerSpecialPowerFromUnitTriggered (with null unit)
  dispatch: ScriptConditions.cpp:2849
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_COMPLETED_SPECIAL_POWER
  id: 61
  internal_name: PLAYER_COMPLETED_SPECIAL_POWER
  ui_name: "Player_/ Player completed using a special power."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
  behavior: |
    Returns TheScriptEngine->isSpecialPowerComplete(playerIndex, name, true, INVALID_ID).
    Latch consumed on read.
  source: ScriptConditions.cpp:1513  # evaluatePlayerSpecialPowerFromUnitComplete (null unit)
  dispatch: ScriptConditions.cpp:2857
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_MIDWAY_SPECIAL_POWER
  id: 62
  internal_name: PLAYER_MIDWAY_SPECIAL_POWER
  ui_name: "Player_/ Player is midway through using a special power."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
  behavior: |
    Returns TheScriptEngine->isSpecialPowerMidway(playerIndex, name, true, INVALID_ID).
    Latch consumed on read.
  source: ScriptConditions.cpp:1488  # evaluatePlayerSpecialPowerFromUnitMidway (null unit)
  dispatch: ScriptConditions.cpp:2853
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_TRIGGERED_SPECIAL_POWER_FROM_NAMED
  id: 63
  internal_name: PLAYER_TRIGGERED_SPECIAL_POWER_FROM_NAMED
  ui_name: "Player_/ Player start using a special power from a named unit."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
    - UNIT
  behavior: |
    Resolves the named source unit; if the unit no longer exists returns false. Otherwise
    returns TheScriptEngine->isSpecialPowerTriggered(playerIndex, name, true, sourceObjectID).
  source: ScriptConditions.cpp:1463  # evaluatePlayerSpecialPowerFromUnitTriggered
  dispatch: ScriptConditions.cpp:2851
  gotchas:
    - "Returns false if the source unit is dead/missing."
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_COMPLETED_SPECIAL_POWER_FROM_NAMED
  id: 64
  internal_name: PLAYER_COMPLETED_SPECIAL_POWER_FROM_NAMED
  ui_name: "Player_/ Player completed using a special power from a named unit."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
    - UNIT
  behavior: |
    Same as PLAYER_COMPLETED_SPECIAL_POWER but matched to a specific source ObjectID; returns
    false if the unit is gone.
  source: ScriptConditions.cpp:1513  # evaluatePlayerSpecialPowerFromUnitComplete
  dispatch: ScriptConditions.cpp:2859
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_MIDWAY_SPECIAL_POWER_FROM_NAMED
  id: 65
  internal_name: PLAYER_MIDWAY_SPECIAL_POWER_FROM_NAMED
  ui_name: "Player_/ Player is midway through using a special power from a named unit."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
    - UNIT
  behavior: |
    Same as PLAYER_MIDWAY_SPECIAL_POWER but matched to a specific source ObjectID.
  source: ScriptConditions.cpp:1488  # evaluatePlayerSpecialPowerFromUnitMidway
  dispatch: ScriptConditions.cpp:2855
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: DEFUNCT_PLAYER_SELECTED_GENERAL
  id: 66
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.
    No template is registered.
  source: ScriptConditions.cpp:2871
  dispatch: ScriptConditions.cpp:2869
  gotchas:
    - "Marked 'no longer in use' in Scripts.h."
  notes: ""

- name: DEFUNCT_PLAYER_SELECTED_GENERAL_FROM_NAMED
  id: 67
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    Hits the explicit DEFUNCT case in the dispatcher: DEBUG_CRASH and returns false.
    No template is registered.
  source: ScriptConditions.cpp:2871
  dispatch: ScriptConditions.cpp:2870
  gotchas:
    - "Marked 'no longer in use' in Scripts.h."
  notes: ""

- name: PLAYER_BUILT_UPGRADE
  id: 68
  internal_name: PLAYER_BUILT_UPGRADE
  ui_name: "Player_/ Player built an upgrade."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - UPGRADE
  behavior: |
    Returns TheScriptEngine->isUpgradeComplete(playerIndex, upgradeName, true, INVALID_ID).
    Latch consumed on read.
  source: ScriptConditions.cpp:1538  # evaluateUpgradeFromUnitComplete (null unit)
  dispatch: ScriptConditions.cpp:2873
  gotchas:
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_BUILT_UPGRADE_FROM_NAMED
  id: 69
  internal_name: PLAYER_BUILT_UPGRADE_FROM_NAMED
  ui_name: "Player_/ Player built an upgrade from a named unit."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - UPGRADE
    - UNIT
  behavior: |
    Resolves the source unit (returns false if missing) and returns isUpgradeComplete bound
    to that source's ObjectID. Latch consumed on read.
  source: ScriptConditions.cpp:1538  # evaluateUpgradeFromUnitComplete
  dispatch: ScriptConditions.cpp:2875
  gotchas:
    - "Returns false if the source unit is gone."
    - "Latch is consumed on read."
  notes: ""

- name: PLAYER_DESTROYED_N_BUILDINGS_PLAYER
  id: 70
  internal_name: PLAYER_DESTROYED_N_BUILDINGS_PLAYER
  ui_name: "Player_/ Player destroyed N or more of an opponent's buildings."
  untested_label: false
  obsolete: true
  params:
    - SIDE
    - INT
    - SIDE
  behavior: |
    Stub: only verifies that both players resolve, then returns FALSE. The implementation
    contains a TODO; the comparison and counting are never performed.
  source: ScriptConditions.cpp:1949  # evaluatePlayerDestroyedNOrMoreBuildings
  dispatch: ScriptConditions.cpp:2879
  gotchas:
    - "Always returns false; never actually counts destroyed buildings."
  notes: ""

- name: UNIT_COMPLETED_SEQUENTIAL_EXECUTION
  id: 71
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    No template registered, no engine handler. Falls through to dispatcher default and
    evaluates as false.
  source: ""
  dispatch: ScriptConditions.cpp:2727  # default
  gotchas: []
  notes: ""

- name: TEAM_COMPLETED_SEQUENTIAL_EXECUTION
  id: 72
  internal_name: ""
  ui_name: ""
  untested_label: false
  obsolete: true
  params: []
  behavior: |
    No template registered, no engine handler. Falls through to dispatcher default and
    evaluates as false.
  source: ""
  dispatch: ScriptConditions.cpp:2727  # default
  gotchas: []
  notes: ""

- name: PLAYER_HAS_COMPARISON_UNIT_TYPE_IN_TRIGGER_AREA
  id: 73
  internal_name: PLAYER_HAS_COMPARISON_UNIT_TYPE_IN_TRIGGER_AREA
  ui_name: "Player_/ Player has (comparison) unit type in an area."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
    - OBJECT_TYPE
    - TRIGGER_AREA
  behavior: |
    Counts the player's units of the matching type that are inside the trigger area, skipping
    effectively-dead and KINDOF_INERT (but counting KINDOF_CRATE even if "dead"). Compares
    count to INT using COMPARISON. Result is sticky-cached on the Condition until any of the
    player's teams reports didEnterOrExit, or frameObjectCountChanged advances. Dispatcher
    asserts >= 5 parameters or returns false.
  source: ScriptConditions.cpp:436  # evaluatePlayerHasUnitTypeInArea
  dispatch: ScriptConditions.cpp:2881
  gotchas:
    - "Crates count even when dead; other dead-or-INERT objects do not."
    - "Sticky cache; relies on Team didEnterOrExit and frameObjectCountChanged for invalidation."
  notes: ""

- name: PLAYER_HAS_COMPARISON_UNIT_KIND_IN_TRIGGER_AREA
  id: 74
  internal_name: PLAYER_HAS_COMPARISON_UNIT_KIND_IN_TRIGGER_AREA
  ui_name: "Player_/ Player has (comparison) kind of unit or structure in an area."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
    - KIND_OF_PARAM
    - TRIGGER_AREA
  behavior: |
    Same logic as the unit-type variant but tested via Object::isKindOf(KindOfType). No
    KINDOF_CRATE special case (dead/INERT objects are skipped unconditionally). The cache
    handling has a quirk: setCustomData(frame) is used at the end (overwriting the truthy
    1/-1 sentinel with the frame number), so subsequent cache reads compare against frame
    numbers and effectively recompute every call.
  source: ScriptConditions.cpp:529  # evaluatePlayerHasUnitKindInArea
  dispatch: ScriptConditions.cpp:2892
  gotchas:
    - "Cache is broken in this evaluator: customData is overwritten with a frame number rather than 1/-1, so the early-out path almost never hits."
  notes: ""

- name: UNIT_EMPTIED
  id: 75
  internal_name: UNIT_EMPTIED
  ui_name: "Unit_/ Unit has emptied its contents."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Per-unit transport tracker: stores a TransportStatus record per ObjectID with the previous
    frame's container count. Returns true exactly when, on the previous frame, the count was
    >0 and on the current frame it is 0 (and previous frame == frame-1). Otherwise updates
    the record and returns false.
  source: ScriptConditions.cpp:1965  # evaluateUnitHasEmptied
  dispatch: ScriptConditions.cpp:2903
  gotchas:
    - "Edge-triggered on the exact frame the transport reaches zero; one frame of latency required after spawn before the tracker can fire."
  notes: ""

- name: TYPE_SIGHTED
  id: 76
  internal_name: TYPE_SIGHTED
  ui_name: "Unit_/ Unit has sighted a type of unit belonging to a side."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - OBJECT_TYPE
    - SIDE
  behavior: |
    Iterates objects in the named unit's vision range filtered for alive, not-stealthed
    (unless detected/disguised), and on-map. Returns true if any visible object is owned by
    SIDE and its template name is in the OBJECT_TYPE param (single type or list).
  source: ScriptConditions.cpp:1106  # evaluateTypeSighted
  dispatch: ScriptConditions.cpp:2799
  gotchas: []
  notes: ""

- name: NAMED_BUILDING_IS_EMPTY
  id: 77
  internal_name: NAMED_BUILDING_IS_EMPTY
  ui_name: "Unit_/ A specific building is empty."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns true if the named building has a ContainModule and getContainCount()==0.
    Returns false if the building does not exist or has no ContainModule.
  source: ScriptConditions.cpp:1024  # evaluateIsBuildingEmpty
  dispatch: ScriptConditions.cpp:2801
  gotchas: []
  notes: ""

- name: PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS
  id: 78
  internal_name: PLAYER_HAS_N_OR_FEWER_FACTION_BUILDINGS
  ui_name: "Player_/ Player currently owns N or fewer faction buildings."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - INT
  behavior: |
    Counts the player's objects matching kind mask {KINDOF_MP_COUNT_FOR_VICTORY, KINDOF_STRUCTURE}
    (i.e. faction buildings that count for victory) and returns true when INT >= count.
  source: ScriptConditions.cpp:1288  # evaluatePlayerHasNOrFewerFactionBuildings
  dispatch: ScriptConditions.cpp:2811
  gotchas: []
  notes: ""

- name: UNIT_HAS_OBJECT_STATUS
  id: 79
  internal_name: UNIT_HAS_OBJECT_STATUS
  ui_name: "Unit_/ Unit has object status."
  untested_label: false
  obsolete: false
  params:
    - UNIT
    - OBJECT_STATUS
  behavior: |
    Returns Object::getStatusBits().testForAny(statusMask) for the named unit. False if the
    unit doesn't exist.
  source: ScriptConditions.cpp:2059  # evaluateUnitHasObjectStatus
  dispatch: ScriptConditions.cpp:2915
  gotchas: []
  notes: ""

- name: TEAM_ALL_HAS_OBJECT_STATUS
  id: 80
  internal_name: TEAM_ALL_HAS_OBJECT_STATUS
  ui_name: "Team_/ Team has object status - all."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - OBJECT_STATUS
  behavior: |
    Returns true if every member of the named team has the requested status bits. False if
    the team doesn't exist or any member lacks the status.
  source: ScriptConditions.cpp:2070  # evaluateTeamHasObjectStatus(.., true)
  dispatch: ScriptConditions.cpp:2918
  gotchas:
    - "An empty team returns true (vacuous all-quantifier)."
  notes: ""

- name: TEAM_SOME_HAVE_OBJECT_STATUS
  id: 81
  internal_name: TEAM_SOME_HAVE_OBJECT_STATUS
  ui_name: "Team_/ Team has object status - partial."
  untested_label: false
  obsolete: false
  params:
    - TEAM
    - OBJECT_STATUS
  behavior: |
    Returns true if any member of the named team has the requested status bits.
  source: ScriptConditions.cpp:2070  # evaluateTeamHasObjectStatus(.., false)
  dispatch: ScriptConditions.cpp:2921
  gotchas: []
  notes: ""

- name: PLAYER_POWER_COMPARE_PERCENT
  id: 82
  internal_name: PLAYER_POWER_COMPARE_PERCENT
  ui_name: "Player_/ Player has (comparison) percent power supply to consumption."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Compares Player::getEnergy()->getEnergySupplyRatio() (a Real) against INT/100.0 using
    the COMPARISON operator.
  source: ScriptConditions.cpp:1853  # evaluatePlayerHasComparisonPercentPower
  dispatch: ScriptConditions.cpp:2906
  gotchas:
    - "Floating-point equality (== / !=) on power ratio is unreliable."
  notes: ""

- name: PLAYER_EXCESS_POWER_COMPARE_VALUE
  id: 83
  internal_name: PLAYER_EXCESS_POWER_COMPARE_VALUE
  ui_name: "Player_/ Player has (comparison) kilowatts excess power supply."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Compares (Energy::getProduction() - Energy::getConsumption()) (in kilowatts) to INT
    using the COMPARISON operator.
  source: ScriptConditions.cpp:1875  # evaluatePlayerHasComparisonValueExcessPower
  dispatch: ScriptConditions.cpp:2909
  gotchas: []
  notes: ""

- name: SKIRMISH_SPECIAL_POWER_READY
  id: 84
  internal_name: SKIRMISH_SPECIAL_POWER_READY
  ui_name: "Skirmish_/ Player's special power is ready to fire."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SPECIAL_POWER
  behavior: |
    Iterates every object owned by the SIDE player; for any object that has a SpecialPowerModule
    matching the named special power AND can use it (canUseSpecialPower), returns true if its
    cooldown is ready. Otherwise records the earliest readyFrame across all candidates back
    into the SPECIAL_POWER param via friend_setInt and short-circuits future calls until the
    current game frame reaches that frame. If the named SpecialPowerTemplate doesn't exist
    the param is set to -1 (permanent false).
  source: ScriptConditions.cpp:1898  # evaluateSkirmishSpecialPowerIsReady
  dispatch: ScriptConditions.cpp:2912
  gotchas:
    - "MUTATES the SPECIAL_POWER parameter (writes a frame number or -1 in place of the original int)."
    - "Skips objects under construction or disabled."
  notes: ""

- name: SKIRMISH_VALUE_IN_AREA
  id: 85
  internal_name: SKIRMISH_VALUE_IN_AREA
  ui_name: "Skirmish Only_/ Player has total value in area."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
    - TRIGGER_AREA
  behavior: |
    Sums build-cost of all the SIDE player's living, non-INERT objects inside the trigger,
    and compares the sum to INT using COMPARISON. Caches the result on the Condition; cache
    invalidates if any team didEnterOrExit OR frameObjectCountChanged differs from the
    cached frame.
  source: ScriptConditions.cpp:2108  # evaluateSkirmishValueInArea
  dispatch: ScriptConditions.cpp:2924
  gotchas:
    - "Cache invalidation uses '!=' on frameObjectCountChanged (unlike sibling functions which use '>'); this still invalidates on each change."
  notes: ""

- name: SKIRMISH_PLAYER_FACTION
  id: 86
  internal_name: SKIRMISH_PLAYER_FACTION
  ui_name: "Skirmish_/ Player is faction. - untested"
  untested_label: true
  obsolete: false
  params:
    - SIDE
    - FACTION_NAME
  behavior: |
    Resolves the SIDE param to a Player and returns true if Player::getSide() == FACTION_NAME
    string. Player::getSide() returns the PlayerTemplate's "Side =" line value (e.g. "China",
    "ChinaTankGeneral"), NOT the "FactionFoo" template name. The FACTION_NAME parameter
    label is misleading.
  source: ScriptConditions.cpp:2194  # evaluateSkirmishPlayerIsFaction
  dispatch: ScriptConditions.cpp:2927
  gotchas:
    - "Compare against side strings (China, ChinaTankGeneral, ...), not template names (FactionChina)."
    - "UI says 'untested'."
  notes: ""

- name: SKIRMISH_SUPPLIES_VALUE_WITHIN_DISTANCE
  id: 87
  internal_name: SKIRMISH_SUPPLIES_VALUE_WITHIN_DISTANCE
  ui_name: "Skirmish Only_/ Supplies are within specified distance."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - REAL
    - TRIGGER_AREA
    - REAL
  behavior: |
    Around the trigger's center+radius (extended by REAL distance), iterates structures with
    SupplyWarehouseDockUpdate that are neutral or affiliated with the SIDE player. Computes
    box value (player->getSupplyBoxValue() * boxesStored) per warehouse and tracks the max.
    Returns true if maxValue > the second REAL param (compareToValue).
  source: ScriptConditions.cpp:2205  # evaluateSkirmishSuppliesWithinDistancePerimeter
  dispatch: ScriptConditions.cpp:2930
  gotchas:
    - "Only warehouses with SupplyWarehouseDockUpdate are counted; supply piles outside that module are ignored."
  notes: ""

- name: SKIRMISH_TECH_BUILDING_WITHIN_DISTANCE
  id: 88
  internal_name: SKIRMISH_TECH_BUILDING_WITHIN_DISTANCE
  ui_name: "Skirmish Only_/ Tech building is within specified distance."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - REAL
    - TRIGGER_AREA
  behavior: |
    Sticky-cached check: returns true if any KINDOF_TECH_BUILDING within the trigger's
    radius+REAL is allied to the SIDE player and not owned by them. Once it returns
    true/false, the cached value is reused indefinitely (no frame-based invalidation).
  source: ScriptConditions.cpp:2253  # evaluateSkirmishPlayerTechBuildingWithinDistancePerimeter
  dispatch: ScriptConditions.cpp:2933
  gotchas:
    - "Once cached, the result NEVER reevaluates for the lifetime of the Condition (per author comment, intended for one-shot checks)."
  notes: ""

- name: SKIRMISH_COMMAND_BUTTON_READY_ALL
  id: 89
  internal_name: SKIRMISH_COMMAND_BUTTON_READY_ALL
  ui_name: "Skirmish_/ Command Ability is ready - all."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - TEAM
    - COMMANDBUTTON_ALL_ABILITIES
  behavior: |
    Iterates members of the named TEAM (the SIDE param is ignored). For each member that
    actually possesses the command button's special power (or upgrade), tests
    CommandButton::isReady(obj). Returns true only if every applicable member is ready
    (returns true on an empty/skipped team since allReady is the default).
  source: ScriptConditions.cpp:2289  # evaluateSkirmishCommandButtonIsReady(true)
  dispatch: ScriptConditions.cpp:2936
  gotchas:
    - "SIDE parameter is unused in the implementation."
    - "Vacuously true if no team members have the ability."
  notes: ""

- name: SKIRMISH_COMMAND_BUTTON_READY_PARTIAL
  id: 90
  internal_name: SKIRMISH_COMMAND_BUTTON_READY_PARTIAL
  ui_name: "Skirmish_/ Command Ability is ready - partial"
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - TEAM
    - COMMANDBUTTON_ALL_ABILITIES
  behavior: |
    Same iteration as the ALL variant but returns true on the first member where
    CommandButton::isReady is true. Returns false if no qualifying member is ready.
  source: ScriptConditions.cpp:2289  # evaluateSkirmishCommandButtonIsReady(false)
  dispatch: ScriptConditions.cpp:2939
  gotchas:
    - "SIDE parameter is unused."
  notes: ""

- name: SKIRMISH_UNOWNED_FACTION_UNIT_EXISTS
  id: 91
  internal_name: SKIRMISH_UNOWNED_FACTION_UNIT_EXISTS
  ui_name: "Skirmish_/ Unowned faction unit -- comparison."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Counts objects on the NEUTRAL player that are DISABLED_UNMANNED (i.e. abandoned faction
    units) and compares the count to INT using COMPARISON. SIDE parameter is unused.
  source: ScriptConditions.cpp:2327  # evaluateSkirmishUnownedFactionUnitComparison
  dispatch: ScriptConditions.cpp:2942
  gotchas:
    - "SIDE parameter is unused; it's always the neutral player."
    - "Counts only units flagged DISABLED_UNMANNED, not generic neutral-owned units."
  notes: ""

- name: SKIRMISH_PLAYER_HAS_PREREQUISITE_TO_BUILD
  id: 92
  internal_name: SKIRMISH_PLAYER_HAS_PREREQUISITE_TO_BUILD
  ui_name: "Skirmish_/ Player has prerequisites to build an object type."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - OBJECT_TYPE
  behavior: |
    Returns ObjectTypes::canBuildAny(player), i.e. true if the SIDE player satisfies the
    prerequisites for any of the templates in the OBJECT_TYPE param (single type or list).
  source: ScriptConditions.cpp:2374  # evaluateSkirmishPlayerHasPrereqsToBuild
  dispatch: ScriptConditions.cpp:2945
  gotchas: []
  notes: ""

- name: SKIRMISH_PLAYER_HAS_COMPARISON_GARRISONED
  id: 93
  internal_name: SKIRMISH_PLAYER_HAS_COMPARISON_GARRISONED
  ui_name: "Skirmish_/ Player has garrisoned buildings -- comparison."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Counts the SIDE player's objects whose ContainModule isGarrisonable() && containCount > 0
    (garrisoned buildings) and compares to INT.
  source: ScriptConditions.cpp:2388  # evaluateSkirmishPlayerHasComparisonGarrisoned
  dispatch: ScriptConditions.cpp:2948
  gotchas: []
  notes: ""

- name: SKIRMISH_PLAYER_HAS_COMPARISON_CAPTURED_UNITS
  id: 94
  internal_name: SKIRMISH_PLAYER_HAS_COMPARISON_CAPTURED_UNITS
  ui_name: "Skirmish_/ Player has captured units -- comparison"
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - COMPARISON
    - INT
  behavior: |
    Counts the SIDE player's objects with Object::isCaptured() == true and compares to INT.
  source: ScriptConditions.cpp:2439  # evaluateSkirmishPlayerHasComparisonCapturedUnits
  dispatch: ScriptConditions.cpp:2951
  gotchas: []
  notes: ""

- name: SKIRMISH_NAMED_AREA_EXIST
  id: 95
  internal_name: SKIRMISH_NAMED_AREA_EXIST
  ui_name: "Skirmish_/ Area exists."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - TRIGGER_AREA
  behavior: |
    Returns true if TheScriptEngine->getQualifiedTriggerAreaByName(name) is non-null. The
    SIDE param is ignored.
  source: ScriptConditions.cpp:2485  # evaluateSkirmishNamedAreaExists
  dispatch: ScriptConditions.cpp:2954
  gotchas:
    - "SIDE parameter is unused."
  notes: ""

- name: SKIRMISH_PLAYER_HAS_UNITS_IN_AREA
  id: 96
  internal_name: SKIRMISH_PLAYER_HAS_UNITS_IN_AREA
  ui_name: "Skirmish_/ Player has units in an area"
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - TRIGGER_AREA
  behavior: |
    Counts the SIDE player's living, non-INERT, non-PROJECTILE objects inside the trigger.
    Returns true iff count > 0. Result is sticky-cached on the Condition; cache is
    invalidated if any of the player's teams report didEnterOrExit OR
    frameObjectCountChanged advanced past the cached frame.
  source: ScriptConditions.cpp:2492  # evaluateSkirmishPlayerHasUnitsInArea
  dispatch: ScriptConditions.cpp:2957
  gotchas: []
  notes: ""

- name: SKIRMISH_PLAYER_HAS_BEEN_ATTACKED_BY_PLAYER
  id: 97
  internal_name: SKIRMISH_PLAYER_HAS_BEEN_ATTACKED_BY_PLAYER
  ui_name: "Skirmish_/ Player has been attacked by player."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SIDE
  behavior: |
    Returns Player::getAttackedBy(otherPlayerIndex) for the first SIDE param (victim) tested
    against the second SIDE (attacker).
  source: ScriptConditions.cpp:2611  # evaluateSkirmishPlayerHasBeenAttackedByPlayer
  dispatch: ScriptConditions.cpp:2960
  gotchas:
    - "Reads a sticky 'has been attacked' flag on Player; once it is true it remains so."
  notes: ""

- name: SKIRMISH_PLAYER_IS_OUTSIDE_AREA
  id: 98
  internal_name: SKIRMISH_PLAYER_IS_OUTSIDE_AREA
  ui_name: "Skirmish_/ Player doesn't have units in an area."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - TRIGGER_AREA
  behavior: |
    Returns the negation of evaluateSkirmishPlayerHasUnitsInArea (after preflight checks for
    a valid player and trigger). If either the player or the trigger is missing, returns
    FALSE (NOT TRUE).
  source: ScriptConditions.cpp:2627  # evaluateSkirmishPlayerIsOutsideArea
  dispatch: ScriptConditions.cpp:2963
  gotchas:
    - "Missing player/trigger returns false instead of true; is not a strict negation."
    - "Shares cache state with SKIRMISH_PLAYER_HAS_UNITS_IN_AREA via the Condition object."
  notes: ""

- name: SKIRMISH_PLAYER_HAS_DISCOVERED_PLAYER
  id: 99
  internal_name: SKIRMISH_PLAYER_HAS_DISCOVERED_PLAYER
  ui_name: "Skirmish_/ Player has discovered another player."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SIDE
  behavior: |
    Iterates every object owned by the FIRST SIDE param (the discovered player) and returns
    true if any of those objects has shroud status CLEAR or PARTIAL_CLEAR for the SECOND
    SIDE (the discoverer).
  source: ScriptConditions.cpp:2644  # evaluateSkirmishPlayerHasDiscoveredPlayer
  dispatch: ScriptConditions.cpp:2966
  gotchas:
    - "Parameter ordering: first SIDE = the OWNER of the units being checked, second SIDE = the OBSERVER. The function body iterates the first player's objects and tests visibility to the second."
  notes: ""

- name: PLAYER_ACQUIRED_SCIENCE
  id: 100
  internal_name: PLAYER_ACQUIRED_SCIENCE
  ui_name: "Player_/ Player acquired a Science."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SCIENCE
  behavior: |
    Resolves SCIENCE by internal name; returns false if invalid. Otherwise
    TheScriptEngine->isScienceAcquired(playerIndex, science, true) consumes any latched
    just-acquired event (the latch returns true once after the science is purchased).
  source: ScriptConditions.cpp:1563  # evaluateScienceAcquired
  dispatch: ScriptConditions.cpp:2861
  gotchas:
    - "Latch is consumed on read (only first reader sees the acquire event)."
  notes: ""

- name: PLAYER_HAS_SCIENCEPURCHASEPOINTS
  id: 101
  internal_name: PLAYER_HAS_SCIENCEPURCHASEPOINTS
  ui_name: "Player_/ Player has a certain number of Science Purchase Points available."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - INT
  behavior: |
    Returns Player::getSciencePurchasePoints() >= INT.
  source: ScriptConditions.cpp:1595  # evaluateSciencePurchasePoints
  dispatch: ScriptConditions.cpp:2865
  gotchas: []
  notes: ""

- name: PLAYER_CAN_PURCHASE_SCIENCE
  id: 102
  internal_name: PLAYER_CAN_PURCHASE_SCIENCE
  ui_name: "Player_/ Player can purchase a particular Science (has all prereqs & points)."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - SCIENCE
  behavior: |
    Returns Player::isCapableOfPurchasingScience(science) (verifies prereqs and points).
  source: ScriptConditions.cpp:1579  # evaluateCanPurchaseScience
  dispatch: ScriptConditions.cpp:2863
  gotchas: []
  notes: ""

- name: MUSIC_TRACK_HAS_COMPLETED
  id: 103
  internal_name: MUSIC_TRACK_HAS_COMPLETED
  ui_name: "Multimedia_/ Music track has completed some number of times."
  untested_label: false
  obsolete: false
  params:
    - MUSIC
    - INT
  behavior: |
    Returns TheAudio->hasMusicTrackCompleted(name, count). The UI string warns this script
    must only be used to start other music; using it to drive arbitrary logic breaks replays.
  source: ScriptConditions.cpp:2684  # evaluateMusicHasCompleted
  dispatch: ScriptConditions.cpp:2969
  gotchas:
    - "Per the UI string, using this for anything other than chaining music breaks replay determinism."
  notes: ""

- name: PLAYER_LOST_OBJECT_TYPE
  id: 104
  internal_name: PLAYER_LOST_OBJECT_TYPE
  ui_name: "Player_/ Player has lost an object of type."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - OBJECT_TYPE
  behavior: |
    Counts the SIDE player's currently owned + recently destroyed objects of the given type
    (the 'true' flag to countObjectsByThingTemplate includes destroyed). Compares with the
    last-known count cached in TheScriptEngine->getObjectCount(playerIndex, typeName); if
    they differ, updates the cache and returns true iff the new sum is LESS than the prior
    cached count (i.e. a unit just left existence).
  source: ScriptConditions.cpp:2691  # evaluatePlayerLostObjectType
  dispatch: ScriptConditions.cpp:2981
  gotchas:
    - "MUTATES engine state: writes back the new count to TheScriptEngine->setObjectCount."
    - "Edge-triggered: only true on the evaluation that first observes the count drop."
    - "Multiple scripts watching the same player+type race: the first to evaluate updates the cache and the second sees no change."
  notes: ""

- name: SUPPLY_SOURCE_SAFE
  id: 105
  internal_name: SUPPLY_SOURCE_SAFE
  ui_name: "Skirmish_/ Supply source is safe."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - INT
  behavior: |
    Throttled check (every 2*LOGICFRAMES_PER_SECOND): returns Player::isSupplySourceSafe(INT)
    where INT is the minimum required supplies. The result is sticky-cached on the
    Condition's customData/customFrame between evaluations.
  source: ScriptConditions.cpp:2567  # evaluateSkirmishSupplySourceSafe
  dispatch: ScriptConditions.cpp:2972
  gotchas:
    - "Result lags behavior by up to 2 seconds (throttle)."
  notes: ""

- name: SUPPLY_SOURCE_ATTACKED
  id: 106
  internal_name: SUPPLY_SOURCE_ATTACKED
  ui_name: "Skirmish_/ Supply source is attacked."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Returns Player::isSupplySourceAttacked() for the resolved player.
  source: ScriptConditions.cpp:2589  # evaluateSkirmishSupplySourceAttacked
  dispatch: ScriptConditions.cpp:2975
  gotchas: []
  notes: ""

- name: START_POSITION_IS
  id: 107
  internal_name: START_POSITION_IS
  ui_name: "Skirmish_/ Start position."
  untested_label: false
  obsolete: false
  params:
    - SIDE
    - INT
  behavior: |
    Returns true if Player::getMpStartIndex() == (INT - 1). The script-author-facing values
    are 1-based (1, 2, 3 ...) but Player stores them 0-based.
  source: ScriptConditions.cpp:2599  # evaluateSkirmishStartPosition
  dispatch: ScriptConditions.cpp:2978
  gotchas:
    - "INT param is 1-based externally; subtract 1 internally."
  notes: ""

- name: NAMED_HAS_FREE_CONTAINER_SLOTS
  id: 108
  internal_name: NAMED_HAS_FREE_CONTAINER_SLOTS
  ui_name: "Unit_/ Unit has free container slots."
  untested_label: false
  obsolete: false
  params:
    - UNIT
  behavior: |
    Returns true if the named unit has a ContainModule with current count < max capacity.
    False otherwise (no unit, no container, or container full).
  source: ScriptConditions.cpp:1609  # evaluateNamedHasFreeContainerSlots
  dispatch: ScriptConditions.cpp:2867
  gotchas: []
  notes: ""

- name: PLAYER_IS_TACTICAL_AI
  id: 109
  internal_name: PLAYER_IS_TACTICAL_AI
  ui_name: "Player_/ Player is a Tactical AI (lobby slot SLOT_TACTICAL_AI)."
  untested_label: false
  obsolete: false
  params:
    - SIDE
  behavior: |
    Resolves the SIDE param to a Player and returns Player::isTacticalAIPlayer(). True only
    when the player's lobby slot was SLOT_TACTICAL_AI; false for human, classic Brutal AI,
    Easy/Medium AI, or any other slot type. A Tactical AI player additionally has
    DIFFICULTY_HARD set, so any script gated on diff=H also runs for them - use this
    condition to differentiate Tactical-AI behaviour from regular Brutal AI behaviour.
  source: ScriptConditions.cpp:1631  # evaluatePlayerIsTacticalAI
  dispatch: ScriptConditions.cpp:2870
  gotchas:
    - "Fork-only: added by GeneralsZulu, not present in vanilla EA Generals/ZH source."
    - "Tactical AI players also satisfy diff=H gating, so existing Hard scripts run unchanged."
  notes: |
    Use with <This Player> to gate a team's production-condition or on-create script to
    Tactical-AI-only behaviour. Use with <This Player's Enemy> to react when fighting a
    Tactical AI.
```
