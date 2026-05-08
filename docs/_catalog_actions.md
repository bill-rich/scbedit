# Generated action catalog (do not edit; regenerate from engine source)

actions:
  - name: DEBUG_MESSAGE_BOX
    id: 0
    internal_name: "DEBUG_MESSAGE_BOX"
    ui_name: "Scripting_/Debug/Display message and pause"
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
    behavior: |
      Calls doDebugMessage(text, pause=true). In debug builds opens a modal message box; in release builds it's a no-op (DEBUG_LOG only).
    source: "ScriptActions.cpp:340"
    dispatch: "ScriptActions.cpp:6549"
    gotchas:
      - "Debug-only output; safe in shipping but produces nothing visible."
    notes: ""
  - name: SET_FLAG
    id: 1
    internal_name: "SET_FLAG"
    ui_name: "Scripting_/Flags/Set flag to value"
    untested_label: false
    obsolete: false
    params:
      - FLAG
      - BOOLEAN
    behavior: |
      Sets the named script flag to the boolean parameter via ScriptEngine::setFlag.
    source: "ScriptEngine.cpp:6484"
    dispatch: "ScriptEngine.cpp:7638"
    gotchas: []
    notes: ""
  - name: SET_COUNTER
    id: 2
    internal_name: "SET_COUNTER"
    ui_name: "Scripting_/Counters/Set counter to a value"
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - INT
    behavior: |
      Sets the named counter to the integer parameter via ScriptEngine::setCounter.
    source: "ScriptEngine.cpp:6357"
    dispatch: "ScriptEngine.cpp:7634"
    gotchas: []
    notes: ""
  - name: VICTORY
    id: 3
    internal_name: "VICTORY"
    ui_name: "User_/ Announce win"
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      Calls doVictory()/registers a victory event for the local player; ends the match in victory.
    source: "ScriptActions.cpp:210"
    dispatch: "ScriptActions.cpp:6707"
    gotchas:
      - "Two templates registered ('User_/ Announce win' and 'Multiplayer_/ Announce victory.'); the second one wins, so this is multiplayer-style victory ending the game with the 'Victorious' window."
    notes: ""
  - name: DEFEAT
    id: 4
    internal_name: "DEFEAT"
    ui_name: "User_/ Announce loss"
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      Calls doDefeat(); registers a defeat for the local player and ends the match.
    source: "ScriptActions.cpp:234"
    dispatch: "ScriptActions.cpp:6710"
    gotchas:
      - "Two templates registered; the multiplayer one wins."
    notes: ""
  - name: NO_OP
    id: 5
    internal_name: "NO_OP"
    ui_name: "Scripting_/Debug/Null operation."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      Does nothing (explicit no-op case in ScriptEngine::executeActions).
    source: ""
    dispatch: "ScriptEngine.cpp:7663"
    gotchas: []
    notes: ""
  - name: SET_TIMER
    id: 6
    internal_name: "SET_TIMER"
    ui_name: "Scripting_/Timer/Frame countdown timer -- set."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - INT
    behavior: |
      Calls ScriptEngine::setTimer(action, millisecondTimer=false, random=false). Starts a frame-based countdown timer with the given expiry frame count.
    source: "ScriptEngine.cpp:6732"
    dispatch: "ScriptEngine.cpp:7641"
    gotchas: []
    notes: ""
  - name: PLAY_SOUND_EFFECT
    id: 7
    internal_name: "PLAY_SOUND_EFFECT"
    ui_name: "Multimedia_/Sound Effect/Play sound effect."
    untested_label: false
    obsolete: false
    params:
      - SOUND
    behavior: |
      doPlaySoundEffect plays the named sound (UI/world-position-less).
    source: "ScriptActions.cpp:348"
    dispatch: "ScriptActions.cpp:6620"
    gotchas: []
    notes: ""
  - name: ENABLE_SCRIPT
    id: 8
    internal_name: "ENABLE_SCRIPT"
    ui_name: "Scripting_/Script/Enable Script."
    untested_label: false
    obsolete: false
    params:
      - SCRIPT
    behavior: |
      ScriptEngine::enableScript flips a script's m_isActive flag on by name.
    source: "ScriptEngine.cpp:6815"
    dispatch: "ScriptEngine.cpp:7647"
    gotchas:
      - "No-op if the named script doesn't exist."
    notes: ""
  - name: DISABLE_SCRIPT
    id: 9
    internal_name: "DISABLE_SCRIPT"
    ui_name: "Scripting_/Script/Disable script."
    untested_label: false
    obsolete: false
    params:
      - SCRIPT
    behavior: |
      ScriptEngine::disableScript flips a script's m_isActive flag off by name.
    source: "ScriptEngine.cpp:6831"
    dispatch: "ScriptEngine.cpp:7648"
    gotchas: []
    notes: ""
  - name: CALL_SUBROUTINE
    id: 10
    internal_name: "CALL_SUBROUTINE"
    ui_name: "Scripting_/Script/Run subroutine script."
    untested_label: false
    obsolete: false
    params:
      - SCRIPT_SUBROUTINE
    behavior: |
      ScriptEngine::callSubroutine evaluates the named subroutine script's actions immediately, inline, regardless of the subroutine's own conditions.
    source: "ScriptEngine.cpp:6847"
    dispatch: "ScriptEngine.cpp:7649"
    gotchas:
      - "Subroutines must be flagged isSubroutine=true in the editor; otherwise they auto-run via the main loop too."
    notes: ""
  - name: PLAY_SOUND_EFFECT_AT
    id: 11
    internal_name: "PLAY_SOUND_EFFECT_AT"
    ui_name: "Multimedia_/Sound Effect/Play sound effect at waypoint."
    untested_label: false
    obsolete: false
    params:
      - SOUND
      - WAYPOINT
    behavior: |
      doPlaySoundEffectAt plays the named sound at the named waypoint's position.
    source: "ScriptActions.cpp:360"
    dispatch: "ScriptActions.cpp:6695"
    gotchas: []
    notes: ""
  - name: DAMAGE_MEMBERS_OF_TEAM
    id: 12
    internal_name: "DAMAGE_MEMBERS_OF_TEAM"
    ui_name: "Team_/Damage/Damage the members of a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - REAL
    behavior: |
      doDamageTeamMembers applies the given damage amount to every unit in the team. Pass -1 for instant kill.
    source: "ScriptActions.cpp:397"
    dispatch: "ScriptActions.cpp:6555"
    gotchas:
      - "Damage type is UNRESISTABLE (bypasses armor)."
    notes: ""
  - name: MOVE_TEAM_TO
    id: 13
    internal_name: "MOVE_TEAM_TO"
    ui_name: "Team_/Move/Set to move to a location."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT
    behavior: |
      doMoveToWaypoint orders every team member to move to the named waypoint via AI guard/move command.
    source: "ScriptActions.cpp:410"
    dispatch: "ScriptActions.cpp:6558"
    gotchas: []
    notes: ""
  - name: MOVE_CAMERA_TO
    id: 14
    internal_name: "MOVE_CAMERA_TO"
    ui_name: "Camera_/Move/Move the camera to a location."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doMoveCameraTo eases the tactical camera to a waypoint over a duration, with shutter, ease-in, and ease-out parameters.
    source: "ScriptActions.cpp:803"
    dispatch: "ScriptActions.cpp:6623"
    gotchas: []
    notes: ""
  - name: INCREMENT_COUNTER
    id: 15
    internal_name: "INCREMENT_COUNTER"
    ui_name: "Scripting_/Counters/Increment counter."
    untested_label: false
    obsolete: false
    params:
      - INT
      - COUNTER
    behavior: |
      ScriptEngine::addCounter adds the integer parameter to the named counter.
    source: "ScriptEngine.cpp:6425"
    dispatch: "ScriptEngine.cpp:7636"
    gotchas: []
    notes: ""
  - name: DECREMENT_COUNTER
    id: 16
    internal_name: "DECREMENT_COUNTER"
    ui_name: "Scripting_/Counters/Decrement counter."
    untested_label: false
    obsolete: false
    params:
      - INT
      - COUNTER
    behavior: |
      ScriptEngine::subCounter subtracts the integer from the named counter.
    source: "ScriptEngine.cpp:6440"
    dispatch: "ScriptEngine.cpp:7637"
    gotchas: []
    notes: ""
  - name: MOVE_CAMERA_ALONG_WAYPOINT_PATH
    id: 17
    internal_name: "MOVE_CAMERA_ALONG_WAYPOINT_PATH"
    ui_name: "Camera_/Move/Move along a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doMoveCameraAlongWaypointPath moves the camera along the waypoint chain starting at the given waypoint, with timing and easing.
    source: "ScriptActions.cpp:959"
    dispatch: "ScriptActions.cpp:6650"
    gotchas: []
    notes: ""
  - name: ROTATE_CAMERA
    id: 18
    internal_name: "ROTATE_CAMERA"
    ui_name: "Camera_/Rotate/ Rotate around the current viewpoint."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doRotateCamera rotates the camera around the current focus point a number of times over the given duration.
    source: "ScriptActions.cpp:930"
    dispatch: "ScriptActions.cpp:6653"
    gotchas: []
    notes: ""
  - name: RESET_CAMERA
    id: 19
    internal_name: "RESET_CAMERA"
    ui_name: "Camera_/Move/ Reset to the default view."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - REAL
    behavior: |
      doResetCamera returns the tactical camera to a default position centered on the named waypoint.
    source: "ScriptActions.cpp:916"
    dispatch: "ScriptActions.cpp:6662"
    gotchas: []
    notes: ""
  - name: SET_MILLISECOND_TIMER
    id: 20
    internal_name: "SET_MILLISECOND_TIMER"
    ui_name: "Scripting_/Timer/Seconds countdown timer -- set."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - REAL
    behavior: |
      ScriptEngine::setTimer with millisecondTimer=true; expires after the given seconds.
    source: "ScriptEngine.cpp:6732"
    dispatch: "ScriptEngine.cpp:7642"
    gotchas: []
    notes: ""
  - name: CAMERA_MOD_FREEZE_TIME
    id: 21
    internal_name: "CAMERA_MOD_FREEZE_TIME"
    ui_name: "Camera_/Move/Modify/ Freeze time during the camera movement."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      Calls TheTacticalView->cameraModFreezeTime(); during the next moveCameraTo/MoveAlongWaypointPath, game time pauses.
    source: ""
    dispatch: "ScriptActions.cpp:6668"
    gotchas:
      - "Has effect only on a subsequent camera-movement action; otherwise no-op."
    notes: ""
  - name: SET_VISUAL_SPEED_MULTIPLIER
    id: 22
    internal_name: "SET_VISUAL_SPEED_MULTIPLIER"
    ui_name: "{Compatibility}_/Multimedia/Modify visual game time."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      TheTacticalView->setTimeMultiplier(N) drops or replays frames so visual playback runs at N times normal speed.
    source: ""
    dispatch: "ScriptActions.cpp:6686"
    gotchas:
      - "Affects rendering cadence only; the simulation tick is unchanged. Marked '{Compatibility}' in the UI."
    notes: ""
  - name: CREATE_OBJECT
    id: 23
    internal_name: "CREATE_OBJECT"
    ui_name: "Unit_/Spawn/Spawn object."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
      - TEAM
      - COORD3D
      - ANGLE
    behavior: |
      doCreateObject (sub-overload) instantiates an OBJECT_TYPE on the given team at a coord with an angle.
    source: "ScriptActions.cpp:972"
    dispatch: "ScriptActions.cpp:6716"
    gotchas:
      - "Used by both CREATE_OBJECT and UNIT_SPAWN_NAMED_LOCATION_ORIENTATION; CREATE_OBJECT does not name the unit."
    notes: ""
  - name: SUSPEND_BACKGROUND_SOUNDS
    id: 24
    internal_name: "SUSPEND_BACKGROUND_SOUNDS"
    ui_name: "Multimedia_/All Sounds/Suspend all sounds."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      TheAudio->pauseAudio(AudioAffect_Sound) silences sound channel.
    source: ""
    dispatch: "ScriptActions.cpp:6689"
    gotchas: []
    notes: ""
  - name: RESUME_BACKGROUND_SOUNDS
    id: 25
    internal_name: "RESUME_BACKGROUND_SOUNDS"
    ui_name: "Multimedia_/All Sounds/Resume all sounds."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      TheAudio->resumeAudio(AudioAffect_Sound) restores sound channel.
    source: ""
    dispatch: "ScriptActions.cpp:6692"
    gotchas: []
    notes: ""
  - name: CAMERA_MOD_SET_FINAL_ZOOM
    id: 26
    internal_name: "CAMERA_MOD_SET_FINAL_ZOOM"
    ui_name: "Camera_/Move/Modify/Set Final zoom for camera movement."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - PERCENT
      - PERCENT
    behavior: |
      TheTacticalView->cameraModFinalZoom(zoom, easeIn, easeOut) sets the zoom the next camera move should end with.
    source: ""
    dispatch: "ScriptActions.cpp:6674"
    gotchas:
      - "Modifies the next pending camera move only."
    notes: ""
  - name: CAMERA_MOD_SET_FINAL_PITCH
    id: 27
    internal_name: "CAMERA_MOD_SET_FINAL_PITCH"
    ui_name: "Camera_/Move/Modify/Set Final pitch for camera movement."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - PERCENT
      - PERCENT
    behavior: |
      TheTacticalView->cameraModFinalPitch(pitch, easeIn, easeOut) sets the pitch the next camera move should end with.
    source: ""
    dispatch: "ScriptActions.cpp:6677"
    gotchas:
      - "Modifies the next pending camera move only."
    notes: ""
  - name: CAMERA_MOD_FREEZE_ANGLE
    id: 28
    internal_name: "CAMERA_MOD_FREEZE_ANGLE"
    ui_name: "Camera_/Move/Modify/ Freeze camera angle during the camera movement."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      TheTacticalView->cameraModFreezeAngle(); during next camera move, the camera angle stays fixed.
    source: ""
    dispatch: "ScriptActions.cpp:6671"
    gotchas:
      - "Modifies the next pending camera move only."
    notes: ""
  - name: CAMERA_MOD_SET_FINAL_SPEED_MULTIPLIER
    id: 29
    internal_name: "CAMERA_MOD_SET_FINAL_SPEED_MULTIPLIER"
    ui_name: "{Compatibility}_/Camera/Modify/Final visual game time for camera movement."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      TheTacticalView->cameraModFinalTimeMultiplier(int) sets a final visual speed for end of next camera movement.
    source: ""
    dispatch: "ScriptActions.cpp:6680"
    gotchas:
      - "Marked '{Compatibility}'."
    notes: ""
  - name: CAMERA_MOD_SET_ROLLING_AVERAGE
    id: 30
    internal_name: "CAMERA_MOD_SET_ROLLING_AVERAGE"
    ui_name: "Camera_/Move/Modify/ Number of frames to average movements."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      TheTacticalView->cameraModRollingAverage(N) smooths the next camera move by averaging the last N frames of position/angle.
    source: ""
    dispatch: "ScriptActions.cpp:6683"
    gotchas: []
    notes: ""
  - name: CAMERA_MOD_FINAL_LOOK_TOWARD
    id: 31
    internal_name: "CAMERA_MOD_FINAL_LOOK_TOWARD"
    ui_name: "{Compatibility}_/Camera/Modify/Move/ Final camera look toward point."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
    behavior: |
      doModCameraFinalLookToward causes the camera to look toward the given waypoint at the end of the next camera move.
    source: "ScriptActions.cpp:873"
    dispatch: "ScriptActions.cpp:6647"
    gotchas:
      - "Marked '{Compatibility}'."
    notes: ""
  - name: CAMERA_MOD_LOOK_TOWARD
    id: 32
    internal_name: "CAMERA_MOD_LOOK_TOWARD"
    ui_name: "Camera_/Modify/Move/Camera look toward point while moving."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
    behavior: |
      doModCameraLookToward sets a per-frame look-toward target during the next camera move.
    source: "ScriptActions.cpp:859"
    dispatch: "ScriptActions.cpp:6644"
    gotchas: []
    notes: ""
  - name: TEAM_ATTACK_TEAM
    id: 33
    internal_name: "TEAM_ATTACK_TEAM"
    ui_name: "Team_/Attack/Set to attack -- another team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TEAM
    behavior: |
      doTeamAttackTeam orders teamA to attack any visible member of teamB. Implementation looks up both teams and issues an AI attack-object command.
    source: "ScriptActions.cpp:1038"
    dispatch: "ScriptActions.cpp:6724"
    gotchas: []
    notes: ""
  - name: CREATE_REINFORCEMENT_TEAM
    id: 34
    internal_name: "CREATE_REINFORCEMENT_TEAM"
    ui_name: "Team_/ Spawn a reinforcement team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT
    behavior: |
      doCreateReinforcements builds a team from its template and spawns it at the named waypoint, then begins its 'on create' script.
    source: "ScriptActions.cpp:502"
    dispatch: "ScriptActions.cpp:6590"
    gotchas:
      - "Spawns the team's full unit list immediately; if the waypoint is occupied or fogged, behavior may be unpredictable."
    notes: ""
  - name: MOVE_CAMERA_TO_SELECTION
    id: 35
    internal_name: "MOVE_CAMERA_TO_SELECTION"
    ui_name: "Camera_/Move/Modify/ End movement at selected unit."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doModCameraMoveToSelection ends the in-progress camera move at the locally-selected unit's position.
    source: "ScriptActions.cpp:887"
    dispatch: "ScriptActions.cpp:6665"
    gotchas:
      - "Acts on the local client's selection; in multiplayer, only that client sees the result."
    notes: ""
  - name: TEAM_FOLLOW_WAYPOINTS
    id: 36
    internal_name: "TEAM_FOLLOW_WAYPOINTS"
    ui_name: "Team_/Move/Set to follow a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT_PATH
      - BOOLEAN
    behavior: |
      doTeamFollowWaypoints orders the team to follow the waypoint path starting at the given waypoint; param2 controls 'as a team' (move together) vs individually.
    source: "ScriptActions.cpp:1819"
    dispatch: "ScriptActions.cpp:6567"
    gotchas: []
    notes: ""
  - name: TEAM_SET_STATE
    id: 37
    internal_name: "TEAM_SET_STATE"
    ui_name: "Team_/Misc/Team custom state - set state."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TEAM_STATE
    behavior: |
      doSetTeamState sets a team's custom state string used by team-state conditions.
    source: "ScriptActions.cpp:490"
    dispatch: "ScriptActions.cpp:6564"
    gotchas: []
    notes: ""
  - name: MOVE_NAMED_UNIT_TO
    id: 38
    internal_name: "MOVE_NAMED_UNIT_TO"
    ui_name: "Unit_/Move/Move a specific unit to a location."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - WAYPOINT
    behavior: |
      doNamedMoveToWaypoint orders the named unit to move to the named waypoint via AI move command.
    source: "ScriptActions.cpp:438"
    dispatch: "ScriptActions.cpp:6561"
    gotchas: []
    notes: ""
  - name: NAMED_ATTACK_NAMED
    id: 39
    internal_name: "NAMED_ATTACK_NAMED"
    ui_name: "Unit_/Attack/Set unit to attack another unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - UNIT
    behavior: |
      Implemented inline (case 6727) via doNamedAttackNamed; orders unit A to attack object B.
    source: "ScriptActions.cpp:1066"
    dispatch: "ScriptActions.cpp:6727"
    gotchas: []
    notes: ""
  - name: CREATE_NAMED_ON_TEAM_AT_WAYPOINT
    id: 40
    internal_name: "CREATE_NAMED_ON_TEAM_AT_WAYPOINT"
    ui_name: "Unit_/Spawn/Spawn -- named unit on a team at a waypoint."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - OBJECT_TYPE
      - TEAM
      - WAYPOINT
    behavior: |
      doCreateNamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team at the named waypoint, naming the unit so future scripts can reference it.
    source: ""
    dispatch: "ScriptActions.cpp:6730"
    gotchas: []
    notes: ""
  - name: CREATE_UNNAMED_ON_TEAM_AT_WAYPOINT
    id: 41
    internal_name: "CREATE_UNNAMED_ON_TEAM_AT_WAYPOINT"
    ui_name: "Unit_/Spawn/Spawn -- unnamed unit on a team at a waypoint."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
      - TEAM
      - WAYPOINT
    behavior: |
      doCreateUnnamedOnTeamAtWaypoint spawns a unit of the given OBJECT_TYPE on the given team at the named waypoint without a name.
    source: ""
    dispatch: "ScriptActions.cpp:6733"
    gotchas: []
    notes: ""
  - name: NAMED_APPLY_ATTACK_PRIORITY_SET
    id: 42
    internal_name: "NAMED_APPLY_ATTACK_PRIORITY_SET"
    ui_name: "AttackPrioritySet_/Apply/Unit/Apply unit's attack priority set."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - ATTACK_PRIORITY_SET
    behavior: |
      doNamedApplyAttackPrioritySet binds the given AttackPrioritySet to the named unit's AI; subsequent attack-target selection consults it.
    source: ""
    dispatch: "ScriptActions.cpp:6737"
    gotchas:
      - "The set must have been defined first via SET_ATTACK_PRIORITY_THING / SET_ATTACK_PRIORITY_KIND_OF / SET_DEFAULT_ATTACK_PRIORITY."
    notes: ""
  - name: TEAM_APPLY_ATTACK_PRIORITY_SET
    id: 43
    internal_name: "TEAM_APPLY_ATTACK_PRIORITY_SET"
    ui_name: "AttackPrioritySet_/Apply/Team/Apply a team's attack priority set."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - ATTACK_PRIORITY_SET
    behavior: |
      doTeamApplyAttackPrioritySet binds the given AttackPrioritySet to every member of the team.
    source: ""
    dispatch: "ScriptActions.cpp:6740"
    gotchas:
      - "Same dependency on prior priority-set construction; without configured priorities the set defaults to all-zero."
    notes: ""
  - name: SET_BASE_CONSTRUCTION_SPEED
    id: 44
    internal_name: "SET_BASE_CONSTRUCTION_SPEED"
    ui_name: "Player_/AI/Set the delay between building teams."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doSetBaseConstructionSpeed sets the AI player's delay (in seconds) between attempts to build the next team.
    source: ""
    dispatch: "ScriptActions.cpp:6743"
    gotchas: []
    notes: ""
  - name: NAMED_SET_ATTITUDE
    id: 45
    internal_name: "NAMED_SET_ATTITUDE"
    ui_name: "Unit_/Mood/Set the general attitude of a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - AI_MOOD
    behavior: |
      doNamedSetAttitude sets the AIAttitude (NORMAL, AGGRESSIVE, ALERT, etc.) on the named unit's AI.
    source: ""
    dispatch: "ScriptActions.cpp:6746"
    gotchas: []
    notes: ""
  - name: TEAM_SET_ATTITUDE
    id: 46
    internal_name: "TEAM_SET_ATTITUDE"
    ui_name: "Team_/Mood/Set the general attitude of a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - AI_MOOD
    behavior: |
      doTeamSetAttitude sets each team member's AIAttitude.
    source: ""
    dispatch: "ScriptActions.cpp:6749"
    gotchas: []
    notes: ""
  - name: NAMED_ATTACK_AREA
    id: 47
    internal_name: "NAMED_ATTACK_AREA"
    ui_name: "Unit_/Attack/Set a specific unit to attack a specific trigger area."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - TRIGGER_AREA
    behavior: |
      doNamedAttackArea orders the named unit to attack any enemy inside the named TriggerArea polygon.
    source: "ScriptActions.cpp:1364"
    dispatch: "ScriptActions.cpp:6758"
    gotchas: []
    notes: ""
  - name: NAMED_ATTACK_TEAM
    id: 48
    internal_name: "NAMED_ATTACK_TEAM"
    ui_name: "Unit_/Attack/Set a specific unit to attack a team."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - TEAM
    behavior: |
      doNamedAttackTeam orders the named unit to attack the given team's members.
    source: "ScriptActions.cpp:1390"
    dispatch: "ScriptActions.cpp:6761"
    gotchas: []
    notes: ""
  - name: TEAM_ATTACK_AREA
    id: 49
    internal_name: "TEAM_ATTACK_AREA"
    ui_name: "Team_/Attack/Set to attack -- trigger area."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TRIGGER_AREA
    behavior: |
      doTeamAttackArea orders the team to attack anything in the named trigger area.
    source: "ScriptActions.cpp:1415"
    dispatch: "ScriptActions.cpp:6764"
    gotchas: []
    notes: ""
  - name: TEAM_ATTACK_NAMED
    id: 50
    internal_name: "TEAM_ATTACK_NAMED"
    ui_name: "Team_/Attack/Set to attack -- specific unit."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - UNIT
    behavior: |
      doTeamAttackNamed orders the team to attack a specific named unit.
    source: "ScriptActions.cpp:1446"
    dispatch: "ScriptActions.cpp:6767"
    gotchas: []
    notes: ""
  - name: TEAM_LOAD_TRANSPORTS
    id: 51
    internal_name: "TEAM_LOAD_TRANSPORTS"
    ui_name: "Team_/Transport/Transport -- automatically load."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamLoadTransports tells transports/passengers in the team to auto-pair and load.
    source: "ScriptActions.cpp:1476"
    dispatch: "ScriptActions.cpp:6770"
    gotchas: []
    notes: ""
  - name: NAMED_ENTER_NAMED
    id: 52
    internal_name: "NAMED_ENTER_NAMED"
    ui_name: "Unit_/Transport/Transport -- load unit into specific transport."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - UNIT
    behavior: |
      doNamedEnterNamed orders unit A to enter transport unit B.
    source: "ScriptActions.cpp:1535"
    dispatch: "ScriptActions.cpp:6773"
    gotchas: []
    notes: ""
  - name: TEAM_ENTER_NAMED
    id: 53
    internal_name: "TEAM_ENTER_NAMED"
    ui_name: "Team_/Transport/Transport -- load team into specific transport."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - UNIT
    behavior: |
      doTeamEnterNamed orders every team member to enter transport unit B.
    source: "ScriptActions.cpp:1559"
    dispatch: "ScriptActions.cpp:6776"
    gotchas: []
    notes: ""
  - name: NAMED_EXIT_ALL
    id: 54
    internal_name: "NAMED_EXIT_ALL"
    ui_name: "Unit_/Transport/Transport -- unload units from specific transport."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedExitAll orders the named transport to unload all riders.
    source: "ScriptActions.cpp:1584"
    dispatch: "ScriptActions.cpp:6779"
    gotchas: []
    notes: ""
  - name: TEAM_EXIT_ALL
    id: 55
    internal_name: "TEAM_EXIT_ALL"
    ui_name: "Team_/Transport/Transport -- unload team from all."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamExitAll has every transport/structure in the team unload its passengers.
    source: "ScriptActions.cpp:1604"
    dispatch: "ScriptActions.cpp:6782"
    gotchas: []
    notes: ""
  - name: NAMED_FOLLOW_WAYPOINTS
    id: 56
    internal_name: "NAMED_FOLLOW_WAYPOINTS"
    ui_name: "Unit_/Move/Set a specific unit to follow a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - WAYPOINT_PATH
    behavior: |
      doNamedFollowWaypoints orders the named unit onto the waypoint chain.
    source: "ScriptActions.cpp:1646"
    dispatch: "ScriptActions.cpp:6788"
    gotchas: []
    notes: ""
  - name: NAMED_GUARD
    id: 57
    internal_name: "NAMED_GUARD"
    ui_name: "Unit_/Move/Set to guard."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedGuard puts the named unit into AIGuard at its current location.
    source: "ScriptActions.cpp:1921"
    dispatch: "ScriptActions.cpp:6791"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD
    id: 58
    internal_name: "TEAM_GUARD"
    ui_name: "Team_/Guard/Set to guard -- current location."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamGuard puts the team into AIGuard at the team's current location.
    source: "ScriptActions.cpp:1942"
    dispatch: "ScriptActions.cpp:6794"
    gotchas: []
    notes: ""
  - name: NAMED_HUNT
    id: 59
    internal_name: "NAMED_HUNT"
    ui_name: "Unit_/Hunt/Set a specific unit to hunt."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedHunt sets the named unit to AI_HUNT, actively roaming for and engaging visible enemies.
    source: "ScriptActions.cpp:2036"
    dispatch: "ScriptActions.cpp:6806"
    gotchas: []
    notes: ""
  - name: TEAM_HUNT
    id: 60
    internal_name: "TEAM_HUNT"
    ui_name: "Team_/Hunt/Set to hunt."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamHunt sets the team's AI to AI_HUNT, causing all units to roam toward and engage enemies. Uses the team's installed attack priority set if any.
    source: "ScriptActions.cpp:2055"
    dispatch: "ScriptActions.cpp:6809"
    gotchas:
      - "Without a TEAM_APPLY_ATTACK_PRIORITY_SET, hunt picks the nearest enemy."
    notes: ""
  - name: PLAYER_SELL_EVERYTHING
    id: 61
    internal_name: "PLAYER_SELL_EVERYTHING"
    ui_name: "Player_/Set/Set a player to sell everything."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerSellEverything sells all of the side's structures, refunding cash per Sellable behavior.
    source: "ScriptActions.cpp:2238"
    dispatch: "ScriptActions.cpp:6818"
    gotchas: []
    notes: ""
  - name: PLAYER_DISABLE_BASE_CONSTRUCTION
    id: 62
    internal_name: "PLAYER_DISABLE_BASE_CONSTRUCTION"
    ui_name: "Player_/Build/Set a player to be unable to build buildings."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerDisableBaseConstruction sets the side's m_canBuildBase=false; dozers can't place new buildings.
    source: "ScriptActions.cpp:2251"
    dispatch: "ScriptActions.cpp:6821"
    gotchas: []
    notes: ""
  - name: PLAYER_DISABLE_FACTORIES
    id: 63
    internal_name: "PLAYER_DISABLE_FACTORIES"
    ui_name: "Player_/Build/Set a player to be unable to build from a specific building."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - OBJECT_TYPE
    behavior: |
      doPlayerDisableFactories disables one specific OBJECT_TYPE factory for the side; queues are cancelled.
    source: "ScriptActions.cpp:2264"
    dispatch: "ScriptActions.cpp:6824"
    gotchas: []
    notes: ""
  - name: PLAYER_DISABLE_UNIT_CONSTRUCTION
    id: 64
    internal_name: "PLAYER_DISABLE_UNIT_CONSTRUCTION"
    ui_name: "Player_/Build/Set a player to be unable to build units."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerDisableUnitConstruction sets the side's m_canBuildUnits=false; factories accept no new orders.
    source: "ScriptActions.cpp:2277"
    dispatch: "ScriptActions.cpp:6827"
    gotchas: []
    notes: ""
  - name: PLAYER_ENABLE_BASE_CONSTRUCTION
    id: 65
    internal_name: "PLAYER_ENABLE_BASE_CONSTRUCTION"
    ui_name: "Player_/Build/Set a player to be able to build buildings."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerEnableBaseConstruction sets the side's m_canBuildBase=true.
    source: "ScriptActions.cpp:2290"
    dispatch: "ScriptActions.cpp:6830"
    gotchas: []
    notes: ""
  - name: PLAYER_ENABLE_FACTORIES
    id: 66
    internal_name: "PLAYER_ENABLE_FACTORIES"
    ui_name: "Player_/Build/Set a player to be able to build from a specific building."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - OBJECT_TYPE
    behavior: |
      doPlayerEnableFactories re-enables one specific OBJECT_TYPE factory for the side.
    source: "ScriptActions.cpp:2304"
    dispatch: "ScriptActions.cpp:6833"
    gotchas: []
    notes: ""
  - name: PLAYER_ENABLE_UNIT_CONSTRUCTION
    id: 67
    internal_name: "PLAYER_ENABLE_UNIT_CONSTRUCTION"
    ui_name: "Player_/Build/Set a player to be able to build units."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerEnableUnitConstruction sets the side's m_canBuildUnits=true.
    source: "ScriptActions.cpp:2335"
    dispatch: "ScriptActions.cpp:6839"
    gotchas: []
    notes: ""
  - name: CAMERA_MOVE_HOME
    id: 68
    internal_name: "CAMERA_MOVE_HOME"
    ui_name: "Camera_/Move/Move the camera to the home position."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraMoveHome scrolls the camera to the side's home waypoint (Player_1_Start, etc.).
    source: "ScriptActions.cpp:2349"
    dispatch: "ScriptActions.cpp:6842"
    gotchas: []
    notes: ""
  - name: BUILD_TEAM
    id: 69
    internal_name: "BUILD_TEAM"
    ui_name: "Team_/AI/Start building a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doBuildTeam tells the team's controlling player's AI to start building this team's units (queueing them at appropriate factories) and execute its on-build script when done.
    source: "ScriptActions.cpp:2357"
    dispatch: "ScriptActions.cpp:6845"
    gotchas: []
    notes: ""
  - name: NAMED_DAMAGE
    id: 70
    internal_name: "NAMED_DAMAGE"
    ui_name: "Unit_/Damage/Deal damage to a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doNamedDamage applies UNRESISTABLE damage of the given amount to the named unit.
    source: "ScriptActions.cpp:2385"
    dispatch: "ScriptActions.cpp:6848"
    gotchas: []
    notes: ""
  - name: NAMED_DELETE
    id: 71
    internal_name: "NAMED_DELETE"
    ui_name: "Unit_/Damage or Remove/Delete a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedDelete removes the named unit from the world without explosion or score event.
    source: "ScriptActions.cpp:2403"
    dispatch: "ScriptActions.cpp:6851"
    gotchas: []
    notes: ""
  - name: TEAM_DELETE
    id: 72
    internal_name: "TEAM_DELETE"
    ui_name: "Team_/Damage or Remove/Delete a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamDelete removes every (alive or dead) member of the team.
    source: "ScriptActions.cpp:2416"
    dispatch: "ScriptActions.cpp:6854"
    gotchas: []
    notes: ""
  - name: NAMED_KILL
    id: 73
    internal_name: "NAMED_KILL"
    ui_name: "Unit_/Damage or Remove/Kill a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedKill applies lethal damage to the named unit, triggering normal death sequence (explosion, kill credit).
    source: "ScriptActions.cpp:2556"
    dispatch: "ScriptActions.cpp:6875"
    gotchas: []
    notes: ""
  - name: TEAM_KILL
    id: 74
    internal_name: "TEAM_KILL"
    ui_name: "Team_/Damage or Remove/Kill an entire team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamKill applies lethal damage to every team member.
    source: "ScriptActions.cpp:2569"
    dispatch: "ScriptActions.cpp:6878"
    gotchas: []
    notes: ""
  - name: PLAYER_KILL
    id: 75
    internal_name: "PLAYER_KILL"
    ui_name: "Player_/Damage or Remove/Kill a player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerKill applies lethal damage to all of the side's units and structures.
    source: "ScriptActions.cpp:2583"
    dispatch: "ScriptActions.cpp:6881"
    gotchas: []
    notes: ""
  - name: DISPLAY_TEXT
    id: 76
    internal_name: "DISPLAY_TEXT"
    ui_name: "User_/String/Display a string."
    untested_label: false
    obsolete: false
    params:
      - LOCALIZED_TEXT
    behavior: |
      doDisplayText shows a localized string in the chat/message log area.
    source: "ScriptActions.cpp:2596"
    dispatch: "ScriptActions.cpp:6884"
    gotchas: []
    notes: ""
  - name: CAMEO_FLASH
    id: 77
    internal_name: "CAMEO_FLASH"
    ui_name: "User_/Flash/Flash a cameo for a specified amount of time."
    untested_label: false
    obsolete: false
    params:
      - COMMAND_BUTTON
      - INT
    behavior: |
      doCameoFlash highlights a UI command-button cameo for the given duration (ms).
    source: "ScriptActions.cpp:2670"
    dispatch: "ScriptActions.cpp:6905"
    gotchas: []
    notes: ""
  - name: NAMED_FLASH
    id: 78
    internal_name: "NAMED_FLASH"
    ui_name: "User_/Flash/Flash a specific unit for a specified amount of time."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doNamedFlash flashes a unit's selection ring for N seconds.
    source: "ScriptActions.cpp:2711"
    dispatch: "ScriptActions.cpp:6908"
    gotchas: []
    notes: ""
  - name: TEAM_FLASH
    id: 79
    internal_name: "TEAM_FLASH"
    ui_name: "User_/Flash/Flash a team for a specified amount of time."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      doTeamFlash flashes every team member's selection ring for N seconds.
    source: "ScriptActions.cpp:2748"
    dispatch: "ScriptActions.cpp:6911"
    gotchas: []
    notes: ""
  - name: MOVIE_PLAY_FULLSCREEN
    id: 80
    internal_name: "MOVIE_PLAY_FULLSCREEN"
    ui_name: "Multimedia_/Movie/Play a movie in fullscreen mode."
    untested_label: false
    obsolete: false
    params:
      - MOVIE
    behavior: |
      doMoviePlay plays the named .bik in fullscreen.
    source: "ScriptActions.cpp:2781"
    dispatch: "ScriptActions.cpp:6933"
    gotchas: []
    notes: ""
  - name: MOVIE_PLAY_RADAR
    id: 81
    internal_name: "MOVIE_PLAY_RADAR"
    ui_name: "Multimedia_/Movie/Play a movie in the radar."
    untested_label: false
    obsolete: false
    params:
      - MOVIE
    behavior: |
      doMoviePlay plays the named .bik in the radar window.
    source: "ScriptActions.cpp:2789"
    dispatch: "ScriptActions.cpp:6936"
    gotchas: []
    notes: ""
  - name: SOUND_PLAY_NAMED
    id: 82
    internal_name: "SOUND_PLAY_NAMED"
    ui_name: "Multimedia_/Sound Effects/Play a sound as though coming from a specific unit."
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
      - UNIT
    behavior: |
      doSoundPlayFromNamed plays the named sound positioned at the named unit.
    source: "ScriptActions.cpp:2797"
    dispatch: "ScriptActions.cpp:6939"
    gotchas: []
    notes: ""
  - name: SPEECH_PLAY
    id: 83
    internal_name: "SPEECH_PLAY"
    ui_name: "Multimedia_/Sound Effects/Play a speech file."
    untested_label: false
    obsolete: false
    params:
      - DIALOG
      - BOOLEAN
    behavior: |
      doSpeechPlay plays a localized dialog event; param2 controls whether overlapping speech is allowed.
    source: "ScriptActions.cpp:2817"
    dispatch: "ScriptActions.cpp:6942"
    gotchas: []
    notes: ""
  - name: PLAYER_TRANSFER_OWNERSHIP_PLAYER
    id: 84
    internal_name: "PLAYER_TRANSFER_OWNERSHIP_PLAYER"
    ui_name: "Player_/Transfer/Transfer assets from one player to another player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SIDE
    behavior: |
      doTransferOwnershipFromPlayerToPlayer reassigns every unit/building of side A to side B.
    source: "ScriptActions.cpp:2844"
    dispatch: "ScriptActions.cpp:6945"
    gotchas: []
    notes: ""
  - name: NAMED_TRANSFER_OWNERSHIP_PLAYER
    id: 85
    internal_name: "NAMED_TRANSFER_OWNERSHIP_PLAYER"
    ui_name: "Player_/Transfer/Transfer a specific unit to the control of a player."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SIDE
    behavior: |
      doNamedTransferOwnership changes the named unit's controlling player.
    source: "ScriptActions.cpp:2859"
    dispatch: "ScriptActions.cpp:6948"
    gotchas: []
    notes: ""
  - name: PLAYER_RELATES_PLAYER
    id: 86
    internal_name: "PLAYER_RELATES_PLAYER"
    ui_name: "Player_/Alliances/Change how a player relates to another player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SIDE
      - RELATION
    behavior: |
      doPlayerRelatesPlayer sets the diplomacy relationship between two sides (ENEMIES/NEUTRAL/ALLIES).
    source: ""
    dispatch: "ScriptActions.cpp:6960"
    gotchas: []
    notes: ""
  - name: RADAR_CREATE_EVENT
    id: 87
    internal_name: "RADAR_CREATE_EVENT"
    ui_name: "Radar_/Create Event/Create a radar event at a specified location."
    untested_label: false
    obsolete: false
    params:
      - COORD3D
      - RADAR_EVENT_TYPE
    behavior: |
      doRadarCreateEvent creates a radar ping at the given world coord with the given event type.
    source: "ScriptActions.cpp:2916"
    dispatch: "ScriptActions.cpp:6963"
    gotchas: []
    notes: ""
  - name: RADAR_DISABLE
    id: 88
    internal_name: "RADAR_DISABLE"
    ui_name: "Radar_/Control/Disable the radar."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doRadarDisable hides the radar (until enabled).
    source: "ScriptActions.cpp:2964"
    dispatch: "ScriptActions.cpp:6976"
    gotchas: []
    notes: ""
  - name: RADAR_ENABLE
    id: 89
    internal_name: "RADAR_ENABLE"
    ui_name: "Radar_/Control/Enable the radar."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doRadarEnable restores the radar.
    source: "ScriptActions.cpp:2972"
    dispatch: "ScriptActions.cpp:6979"
    gotchas: []
    notes: ""
  - name: MAP_REVEAL_AT_WAYPOINT
    id: 90
    internal_name: "MAP_REVEAL_AT_WAYPOINT"
    ui_name: "Map_/Shroud or Reveal/Reveal map at waypoint -- fog."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - SIDE
    behavior: |
      doRevealMapAtWaypoint clears shroud in a circular radius around the named waypoint for the given side.
    source: "ScriptActions.cpp:3073"
    dispatch: "ScriptActions.cpp:7000"
    gotchas: []
    notes: ""
  - name: TEAM_AVAILABLE_FOR_RECRUITMENT
    id: 91
    internal_name: "TEAM_AVAILABLE_FOR_RECRUITMENT"
    ui_name: "Team_/AI/Set whether members of a team can be recruited into another team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - BOOLEAN
    behavior: |
      doTeamAvailableForRecruitment sets each team member's AI to allow (or forbid) being recruited into other teams via TEAM_COLLECT_NEARBY_FOR_TEAM.
    source: "ScriptActions.cpp:3201"
    dispatch: "ScriptActions.cpp:7018"
    gotchas: []
    notes: ""
  - name: TEAM_COLLECT_NEARBY_FOR_TEAM
    id: 92
    internal_name: "TEAM_COLLECT_NEARBY_FOR_TEAM"
    ui_name: "Team_/AI/Set to collect nearby units."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamCollectNearbyForTeam absorbs nearby recruitable, idle units of the same player into this team.
    source: "ScriptActions.cpp:3214"
    dispatch: "ScriptActions.cpp:7021"
    gotchas: []
    notes: ""
  - name: TEAM_MERGE_INTO_TEAM
    id: 93
    internal_name: "TEAM_MERGE_INTO_TEAM"
    ui_name: "Team_/Merge/Merge a team into another team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TEAM
    behavior: |
      doTeamMergeIntoTeam moves all members of team A into team B; team A is dissolved.
    source: "ScriptActions.cpp:3222"
    dispatch: "ScriptActions.cpp:7024"
    gotchas: []
    notes: ""
  - name: DISABLE_INPUT
    id: 94
    internal_name: "DISABLE_INPUT"
    ui_name: "User_/Input/User input -- disable."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDisableInput sets a flag blocking mouse and keyboard input.
    source: "ScriptActions.cpp:3263"
    dispatch: "ScriptActions.cpp:7033"
    gotchas:
      - "Used heavily in cinematics; pair with ENABLE_INPUT or the player will be locked out."
    notes: ""
  - name: ENABLE_INPUT
    id: 95
    internal_name: "ENABLE_INPUT"
    ui_name: "User_/Input/User input -- enable."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doEnableInput restores user input.
    source: "ScriptActions.cpp:3282"
    dispatch: "ScriptActions.cpp:7036"
    gotchas: []
    notes: ""
  - name: PLAYER_HUNT
    id: 96
    internal_name: "PLAYER_HUNT"
    ui_name: "Player_/Hunt/Set all of a player's units to hunt."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerHunt sets every team owned by the side to AI_HUNT.
    source: "ScriptActions.cpp:2225"
    dispatch: "ScriptActions.cpp:6815"
    gotchas: []
    notes: ""
  - name: SOUND_AMBIENT_PAUSE
    id: 97
    internal_name: "SOUND_AMBIENT_PAUSE"
    ui_name: "Multimedia_/SoundEffects/Pause the ambient sounds."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSoundAmbientPause silences ambient channel.
    source: "ScriptActions.cpp:3350"
    dispatch: "ScriptActions.cpp:7045"
    gotchas: []
    notes: ""
  - name: SOUND_AMBIENT_RESUME
    id: 98
    internal_name: "SOUND_AMBIENT_RESUME"
    ui_name: "Multimedia_/SoundEffects/Resume the ambient sounds."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSoundAmbientResume restores ambient channel.
    source: "ScriptActions.cpp:3350"
    dispatch: "ScriptActions.cpp:7048"
    gotchas: []
    notes: ""
  - name: MUSIC_SET_TRACK
    id: 99
    internal_name: "MUSIC_SET_TRACK"
    ui_name: "Multimedia_/Music/Play a music track."
    untested_label: false
    obsolete: false
    params:
      - MUSIC
      - BOOLEAN
      - BOOLEAN
    behavior: |
      doMusicSetTrack switches to the named music track with optional fade-out (param2) and fade-in (param3).
    source: "ScriptActions.cpp:3358"
    dispatch: "ScriptActions.cpp:7051"
    gotchas: []
    notes: ""
  - name: SET_TREE_SWAY
    id: 100
    internal_name: "SET_TREE_SWAY"
    ui_name: "Map_/Environment/Set wind sway amount and direction."
    untested_label: false
    obsolete: false
    params:
      - ANGLE
      - ANGLE
      - ANGLE
      - INT
      - REAL
    behavior: |
      ScriptEngine::setSway updates the global tree-sway parameters (direction, magnitudes, period frames, randomness).
    source: "ScriptEngine.cpp:6406"
    dispatch: "ScriptEngine.cpp:7635"
    gotchas: []
    notes: ""
  - name: DEBUG_STRING
    id: 101
    internal_name: "DEBUG_STRING"
    ui_name: "Scripting_/Debug/Display string"
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
    behavior: |
      Calls doDebugMessage(text, pause=false). Logs to console in debug builds; effectively a no-op in release builds.
    source: "ScriptActions.cpp:340"
    dispatch: "ScriptActions.cpp:6552"
    gotchas: []
    notes: ""
  - name: MAP_REVEAL_ALL
    id: 102
    internal_name: "MAP_REVEAL_ALL"
    ui_name: "Map_/Shroud or Reveal/Reveal the entire map for a player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doMapRevealAll uncovers the entire map for the named side, but the reveal can be re-shrouded with normal fog rules.
    source: "ScriptActions.cpp:3123"
    dispatch: "ScriptActions.cpp:7006"
    gotchas: []
    notes: ""
  - name: TEAM_GARRISON_SPECIFIC_BUILDING
    id: 103
    internal_name: "TEAM_GARRISON_SPECIFIC_BUILDING"
    ui_name: "Team_/Garrison/Garrison a specific building with a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - UNIT
    behavior: |
      doTeamGarrisonSpecificBuilding orders the team into the named building.
    source: "ScriptActions.cpp:3378"
    dispatch: "ScriptActions.cpp:7054"
    gotchas: []
    notes: ""
  - name: EXIT_SPECIFIC_BUILDING
    id: 104
    internal_name: "EXIT_SPECIFIC_BUILDING"
    ui_name: "Unit_/Garrison/Empty a specific building."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doExitSpecificBuilding empties the named building of all garrisoned units.
    source: "ScriptActions.cpp:3416"
    dispatch: "ScriptActions.cpp:7057"
    gotchas: []
    notes: ""
  - name: TEAM_GARRISON_NEAREST_BUILDING
    id: 105
    internal_name: "TEAM_GARRISON_NEAREST_BUILDING"
    ui_name: "Team_/Garrison/Garrison a nearby building with a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamGarrisonNearestBuilding has the team garrison whichever empty garrisonable building is closest.
    source: "ScriptActions.cpp:3447"
    dispatch: "ScriptActions.cpp:7060"
    gotchas: []
    notes: ""
  - name: TEAM_EXIT_ALL_BUILDINGS
    id: 106
    internal_name: "TEAM_EXIT_ALL_BUILDINGS"
    ui_name: "Team_/Garrison/Exit all buildings a team is in."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamExitAllBuildings has every team member leave its current building.
    source: "ScriptActions.cpp:3516"
    dispatch: "ScriptActions.cpp:7063"
    gotchas: []
    notes: ""
  - name: NAMED_GARRISON_SPECIFIC_BUILDING
    id: 107
    internal_name: "NAMED_GARRISON_SPECIFIC_BUILDING"
    ui_name: "Unit_/Garrison/Garrison a specific building with a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - UNIT
    behavior: |
      doNamedGarrisonSpecificBuilding orders unit A to garrison building B.
    source: "ScriptActions.cpp:3542"
    dispatch: "ScriptActions.cpp:7066"
    gotchas: []
    notes: ""
  - name: NAMED_GARRISON_NEAREST_BUILDING
    id: 108
    internal_name: "NAMED_GARRISON_NEAREST_BUILDING"
    ui_name: "Unit_/Garrison/Garrison a nearby building with a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedGarrisonNearestBuilding orders the named unit into the closest garrisonable building.
    source: "ScriptActions.cpp:3578"
    dispatch: "ScriptActions.cpp:7069"
    gotchas: []
    notes: ""
  - name: NAMED_EXIT_BUILDING
    id: 109
    internal_name: "NAMED_EXIT_BUILDING"
    ui_name: "Unit_/Garrison/Exit the building the unit is in."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedExitBuilding orders the named unit out of whatever building contains it.
    source: "ScriptActions.cpp:3791"
    dispatch: "ScriptActions.cpp:7072"
    gotchas: []
    notes: ""
  - name: PLAYER_GARRISON_ALL_BUILDINGS
    id: 110
    internal_name: "PLAYER_GARRISON_ALL_BUILDINGS"
    ui_name: "Player_/Garrison/Garrison as many buildings as player has units for."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerGarrisonAllBuildings fills as many garrisonable buildings as the side has eligible units for.
    source: "ScriptActions.cpp:3810"
    dispatch: "ScriptActions.cpp:7075"
    gotchas: []
    notes: ""
  - name: PLAYER_EXIT_ALL_BUILDINGS
    id: 111
    internal_name: "PLAYER_EXIT_ALL_BUILDINGS"
    ui_name: "Player_/Garrison/All units leave their garrisons."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerExitAllBuildings empties every garrisoned building owned by the side.
    source: "ScriptActions.cpp:3824"
    dispatch: "ScriptActions.cpp:7078"
    gotchas: []
    notes: ""
  - name: TEAM_WANDER
    id: 112
    internal_name: "TEAM_WANDER"
    ui_name: "Team_/Move/Set to follow a waypoint path -- wander."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT_PATH
    behavior: |
      doTeamWander sets the team to WANDER along the named waypoint path; AI picks any waypoint, then a random next neighbor.
    source: "ScriptActions.cpp:2430"
    dispatch: "ScriptActions.cpp:6860"
    gotchas: []
    notes: ""
  - name: TEAM_PANIC
    id: 113
    internal_name: "TEAM_PANIC"
    ui_name: "Team_/Move/Set to follow a waypoint path -- panic."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT_PATH
    behavior: |
      doTeamPanic sets the team to PANIC along a waypoint path; units run with the panic-flee animation.
    source: "ScriptActions.cpp:2527"
    dispatch: "ScriptActions.cpp:6872"
    gotchas: []
    notes: ""
  - name: SETUP_CAMERA
    id: 114
    internal_name: "SETUP_CAMERA"
    ui_name: "Camera_/Adjust/Set up the camera."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - WAYPOINT
    behavior: |
      doSetupCamera positions the tactical camera at a waypoint with explicit zoom, pitch, and look-toward target without easing (instant).
    source: "ScriptActions.cpp:842"
    dispatch: "ScriptActions.cpp:6626"
    gotchas:
      - "Designed for cinematic intros; using mid-mission may snap-cut the camera."
    notes: ""
  - name: CAMERA_LETTERBOX_BEGIN
    id: 115
    internal_name: "CAMERA_LETTERBOX_BEGIN"
    ui_name: "Camera_/Letterbox/Start letterbox mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraLetterboxBegin enables top/bottom letterbox bars and hides the in-game UI.
    source: "ScriptActions.cpp:3838"
    dispatch: "ScriptActions.cpp:7081"
    gotchas: []
    notes: ""
  - name: CAMERA_LETTERBOX_END
    id: 116
    internal_name: "CAMERA_LETTERBOX_END"
    ui_name: "Camera_/ End letterbox mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraLetterboxEnd reverses the above.
    source: "ScriptActions.cpp:3838"
    dispatch: "ScriptActions.cpp:7084"
    gotchas: []
    notes: ""
  - name: ZOOM_CAMERA
    id: 117
    internal_name: "ZOOM_CAMERA"
    ui_name: "Camera_/Adjust/Change the camera zoom."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doZoomCamera changes the camera's zoom over a duration with ease-in/ease-out.
    source: "ScriptActions.cpp:817"
    dispatch: "ScriptActions.cpp:6629"
    gotchas: []
    notes: ""
  - name: PITCH_CAMERA
    id: 118
    internal_name: "PITCH_CAMERA"
    ui_name: "Camera_/Adjust/Change the camera pitch."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doPitchCamera changes the camera's pitch over a duration with ease-in/ease-out.
    source: "ScriptActions.cpp:825"
    dispatch: "ScriptActions.cpp:6632"
    gotchas: []
    notes: ""
  - name: CAMERA_FOLLOW_NAMED
    id: 119
    internal_name: "CAMERA_FOLLOW_NAMED"
    ui_name: "Camera_/Move/Follow a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
    behavior: |
      doCameraFollowNamed makes the tactical camera track the named unit; param2 snaps-to immediately if true.
    source: "ScriptActions.cpp:466"
    dispatch: "ScriptActions.cpp:6635"
    gotchas: []
    notes: ""
  - name: OVERSIZE_TERRAIN
    id: 120
    internal_name: "OVERSIZE_TERRAIN"
    ui_name: "Camera_/Terrain/Oversize the terrain."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      doOversizeTheTerrain extends rendered terrain N tiles past the playable border, useful for cinematics; 0 resets.
    source: "ScriptActions.cpp:833"
    dispatch: "ScriptActions.cpp:6641"
    gotchas: []
    notes: ""
  - name: CAMERA_FADE_ADD
    id: 121
    internal_name: "CAMERA_FADE_ADD"
    ui_name: "Camera_/Fade Effects/Fade using an add blend to white."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - INT
      - INT
      - INT
    behavior: |
      ScriptEngine::setFade with FADE_ADD; fades from value A to value B over up/hold/down frames using additive blend toward white.
    source: ""
    dispatch: "ScriptEngine.cpp:7652"
    gotchas: []
    notes: ""
  - name: CAMERA_FADE_SUBTRACT
    id: 122
    internal_name: "CAMERA_FADE_SUBTRACT"
    ui_name: "Camera_/Fade Effects/Fade using a subtractive blend to black."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - INT
      - INT
      - INT
    behavior: |
      Same as above with FADE_SUBTRACT (toward black).
    source: ""
    dispatch: "ScriptEngine.cpp:7653"
    gotchas: []
    notes: ""
  - name: CAMERA_FADE_SATURATE
    id: 123
    internal_name: "CAMERA_FADE_SATURATE"
    ui_name: "Camera_/Fade Effects/Fade using a saturate blend."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - INT
      - INT
      - INT
    behavior: |
      Same as above with FADE_SATURATE (saturation push).
    source: ""
    dispatch: "ScriptEngine.cpp:7654"
    gotchas: []
    notes: ""
  - name: CAMERA_FADE_MULTIPLY
    id: 124
    internal_name: "CAMERA_FADE_MULTIPLY"
    ui_name: "Camera_/Fade Effects/Fade using a multiply blend to black."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - INT
      - INT
      - INT
    behavior: |
      Same as above with FADE_MULTIPLY (multiply toward black).
    source: ""
    dispatch: "ScriptEngine.cpp:7655"
    gotchas:
      - "Template registered twice (line 1080 and again at 3557, second registration is empty/incomplete); first registration's parameters are used."
    notes: ""
  - name: CAMERA_BW_MODE_BEGIN
    id: 125
    internal_name: "CAMERA_BW_MODE_BEGIN"
    ui_name: "Camera_/Fade Effects/Start black & white mode."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      doCameraBWModeBegin starts black-and-white post-process; param1 = frames to fade in.
    source: "ScriptActions.cpp:3855"
    dispatch: "ScriptActions.cpp:7087"
    gotchas: []
    notes: ""
  - name: CAMERA_BW_MODE_END
    id: 126
    internal_name: "CAMERA_BW_MODE_END"
    ui_name: "Camera_/Fade Effects/End black & white mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraBWModeEnd ends black-and-white post-process; param1 = frames to fade out.
    source: "ScriptActions.cpp:3855"
    dispatch: "ScriptActions.cpp:7090"
    gotchas: []
    notes: ""
  - name: DRAW_SKYBOX_BEGIN
    id: 127
    internal_name: "DRAW_SKYBOX_BEGIN"
    ui_name: "Camera_/Skybox/Start skybox mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDrawSkyboxBegin enables a sky background for cinematic camera angles.
    source: "ScriptActions.cpp:3877"
    dispatch: "ScriptActions.cpp:7093"
    gotchas: []
    notes: ""
  - name: DRAW_SKYBOX_END
    id: 128
    internal_name: "DRAW_SKYBOX_END"
    ui_name: "Camera_/Skybox/End skybox mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDrawSkyboxEnd disables the sky background.
    source: "ScriptActions.cpp:3877"
    dispatch: "ScriptActions.cpp:7096"
    gotchas: []
    notes: ""
  - name: SET_ATTACK_PRIORITY_THING
    id: 129
    internal_name: "SET_ATTACK_PRIORITY_THING"
    ui_name: "AttackPrioritySet_/Set/Modify a set's priority for a single unit type."
    untested_label: false
    obsolete: false
    params:
      - ATTACK_PRIORITY_SET
      - OBJECT_TYPE
      - INT
    behavior: |
      ScriptEngine::setPriorityThing finds (or creates) the named priority set and sets the priority of the given OBJECT_TYPE within it to the given int.
    source: "ScriptEngine.cpp:6547"
    dispatch: "ScriptEngine.cpp:7659"
    gotchas:
      - "Building a set is independent of applying it; combine with NAMED_APPLY_ATTACK_PRIORITY_SET / TEAM_APPLY_ATTACK_PRIORITY_SET to take effect."
    notes: ""
  - name: SET_ATTACK_PRIORITY_KIND_OF
    id: 130
    internal_name: "SET_ATTACK_PRIORITY_KIND_OF"
    ui_name: "AttackPrioritySet_/Set/Modify a set's priorities for all of a kind."
    untested_label: false
    obsolete: false
    params:
      - ATTACK_PRIORITY_SET
      - KIND_OF_PARAM
      - INT
    behavior: |
      ScriptEngine::setPriorityKind sets priority for everything matching a KindOf flag (INFANTRY, VEHICLE, etc.).
    source: "ScriptEngine.cpp:6623"
    dispatch: "ScriptEngine.cpp:7660"
    gotchas: []
    notes: ""
  - name: SET_DEFAULT_ATTACK_PRIORITY
    id: 131
    internal_name: "SET_DEFAULT_ATTACK_PRIORITY"
    ui_name: "AttackPrioritySet_/Set/Specify the set's default priority."
    untested_label: false
    obsolete: false
    params:
      - ATTACK_PRIORITY_SET
      - INT
    behavior: |
      ScriptEngine::setPriorityDefault sets the fall-through default priority for objects not otherwise enumerated in the set.
    source: "ScriptEngine.cpp:6647"
    dispatch: "ScriptEngine.cpp:7661"
    gotchas: []
    notes: ""
  - name: CAMERA_STOP_FOLLOW
    id: 132
    internal_name: "CAMERA_STOP_FOLLOW"
    ui_name: "Camera_/Move/Stop following any units."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doStopCameraFollowUnit detaches the camera from any follow target.
    source: "ScriptActions.cpp:482"
    dispatch: "ScriptActions.cpp:6638"
    gotchas: []
    notes: ""
  - name: CAMERA_MOTION_BLUR
    id: 133
    internal_name: "CAMERA_MOTION_BLUR"
    ui_name: "Camera_/Fade Effects/Motion blur zoom."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
      - BOOLEAN
    behavior: |
      doCameraMotionBlur enables a motion-blur zoom effect (in or out).
    source: "ScriptActions.cpp:3023"
    dispatch: "ScriptActions.cpp:7102"
    gotchas: []
    notes: ""
  - name: CAMERA_MOTION_BLUR_JUMP
    id: 134
    internal_name: "CAMERA_MOTION_BLUR_JUMP"
    ui_name: "Camera_/Fade Effects/Motion blur zoom with jump cut."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - BOOLEAN
    behavior: |
      doCameraMotionBlurJump performs a motion-blur cut to the named waypoint.
    source: "ScriptActions.cpp:2980"
    dispatch: "ScriptActions.cpp:7105"
    gotchas: []
    notes: ""
  - name: CAMERA_MOTION_BLUR_FOLLOW
    id: 135
    internal_name: "CAMERA_MOTION_BLUR_FOLLOW"
    ui_name: "Camera_/Fade Effects/Start motion blur as the camera moves."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      doCameraMotionBlurFollow turns on persistent motion blur as the camera moves.
    source: ""
    dispatch: "ScriptActions.cpp:7108"
    gotchas:
      - "Template only assigns m_parameters[1] but numParameters=1, so the parameter at index 0 is never assigned. Likely buggy in the editor; use with caution."
    notes: ""
  - name: CAMERA_MOTION_BLUR_END_FOLLOW
    id: 136
    internal_name: "CAMERA_MOTION_BLUR_END_FOLLOW"
    ui_name: "Camera_/Fade Effects/End motion blur as the camera moves."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraMotionBlurEndFollow turns off the follow-style motion blur.
    source: ""
    dispatch: "ScriptActions.cpp:7112"
    gotchas: []
    notes: ""
  - name: FREEZE_TIME
    id: 137
    internal_name: "FREEZE_TIME"
    ui_name: "Scripting_/Time/Freeze time."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doFreezeTime pauses the simulation timestep (UI/cinematic still runs).
    source: "ScriptActions.cpp:3901"
    dispatch: "ScriptActions.cpp:7116"
    gotchas: []
    notes: ""
  - name: UNFREEZE_TIME
    id: 138
    internal_name: "UNFREEZE_TIME"
    ui_name: "Scripting_/Time/Unfreeze time."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doUnfreezeTime resumes the simulation.
    source: "ScriptActions.cpp:3909"
    dispatch: "ScriptActions.cpp:7119"
    gotchas: []
    notes: ""
  - name: SHOW_MILITARY_CAPTION
    id: 139
    internal_name: "SHOW_MILITARY_CAPTION"
    ui_name: "Scripting_/Briefing/Show military briefing caption."
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
      - INT
    behavior: |
      doShowMilitaryCaption displays a typewriter-style military briefing caption for N milliseconds.
    source: "ScriptActions.cpp:3917"
    dispatch: "ScriptActions.cpp:7122"
    gotchas: []
    notes: ""
  - name: CAMERA_SET_AUDIBLE_DISTANCE
    id: 140
    internal_name: "CAMERA_SET_AUDIBLE_DISTANCE"
    ui_name: "Camera_/Sounds/Set the audible distance for camera-up shots."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doCameraSetAudibleDistance sets the audible distance multiplier used during cinematic camera shots.
    source: "ScriptActions.cpp:3930"
    dispatch: "ScriptActions.cpp:7125"
    gotchas: []
    notes: ""
  - name: SET_STOPPING_DISTANCE
    id: 141
    internal_name: "SET_STOPPING_DISTANCE"
    ui_name: "Team_/Move/Set stopping distance for each unit's current locomotor."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - REAL
    behavior: |
      doSetStoppingDistance sets every team member's locomotor stopping distance.
    source: "ScriptActions.cpp:3938"
    dispatch: "ScriptActions.cpp:7128"
    gotchas: []
    notes: ""
  - name: NAMED_SET_STOPPING_DISTANCE
    id: 142
    internal_name: "NAMED_SET_STOPPING_DISTANCE"
    ui_name: "Unit_/Move/Set stopping distance for current locomotor."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - REAL
    behavior: |
      doNamedSetStoppingDistance sets the named unit's locomotor stopping distance.
    source: "ScriptActions.cpp:3976"
    dispatch: "ScriptActions.cpp:7160"
    gotchas: []
    notes: ""
  - name: SET_FPS_LIMIT
    id: 143
    internal_name: "SET_FPS_LIMIT"
    ui_name: "Scripting_/ Set max frames per second."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      doSetFPSLimit caps the game's max FPS; 0 reverts to the engine default.
    source: ""
    dispatch: "ScriptActions.cpp:7131"
    gotchas: []
    notes: ""
  - name: MUSIC_SET_VOLUME
    id: 144
    internal_name: "MUSIC_SET_VOLUME"
    ui_name: "Multimedia_/ Set the current music volume."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doMusicSetVolume sets the music channel volume in 0-100 percent.
    source: "ScriptActions.cpp:4036"
    dispatch: "ScriptActions.cpp:7168"
    gotchas: []
    notes: ""
  - name: MAP_SHROUD_AT_WAYPOINT
    id: 145
    internal_name: "MAP_SHROUD_AT_WAYPOINT"
    ui_name: "Map_/Shroud or Reveal/Shroud map at waypoint -- add fog."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - SIDE
    behavior: |
      doShroudMapAtWaypoint re-shrouds the map in a radius around the waypoint for the given side.
    source: "ScriptActions.cpp:3098"
    dispatch: "ScriptActions.cpp:7003"
    gotchas: []
    notes: ""
  - name: MAP_SHROUD_ALL
    id: 146
    internal_name: "MAP_SHROUD_ALL"
    ui_name: "Map_/Shroud or Reveal/Shroud the entire map for a player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doShroudMapForPlayer shrouds the entire map for the side.
    source: "ScriptActions.cpp:3177"
    dispatch: "ScriptActions.cpp:7015"
    gotchas: []
    notes: ""
  - name: SET_RANDOM_TIMER
    id: 147
    internal_name: "SET_RANDOM_TIMER"
    ui_name: "Scripting_/Timer/Frame countdown timer -- set random."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - INT
      - INT
    behavior: |
      ScriptEngine::setTimer with random=true; expires uniformly between min and max frame counts.
    source: "ScriptEngine.cpp:6732"
    dispatch: "ScriptEngine.cpp:7643"
    gotchas: []
    notes: ""
  - name: SET_RANDOM_MSEC_TIMER
    id: 148
    internal_name: "SET_RANDOM_MSEC_TIMER"
    ui_name: "Scripting_/Timer/Seconds countdown timer -- set random."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - REAL
      - REAL
    behavior: |
      ScriptEngine::setTimer with millisecondTimer=true, random=true; expires uniformly between min and max seconds.
    source: "ScriptEngine.cpp:6732"
    dispatch: "ScriptEngine.cpp:7644"
    gotchas: []
    notes: ""
  - name: STOP_TIMER
    id: 149
    internal_name: "STOP_TIMER"
    ui_name: "Scripting_/Timer/Timer -- stop."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
    behavior: |
      ScriptEngine::pauseTimer freezes the named timer at its current value.
    source: "ScriptEngine.cpp:6761"
    dispatch: "ScriptEngine.cpp:7639"
    gotchas: []
    notes: ""
  - name: RESTART_TIMER
    id: 150
    internal_name: "RESTART_TIMER"
    ui_name: "Scripting_/Timer/Timer -- restart stopped."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
    behavior: |
      ScriptEngine::restartTimer resumes a previously stopped timer from its remembered value.
    source: "ScriptEngine.cpp:6775"
    dispatch: "ScriptEngine.cpp:7640"
    gotchas: []
    notes: ""
  - name: ADD_TO_MSEC_TIMER
    id: 151
    internal_name: "ADD_TO_MSEC_TIMER"
    ui_name: "Scripting_/Timer/Seconds countdown timer -- add seconds."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - COUNTER
    behavior: |
      ScriptEngine::adjustTimer(action, ms=true, add=true) adds N seconds to the named timer.
    source: "ScriptEngine.cpp:6791"
    dispatch: "ScriptEngine.cpp:7645"
    gotchas: []
    notes: ""
  - name: SUB_FROM_MSEC_TIMER
    id: 152
    internal_name: "SUB_FROM_MSEC_TIMER"
    ui_name: "Scripting_/Timer/Seconds countdown timer -- subtract seconds."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - COUNTER
    behavior: |
      ScriptEngine::adjustTimer(action, ms=true, add=false) subtracts N seconds.
    source: "ScriptEngine.cpp:6791"
    dispatch: "ScriptEngine.cpp:7646"
    gotchas: []
    notes: ""
  - name: TEAM_TRANSFER_TO_PLAYER
    id: 153
    internal_name: "TEAM_TRANSFER_TO_PLAYER"
    ui_name: "Team_/ Transfer control of a team to a player."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SIDE
    behavior: |
      doTeamTransferToPlayer reassigns every unit in team A to side B while keeping team membership intact.
    source: "ScriptActions.cpp:4051"
    dispatch: "ScriptActions.cpp:7180"
    gotchas: []
    notes: ""
  - name: PLAYER_SET_MONEY
    id: 154
    internal_name: "PLAYER_SET_MONEY"
    ui_name: "Player_/ Set player's money."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doPlayerSetMoney sets the side's cash to N.
    source: "ScriptActions.cpp:4069"
    dispatch: "ScriptActions.cpp:7183"
    gotchas: []
    notes: ""
  - name: PLAYER_GIVE_MONEY
    id: 155
    internal_name: "PLAYER_GIVE_MONEY"
    ui_name: "Player_/ Gives/takes from player's money."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doPlayerGiveMoney adds (or subtracts, with negative N) cash to the side.
    source: "ScriptActions.cpp:4088"
    dispatch: "ScriptActions.cpp:7186"
    gotchas: []
    notes: ""
  - name: DISABLE_SPECIAL_POWER_DISPLAY
    id: 156
    internal_name: "DISABLE_SPECIAL_POWER_DISPLAY"
    ui_name: "Scripting_/ Special power countdown display -- disable."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDisableSpecialPowerDisplay hides the global special-power countdown HUD.
    source: "ScriptActions.cpp:3996"
    dispatch: "ScriptActions.cpp:7144"
    gotchas: []
    notes: ""
  - name: ENABLE_SPECIAL_POWER_DISPLAY
    id: 157
    internal_name: "ENABLE_SPECIAL_POWER_DISPLAY"
    ui_name: "Scripting_/ Special power countdown display -- enable."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doEnableSpecialPowerDisplay shows the global special-power countdown HUD.
    source: "ScriptActions.cpp:4004"
    dispatch: "ScriptActions.cpp:7148"
    gotchas: []
    notes: ""
  - name: NAMED_HIDE_SPECIAL_POWER_DISPLAY
    id: 158
    internal_name: "NAMED_HIDE_SPECIAL_POWER_DISPLAY"
    ui_name: "Unit_/ Special power countdown timer -- hide."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedHideSpecialPowerDisplay hides the per-object countdown for the named unit.
    source: "ScriptActions.cpp:4012"
    dispatch: "ScriptActions.cpp:7152"
    gotchas: []
    notes: ""
  - name: NAMED_SHOW_SPECIAL_POWER_DISPLAY
    id: 159
    internal_name: "NAMED_SHOW_SPECIAL_POWER_DISPLAY"
    ui_name: "Unit_/ Special power countdown timer -- display."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedShowSpecialPowerDisplay shows the per-object countdown for the named unit.
    source: "ScriptActions.cpp:4024"
    dispatch: "ScriptActions.cpp:7156"
    gotchas: []
    notes: ""
  - name: DISPLAY_COUNTDOWN_TIMER
    id: 160
    internal_name: "DISPLAY_COUNTDOWN_TIMER"
    ui_name: "Scripting_/ Timer -- display an individual timer to the user."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - LOCALIZED_TEXT
    behavior: |
      doDisplayCountdownTimer creates an on-screen counter UI showing the named timer with localized label text.
    source: "ScriptActions.cpp:4125"
    dispatch: "ScriptActions.cpp:7190"
    gotchas: []
    notes: ""
  - name: HIDE_COUNTDOWN_TIMER
    id: 161
    internal_name: "HIDE_COUNTDOWN_TIMER"
    ui_name: "Scripting_/ Timer -- hides an individual timer from the user."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
    behavior: |
      doHideCountdownTimer removes the named timer's UI.
    source: "ScriptActions.cpp:4133"
    dispatch: "ScriptActions.cpp:7194"
    gotchas: []
    notes: ""
  - name: ENABLE_COUNTDOWN_TIMER_DISPLAY
    id: 162
    internal_name: "ENABLE_COUNTDOWN_TIMER_DISPLAY"
    ui_name: "Scripting_/ Timer -- display all timers to the user."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doEnableCountdownTimerDisplay shows the timer-display HUD.
    source: "ScriptActions.cpp:4149"
    dispatch: "ScriptActions.cpp:7210"
    gotchas: []
    notes: ""
  - name: DISABLE_COUNTDOWN_TIMER_DISPLAY
    id: 163
    internal_name: "DISABLE_COUNTDOWN_TIMER_DISPLAY"
    ui_name: "Scripting_/ Timer -- hide all timers from the user."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDisableCountdownTimerDisplay hides the timer-display HUD.
    source: "ScriptActions.cpp:4141"
    dispatch: "ScriptActions.cpp:7206"
    gotchas: []
    notes: ""
  - name: NAMED_STOP_SPECIAL_POWER_COUNTDOWN
    id: 164
    internal_name: "NAMED_STOP_SPECIAL_POWER_COUNTDOWN"
    ui_name: "Unit_/ Special power countdown timer -- pause."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
    behavior: |
      doNamedStopSpecialPowerCountdown pauses the named unit's special-power cooldown.
    source: "ScriptActions.cpp:4157"
    dispatch: "ScriptActions.cpp:7214"
    gotchas: []
    notes: ""
  - name: NAMED_START_SPECIAL_POWER_COUNTDOWN
    id: 165
    internal_name: "NAMED_START_SPECIAL_POWER_COUNTDOWN"
    ui_name: "Unit_/ Special power countdown timer -- resume."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
    behavior: |
      doNamedStartSpecialPowerCountdown resumes a paused special-power cooldown.
    source: "ScriptActions.cpp:4157"
    dispatch: "ScriptActions.cpp:7218"
    gotchas: []
    notes: ""
  - name: NAMED_SET_SPECIAL_POWER_COUNTDOWN
    id: 166
    internal_name: "NAMED_SET_SPECIAL_POWER_COUNTDOWN"
    ui_name: "Unit_/ Special power countdown timer -- set."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
      - INT
    behavior: |
      doNamedSetSpecialPowerCountdown sets the remaining time on the named unit's special-power cooldown to N seconds.
    source: "ScriptActions.cpp:4174"
    dispatch: "ScriptActions.cpp:7222"
    gotchas: []
    notes: ""
  - name: NAMED_ADD_SPECIAL_POWER_COUNTDOWN
    id: 167
    internal_name: "NAMED_ADD_SPECIAL_POWER_COUNTDOWN"
    ui_name: "Unit_/ Special power countdown timer -- add seconds."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
      - INT
    behavior: |
      doNamedAddSpecialPowerCountdown adds (or subtracts) N seconds from the named unit's special-power cooldown.
    source: "ScriptActions.cpp:4192"
    dispatch: "ScriptActions.cpp:7226"
    gotchas: []
    notes: ""
  - name: NAMED_FIRE_SPECIAL_POWER_AT_WAYPOINT
    id: 168
    internal_name: "NAMED_FIRE_SPECIAL_POWER_AT_WAYPOINT"
    ui_name: "Unit_/ Special power -- fire at location."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
      - WAYPOINT
    behavior: |
      doNamedFireSpecialPowerAtWaypoint fires the named unit's specified SpecialPower at the named waypoint location.
    source: "ScriptActions.cpp:4210"
    dispatch: "ScriptActions.cpp:7230"
    gotchas: []
    notes: ""
  - name: NAMED_FIRE_SPECIAL_POWER_AT_NAMED
    id: 169
    internal_name: "NAMED_FIRE_SPECIAL_POWER_AT_NAMED"
    ui_name: "Unit_/ Special power -- fire at unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SPECIAL_POWER
      - UNIT
    behavior: |
      doNamedFireSpecialPowerAtNamed fires the named unit's specified SpecialPower at another named unit.
    source: "ScriptActions.cpp:4306"
    dispatch: "ScriptActions.cpp:7238"
    gotchas: []
    notes: ""
  - name: REFRESH_RADAR
    id: 170
    internal_name: "REFRESH_RADAR"
    ui_name: "Scripting_/ Refresh radar terrain."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doRadarRefresh forces the radar to recompute terrain bitmap.
    source: "ScriptActions.cpp:4576"
    dispatch: "ScriptActions.cpp:7242"
    gotchas: []
    notes: ""
  - name: CAMERA_TETHER_NAMED
    id: 171
    internal_name: "CAMERA_TETHER_NAMED"
    ui_name: "Camera_/ Tether camera to a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
      - REAL
    behavior: |
      doCameraTetherNamed attaches the camera to the named unit with a max-play radius (param3).
    source: "ScriptActions.cpp:4585"
    dispatch: "ScriptActions.cpp:7258"
    gotchas: []
    notes: ""
  - name: CAMERA_STOP_TETHER_NAMED
    id: 172
    internal_name: "CAMERA_STOP_TETHER_NAMED"
    ui_name: "Camera_/ Stop tether to any units."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doCameraStopTetherNamed releases any tether.
    source: "ScriptActions.cpp:4601"
    dispatch: "ScriptActions.cpp:7262"
    gotchas: []
    notes: ""
  - name: CAMERA_SET_DEFAULT
    id: 173
    internal_name: "CAMERA_SET_DEFAULT"
    ui_name: "Camera_/ Set default camera."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
      - REAL
    behavior: |
      doCameraSetDefault overrides the default camera pitch, angle, and height for the map.
    source: "ScriptActions.cpp:4609"
    dispatch: "ScriptActions.cpp:7266"
    gotchas: []
    notes: ""
  - name: NAMED_STOP
    id: 174
    internal_name: "NAMED_STOP"
    ui_name: "Unit_/ Set a specific unit to stop."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedStop interrupts the named unit's current AI command (issues an AIidle).
    source: "ScriptActions.cpp:4623"
    dispatch: "ScriptActions.cpp:7246"
    gotchas: []
    notes: ""
  - name: TEAM_STOP
    id: 175
    internal_name: "TEAM_STOP"
    ui_name: "Team_/ Set to stop."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamStop interrupts every team member's AI command.
    source: "ScriptActions.cpp:4641"
    dispatch: "ScriptActions.cpp:7250"
    gotchas: []
    notes: ""
  - name: TEAM_STOP_AND_DISBAND
    id: 176
    internal_name: "TEAM_STOP_AND_DISBAND"
    ui_name: "Team_/ Set to stop, then disband."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamStop with disband=true: stops every team member and merges them into the controlling player's default team, marking them recruitable.
    source: "ScriptActions.cpp:4641"
    dispatch: "ScriptActions.cpp:7254"
    gotchas: []
    notes: ""
  - name: RECRUIT_TEAM
    id: 177
    internal_name: "RECRUIT_TEAM"
    ui_name: "Team_/Create/Recruit a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - REAL
    behavior: |
      doRecruitTeam attempts to staff the named team template with already-existing recruitable units within param2 distance.
    source: "ScriptActions.cpp:2371"
    dispatch: "ScriptActions.cpp:6617"
    gotchas: []
    notes: ""
  - name: TEAM_SET_OVERRIDE_RELATION_TO_TEAM
    id: 178
    internal_name: "TEAM_SET_OVERRIDE_RELATION_TO_TEAM"
    ui_name: "Team_/ Override a team's relationship to another team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TEAM
      - RELATION
    behavior: |
      doTeamSetOverrideRelationToTeam temporarily overrides the team-vs-team diplomacy.
    source: "ScriptActions.cpp:4680"
    dispatch: "ScriptActions.cpp:7270"
    gotchas: []
    notes: ""
  - name: TEAM_REMOVE_OVERRIDE_RELATION_TO_TEAM
    id: 179
    internal_name: "TEAM_REMOVE_OVERRIDE_RELATION_TO_TEAM"
    ui_name: "Team_/ Remove an override to a team's relationship to another team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TEAM
    behavior: |
      doTeamRemoveOverrideRelationToTeam clears one specific override.
    source: "ScriptActions.cpp:4692"
    dispatch: "ScriptActions.cpp:7276"
    gotchas: []
    notes: ""
  - name: TEAM_REMOVE_ALL_OVERRIDE_RELATIONS
    id: 180
    internal_name: "TEAM_REMOVE_ALL_OVERRIDE_RELATIONS"
    ui_name: "Team_/ Remove all overrides to team's relationship to teams and/or players."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamRemoveAllOverrideRelations clears every override on the team.
    source: "ScriptActions.cpp:4752"
    dispatch: "ScriptActions.cpp:7281"
    gotchas: []
    notes: ""
  - name: CAMERA_LOOK_TOWARD_OBJECT
    id: 181
    internal_name: "CAMERA_LOOK_TOWARD_OBJECT"
    ui_name: "Camera (R)_/ Rotate toward unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - REAL
      - REAL
      - REAL
      - REAL
    behavior: |
      doRotateCameraTowardObject rotates the camera to face the named unit over a duration.
    source: "ScriptActions.cpp:938"
    dispatch: "ScriptActions.cpp:6656"
    gotchas: []
    notes: ""
  - name: NAMED_FIRE_WEAPON_FOLLOWING_WAYPOINT_PATH
    id: 182
    internal_name: "NAMED_FIRE_WEAPON_FOLLOWING_WAYPOINT_PATH"
    ui_name: "Unit_/ Fire waypoint-weapon following waypoint path."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - WAYPOINT_PATH
    behavior: |
      doNamedFireWeaponFollowingWaypointPath fires a waypoint-following weapon (e.g. Particle Cannon beam) along the path.
    source: "ScriptActions.cpp:4806"
    dispatch: "ScriptActions.cpp:7307"
    gotchas: []
    notes: ""
  - name: TEAM_SET_OVERRIDE_RELATION_TO_PLAYER
    id: 183
    internal_name: "TEAM_SET_OVERRIDE_RELATION_TO_PLAYER"
    ui_name: "Team_/ Override a team's relationship to another player."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SIDE
      - RELATION
    behavior: |
      doTeamSetOverrideRelationToPlayer overrides the team-vs-player diplomacy.
    source: "ScriptActions.cpp:4728"
    dispatch: "ScriptActions.cpp:7285"
    gotchas: []
    notes: ""
  - name: TEAM_REMOVE_OVERRIDE_RELATION_TO_PLAYER
    id: 184
    internal_name: "TEAM_REMOVE_OVERRIDE_RELATION_TO_PLAYER"
    ui_name: "Team_/ Remove an override to a team's relationship to another player."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SIDE
    behavior: |
      doTeamRemoveOverrideRelationToPlayer clears that override.
    source: "ScriptActions.cpp:4740"
    dispatch: "ScriptActions.cpp:7291"
    gotchas: []
    notes: ""
  - name: PLAYER_SET_OVERRIDE_RELATION_TO_TEAM
    id: 185
    internal_name: "PLAYER_SET_OVERRIDE_RELATION_TO_TEAM"
    ui_name: "Player_/ Override a player's relationship to another team."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - TEAM
      - RELATION
    behavior: |
      doPlayerSetOverrideRelationToTeam overrides the player-vs-team diplomacy.
    source: "ScriptActions.cpp:4704"
    dispatch: "ScriptActions.cpp:7296"
    gotchas: []
    notes: ""
  - name: PLAYER_REMOVE_OVERRIDE_RELATION_TO_TEAM
    id: 186
    internal_name: "PLAYER_REMOVE_OVERRIDE_RELATION_TO_TEAM"
    ui_name: "Player_/ Remove an override to a player's relationship to another team."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - TEAM
    behavior: |
      doPlayerRemoveOverrideRelationToTeam clears that override.
    source: "ScriptActions.cpp:4716"
    dispatch: "ScriptActions.cpp:7302"
    gotchas: []
    notes: ""
  - name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT
    id: 187
    internal_name: "UNIT_EXECUTE_SEQUENTIAL_SCRIPT"
    ui_name: "Unit_/ Set a specific unit to execute a script sequentially."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SCRIPT
    behavior: |
      doUnitStartSequentialScript binds the named script to the named unit; its actions execute one per frame, advancing only when the prior action's wait condition (e.g. wait-for-not-contained) clears.
    source: "ScriptActions.cpp:4764"
    dispatch: "ScriptActions.cpp:7339"
    gotchas:
      - "Sequential scripts are how the game implements 'do A, then wait, then do B' chains. Param 'loops' is 0 == once."
    notes: ""
  - name: UNIT_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
    id: 188
    internal_name: "UNIT_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING"
    ui_name: "Unit_/ Set a specific unit to execute a looping sequential script."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - SCRIPT
      - INT
    behavior: |
      doUnitStartSequentialScript with param2-1 loop count; 0 means forever.
    source: "ScriptActions.cpp:4764"
    dispatch: "ScriptActions.cpp:7343"
    gotchas: []
    notes: ""
  - name: UNIT_STOP_SEQUENTIAL_SCRIPT
    id: 189
    internal_name: "UNIT_STOP_SEQUENTIAL_SCRIPT"
    ui_name: "Unit_/ Set a specific unit to stop executing a sequential script."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doUnitStopSequentialScript cancels the unit's current sequential script.
    source: "ScriptActions.cpp:4789"
    dispatch: "ScriptActions.cpp:7347"
    gotchas: []
    notes: ""
  - name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT
    id: 190
    internal_name: "TEAM_EXECUTE_SEQUENTIAL_SCRIPT"
    ui_name: "Team_/ Execute script sequentially -- start."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SCRIPT
    behavior: |
      doTeamStartSequentialScript binds the script to the team.
    source: "ScriptActions.cpp:4851"
    dispatch: "ScriptActions.cpp:7351"
    gotchas: []
    notes: ""
  - name: TEAM_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING
    id: 191
    internal_name: "TEAM_EXECUTE_SEQUENTIAL_SCRIPT_LOOPING"
    ui_name: "Team_/ Execute script sequentially -- looping."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SCRIPT
      - INT
    behavior: |
      doTeamStartSequentialScript with looping count; 0 means forever.
    source: "ScriptActions.cpp:4851"
    dispatch: "ScriptActions.cpp:7355"
    gotchas: []
    notes: ""
  - name: TEAM_STOP_SEQUENTIAL_SCRIPT
    id: 192
    internal_name: "TEAM_STOP_SEQUENTIAL_SCRIPT"
    ui_name: "Team_/ Execute script sequentially -- stop."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamStopSequentialScript cancels the team's current sequential script.
    source: "ScriptActions.cpp:4889"
    dispatch: "ScriptActions.cpp:7359"
    gotchas: []
    notes: ""
  - name: UNIT_GUARD_FOR_FRAMECOUNT
    id: 193
    internal_name: "UNIT_GUARD_FOR_FRAMECOUNT"
    ui_name: "Unit_/ Set to guard for some number of frames."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doUnitGuardForFramecount inserts a guard-N-frames step (used inside sequential scripts).
    source: "ScriptActions.cpp:4903"
    dispatch: "ScriptActions.cpp:7363"
    gotchas: []
    notes: ""
  - name: UNIT_IDLE_FOR_FRAMECOUNT
    id: 194
    internal_name: "UNIT_IDLE_FOR_FRAMECOUNT"
    ui_name: "Unit_/ Set to idle for some number of frames."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doUnitIdleForFramecount inserts an idle-N-frames step.
    source: "ScriptActions.cpp:4924"
    dispatch: "ScriptActions.cpp:7367"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD_FOR_FRAMECOUNT
    id: 195
    internal_name: "TEAM_GUARD_FOR_FRAMECOUNT"
    ui_name: "Team_/ Set to guard -- number of frames."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      Aliases doTeamIdleForFramecount in the dispatch (note: same impl as TEAM_IDLE_FOR_FRAMECOUNT, despite the name).
    source: "ScriptActions.cpp:4967"
    dispatch: "ScriptActions.cpp:7371"
    gotchas:
      - "Bug or design quirk: dispatcher calls doTeamIdleForFramecount for both TEAM_GUARD_FOR_FRAMECOUNT and TEAM_IDLE_FOR_FRAMECOUNT (ScriptActions.cpp:7372 and 7376). Effectively, neither truly 'guards'."
    notes: ""
  - name: TEAM_IDLE_FOR_FRAMECOUNT
    id: 196
    internal_name: "TEAM_IDLE_FOR_FRAMECOUNT"
    ui_name: "Team_/ Set to idle for some number of frames."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      doTeamIdleForFramecount inserts an idle-N-frames step for the team.
    source: "ScriptActions.cpp:4967"
    dispatch: "ScriptActions.cpp:7375"
    gotchas: []
    notes: ""
  - name: WATER_CHANGE_HEIGHT
    id: 197
    internal_name: "WATER_CHANGE_HEIGHT"
    ui_name: "Map_/ Adjust water height to a new level"
    untested_label: false
    obsolete: false
    params:
      - TRIGGER_AREA
      - REAL
    behavior: |
      doWaterChangeHeight instantly sets water altitude inside the trigger area.
    source: "ScriptActions.cpp:4993"
    dispatch: "ScriptActions.cpp:7379"
    gotchas: []
    notes: ""
  - name: NAMED_USE_COMMANDBUTTON_ABILITY_ON_NAMED
    id: 198
    internal_name: "NAMED_USE_COMMANDBUTTON_ABILITY_ON_NAMED"
    ui_name: "Unit_/ Use commandbutton ability on an object."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COMMANDBUTTON_ABILITY
      - UNIT
    behavior: |
      doNamedUseCommandButtonAbilityOnNamed fires the named unit's specified command button targeted at another named unit.
    source: "ScriptActions.cpp:4355"
    dispatch: "ScriptActions.cpp:7315"
    gotchas: []
    notes: ""
  - name: NAMED_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
    id: 199
    internal_name: "NAMED_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT"
    ui_name: "Unit_/ Use commandbutton ability at a waypoint."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COMMANDBUTTON_ABILITY
      - WAYPOINT
    behavior: |
      doNamedUseCommandButtonAbilityAtWaypoint fires the command button at a waypoint location.
    source: "ScriptActions.cpp:4389"
    dispatch: "ScriptActions.cpp:7319"
    gotchas: []
    notes: ""
  - name: WATER_CHANGE_HEIGHT_OVER_TIME
    id: 200
    internal_name: "WATER_CHANGE_HEIGHT_OVER_TIME"
    ui_name: "Map_/ Adjust water height to a new level with damage over time"
    untested_label: false
    obsolete: false
    params:
      - TRIGGER_AREA
      - REAL
      - REAL
      - REAL
    behavior: |
      doWaterChangeHeightOverTime ramps water altitude over time and applies damage rate to objects in the trigger area.
    source: "ScriptActions.cpp:5006"
    dispatch: "ScriptActions.cpp:7383"
    gotchas: []
    notes: ""
  - name: MAP_SWITCH_BORDER
    id: 201
    internal_name: "MAP_SWITCH_BORDER"
    ui_name: "Map_/ Change the active boundary."
    untested_label: false
    obsolete: false
    params:
      - BOUNDARY
    behavior: |
      doBorderSwitch swaps the active map border (multiple boundaries can be defined).
    source: "ScriptActions.cpp:5018"
    dispatch: "ScriptActions.cpp:7388"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD_POSITION
    id: 202
    internal_name: "TEAM_GUARD_POSITION"
    ui_name: "Team_/Guard/Set to guard -- location."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT
    behavior: |
      doTeamGuardPosition orders the team to AIGuard at the given waypoint.
    source: "ScriptActions.cpp:1965"
    dispatch: "ScriptActions.cpp:6797"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD_OBJECT
    id: 203
    internal_name: "TEAM_GUARD_OBJECT"
    ui_name: "Team_/Guard/Set to guard -- specific unit."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - UNIT
    behavior: |
      doTeamGuardObject orders the team to AIGuard the named unit (will follow if it moves).
    source: "ScriptActions.cpp:1990"
    dispatch: "ScriptActions.cpp:6800"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD_AREA
    id: 204
    internal_name: "TEAM_GUARD_AREA"
    ui_name: "Team_/Guard/Set to guard -- area."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - TRIGGER_AREA
    behavior: |
      doTeamGuardArea orders the team to AIGuard the polygon trigger area.
    source: "ScriptActions.cpp:2013"
    dispatch: "ScriptActions.cpp:6803"
    gotchas: []
    notes: ""
  - name: OBJECT_FORCE_SELECT
    id: 205
    internal_name: "OBJECT_FORCE_SELECT"
    ui_name: "Scripting_/ Select the first object type on a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - OBJECT_TYPE
      - BOOLEAN
      - DIALOG
    behavior: |
      doForceObjectSelection selects the first matching object on the team's roster on the local client, optionally centering the camera and playing a dialog/voice cue.
    source: "ScriptActions.cpp:5054"
    dispatch: "ScriptActions.cpp:7392"
    gotchas:
      - "Local-only: only the local player's screen is affected; in network multiplayer this can desync the UI experience."
    notes: ""
  - name: CAMERA_LOOK_TOWARD_WAYPOINT
    id: 206
    internal_name: "CAMERA_LOOK_TOWARD_WAYPOINT"
    ui_name: "Camera (R)_/ Rotate to look at a waypoint."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - REAL
      - BOOLEAN
    behavior: |
      doRotateCameraTowardWaypoint rotates the camera toward the named waypoint over the given duration; param4 controls reverse rotation.
    source: "ScriptActions.cpp:949"
    dispatch: "ScriptActions.cpp:6659"
    gotchas: []
    notes: ""
  - name: UNIT_DESTROY_ALL_CONTAINED
    id: 207
    internal_name: "UNIT_DESTROY_ALL_CONTAINED"
    ui_name: "Unit_/ Kill all units contained within a specific transport or structure."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doDestroyAllContained kills every passenger inside the named transport/structure (without destroying the container).
    source: "ScriptActions.cpp:5105"
    dispatch: "ScriptActions.cpp:7398"
    gotchas: []
    notes: ""
  - name: RADAR_FORCE_ENABLE
    id: 208
    internal_name: "RADAR_FORCE_ENABLE"
    ui_name: "Radar_/ Force enable the radar."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doRadarForceEnable forces radar on regardless of player tech (overrides RADAR_DISABLE).
    source: "ScriptActions.cpp:5124"
    dispatch: "ScriptActions.cpp:7402"
    gotchas: []
    notes: ""
  - name: RADAR_REVERT_TO_NORMAL
    id: 209
    internal_name: "RADAR_REVERT_TO_NORMAL"
    ui_name: "Radar_/ Revert radar to normal behavior."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doRadarRevertNormal lets radar return to normal player-tech-driven behavior.
    source: "ScriptActions.cpp:5132"
    dispatch: "ScriptActions.cpp:7406"
    gotchas: []
    notes: ""
  - name: SCREEN_SHAKE
    id: 210
    internal_name: "SCREEN_SHAKE"
    ui_name: "Camera_/ Shake Screen."
    untested_label: false
    obsolete: false
    params:
      - SHAKE_INTENSITY
    behavior: |
      doScreenShake triggers a camera shake of the given intensity preset.
    source: "ScriptActions.cpp:5140"
    dispatch: "ScriptActions.cpp:7410"
    gotchas: []
    notes: ""
  - name: TECHTREE_MODIFY_BUILDABILITY_OBJECT
    id: 211
    internal_name: "TECHTREE_MODIFY_BUILDABILITY_OBJECT"
    ui_name: "Map_/ Adjust the tech tree for a specific object type."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
      - BUILDABLE
    behavior: |
      doModifyBuildableStatus changes whether a specific OBJECT_TYPE is buildable (Yes / No / Only).
    source: "ScriptActions.cpp:5149"
    dispatch: "ScriptActions.cpp:7414"
    gotchas: []
    notes: ""
  - name: WAREHOUSE_SET_VALUE
    id: 212
    internal_name: "WAREHOUSE_SET_VALUE"
    ui_name: "Unit_/ Set cash value of Warehouse."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doSetWarehouseValue sets the cash worth held inside the named Supply Warehouse.
    source: "ScriptActions.cpp:5193"
    dispatch: "ScriptActions.cpp:7423"
    gotchas: []
    notes: ""
  - name: OBJECT_CREATE_RADAR_EVENT
    id: 213
    internal_name: "OBJECT_CREATE_RADAR_EVENT"
    ui_name: "Radar_/Create Event/Create a radar event at a specific object."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - RADAR_EVENT_TYPE
    behavior: |
      doObjectCreateRadarEvent creates a radar event at the named object's position.
    source: "ScriptActions.cpp:2924"
    dispatch: "ScriptActions.cpp:6970"
    gotchas: []
    notes: ""
  - name: TEAM_CREATE_RADAR_EVENT
    id: 214
    internal_name: "TEAM_CREATE_RADAR_EVENT"
    ui_name: "Radar_/Create Event/Create a radar event at a specific team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - RADAR_EVENT_TYPE
    behavior: |
      doTeamCreateRadarEvent creates a radar event at the team's centroid.
    source: "ScriptActions.cpp:2943"
    dispatch: "ScriptActions.cpp:6973"
    gotchas: []
    notes: ""
  - name: DISPLAY_CINEMATIC_TEXT
    id: 215
    internal_name: "DISPLAY_CINEMATIC_TEXT"
    ui_name: "User_/String/Display a cinematic string."
    untested_label: false
    obsolete: false
    params:
      - LOCALIZED_TEXT
      - FONT_NAME
      - INT
    behavior: |
      doDisplayCinematicText displays text in the bottom letterbox area with the given font for N seconds.
    source: "ScriptActions.cpp:2612"
    dispatch: "ScriptActions.cpp:6887"
    gotchas:
      - "Used during cinematics; needs CAMERA_LETTERBOX_BEGIN to look right."
    notes: ""
  - name: DEBUG_CRASH_BOX
    id: 216
    internal_name: "DEBUG_CRASH_BOX"
    ui_name: "{INTERNAL}_/Debug/Display a crash box (debug builds only)."
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
    behavior: |
      Debug-only: in internal/debug builds shows a crash dialog with the message; in retail it's a no-op.
    source: ""
    dispatch: "ScriptActions.cpp:6891"
    gotchas:
      - "UI name marked '{INTERNAL}'; intended for engine bring-up only."
    notes: ""
  - name: SOUND_DISABLE_TYPE
    id: 217
    internal_name: "SOUND_DISABLE_TYPE"
    ui_name: "Multimedia_/ Sound Events -- disable type."
    untested_label: false
    obsolete: false
    params:
      - SOUND
    behavior: |
      doSoundEnableType(name, false) disables the named sound type globally.
    source: "ScriptActions.cpp:5212"
    dispatch: "ScriptActions.cpp:7427"
    gotchas: []
    notes: ""
  - name: SOUND_ENABLE_TYPE
    id: 218
    internal_name: "SOUND_ENABLE_TYPE"
    ui_name: "Multimedia_/ Sound Events -- enable type."
    untested_label: false
    obsolete: false
    params:
      - SOUND
    behavior: |
      doSoundEnableType(name, true) re-enables it.
    source: "ScriptActions.cpp:5212"
    dispatch: "ScriptActions.cpp:7431"
    gotchas: []
    notes: ""
  - name: SOUND_ENABLE_ALL
    id: 219
    internal_name: "SOUND_ENABLE_ALL"
    ui_name: "Multimedia_/ Sound Events -- enable all."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSoundEnableType(empty, true) re-enables all sound types.
    source: "ScriptActions.cpp:5212"
    dispatch: "ScriptActions.cpp:7435"
    gotchas: []
    notes: ""
  - name: AUDIO_OVERRIDE_VOLUME_TYPE
    id: 220
    internal_name: "AUDIO_OVERRIDE_VOLUME_TYPE"
    ui_name: "Multimedia_/ Sound Events -- override volume -- type."
    untested_label: false
    obsolete: false
    params:
      - SOUND
      - REAL
    behavior: |
      doSoundOverrideVolume sets the named sound type's volume to a percentage (0-100).
    source: "ScriptActions.cpp:5232"
    dispatch: "ScriptActions.cpp:7447"
    gotchas: []
    notes: ""
  - name: AUDIO_RESTORE_VOLUME_TYPE
    id: 221
    internal_name: "AUDIO_RESTORE_VOLUME_TYPE"
    ui_name: "Multimedia_/ Sound Events -- restore volume -- type."
    untested_label: false
    obsolete: false
    params:
      - SOUND
    behavior: |
      doSoundOverrideVolume(name, -100) restores normal volume for that type.
    source: "ScriptActions.cpp:5232"
    dispatch: "ScriptActions.cpp:7450"
    gotchas: []
    notes: ""
  - name: AUDIO_RESTORE_VOLUME_ALL_TYPE
    id: 222
    internal_name: "AUDIO_RESTORE_VOLUME_ALL_TYPE"
    ui_name: "Multimedia_/ Sound Events -- restore volume -- all."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSoundOverrideVolume(empty, -100) restores volume for all types.
    source: "ScriptActions.cpp:5232"
    dispatch: "ScriptActions.cpp:7453"
    gotchas: []
    notes: ""
  - name: INGAME_POPUP_MESSAGE
    id: 223
    internal_name: "INGAME_POPUP_MESSAGE"
    ui_name: "User_/String/Display Popup Message Box."
    untested_label: false
    obsolete: false
    params:
      - LOCALIZED_TEXT
      - INT
      - INT
      - INT
      - BOOLEAN
    behavior: |
      doInGamePopupMessage opens a modal popup at the given screen percentage size; pauses game if param4 is true.
    source: "ScriptActions.cpp:2604"
    dispatch: "ScriptActions.cpp:6900"
    gotchas: []
    notes: ""
  - name: SET_CAVE_INDEX
    id: 224
    internal_name: "SET_CAVE_INDEX"
    ui_name: "Unit_/ Set Cave connectivity index."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doSetCaveIndex changes the network index of the named Cave; only takes effect when the named cave and target index are both empty.
    source: "ScriptActions.cpp:5175"
    dispatch: "ScriptActions.cpp:7419"
    gotchas:
      - "Applies only to objects with the CaveContain behavior."
    notes: ""
  - name: NAMED_SET_HELD
    id: 225
    internal_name: "NAMED_SET_HELD"
    ui_name: "Unit_/Move/Set unit to be held in place, ignoring Physics, Locomotors, etc."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
    behavior: |
      doNamedSetHeld sets the unit's HELD bit; HELD units ignore physics, gravity, locomotors, and AI movement.
    source: "ScriptActions.cpp:3964"
    dispatch: "ScriptActions.cpp:7164"
    gotchas: []
    notes: ""
  - name: NAMED_SET_TOPPLE_DIRECTION
    id: 226
    internal_name: "NAMED_SET_TOPPLE_DIRECTION"
    ui_name: "Unit_/ Set topple direction."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COORD3D
    behavior: |
      doSetToppleDirection biases the named topple-able object (e.g. tree, lamppost) to fall in the given Coord3D direction when destroyed.
    source: "ScriptActions.cpp:5240"
    dispatch: "ScriptActions.cpp:7457"
    gotchas: []
    notes: ""
  - name: UNIT_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
    id: 227
    internal_name: "UNIT_MOVE_TOWARDS_NEAREST_OBJECT_TYPE"
    ui_name: "Unit_/ Move unit towards the nearest object of a specific type."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - OBJECT_TYPE
      - TRIGGER_AREA
    behavior: |
      doMoveUnitTowardsNearest moves the named unit toward the nearest instance of OBJECT_TYPE within the named trigger area.
    source: "ScriptActions.cpp:5248"
    dispatch: "ScriptActions.cpp:7466"
    gotchas: []
    notes: ""
  - name: TEAM_MOVE_TOWARDS_NEAREST_OBJECT_TYPE
    id: 228
    internal_name: "TEAM_MOVE_TOWARDS_NEAREST_OBJECT_TYPE"
    ui_name: "Team_/ Move team towards the nearest object of a specific type."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - OBJECT_TYPE
      - TRIGGER_AREA
    behavior: |
      doMoveTeamTowardsNearest is per-member: each unit in the team moves toward its own nearest match.
    source: "ScriptActions.cpp:5327"
    dispatch: "ScriptActions.cpp:7470"
    gotchas: []
    notes: ""
  - name: MAP_REVEAL_ALL_PERM
    id: 229
    internal_name: "MAP_REVEAL_ALL_PERM"
    ui_name: "Map_/Shroud or Reveal/Reveal the entire map permanently for a player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doMapRevealAllPermanent reveals the entire map for the side and prevents re-shrouding.
    source: "ScriptActions.cpp:3147"
    dispatch: "ScriptActions.cpp:7009"
    gotchas:
      - "Stacks are tracked via per-side permanence counters; pair with MAP_REVEAL_ALL_UNDO_PERM."
    notes: ""
  - name: MAP_REVEAL_ALL_UNDO_PERM
    id: 230
    internal_name: "MAP_REVEAL_ALL_UNDO_PERM"
    ui_name: "Map_/Shroud or Reveal/Un-Reveal the entire map permanently for a player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doMapRevealAllUndoPermanent decrements the permanence stack; if called without a matching MAP_REVEAL_ALL_PERM, fog will become inconsistent.
    source: "ScriptActions.cpp:3147"
    dispatch: "ScriptActions.cpp:7012"
    gotchas:
      - "UI string warns: 'will mess things up badly if called when there has been no permanent reveal.'"
    notes: ""
  - name: NAMED_SET_REPULSOR
    id: 231
    internal_name: "NAMED_SET_REPULSOR"
    ui_name: "Unit_/Internal/Repulsor/Set the REPULSOR flag of a specific unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
    behavior: |
      doNamedSetRepulsor toggles the unit's REPULSOR flag; civilians flee from repulsor units.
    source: "ScriptActions.cpp:1327"
    dispatch: "ScriptActions.cpp:6752"
    gotchas: []
    notes: ""
  - name: TEAM_SET_REPULSOR
    id: 232
    internal_name: "TEAM_SET_REPULSOR"
    ui_name: "Team_/Internal/Repulsor/Set the REPULSOR flag of a team."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - BOOLEAN
    behavior: |
      doTeamSetRepulsor toggles REPULSOR on every team member.
    source: "ScriptActions.cpp:1339"
    dispatch: "ScriptActions.cpp:6755"
    gotchas: []
    notes: ""
  - name: TEAM_WANDER_IN_PLACE
    id: 233
    internal_name: "TEAM_WANDER_IN_PLACE"
    ui_name: "Team_/Move/Set to wander around current location."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamWanderInPlace sets the team to wander randomly within a small radius of their current location.
    source: "ScriptActions.cpp:2503"
    dispatch: "ScriptActions.cpp:6863"
    gotchas: []
    notes: ""
  - name: TEAM_INCREASE_PRIORITY
    id: 234
    internal_name: "TEAM_INCREASE_PRIORITY"
    ui_name: "Team_/AI/Increase priority by Success Priority Increase amount."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamIncreasePriority adds the team's SuccessPriorityIncrease (from team template) to its current AI priority.
    source: "ScriptActions.cpp:2459"
    dispatch: "ScriptActions.cpp:6866"
    gotchas: []
    notes: ""
  - name: TEAM_DECREASE_PRIORITY
    id: 235
    internal_name: "TEAM_DECREASE_PRIORITY"
    ui_name: "Team_/AI/Reduce priority by Failure Priority Decrease amount."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamDecreasePriority subtracts the team's FailurePriorityDecrease from its current AI priority.
    source: "ScriptActions.cpp:2481"
    dispatch: "ScriptActions.cpp:6869"
    gotchas: []
    notes: ""
  - name: DISPLAY_COUNTER
    id: 236
    internal_name: "DISPLAY_COUNTER"
    ui_name: "Scripting_/ Counter -- display an individual counter to the user."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
      - LOCALIZED_TEXT
    behavior: |
      doDisplayCounter creates an on-screen counter UI for the named counter with a localized label.
    source: "ScriptActions.cpp:4109"
    dispatch: "ScriptActions.cpp:7198"
    gotchas: []
    notes: ""
  - name: HIDE_COUNTER
    id: 237
    internal_name: "HIDE_COUNTER"
    ui_name: "Scripting_/ Counter -- hides an individual counter from the user."
    untested_label: false
    obsolete: false
    params:
      - COUNTER
    behavior: |
      doHideCounter removes the named counter's UI.
    source: "ScriptActions.cpp:4117"
    dispatch: "ScriptActions.cpp:7202"
    gotchas: []
    notes: ""
  - name: TEAM_USE_COMMANDBUTTON_ABILITY_ON_NAMED
    id: 238
    internal_name: "TEAM_USE_COMMANDBUTTON_ABILITY_ON_NAMED"
    ui_name: "Team_/ Use commandbutton ability on an object."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - UNIT
    behavior: |
      doTeamUseCommandButtonAbilityOnNamed orders every team member to fire the command button at a named target.
    source: "ScriptActions.cpp:4494"
    dispatch: "ScriptActions.cpp:7331"
    gotchas: []
    notes: ""
  - name: TEAM_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT
    id: 239
    internal_name: "TEAM_USE_COMMANDBUTTON_ABILITY_AT_WAYPOINT"
    ui_name: "Team_/ Use commandbutton ability at a waypoint."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - WAYPOINT
    behavior: |
      doTeamUseCommandButtonAbilityAtWaypoint orders every team member to fire the command button at a waypoint position.
    source: "ScriptActions.cpp:4532"
    dispatch: "ScriptActions.cpp:7335"
    gotchas: []
    notes: ""
  - name: NAMED_USE_COMMANDBUTTON_ABILITY
    id: 240
    internal_name: "NAMED_USE_COMMANDBUTTON_ABILITY"
    ui_name: "Unit_/ Use commandbutton ability."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COMMANDBUTTON_ABILITY
    behavior: |
      doNamedUseCommandButtonAbility fires the named unit's command button without a target.
    source: "ScriptActions.cpp:4322"
    dispatch: "ScriptActions.cpp:7311"
    gotchas: []
    notes: ""
  - name: TEAM_USE_COMMANDBUTTON_ABILITY
    id: 241
    internal_name: "TEAM_USE_COMMANDBUTTON_ABILITY"
    ui_name: "Team_/ Use commandbutton ability."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamUseCommandButtonAbility fires every team member's command button without a target.
    source: "ScriptActions.cpp:4462"
    dispatch: "ScriptActions.cpp:7327"
    gotchas: []
    notes: ""
  - name: NAMED_FLASH_WHITE
    id: 242
    internal_name: "NAMED_FLASH_WHITE"
    ui_name: "User_/Flash/Flash a specific unit white for a specified amount of time."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - INT
    behavior: |
      doNamedFlashWhite flashes the unit white for N seconds (different visual from NAMED_FLASH).
    source: "ScriptActions.cpp:2711"
    dispatch: "ScriptActions.cpp:6914"
    gotchas: []
    notes: ""
  - name: TEAM_FLASH_WHITE
    id: 243
    internal_name: "TEAM_FLASH_WHITE"
    ui_name: "User_/Flash/Flash a team white for a specified amount of time."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      doTeamFlashWhite flashes every team member white for N seconds.
    source: "ScriptActions.cpp:2748"
    dispatch: "ScriptActions.cpp:6926"
    gotchas: []
    notes: ""
  - name: SKIRMISH_BUILD_BUILDING
    id: 244
    internal_name: "SKIRMISH_BUILD_BUILDING"
    ui_name: "Skirmish Only_/ Build a building."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
    behavior: |
      doBuildBuilding queues a single building of the given OBJECT_TYPE for the AI controlling player; placement is chosen by skirmish base layout heuristics.
    source: "ScriptActions.cpp:1094"
    dispatch: "ScriptActions.cpp:6593"
    gotchas:
      - "Skirmish-specific: only meaningful for AI players in skirmish/multiplayer."
    notes: ""
  - name: SKIRMISH_FOLLOW_APPROACH_PATH
    id: 245
    internal_name: "SKIRMISH_FOLLOW_APPROACH_PATH"
    ui_name: "Skirmish Only_/Move/Team follow approach path."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SKIRMISH_WAYPOINT_PATH
      - BOOLEAN
    behavior: |
      doTeamFollowSkirmishApproachPath orders the team along a faction approach path defined in the map's skirmish setup.
    source: "ScriptActions.cpp:1700"
    dispatch: "ScriptActions.cpp:6581"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: IDLE_ALL_UNITS
    id: 246
    internal_name: "IDLE_ALL_UNITS"
    ui_name: "Scripting_/Idle or Restart/Idle all units for all players."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doIdleAllUnits issues idle to every unit on every team for every player.
    source: "ScriptActions.cpp:3302"
    dispatch: "ScriptActions.cpp:7027"
    gotchas: []
    notes: ""
  - name: RESUME_SUPPLY_TRUCKING
    id: 247
    internal_name: "RESUME_SUPPLY_TRUCKING"
    ui_name: "Scripting_/Idle or Restart/All idle Supply Trucks attempt to resume supply routes."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doResumeSupplyTrucking unsticks idle Supply Trucks and resumes their default supply route.
    source: "ScriptActions.cpp:3326"
    dispatch: "ScriptActions.cpp:7030"
    gotchas: []
    notes: ""
  - name: NAMED_CUSTOM_COLOR
    id: 248
    internal_name: "NAMED_CUSTOM_COLOR"
    ui_name: "User_/Flash/Set a specific unit to use a special indicator color."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COLOR
    behavior: |
      doNamedCustomColor overrides the named unit's faction-color tint with a custom RGB color (still uses faction model).
    source: "ScriptActions.cpp:2697"
    dispatch: "ScriptActions.cpp:6921"
    gotchas:
      - "Used for cinematics where two units of the same faction need to look distinct."
    notes: ""
  - name: SKIRMISH_MOVE_TO_APPROACH_PATH
    id: 249
    internal_name: "SKIRMISH_MOVE_TO_APPROACH_PATH"
    ui_name: "Skirmish Only_/Move/Team move to approach path."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - SKIRMISH_WAYPOINT_PATH
    behavior: |
      doTeamMoveToSkirmishApproachPath moves the team to the start of the named approach path.
    source: "ScriptActions.cpp:1767"
    dispatch: "ScriptActions.cpp:6586"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_BUILD_BASE_DEFENSE_FRONT
    id: 250
    internal_name: "SKIRMISH_BUILD_BASE_DEFENSE_FRONT"
    ui_name: "Skirmish Only_/Build/Build base defense on front perimeter."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doBuildBaseDefense(false) queues one additional perimeter defense at the AI's front position.
    source: "ScriptActions.cpp:1142"
    dispatch: "ScriptActions.cpp:6605"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST
    id: 251
    internal_name: "SKIRMISH_FIRE_SPECIAL_POWER_AT_MOST_COST"
    ui_name: "Skirmish_/ Special power -- fire at enemy's highest cost area."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SPECIAL_POWER
    behavior: |
      doSkirmishFireSpecialPowerAtMostCost fires the named special power at the enemy's highest-cost concentration of structures and units.
    source: "ScriptActions.cpp:4231"
    dispatch: "ScriptActions.cpp:7234"
    gotchas:
      - "Skirmish only; AI-only."
    notes: ""
  - name: NAMED_RECEIVE_UPGRADE
    id: 252
    internal_name: "NAMED_RECEIVE_UPGRADE"
    ui_name: ""
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doUnitReceiveUpgrade applies the named upgrade to the named unit (sets its UpgradeMask bit and triggers any UpgradeMux behavior).
    source: "ScriptActions.cpp:5428"
    dispatch: "ScriptActions.cpp:7474"
    gotchas:
      - "No template registered: action exists only as a dispatch case (ScriptActions.cpp:7474). Designer-only / programmer convenience; does not appear in the script editor's UI."
    notes: ""
  - name: PLAYER_REPAIR_NAMED_STRUCTURE
    id: 253
    internal_name: "PLAYER_REPAIR_NAMED_STRUCTURE"
    ui_name: "Player_/ Repair named bridge or structure."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - UNIT
    behavior: |
      doPlayerRepairNamedStructure dispatches a Dozer of the side to repair the named building/bridge.
    source: "ScriptActions.cpp:2317"
    dispatch: "ScriptActions.cpp:6836"
    gotchas: []
    notes: ""
  - name: SKIRMISH_BUILD_BASE_DEFENSE_FLANK
    id: 254
    internal_name: "SKIRMISH_BUILD_BASE_DEFENSE_FLANK"
    ui_name: "Skirmish Only_/Build/Build base defense on flank perimeter."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doBuildBaseDefense(true) queues one additional perimeter defense at the flank.
    source: "ScriptActions.cpp:1142"
    dispatch: "ScriptActions.cpp:6608"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_BUILD_STRUCTURE_FRONT
    id: 255
    internal_name: "SKIRMISH_BUILD_STRUCTURE_FRONT"
    ui_name: "Skirmish Only_/Build/Build structure on front perimeter."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
    behavior: |
      doBuildBaseStructure(name, false) queues a structure of the given OBJECT_TYPE at the AI's front.
    source: "ScriptActions.cpp:1154"
    dispatch: "ScriptActions.cpp:6611"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_BUILD_STRUCTURE_FLANK
    id: 256
    internal_name: "SKIRMISH_BUILD_STRUCTURE_FLANK"
    ui_name: "Skirmish Only_/Build/Build structure on flank perimeter."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
    behavior: |
      doBuildBaseStructure(name, true) queues a structure at the flank.
    source: "ScriptActions.cpp:1154"
    dispatch: "ScriptActions.cpp:6614"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_ATTACK_NEAREST_GROUP_WITH_VALUE
    id: 257
    internal_name: "SKIRMISH_ATTACK_NEAREST_GROUP_WITH_VALUE"
    ui_name: "Skirmish_/ Team attacks nearest group matching value comparison."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMPARISON
      - INT
    behavior: |
      doSkirmishAttackNearestGroupWithValue tells the team to attack the nearest enemy group whose total cash value matches the COMPARISON/INT condition (LESS, EQUAL, GREATER, etc.).
    source: "ScriptActions.cpp:5448"
    dispatch: "ScriptActions.cpp:7478"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_PERFORM_COMMANDBUTTON_ON_MOST_VALUABLE_OBJECT
    id: 258
    internal_name: "SKIRMISH_PERFORM_COMMANDBUTTON_ON_MOST_VALUABLE_OBJECT"
    ui_name: "Skirmish_/ Team performs command ability on most valuable object."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - REAL
      - BOOLEAN
    behavior: |
      doSkirmishCommandButtonOnMostValuable orders the team to use the command button on the most expensive enemy within the radius; param4 picks 'all valid sources' vs 'first only'.
    source: "ScriptActions.cpp:5481"
    dispatch: "ScriptActions.cpp:7482"
    gotchas:
      - "Skirmish only."
    notes: ""
  - name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_ALL
    id: 259
    internal_name: "SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_ALL"
    ui_name: "Skirmish_/ Delay a sequential script until the specified command ability is ready - all."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      Stays on the current sequential-script step until every team member's command button is ready.
    source: ""
    dispatch: "ScriptActions.cpp:7486"
    gotchas:
      - "Hits DEBUG_CRASH if executed outside a sequential script context (ScriptActions.cpp:7488)."
    notes: ""
  - name: SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_PARTIAL
    id: 260
    internal_name: "SKIRMISH_WAIT_FOR_COMMANDBUTTON_AVAILABLE_PARTIAL"
    ui_name: "Skirmish_/ Delay a sequential script until the specified command ability is ready - partial."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      Stays on the current sequential-script step until at least one team member's command button is ready.
    source: ""
    dispatch: "ScriptActions.cpp:7491"
    gotchas:
      - "Hits DEBUG_CRASH outside a sequential script (ScriptActions.cpp:7493)."
    notes: ""
  - name: TEAM_SPIN_FOR_FRAMECOUNT
    id: 261
    internal_name: "TEAM_SPIN_FOR_FRAMECOUNT"
    ui_name: "Team_/ Set to continue current action for some number of frames."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      doTeamSpinForFramecount holds the team on its current task for at least N frames before letting the AI pick a new task.
    source: "ScriptActions.cpp:5535"
    dispatch: "ScriptActions.cpp:7506"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NAMED
    id: 262
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NAMED"
    ui_name: "Team_/ Use command ability -- all -- named enemy"
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - UNIT
    behavior: |
      doTeamUseCommandButtonOnNamed: every team member fires the command button at the named target.
    source: "ScriptActions.cpp:5548"
    dispatch: "ScriptActions.cpp:7510"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_UNIT
    id: 263
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_UNIT"
    ui_name: "Team_/ Use command ability -- all -- nearest enemy unit"
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamUseCommandButtonOnNearestEnemy: each member targets its nearest enemy unit.
    source: "ScriptActions.cpp:5591"
    dispatch: "ScriptActions.cpp:7513"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_GARRISONED_BUILDING
    id: 264
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_GARRISONED_BUILDING"
    ui_name: "Team_/ Use command ability -- all -- nearest enemy garrisoned building."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamUseCommandButtonOnNearestGarrisonedBuilding: each member targets the nearest enemy garrisoned building.
    source: "ScriptActions.cpp:5641"
    dispatch: "ScriptActions.cpp:7516"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_KINDOF
    id: 265
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_KINDOF"
    ui_name: "Team_/ Use command ability -- all -- nearest enemy object with kind of."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - KIND_OF_PARAM
    behavior: |
      doTeamUseCommandButtonOnNearestKindof: each member targets the nearest enemy matching the KindOf flag.
    source: "ScriptActions.cpp:5693"
    dispatch: "ScriptActions.cpp:7519"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING
    id: 266
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING"
    ui_name: "Team_/ Use command ability -- all -- nearest enemy building."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamUseCommandButtonOnNearestBuilding: each member targets the nearest enemy building.
    source: "ScriptActions.cpp:5744"
    dispatch: "ScriptActions.cpp:7522"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING_CLASS
    id: 267
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_ENEMY_BUILDING_CLASS"
    ui_name: "Team_/ Use command ability -- all -- nearest enemy building kindof."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - KIND_OF_PARAM
    behavior: |
      doTeamUseCommandButtonOnNearestBuildingClass: each member targets the nearest enemy building matching the KindOf flag.
    source: "ScriptActions.cpp:5795"
    dispatch: "ScriptActions.cpp:7525"
    gotchas: []
    notes: ""
  - name: TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_OBJECTTYPE
    id: 268
    internal_name: "TEAM_ALL_USE_COMMANDBUTTON_ON_NEAREST_OBJECTTYPE"
    ui_name: "Team_/ Use command ability -- all -- nearest object type."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
      - OBJECT_TYPE
    behavior: |
      doTeamUseCommandButtonOnNearestObjectType: each member targets the nearest object of the given type.
    source: "ScriptActions.cpp:5847"
    dispatch: "ScriptActions.cpp:7528"
    gotchas: []
    notes: ""
  - name: TEAM_PARTIAL_USE_COMMANDBUTTON
    id: 269
    internal_name: "TEAM_PARTIAL_USE_COMMANDBUTTON"
    ui_name: "Team_/ Use command ability -- partial -- self."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamPartialUseCommandButton: a percentage (param0) of team members fire the named command button on themselves.
    source: "ScriptActions.cpp:5947"
    dispatch: "ScriptActions.cpp:7531"
    gotchas: []
    notes: ""
  - name: TEAM_CAPTURE_NEAREST_UNOWNED_FACTION_UNIT
    id: 270
    internal_name: "TEAM_CAPTURE_NEAREST_UNOWNED_FACTION_UNIT"
    ui_name: "Team_/ Capture unowned faction unit -- nearest."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamCaptureNearestUnownedFactionUnit: each team member tries to capture (Jarmen-Kell-style) the nearest unowned faction unit (vehicle whose pilot has been killed).
    source: "ScriptActions.cpp:5986"
    dispatch: "ScriptActions.cpp:7534"
    gotchas: []
    notes: ""
  - name: PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS
    id: 271
    internal_name: "PLAYER_CREATE_TEAM_FROM_CAPTURED_UNITS"
    ui_name: "Player_/ Create team from all captured units."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - TEAM
    behavior: |
      doCreateTeamFromCapturedUnits collects every unit captured by the side into the named team template.
    source: "ScriptActions.cpp:6019"
    dispatch: "ScriptActions.cpp:7537"
    gotchas: []
    notes: ""
  - name: PLAYER_ADD_SKILLPOINTS
    id: 272
    internal_name: "PLAYER_ADD_SKILLPOINTS"
    ui_name: "Player_/Experience/Add or Subtract Skill Points."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doPlayerAddSkillPoints adjusts the side's General skill points by N (can be negative).
    source: "ScriptActions.cpp:6029"
    dispatch: "ScriptActions.cpp:7540"
    gotchas: []
    notes: ""
  - name: PLAYER_ADD_RANKLEVEL
    id: 273
    internal_name: "PLAYER_ADD_RANKLEVEL"
    ui_name: "Player_/Experience/Add or Subtract Rank Levels."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doPlayerAddRankLevels adjusts the side's General rank by N (can be negative).
    source: "ScriptActions.cpp:6038"
    dispatch: "ScriptActions.cpp:7543"
    gotchas: []
    notes: ""
  - name: PLAYER_SET_RANKLEVEL
    id: 274
    internal_name: "PLAYER_SET_RANKLEVEL"
    ui_name: "Player_/Experience/Set Rank Level."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doPlayerSetRankLevel sets the side's General rank to N exactly.
    source: "ScriptActions.cpp:6047"
    dispatch: "ScriptActions.cpp:7546"
    gotchas: []
    notes: ""
  - name: PLAYER_SET_RANKLEVELLIMIT
    id: 275
    internal_name: "PLAYER_SET_RANKLEVELLIMIT"
    ui_name: "Map_/Experience/Set Rank Level Limit for current Map."
    untested_label: false
    obsolete: false
    params:
      - INT
    behavior: |
      doMapSetRankLevelLimit sets the maximum allowed rank for the current map.
    source: "ScriptActions.cpp:6056"
    dispatch: "ScriptActions.cpp:7549"
    gotchas: []
    notes: ""
  - name: PLAYER_GRANT_SCIENCE
    id: 276
    internal_name: "PLAYER_GRANT_SCIENCE"
    ui_name: "Player_/Science/Grant a Science to a given Player (ignoring prerequisites)."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SCIENCE
    behavior: |
      doPlayerGrantScience grants the named Science to the side, ignoring point cost and prereqs.
    source: "ScriptActions.cpp:6063"
    dispatch: "ScriptActions.cpp:7552"
    gotchas: []
    notes: ""
  - name: PLAYER_PURCHASE_SCIENCE
    id: 277
    internal_name: "PLAYER_PURCHASE_SCIENCE"
    ui_name: "Player_/Science/Player attempts to purchase a Science."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SCIENCE
    behavior: |
      doPlayerPurchaseScience attempts the standard purchase: only succeeds if prereqs and points are satisfied.
    source: "ScriptActions.cpp:6075"
    dispatch: "ScriptActions.cpp:7555"
    gotchas: []
    notes: ""
  - name: TEAM_HUNT_WITH_COMMAND_BUTTON
    id: 278
    internal_name: "TEAM_HUNT_WITH_COMMAND_BUTTON"
    ui_name: "Team_/Hunt/Set to hunt using commandbutton ability."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - COMMANDBUTTON_ALL_ABILITIES
    behavior: |
      doTeamHuntWithCommandButton sets the team to AI_HUNT, but uses the given command button (special weapon/ability) when engaging.
    source: "ScriptActions.cpp:2076"
    dispatch: "ScriptActions.cpp:6812"
    gotchas: []
    notes: ""
  - name: TEAM_WAIT_FOR_NOT_CONTAINED_ALL
    id: 279
    internal_name: "TEAM_WAIT_FOR_NOT_CONTAINED_ALL"
    ui_name: "Team_/ Delay a sequential script until the team is no longer contained - all"
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      Holds the sequential-script step until every team member is no longer contained.
    source: ""
    dispatch: "ScriptActions.cpp:7496"
    gotchas:
      - "Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7498)."
    notes: ""
  - name: TEAM_WAIT_FOR_NOT_CONTAINED_PARTIAL
    id: 280
    internal_name: "TEAM_WAIT_FOR_NOT_CONTAINED_PARTIAL"
    ui_name: "Team_/ Delay a sequential script until the team is no longer contained - partial"
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      Holds the sequential-script step until at least one team member is no longer contained.
    source: ""
    dispatch: "ScriptActions.cpp:7501"
    gotchas:
      - "Outside a sequential script triggers DEBUG_CRASH (ScriptActions.cpp:7503)."
    notes: ""
  - name: TEAM_FOLLOW_WAYPOINTS_EXACT
    id: 281
    internal_name: "TEAM_FOLLOW_WAYPOINTS_EXACT"
    ui_name: "Team_/Move/Set to EXACTLY follow a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT_PATH
      - BOOLEAN
    behavior: |
      doTeamFollowWaypointsExact orders the team to follow the waypoint chain hitting each point precisely (no smoothing).
    source: "ScriptActions.cpp:1870"
    dispatch: "ScriptActions.cpp:6572"
    gotchas: []
    notes: ""
  - name: NAMED_FOLLOW_WAYPOINTS_EXACT
    id: 282
    internal_name: "NAMED_FOLLOW_WAYPOINTS_EXACT"
    ui_name: "Unit_/Move/Set a specific unit to EXACTLY follow a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - WAYPOINT_PATH
    behavior: |
      doNamedFollowWaypointsExact orders the named unit to follow the chain exactly.
    source: "ScriptActions.cpp:1673"
    dispatch: "ScriptActions.cpp:6577"
    gotchas: []
    notes: ""
  - name: TEAM_SET_EMOTICON
    id: 283
    internal_name: "TEAM_SET_EMOTICON"
    ui_name: "Team_/ Set emoticon for duration (-1.0 permanent, otherwise duration in sec)."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - EMOTICON
      - REAL
    behavior: |
      doTeamEmoticon places the named emoticon over each team member's head; param2 < 0 means permanent, > 0 means duration in seconds.
    source: "ScriptActions.cpp:6105"
    dispatch: "ScriptActions.cpp:7561"
    gotchas: []
    notes: ""
  - name: NAMED_SET_EMOTICON
    id: 284
    internal_name: "NAMED_SET_EMOTICON"
    ui_name: "Unit_/ Set emoticon for duration (-1.0 permanent, otherwise duration in sec)."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - EMOTICON
      - REAL
    behavior: |
      doNamedEmoticon places the emoticon over the named unit; same duration semantics.
    source: "ScriptActions.cpp:6129"
    dispatch: "ScriptActions.cpp:7564"
    gotchas: []
    notes: ""
  - name: AI_PLAYER_BUILD_SUPPLY_CENTER
    id: 285
    internal_name: "AI_PLAYER_BUILD_SUPPLY_CENTER"
    ui_name: "Player_/AI/AI player build near a supply source."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - OBJECT_TYPE
      - INT
    behavior: |
      doBuildSupplyCenter tells the AI side to build the given supply-center OBJECT_TYPE near a supply pile holding at least N resources.
    source: "ScriptActions.cpp:1106"
    dispatch: "ScriptActions.cpp:6596"
    gotchas: []
    notes: ""
  - name: AI_PLAYER_BUILD_UPGRADE
    id: 286
    internal_name: "AI_PLAYER_BUILD_UPGRADE"
    ui_name: "Player_/AI/AI player build an upgrade."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - UPGRADE
    behavior: |
      doBuildUpgrade tells the AI side to research the named upgrade.
    source: "ScriptActions.cpp:1130"
    dispatch: "ScriptActions.cpp:6602"
    gotchas: []
    notes: ""
  - name: OBJECTLIST_ADDOBJECTTYPE
    id: 287
    internal_name: "OBJECTLIST_ADDOBJECTTYPE"
    ui_name: "Scripting_/ Object Type List -- Add Object Type."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE_LIST
      - OBJECT_TYPE
    behavior: |
      doObjectTypeListMaintenance(name, type, true) appends the OBJECT_TYPE to the named runtime list (used by 'PLAYER_HAS_N_OR_FEWER_TYPE_LIST' conditions).
    source: "ScriptActions.cpp:6147"
    dispatch: "ScriptActions.cpp:7567"
    gotchas: []
    notes: ""
  - name: OBJECTLIST_REMOVEOBJECTTYPE
    id: 288
    internal_name: "OBJECTLIST_REMOVEOBJECTTYPE"
    ui_name: "Scripting_/ Object Type List -- Remove Object Type."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE_LIST
      - OBJECT_TYPE
    behavior: |
      doObjectTypeListMaintenance(name, type, false) removes the OBJECT_TYPE.
    source: "ScriptActions.cpp:6147"
    dispatch: "ScriptActions.cpp:7570"
    gotchas: []
    notes: ""
  - name: MAP_REVEAL_PERMANENTLY_AT_WAYPOINT
    id: 289
    internal_name: "MAP_REVEAL_PERMANENTLY_AT_WAYPOINT"
    ui_name: "Map_/ Reveal map at waypoint -- permanently."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - SIDE
      - REVEALNAME
    behavior: |
      doRevealMapAtWaypointPermanent reveals a radius around a waypoint for the side and tags the reveal with a name; pair with MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT.
    source: "ScriptActions.cpp:6153"
    dispatch: "ScriptActions.cpp:7573"
    gotchas: []
    notes: ""
  - name: MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT
    id: 290
    internal_name: "MAP_UNDO_REVEAL_PERMANENTLY_AT_WAYPOINT"
    ui_name: "Map_/ Reveal map at waypoint -- undo permanently."
    untested_label: false
    obsolete: false
    params:
      - REVEALNAME
    behavior: |
      doUndoRevealMapAtWaypointPermanent undoes the named reveal.
    source: "ScriptActions.cpp:6160"
    dispatch: "ScriptActions.cpp:7576"
    gotchas: []
    notes: ""
  - name: NAMED_SET_STEALTH_ENABLED
    id: 291
    internal_name: "NAMED_SET_STEALTH_ENABLED"
    ui_name: "Unit_/Status/Stealth set enabled or disabled."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
    behavior: |
      doNamedSetStealthEnabled enables/disables the unit's StealthUpdate behavior.
    source: "ScriptActions.cpp:3642"
    dispatch: "ScriptActions.cpp:6982"
    gotchas: []
    notes: ""
  - name: TEAM_SET_STEALTH_ENABLED
    id: 292
    internal_name: "TEAM_SET_STEALTH_ENABLED"
    ui_name: "Team_/Status/Stealth set enabled or disabled."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - BOOLEAN
    behavior: |
      doTeamSetStealthEnabled does the same for every team member.
    source: "ScriptActions.cpp:3654"
    dispatch: "ScriptActions.cpp:6985"
    gotchas: []
    notes: ""
  - name: EVA_SET_ENABLED_DISABLED
    id: 293
    internal_name: "EVA_SET_ENABLED_DISABLED"
    ui_name: "Scripting_/ Enable or Disable EVA."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doEvaEnabledDisabled toggles whether EVA voice messages will be processed.
    source: "ScriptActions.cpp:6167"
    dispatch: "ScriptActions.cpp:7579"
    gotchas: []
    notes: ""
  - name: OPTIONS_SET_OCCLUSION_MODE
    id: 294
    internal_name: "OPTIONS_SET_OCCLUSION_MODE"
    ui_name: "Scripting_/ Enable or Disable Occlusion (Drawing Behind Buildings)."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doSetOcclusionMode toggles the 'see-through buildings' visualization for the local client.
    source: "ScriptActions.cpp:6173"
    dispatch: "ScriptActions.cpp:7582"
    gotchas:
      - "Local-only setting; persists into the user's options."
    notes: ""
  - name: LOCALDEFEAT
    id: 295
    internal_name: "LOCALDEFEAT"
    ui_name: "Multiplayer_/ Announce local defeat."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doLocalDefeat shows the 'Game Over' window for the local player only (other players continue in multiplayer).
    source: "ScriptActions.cpp:258"
    dispatch: "ScriptActions.cpp:6713"
    gotchas: []
    notes: ""
  - name: OPTIONS_SET_DRAWICON_UI_MODE
    id: 296
    internal_name: "OPTIONS_SET_DRAWICON_UI_MODE"
    ui_name: "Scripting_/ Enable or Disable Draw-icon UI."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doSetDrawIconUIMode enables/disables drawing of all emoticons.
    source: "ScriptActions.cpp:6179"
    dispatch: "ScriptActions.cpp:7585"
    gotchas:
      - "Local-only client setting."
    notes: ""
  - name: OPTIONS_SET_PARTICLE_CAP_MODE
    id: 297
    internal_name: "OPTIONS_SET_PARTICLE_CAP_MODE"
    ui_name: "Scripting_/ Enable or Disable Particle Cap."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doSetDynamicLODMode enables/disables the particle cap.
    source: "ScriptActions.cpp:6185"
    dispatch: "ScriptActions.cpp:7613"
    gotchas:
      - "Local-only client setting."
    notes: ""
  - name: PLAYER_SCIENCE_AVAILABILITY
    id: 298
    internal_name: "PLAYER_SCIENCE_AVAILABILITY"
    ui_name: "Player_/Science/Set science availability."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - SCIENCE
      - SCIENCE_AVAILABILITY
    behavior: |
      doPlayerSetScienceAvailability sets a per-side per-Science availability flag (Available, Disabled, Hidden).
    source: "ScriptActions.cpp:6087"
    dispatch: "ScriptActions.cpp:7558"
    gotchas: []
    notes: ""
  - name: UNIT_AFFECT_OBJECT_PANEL_FLAGS
    id: 299
    internal_name: "UNIT_AFFECT_OBJECT_PANEL_FLAGS"
    ui_name: "Unit_/ Affect flags set on object panel."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - OBJECT_PANEL_FLAG
      - BOOLEAN
    behavior: |
      doAffectObjectPanelFlagsUnit sets/clears one of the unit's object-panel flags (e.g. CanDriveAvailable).
    source: "ScriptActions.cpp:6343"
    dispatch: "ScriptActions.cpp:7637"
    gotchas: []
    notes: ""
  - name: TEAM_AFFECT_OBJECT_PANEL_FLAGS
    id: 300
    internal_name: "TEAM_AFFECT_OBJECT_PANEL_FLAGS"
    ui_name: "Team_/ Affect flags set on object panel - all."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - OBJECT_PANEL_FLAG
      - BOOLEAN
    behavior: |
      doAffectObjectPanelFlagsTeam does it for every team member.
    source: "ScriptActions.cpp:6354"
    dispatch: "ScriptActions.cpp:7641"
    gotchas: []
    notes: ""
  - name: PLAYER_SELECT_SKILLSET
    id: 301
    internal_name: "PLAYER_SELECT_SKILLSET"
    ui_name: "Player_/ Set the skillset for a computer player."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - INT
    behavior: |
      doAffectPlayerSkillset switches the AI side's General skillset/loadout to the numbered preset (1-5).
    source: "ScriptActions.cpp:6369"
    dispatch: "ScriptActions.cpp:7645"
    gotchas: []
    notes: ""
  - name: SCRIPTING_OVERRIDE_HULK_LIFETIME
    id: 302
    internal_name: "SCRIPTING_OVERRIDE_HULK_LIFETIME"
    ui_name: "Scripting_/ Hulk set override lifetime."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doOverrideHulkLifetime overrides the global vehicle-hulk lifetime in seconds; negative reverts to default.
    source: "ScriptActions.cpp:6191"
    dispatch: "ScriptActions.cpp:7617"
    gotchas: []
    notes: ""
  - name: NAMED_FACE_NAMED
    id: 303
    internal_name: "NAMED_FACE_NAMED"
    ui_name: "Unit_/ Set unit to face another unit."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - UNIT
    behavior: |
      doNamedFaceNamed orders the unit to rotate to face another unit (no movement).
    source: "ScriptActions.cpp:6243"
    dispatch: "ScriptActions.cpp:7621"
    gotchas: []
    notes: ""
  - name: NAMED_FACE_WAYPOINT
    id: 304
    internal_name: "NAMED_FACE_WAYPOINT"
    ui_name: "Unit_/ Set unit to face a waypoint."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - WAYPOINT
    behavior: |
      doNamedFaceWaypoint rotates to face the waypoint.
    source: "ScriptActions.cpp:6264"
    dispatch: "ScriptActions.cpp:7625"
    gotchas: []
    notes: ""
  - name: TEAM_FACE_NAMED
    id: 305
    internal_name: "TEAM_FACE_NAMED"
    ui_name: "Team_/ Set team to face another unit."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - UNIT
    behavior: |
      doTeamFaceNamed has every team member rotate to face the unit.
    source: "ScriptActions.cpp:6285"
    dispatch: "ScriptActions.cpp:7629"
    gotchas: []
    notes: ""
  - name: TEAM_FACE_WAYPOINT
    id: 306
    internal_name: "TEAM_FACE_WAYPOINT"
    ui_name: "Team_/ Set team to face a waypoint."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - WAYPOINT
    behavior: |
      doTeamFaceWaypoint has every team member rotate to face the waypoint.
    source: "ScriptActions.cpp:6314"
    dispatch: "ScriptActions.cpp:7633"
    gotchas: []
    notes: ""
  - name: COMMANDBAR_REMOVE_BUTTON_OBJECTTYPE
    id: 307
    internal_name: "COMMANDBAR_REMOVE_BUTTON_OBJECTTYPE"
    ui_name: "Scripting_/ Remove a command button from an object type."
    untested_label: false
    obsolete: false
    params:
      - COMMAND_BUTTON
      - OBJECT_TYPE
    behavior: |
      doRemoveCommandBarButton removes the named CommandButton from every present and future instance of the OBJECT_TYPE.
    source: "ScriptActions.cpp:6415"
    dispatch: "ScriptActions.cpp:7649"
    gotchas: []
    notes: ""
  - name: COMMANDBAR_ADD_BUTTON_OBJECTTYPE_SLOT
    id: 308
    internal_name: "COMMANDBAR_ADD_BUTTON_OBJECTTYPE_SLOT"
    ui_name: "Scripting_/ Add a command button to an object type."
    untested_label: false
    obsolete: false
    params:
      - COMMAND_BUTTON
      - OBJECT_TYPE
      - INT
    behavior: |
      doAddCommandBarButton adds the named CommandButton in slot N (1-12) on every instance of the OBJECT_TYPE.
    source: "ScriptActions.cpp:6443"
    dispatch: "ScriptActions.cpp:7653"
    gotchas: []
    notes: ""
  - name: UNIT_SPAWN_NAMED_LOCATION_ORIENTATION
    id: 309
    internal_name: "UNIT_SPAWN_NAMED_LOCATION_ORIENTATION"
    ui_name: "Unit_/ Spawn -- named unit on a team at a position with an orientation."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - OBJECT_TYPE
      - TEAM
      - COORD3D
      - ANGLE
    behavior: |
      doCreateObject (overload) spawns a named unit of OBJECT_TYPE on the named team at an explicit Coord3D and angle.
    source: "ScriptActions.cpp:972"
    dispatch: "ScriptActions.cpp:7657"
    gotchas: []
    notes: ""
  - name: PLAYER_AFFECT_RECEIVING_EXPERIENCE
    id: 310
    internal_name: "PLAYER_AFFECT_RECEIVING_EXPERIENCE"
    ui_name: "Player_/ Change the modifier to generals experience that a player receives."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - REAL
    behavior: |
      doAffectSkillPointsModifier multiplies the rate at which the side accumulates General experience (0.0 disables, 1.0 normal).
    source: "ScriptActions.cpp:6467"
    dispatch: "ScriptActions.cpp:7665"
    gotchas: []
    notes: ""
  - name: PLAYER_EXCLUDE_FROM_SCORE_SCREEN
    id: 311
    internal_name: "PLAYER_EXCLUDE_FROM_SCORE_SCREEN"
    ui_name: "Player_/Score/Exclude this player from the score screen."
    untested_label: false
    obsolete: false
    params:
      - SIDE
    behavior: |
      doPlayerExcludeFromScoreScreen omits the side from the post-game score screen.
    source: ""
    dispatch: "ScriptActions.cpp:6951"
    gotchas:
      - "Used in campaign for non-player entities."
    notes: ""
  - name: TEAM_GUARD_SUPPLY_CENTER
    id: 312
    internal_name: "TEAM_GUARD_SUPPLY_CENTER"
    ui_name: "Team_/Guard/Set to guard a supply source."
    untested_label: false
    obsolete: false
    params:
      - TEAM
      - INT
    behavior: |
      doGuardSupplyCenter has the team guard the closest supply pile that holds at least N resources, switching to a newly attacked pile if needed.
    source: "ScriptActions.cpp:6381"
    dispatch: "ScriptActions.cpp:7669"
    gotchas:
      - "Skirmish-flavored; intended for AI sides."
    notes: ""
  - name: ENABLE_SCORING
    id: 313
    internal_name: "ENABLE_SCORING"
    ui_name: "Player_/Score/Turn on scoring."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doEnableScoring turns on tracking of kills/units destroyed for the score screen.
    source: "ScriptActions.cpp:2893"
    dispatch: "ScriptActions.cpp:6954"
    gotchas: []
    notes: ""
  - name: DISABLE_SCORING
    id: 314
    internal_name: "DISABLE_SCORING"
    ui_name: "Player_/Score/Turn off scoring."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDisableScoring turns off tracking.
    source: "ScriptActions.cpp:2893"
    dispatch: "ScriptActions.cpp:6957"
    gotchas: []
    notes: ""
  - name: SOUND_SET_VOLUME
    id: 315
    internal_name: "SOUND_SET_VOLUME"
    ui_name: "Multimedia_/ Set the current sound volume."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doSoundSetVolume sets the sound channel volume in 0-100 percent.
    source: "ScriptActions.cpp:4036"
    dispatch: "ScriptActions.cpp:7172"
    gotchas: []
    notes: ""
  - name: SPEECH_SET_VOLUME
    id: 316
    internal_name: "SPEECH_SET_VOLUME"
    ui_name: "Multimedia_/ Set the current speech volume."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doSpeechSetVolume sets the speech channel volume in 0-100 percent.
    source: "ScriptActions.cpp:4036"
    dispatch: "ScriptActions.cpp:7176"
    gotchas: []
    notes: ""
  - name: DISABLE_BORDER_SHROUD
    id: 317
    internal_name: "DISABLE_BORDER_SHROUD"
    ui_name: "Map_/Shroud or Reveal/Border Shroud is turned off."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doDisableBorderShroud removes the off-map shroud border (used in cinematics with oversized terrain).
    source: "ScriptActions.cpp:3291"
    dispatch: "ScriptActions.cpp:7039"
    gotchas: []
    notes: ""
  - name: ENABLE_BORDER_SHROUD
    id: 318
    internal_name: "ENABLE_BORDER_SHROUD"
    ui_name: "Map_/Shroud or Reveal/Border Shroud is turned on."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doEnableBorderShroud restores the off-map shroud border (the default).
    source: "ScriptActions.cpp:3291"
    dispatch: "ScriptActions.cpp:7042"
    gotchas: []
    notes: ""
  - name: OBJECT_ALLOW_BONUSES
    id: 319
    internal_name: "OBJECT_ALLOW_BONUSES"
    ui_name: "Map_/ Adjust Object Bonuses based on difficulty."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doEnableOrDisableObjectDifficultyBonuses toggles whether difficulty-based bonuses are applied to AI units.
    source: "ScriptActions.cpp:6501"
    dispatch: "ScriptActions.cpp:7673"
    gotchas: []
    notes: ""
  - name: SOUND_REMOVE_ALL_DISABLED
    id: 320
    internal_name: "SOUND_REMOVE_ALL_DISABLED"
    ui_name: "Multimedia_/ Sound Events -- remove all disabled."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSoundRemoveAllDisabled drops every disabled sound from the active sound channels.
    source: "ScriptActions.cpp:5218"
    dispatch: "ScriptActions.cpp:7439"
    gotchas: []
    notes: ""
  - name: SOUND_REMOVE_TYPE
    id: 321
    internal_name: "SOUND_REMOVE_TYPE"
    ui_name: "Multimedia_/ Sound Events -- remove type."
    untested_label: false
    obsolete: false
    params:
      - SOUND
    behavior: |
      doSoundRemoveType drops one disabled sound type from the active sound channels.
    source: "ScriptActions.cpp:5224"
    dispatch: "ScriptActions.cpp:7443"
    gotchas: []
    notes: ""
  - name: TEAM_GUARD_IN_TUNNEL_NETWORK
    id: 322
    internal_name: "TEAM_GUARD_IN_TUNNEL_NETWORK"
    ui_name: "Team_/ Set to guard - from inside tunnel network."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamGuardInTunnelNetwork has the team enter the nearest tunnel network and guard from inside.
    source: "ScriptActions.cpp:6396"
    dispatch: "ScriptActions.cpp:7677"
    gotchas: []
    notes: ""
  - name: QUICKVICTORY
    id: 323
    internal_name: "QUICKVICTORY"
    ui_name: "User_/ Announce quick win"
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doQuickVictory ends the map in victory immediately without the usual victory screen flow.
    source: "ScriptActions.cpp:188"
    dispatch: "ScriptActions.cpp:6704"
    gotchas: []
    notes: ""
  - name: SET_INFANTRY_LIGHTING_OVERRIDE
    id: 324
    internal_name: "SET_INFANTRY_LIGHTING_OVERRIDE"
    ui_name: "Map_/Environment/Infantry Lighting - Set."
    untested_label: false
    obsolete: false
    params:
      - REAL
    behavior: |
      doSetInfantryLightingOverride sets a global multiplier for infantry diffuse lighting (used in close-up cinematics).
    source: "ScriptActions.cpp:201"
    dispatch: "ScriptActions.cpp:6698"
    gotchas: []
    notes: ""
  - name: RESET_INFANTRY_LIGHTING_OVERRIDE
    id: 325
    internal_name: "RESET_INFANTRY_LIGHTING_OVERRIDE"
    ui_name: "Map_/Environment/Infantry Lighting - Reset."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doSetInfantryLightingOverride(-1.0f) reverts to GameData.ini defaults.
    source: "ScriptActions.cpp:201"
    dispatch: "ScriptActions.cpp:6701"
    gotchas: []
    notes: ""
  - name: TEAM_DELETE_LIVING
    id: 326
    internal_name: "TEAM_DELETE_LIVING"
    ui_name: "Team_/Damage or Remove/Delete a team, but ignore dead guys."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamDeleteLiving removes only living members of the team (preserves death events for dead members).
    source: "ScriptActions.cpp:2416"
    dispatch: "ScriptActions.cpp:6857"
    gotchas: []
    notes: ""
  - name: RESIZE_VIEW_GUARDBAND
    id: 327
    internal_name: "RESIZE_VIEW_GUARDBAND"
    ui_name: "Map_/ Resize view guardband."
    untested_label: false
    obsolete: false
    params:
      - REAL
      - REAL
    behavior: |
      doResizeViewGuardband enlarges the off-screen 'still onscreen for big objects' margin in world units.
    source: "ScriptActions.cpp:6480"
    dispatch: "ScriptActions.cpp:7681"
    gotchas: []
    notes: ""
  - name: DELETE_ALL_UNMANNED
    id: 328
    internal_name: "DELETE_ALL_UNMANNED"
    ui_name: "Scripting_/ Delete all unmanned (sniped) vehicles."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      deleteAllUnmanned removes every unmanned (sniped) vehicle on the map.
    source: "ScriptActions.cpp:6490"
    dispatch: "ScriptActions.cpp:7685"
    gotchas: []
    notes: ""
  - name: CHOOSE_VICTIM_ALWAYS_USES_NORMAL
    id: 329
    internal_name: "CHOOSE_VICTIM_ALWAYS_USES_NORMAL"
    ui_name: "Map_/ Force ChooseVictim to ignore game difficulty and always use Normal setting."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doChooseVictimAlwaysUsesNormal forces ChooseVictim AI logic to ignore the difficulty setting and always behave as Normal.
    source: "ScriptActions.cpp:6515"
    dispatch: "ScriptActions.cpp:7689"
    gotchas: []
    notes: ""
  - name: CAMERA_ENABLE_SLAVE_MODE
    id: 330
    internal_name: "CAMERA_ENABLE_SLAVE_MODE"
    ui_name: "Camera_/Enable 3DSMax Camera Animation Playback mode."
    untested_label: false
    obsolete: false
    params:
      - TEXT_STRING
      - TEXT_STRING
    behavior: |
      doC3CameraEnableSlaveMode plays back a 3DSMax-authored camera animation matching the given thing/bone names.
    source: "ScriptActions.cpp:6209"
    dispatch: "ScriptActions.cpp:7588"
    gotchas:
      - "Used in cinematic-grade scripted scenes only."
    notes: ""
  - name: CAMERA_DISABLE_SLAVE_MODE
    id: 331
    internal_name: "CAMERA_DISABLE_SLAVE_MODE"
    ui_name: "Camera_/Disable 3DSMax Camera Animation Playback mode."
    untested_label: false
    obsolete: false
    params: []
    behavior: |
      doC3CameraDisableSlaveMode releases the 3DSMax camera playback.
    source: "ScriptActions.cpp:6219"
    dispatch: "ScriptActions.cpp:7597"
    gotchas: []
    notes: ""
  - name: CAMERA_ADD_SHAKER_AT
    id: 332
    internal_name: "CAMERA_ADD_SHAKER_AT"
    ui_name: "Camera_/Add Camera Shaker Effect at."
    untested_label: false
    obsolete: false
    params:
      - WAYPOINT
      - REAL
      - REAL
      - REAL
    behavior: |
      doC3CameraShake produces a localized camera shake centered at a waypoint with amplitude, duration, and radius parameters.
    source: "ScriptActions.cpp:6227"
    dispatch: "ScriptActions.cpp:7602"
    gotchas: []
    notes: ""
  - name: SET_TRAIN_HELD
    id: 333
    internal_name: "SET_TRAIN_HELD"
    ui_name: "Unit/ Set a train to stay at a station. TRUE = stay. FALSE = go-ahead."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - BOOLEAN
    behavior: |
      doNamedSetTrainHeld pins/unpins a train at its current station (TRUE = stay, FALSE = depart).
    source: "ScriptActions.cpp:6523"
    dispatch: "ScriptActions.cpp:7693"
    gotchas: []
    notes: ""
  - name: NAMED_SET_EVAC_LEFT_OR_RIGHT
    id: 334
    internal_name: "NAMED_SET_EVAC_LEFT_OR_RIGHT"
    ui_name: "Unit/ Set which side of a container (likely a train) you want the riders to exit on."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - LEFT_OR_RIGHT
    behavior: |
      doNamedSetEvacSide sets which side (LEFT or RIGHT) garrisoned riders exit from the named container.
    source: "ScriptActions.cpp:1625"
    dispatch: "ScriptActions.cpp:6785"
    gotchas: []
    notes: ""
  - name: ENABLE_OBJECT_SOUND
    id: 335
    internal_name: "ENABLE_OBJECT_SOUND"
    ui_name: "Multimedia_/Sound Effect/Enable object's ambient sound"
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doEnableObjectSound(name, true) enables/triggers the object's ambient (or one-shot 'ambient') sound.
    source: "ScriptActions.cpp:376"
    dispatch: "ScriptActions.cpp:7697"
    gotchas: []
    notes: ""
  - name: DISABLE_OBJECT_SOUND
    id: 336
    internal_name: "DISABLE_OBJECT_SOUND"
    ui_name: "Multimedia_/Sound Effect/Disable object's ambient sound"
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doEnableObjectSound(name, false) disables or kills the object's ambient sound.
    source: "ScriptActions.cpp:376"
    dispatch: "ScriptActions.cpp:7701"
    gotchas: []
    notes: ""
  - name: NAMED_USE_COMMANDBUTTON_ABILITY_USING_WAYPOINT_PATH
    id: 337
    internal_name: "NAMED_USE_COMMANDBUTTON_ABILITY_USING_WAYPOINT_PATH"
    ui_name: "Unit_/ Use commandbutton ability using a waypoint path."
    untested_label: false
    obsolete: false
    params:
      - UNIT
      - COMMANDBUTTON_ABILITY
      - WAYPOINT_PATH
    behavior: |
      doNamedUseCommandButtonAbilityUsingWaypointPath fires a named unit's command button (e.g. Particle Cannon, A10) along a waypoint path.
    source: "ScriptActions.cpp:4423"
    dispatch: "ScriptActions.cpp:7323"
    gotchas: []
    notes: ""
  - name: NAMED_SET_UNMANNED_STATUS
    id: 338
    internal_name: "NAMED_SET_UNMANNED_STATUS"
    ui_name: "Unit_/Status/Make unmanned."
    untested_label: false
    obsolete: false
    params:
      - UNIT
    behavior: |
      doNamedSetUnmanned changes the named unit's manned/unmanned bit (snipeable vehicle becomes unmanned, etc.).
    source: "ScriptActions.cpp:3675"
    dispatch: "ScriptActions.cpp:6988"
    gotchas: []
    notes: ""
  - name: TEAM_SET_UNMANNED_STATUS
    id: 339
    internal_name: "TEAM_SET_UNMANNED_STATUS"
    ui_name: "Team_/Status/Make unmanned."
    untested_label: false
    obsolete: false
    params:
      - TEAM
    behavior: |
      doTeamSetUnmanned does the same for every team member.
    source: "ScriptActions.cpp:3690"
    dispatch: "ScriptActions.cpp:6991"
    gotchas: []
    notes: ""
  - name: NAMED_SET_BOOBYTRAPPED
    id: 340
    internal_name: "NAMED_SET_BOOBYTRAPPED"
    ui_name: "Unit_/Status/Add boobytrap."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
      - UNIT
    behavior: |
      doNamedSetBoobytrapped attaches a boobytrap of the given OBJECT_TYPE to the named unit.
    source: "ScriptActions.cpp:3718"
    dispatch: "ScriptActions.cpp:6994"
    gotchas: []
    notes: ""
  - name: TEAM_SET_BOOBYTRAPPED
    id: 341
    internal_name: "TEAM_SET_BOOBYTRAPPED"
    ui_name: "Team_/Status/Add boobytrap."
    untested_label: false
    obsolete: false
    params:
      - OBJECT_TYPE
      - TEAM
    behavior: |
      doTeamSetBoobytrapped attaches the boobytrap to every team member.
    source: "ScriptActions.cpp:3750"
    dispatch: "ScriptActions.cpp:6997"
    gotchas: []
    notes: ""
  - name: SHOW_WEATHER
    id: 342
    internal_name: "SHOW_WEATHER"
    ui_name: "Map/Environment/Show Weather."
    untested_label: false
    obsolete: false
    params:
      - BOOLEAN
    behavior: |
      doShowWeather toggles the map's defined weather effects on/off.
    source: "ScriptActions.cpp:3893"
    dispatch: "ScriptActions.cpp:7099"
    gotchas: []
    notes: ""
  - name: AI_PLAYER_BUILD_TYPE_NEAREST_TEAM
    id: 343
    internal_name: "AI_PLAYER_BUILD_TYPE_NEAREST_TEAM"
    ui_name: "Player_/AI/AI player build nearest specified team."
    untested_label: false
    obsolete: false
    params:
      - SIDE
      - OBJECT_TYPE
      - TEAM
    behavior: |
      doBuildObjectNearestTeam tells the AI side to build the given OBJECT_TYPE near the indicated team (typically a defensive structure near a base).
    source: "ScriptActions.cpp:1117"
    dispatch: "ScriptActions.cpp:6599"
    gotchas: []
    notes: ""
