package scbedit

import "fmt"

// FindChunk returns the first top-level chunk with the given label, or nil.
func (f *File) FindChunk(label string) *Chunk {
	for _, c := range f.Chunks {
		if c.Label == label {
			return c
		}
	}
	return nil
}

// FindAllChunks returns all top-level chunks with the given label.
func (f *File) FindAllChunks(label string) []*Chunk {
	var out []*Chunk
	for _, c := range f.Chunks {
		if c.Label == label {
			out = append(out, c)
		}
	}
	return out
}

// Teams returns the body of the first ScriptTeams chunk, or nil.
func (f *File) Teams() *TeamsBody {
	c := f.FindChunk("ScriptTeams")
	if c == nil {
		return nil
	}
	b, _ := c.Body.(*TeamsBody)
	return b
}

// Players returns the body of the first ScriptsPlayers chunk, or nil.
func (f *File) Players() *ScriptsPlayersBody {
	c := f.FindChunk("ScriptsPlayers")
	if c == nil {
		return nil
	}
	b, _ := c.Body.(*ScriptsPlayersBody)
	return b
}

// PlayerScriptsList returns the body of the first PlayerScriptsList chunk.
// Each child ScriptList in this body corresponds (positionally) to a player
// in the Players() body.
func (f *File) PlayerScriptsList() *NestedBody {
	c := f.FindChunk("PlayerScriptsList")
	if c == nil {
		return nil
	}
	b, _ := c.Body.(*NestedBody)
	return b
}

// PlayerScriptListByName looks up the ScriptList chunk whose positional index
// matches the player name in the ScriptsPlayers chunk. Returns nil if either
// is missing or the index is out of range.
func (f *File) PlayerScriptListByName(playerName string) *Chunk {
	players := f.Players()
	psl := f.PlayerScriptsList()
	if players == nil || psl == nil {
		return nil
	}
	for i, p := range players.Players {
		if p.Name == playerName {
			if i < len(psl.Children) {
				return psl.Children[i]
			}
			return nil
		}
	}
	return nil
}

// FindTeam returns the team whose teamName key equals name, or nil.
func (b *TeamsBody) FindTeam(name string) *Dict {
	for _, d := range b.Teams {
		if v := d.GetString("teamName"); v == name {
			return d
		}
	}
	return nil
}

// AddTeam appends a new team dict with teamName=name. The dict starts empty
// apart from the teamName entry; callers are expected to fill in the rest of
// the schema (teamOwner, teamUnitType1, teamProductionCondition, etc.).
func (b *TeamsBody) AddTeam(name string) *Dict {
	d := &Dict{}
	d.SetString("teamName", name)
	b.Teams = append(b.Teams, d)
	return d
}

// Get returns the pair for key, or nil.
func (d *Dict) Get(key string) *DictPair {
	for _, p := range d.Pairs {
		if p.Key == key {
			return p
		}
	}
	return nil
}

// upsert returns the existing pair for key (after enforcing the requested
// type) or appends a new pair with that type.
func (d *Dict) upsert(key string, typ uint8) *DictPair {
	if p := d.Get(key); p != nil {
		p.Type = typ
		return p
	}
	p := &DictPair{Key: key, Type: typ}
	d.Pairs = append(d.Pairs, p)
	return p
}

// SetBool sets (or creates) a bool pair.
func (d *Dict) SetBool(key string, v bool) { d.upsert(key, DictBool).BoolVal = v }

// SetInt sets (or creates) an int32 pair.
func (d *Dict) SetInt(key string, v int32) { d.upsert(key, DictInt).IntVal = v }

// SetReal sets (or creates) a float32 pair.
func (d *Dict) SetReal(key string, v float32) { d.upsert(key, DictReal).RealVal = v }

// SetString sets (or creates) an ASCIISTRING pair.
func (d *Dict) SetString(key, v string) { d.upsert(key, DictAsciiString).StrVal = v }

