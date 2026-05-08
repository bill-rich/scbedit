package scbedit

import "fmt"

const magic = "CkMp"

// Parse decodes a .scb byte slice into a *File. The returned File can be
// inspected, mutated, and serialized via (*File).Bytes.
func Parse(data []byte) (*File, error) {
	r := newReader(data)
	hdr, err := r.read(4)
	if err != nil {
		return nil, err
	}
	if string(hdr) != magic {
		return nil, fmt.Errorf("scbedit: bad magic %q (expected %q; if this is a .map straight from a .big it is probably RefPack-compressed)", hdr, magic)
	}
	syms, err := readSymbolTable(r)
	if err != nil {
		return nil, fmt.Errorf("scbedit: reading symbol table: %w", err)
	}
	chunks, err := parseChunks(r, syms)
	if err != nil {
		return nil, fmt.Errorf("scbedit: reading chunks: %w", err)
	}
	if r.remaining() != 0 {
		return nil, fmt.Errorf("scbedit: %d trailing bytes after last chunk", r.remaining())
	}
	return &File{Symbols: syms, Chunks: chunks}, nil
}

func readSymbolTable(r *reader) (*SymbolTable, error) {
	count, err := r.i32()
	if err != nil {
		return nil, err
	}
	if count < 0 {
		return nil, fmt.Errorf("negative symbol count %d", count)
	}
	st := NewSymbolTable()
	for i := int32(0); i < count; i++ {
		nlen, err := r.u8()
		if err != nil {
			return nil, fmt.Errorf("symbol[%d] name length: %w", i, err)
		}
		nameBytes, err := r.read(int(nlen))
		if err != nil {
			return nil, fmt.Errorf("symbol[%d] name: %w", i, err)
		}
		id, err := r.u32()
		if err != nil {
			return nil, fmt.Errorf("symbol[%d] id: %w", i, err)
		}
		if err := st.Add(string(nameBytes), id); err != nil {
			return nil, fmt.Errorf("symbol[%d]: %w", i, err)
		}
	}
	return st, nil
}