// SetWString sets (or creates) a UNICODESTRING pair.
func (d *Dict) SetWString(key, v string) { d.upsert(key, DictUnicodeString).WStrVal = v }

// GetString returns the ASCIISTRING value, or "" if missing or wrong type.
func (d *Dict) GetString(key string) string {
	p := d.Get(key)
	if p == nil || p.Type != DictAsciiString {
		return ""
	}
	return p.StrVal
}

// GetInt returns the int value, or 0 if missing or wrong type.
func (d *Dict) GetInt(key string) int32 {
	p := d.Get(key)
	if p == nil || p.Type != DictInt {
		return 0
	}
	return p.IntVal
}

// GetBool returns the bool value, or false if missing or wrong type.
func (d *Dict) GetBool(key string) bool {
	p := d.Get(key)
	if p == nil || p.Type != DictBool {
		return false
	}
	return p.BoolVal
}

// GetReal returns the real value, or 0 if missing or wrong type.
func (d *Dict) GetReal(key string) float32 {
	p := d.Get(key)
	if p == nil || p.Type != DictReal {
		return 0
	}
	return p.RealVal
}

// Remove deletes the pair for key, if present.
func (d *Dict) Remove(key string) {
	out := d.Pairs[:0]
	for _, p := range d.Pairs {
		if p.Key != key {
			out = append(out, p)
		}
	}
	d.Pairs = out
}

// FindScript walks a NestedBody (typically a ScriptList) looking for a Script
// chunk with the given name, descending into ScriptGroup children.
func (b *NestedBody) FindScript(name string) *Chunk {
	for _, c := range b.Children {
		switch body := c.Body.(type) {
		case *ScriptBody:
			if body.Name == name {
				return c
			}
		case *ScriptGroupBody:
			inner := &NestedBody{Children: body.Children}
			if found := inner.FindScript(name); found != nil {
				return found
			}
		}
	}
	return nil
}

// FindScriptGroup returns the first ScriptGroup child whose name matches.
func (b *NestedBody) FindScriptGroup(name string) *Chunk {
	for _, c := range b.Children {
		if g, ok := c.Body.(*ScriptGroupBody); ok && g.Name == name {
			return c
		}
	}
	return nil
}

// AppendChunk adds c to the end of the nested body.
func (b *NestedBody) AppendChunk(c *Chunk) { b.Children = append(b.Children, c) }

// NewScript builds a new Script chunk with the given name. The returned chunk
// is at the latest known version (2) so DelaySeconds is supported.
func NewScript(name string) *Chunk {
	return &Chunk{
		Label:   "Script",
		Version: 2,
		Body: &ScriptBody{
			Name:   name,
			Active: true,
			Easy:   true,
			Normal: true,
			Hard:   true,
		},
	}
}

// NewScriptGroup builds a new ScriptGroup chunk at the latest known version.
func NewScriptGroup(name string) *Chunk {
	return &Chunk{
		Label:   "ScriptGroup",
		Version: 2,
		Body: &ScriptGroupBody{
			Name:   name,
			Active: true,
		},
	}
}

// AddOrCondition appends a fresh OrCondition chunk to the script and returns
// its body so conditions can be added.
func (s *ScriptBody) AddOrCondition() *NestedBody {
	body := &NestedBody{}
	s.Children = append(s.Children, &Chunk{
		Label:   "OrCondition",
		Version: 1,
		Body:    body,
	})
	return body
}

// AddAction appends a ScriptAction chunk for the given primitive name.
// conditionType is the engine enum value (ScriptAction::ScriptActionType).
// Pass 0 if you do not have it; the engine rebinds by internal name on read.
func (s *ScriptBody) AddAction(syms *SymbolTable, conditionType int32, name string, params ...Parameter) *Chunk {
	c := newConditionLikeChunk("ScriptAction", syms, conditionType, name, params)
	s.Children = append(s.Children, c)
	return c
}

// AddActionFalse appends a ScriptActionFalse chunk (the script's "else" branch).
func (s *ScriptBody) AddActionFalse(syms *SymbolTable, conditionType int32, name string, params ...Parameter) *Chunk {
	c := newConditionLikeChunk("ScriptActionFalse", syms, conditionType, name, params)
	s.Children = append(s.Children, c)
	return c
}

// AddCondition appends a Condition chunk to an OrCondition body.
// conditionType is the engine enum value (Condition::ConditionType). Pass 0
// if unknown; the engine rebinds by internal name on read.
func (or *NestedBody) AddCondition(syms *SymbolTable, conditionType int32, name string, params ...Parameter) *Chunk {
	c := &Chunk{
		Label:   "Condition",
		Version: 4,
		Body: &ConditionBody{
			Type:      conditionType,
			NameSymID: syms.EnsureSymbol(name),
			Params:    append([]Parameter(nil), params...),
		},
	}
	or.Children = append(or.Children, c)
	return c
}

func newConditionLikeChunk(label string, syms *SymbolTable, typ int32, name string, params []Parameter) *Chunk {
	body := &ScriptActionBody{
		Type:      typ,
		NameSymID: syms.EnsureSymbol(name),
		Params:    append([]Parameter(nil), params...),
	}
	return &Chunk{Label: label, Version: 2, Body: body}
}

// StringParam builds a Parameter with the given paramType (engine enum) and
// string value. Use this for SCRIPT, TEAM, OBJECT_TYPE, FACTION_NAME, etc.
func StringParam(paramType int32, value string) Parameter {
	return Parameter{Type: paramType, String: value}
}

// IntParam builds a Parameter holding an int (BOOLEAN, COMPARISON, etc.).
func IntParam(paramType int32, value int32) Parameter {
	return Parameter{Type: paramType, Int: value}
}

// RealParam builds a Parameter holding a real (REAL, ANGLE, PERCENT).
func RealParam(paramType int32, value float32) Parameter {
	return Parameter{Type: paramType, Real: value}
}

// Coord3DParam builds a COORD3D parameter.
func Coord3DParam(x, y, z float32) Parameter {
	return Parameter{Type: Coord3DParamType, X: x, Y: y, Z: z}
}

// SideFactionParam pairs the SIDE parameter type with a string. Convenience
// shortcut for SKIRMISH_PLAYER_FACTION-style conditions whose first parameter
// is "<This Player's Enemy>" or a literal player slot name.
func SideFactionParam(side string) Parameter {
	return Parameter{Type: 11 /* SIDE */, String: side}
}

// EnsureChunkSymbol guarantees the file's symbol table contains every symbol
// the file needs to serialize. It walks the chunk tree and registers any
// labels or referenced names that aren't already in the table. Newly-added
// symbols are appended to preserve original ordering and IDs.
func (f *File) EnsureSymbols() {
	walkSymbols(f.Symbols, f.Chunks)
}

func walkSymbols(syms *SymbolTable, chunks []*Chunk) {
	for _, c := range chunks {
		syms.EnsureSymbol(c.Label)
		switch b := c.Body.(type) {
		case *NestedBody:
			walkSymbols(syms, b.Children)
		case *TeamsBody:
			for _, d := range b.Teams {
				for _, p := range d.Pairs {
					syms.EnsureSymbol(p.Key)
				}
			}
		case *ScriptsPlayersBody:
			for _, p := range b.Players {
				if p.Dict != nil {
					for _, dp := range p.Dict.Pairs {
						syms.EnsureSymbol(dp.Key)
					}
				}
			}
		case *ScriptBody:
			walkSymbols(syms, b.Children)
		case *ScriptGroupBody:
			walkSymbols(syms, b.Children)
		case *ConditionBody:
			// NameSymID already in table by construction; nothing to do.
		case *ScriptActionBody:
			// Same.
		case *RawBody:
			// Nothing to walk.
		default:
			panic(fmt.Sprintf("walkSymbols: unhandled body type %T", c.Body))
		}
	}
}