func parseChunks(r *reader, syms *SymbolTable) ([]*Chunk, error) {
	var out []*Chunk
	for r.remaining() >= 10 {
		c, err := parseChunk(r, syms)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func parseChunk(r *reader, syms *SymbolTable) (*Chunk, error) {
	id, err := r.u32()
	if err != nil {
		return nil, err
	}
	version, err := r.u16()
	if err != nil {
		return nil, err
	}
	size, err := r.i32()
	if err != nil {
		return nil, err
	}
	if size < 0 || size > int32(r.remaining()) {
		return nil, fmt.Errorf("chunk id %d at offset claims %d bytes, only %d available", id, size, r.remaining())
	}
	bodyBytes, err := r.read(int(size))
	if err != nil {
		return nil, err
	}
	label, ok := syms.NameOf(id)
	if !ok {
		return nil, fmt.Errorf("unknown chunk id %d", id)
	}
	body, err := decodeChunkBody(label, version, bodyBytes, syms)
	if err != nil {
		return nil, fmt.Errorf("chunk %q: %w", label, err)
	}
	return &Chunk{Label: label, Version: version, Body: body}, nil
}

// decodeChunkBody dispatches by chunk label. Unknown chunks become *RawBody.
func decodeChunkBody(label string, version uint16, body []byte, syms *SymbolTable) (ChunkBody, error) {
	switch label {
	case "ScriptTeams":
		return decodeTeams(body, syms)
	case "ScriptsPlayers":
		return decodeScriptsPlayers(version, body, syms)
	case "Script":
		return decodeScript(version, body, syms)
	case "ScriptGroup":
		return decodeScriptGroup(version, body, syms)
	case "OrCondition", "PlayerScriptsList", "ScriptList":
		return decodeNested(body, syms)
	case "Condition":
		b, err := decodeConditionLike(body)
		if err != nil {
			return nil, err
		}
		return &ConditionBody{Type: b.Type, NameSymID: b.NameSymID, Params: b.Params}, nil
	case "ScriptAction", "ScriptActionFalse":
		b, err := decodeConditionLike(body)
		if err != nil {
			return nil, err
		}
		return &ScriptActionBody{Type: b.Type, NameSymID: b.NameSymID, Params: b.Params}, nil
	default:
		raw := make([]byte, len(body))
		copy(raw, body)
		return &RawBody{Data: raw}, nil
	}
}

// decodeNested parses the entire body as a flat sequence of chunks.
func decodeNested(body []byte, syms *SymbolTable) (*NestedBody, error) {
	if len(body) == 0 {
		return &NestedBody{}, nil
	}
	r := newReader(body)
	children, err := parseChunks(r, syms)
	if err != nil {
		return nil, err
	}
	if r.remaining() != 0 {
		return nil, fmt.Errorf("nested body has %d trailing bytes", r.remaining())
	}
	return &NestedBody{Children: children}, nil
}

func decodeTeams(body []byte, syms *SymbolTable) (*TeamsBody, error) {
	r := newReader(body)
	var teams []*Dict
	for r.remaining() > 0 {
		d, err := readDict(r, syms)
		if err != nil {
			return nil, fmt.Errorf("team[%d]: %w", len(teams), err)
		}
		teams = append(teams, d)
	}
	return &TeamsBody{Teams: teams}, nil
}

func decodeScriptsPlayers(version uint16, body []byte, syms *SymbolTable) (*ScriptsPlayersBody, error) {
	r := newReader(body)
	out := &ScriptsPlayersBody{}
	if version >= 2 {
		flag, err := r.i32()
		if err != nil {
			return nil, err
		}
		out.ReadDicts = flag != 0
	}
	num, err := r.i32()
	if err != nil {
		return nil, err
	}
	if num < 0 {
		return nil, fmt.Errorf("negative player count %d", num)
	}
	for i := int32(0); i < num; i++ {
		name, err := r.asciiString()
		if err != nil {
			return nil, fmt.Errorf("player[%d] name: %w", i, err)
		}
		entry := &PlayerEntry{Name: name}
		if out.ReadDicts {
			d, err := readDict(r, syms)
			if err != nil {
				return nil, fmt.Errorf("player[%d] dict: %w", i, err)
			}
			entry.Dict = d
		}
		out.Players = append(out.Players, entry)
	}
	if r.remaining() != 0 {
		return nil, fmt.Errorf("ScriptsPlayers has %d trailing bytes", r.remaining())
	}
	return out, nil
}

func decodeScript(version uint16, body []byte, syms *SymbolTable) (*ScriptBody, error) {
	r := newReader(body)
	out := &ScriptBody{}
	var err error
	if out.Name, err = r.asciiString(); err != nil {
		return nil, fmt.Errorf("scriptName: %w", err)
	}
	if out.Comment, err = r.asciiString(); err != nil {
		return nil, fmt.Errorf("comment: %w", err)
	}
	if out.ConditionComment, err = r.asciiString(); err != nil {
		return nil, fmt.Errorf("conditionComment: %w", err)
	}
	if out.ActionComment, err = r.asciiString(); err != nil {
		return nil, fmt.Errorf("actionComment: %w", err)
	}
	if out.Active, err = r.bool8(); err != nil {
		return nil, err
	}
	if out.OneShot, err = r.bool8(); err != nil {
		return nil, err
	}
	if out.Easy, err = r.bool8(); err != nil {
		return nil, err
	}
	if out.Normal, err = r.bool8(); err != nil {
		return nil, err
	}
	if out.Hard, err = r.bool8(); err != nil {
		return nil, err
	}
	if out.Subroutine, err = r.bool8(); err != nil {
		return nil, err
	}
	if version >= 2 {
		if out.DelaySeconds, err = r.i32(); err != nil {
			return nil, fmt.Errorf("delayEvaluationSeconds: %w", err)
		}
	}
	if r.remaining() > 0 {
		out.Children, err = parseChunks(r, syms)
		if err != nil {
			return nil, err
		}
		if r.remaining() != 0 {
			return nil, fmt.Errorf("Script has %d trailing bytes after children", r.remaining())
		}
	}
	return out, nil
}

func decodeScriptGroup(version uint16, body []byte, syms *SymbolTable) (*ScriptGroupBody, error) {
	r := newReader(body)
	out := &ScriptGroupBody{}
	var err error
	if out.Name, err = r.asciiString(); err != nil {
		return nil, fmt.Errorf("groupName: %w", err)
	}
	if out.Active, err = r.bool8(); err != nil {
		return nil, err
	}
	if version >= 2 {
		if out.Subroutine, err = r.bool8(); err != nil {
			return nil, err
		}
	}
	if r.remaining() > 0 {
		out.Children, err = parseChunks(r, syms)
		if err != nil {
			return nil, err
		}
		if r.remaining() != 0 {
			return nil, fmt.Errorf("ScriptGroup has %d trailing bytes after children", r.remaining())
		}
	}
	return out, nil
}

// conditionLike is the shared layout of Condition, ScriptAction, ScriptActionFalse.
type conditionLike struct {
	Type      int32
	NameSymID uint32
	Params    []Parameter
}

func decodeConditionLike(body []byte) (*conditionLike, error) {
	r := newReader(body)
	out := &conditionLike{}
	t, err := r.i32()
	if err != nil {
		return nil, err
	}
	out.Type = t
	nk, err := r.u32()
	if err != nil {
		return nil, err
	}
	if (nk & 0xFF) != uint32(nameKeyTypeByte) {
		return nil, fmt.Errorf("unexpected nameKey low byte %#x (expected %#x)", nk&0xFF, nameKeyTypeByte)
	}
	out.NameSymID = nk >> 8
	np, err := r.i32()
	if err != nil {
		return nil, err
	}
	if np < 0 {
		return nil, fmt.Errorf("negative param count %d", np)
	}
	for i := int32(0); i < np; i++ {
		p, err := readParameter(r)
		if err != nil {
			return nil, fmt.Errorf("param[%d]: %w", i, err)
		}
		out.Params = append(out.Params, p)
	}
	if r.remaining() != 0 {
		return nil, fmt.Errorf("trailing %d bytes after params", r.remaining())
	}
	return out, nil
}

func readParameter(r *reader) (Parameter, error) {
	var p Parameter
	t, err := r.i32()
	if err != nil {
		return p, err
	}
	p.Type = t
	if t == Coord3DParamType {
		if p.X, err = r.f32(); err != nil {
			return p, err
		}
		if p.Y, err = r.f32(); err != nil {
			return p, err
		}
		if p.Z, err = r.f32(); err != nil {
			return p, err
		}
		return p, nil
	}
	if p.Int, err = r.i32(); err != nil {
		return p, err
	}
	if p.Real, err = r.f32(); err != nil {
		return p, err
	}
	if p.String, err = r.asciiString(); err != nil {
		return p, err
	}
	return p, nil
}

func readDict(r *reader, syms *SymbolTable) (*Dict, error) {
	pc, err := r.u16()
	if err != nil {
		return nil, err
	}
	d := &Dict{Pairs: make([]*DictPair, 0, pc)}
	for i := uint16(0); i < pc; i++ {
		p, err := readDictPair(r, syms)
		if err != nil {
			return nil, fmt.Errorf("pair[%d]: %w", i, err)
		}
		d.Pairs = append(d.Pairs, p)
	}
	return d, nil
}

func readDictPair(r *reader, syms *SymbolTable) (*DictPair, error) {
	keyAndType, err := r.u32()
	if err != nil {
		return nil, err
	}
	typeCode := uint8(keyAndType & 0xFF)
	sid := keyAndType >> 8
	key, ok := syms.NameOf(sid)
	if !ok {
		return nil, fmt.Errorf("unknown symbol id %d in dict key", sid)
	}
	p := &DictPair{Key: key, Type: typeCode}
	switch typeCode {
	case DictBool:
		if p.BoolVal, err = r.bool8(); err != nil {
			return nil, err
		}
	case DictInt:
		if p.IntVal, err = r.i32(); err != nil {
			return nil, err
		}
	case DictReal:
		if p.RealVal, err = r.f32(); err != nil {
			return nil, err
		}
	case DictAsciiString:
		if p.StrVal, err = r.asciiString(); err != nil {
			return nil, err
		}
	case DictUnicodeString:
		if p.WStrVal, err = r.unicodeString(); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown dict type code %d for key %q", typeCode, key)
	}
	return p, nil
}
