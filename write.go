package scbedit

import "fmt"

// Bytes serializes the file back to a byte slice. For unmodified files this
// is byte-identical to the input.
func (f *File) Bytes() ([]byte, error) {
	w := newWriter()
	w.writeRaw([]byte(magic))
	if err := writeSymbolTable(w, f.Symbols); err != nil {
		return nil, err
	}
	for i, c := range f.Chunks {
		if err := writeChunk(w, c, f.Symbols); err != nil {
			return nil, fmt.Errorf("chunk[%d] %q: %w", i, c.Label, err)
		}
	}
	return w.bytes(), nil
}

func writeSymbolTable(w *writer, st *SymbolTable) error {
	w.i32(int32(len(st.entries)))
	for _, e := range st.entries {
		if len(e.Name) > 255 {
			return fmt.Errorf("symbol name %q too long (%d bytes; max 255)", e.Name, len(e.Name))
		}
		w.u8(uint8(len(e.Name)))
		w.writeRaw([]byte(e.Name))
		w.u32(e.ID)
	}
	return nil
}

func writeChunk(w *writer, c *Chunk, syms *SymbolTable) error {
	id, ok := syms.IDOf(c.Label)
	if !ok {
		return fmt.Errorf("chunk label %q not in symbol table", c.Label)
	}
	body, err := encodeChunkBody(c, syms)
	if err != nil {
		return err
	}
	w.u32(id)
	w.u16(c.Version)
	w.i32(int32(len(body)))
	w.writeRaw(body)
	return nil
}

func encodeChunkBody(c *Chunk, syms *SymbolTable) ([]byte, error) {
	bw := newWriter()
	switch b := c.Body.(type) {
	case *RawBody:
		bw.writeRaw(b.Data)
	case *NestedBody:
		for i, child := range b.Children {
			if err := writeChunk(bw, child, syms); err != nil {
				return nil, fmt.Errorf("child[%d] %q: %w", i, child.Label, err)
			}
		}
	case *TeamsBody:
		for i, t := range b.Teams {
			if err := writeDict(bw, t, syms); err != nil {
				return nil, fmt.Errorf("team[%d]: %w", i, err)
			}
		}
	case *ScriptsPlayersBody:
		if c.Version >= 2 {
			if b.ReadDicts {
				bw.i32(1)
			} else {
				bw.i32(0)
			}
		} else if b.ReadDicts {
			return nil, fmt.Errorf("ScriptsPlayersBody.ReadDicts=true unsupported for chunk version %d", c.Version)
		}
		bw.i32(int32(len(b.Players)))
		for i, p := range b.Players {
			if err := bw.asciiString(p.Name); err != nil {
				return nil, fmt.Errorf("player[%d] name: %w", i, err)
			}
			if b.ReadDicts {
				if p.Dict == nil {
					return nil, fmt.Errorf("player[%d]: ReadDicts=true but Dict==nil", i)
				}
				if err := writeDict(bw, p.Dict, syms); err != nil {
					return nil, fmt.Errorf("player[%d] dict: %w", i, err)
				}
			}
		}
	case *ScriptBody:
		if err := bw.asciiString(b.Name); err != nil {
			return nil, err
		}
		if err := bw.asciiString(b.Comment); err != nil {
			return nil, err
		}
		if err := bw.asciiString(b.ConditionComment); err != nil {
			return nil, err
		}
		if err := bw.asciiString(b.ActionComment); err != nil {
			return nil, err
		}
		bw.bool8(b.Active)
		bw.bool8(b.OneShot)
		bw.bool8(b.Easy)
		bw.bool8(b.Normal)
		bw.bool8(b.Hard)
		bw.bool8(b.Subroutine)
		if c.Version >= 2 {
			bw.i32(b.DelaySeconds)
		}
		for i, child := range b.Children {
			if err := writeChunk(bw, child, syms); err != nil {
				return nil, fmt.Errorf("child[%d] %q: %w", i, child.Label, err)
			}
		}
	case *ScriptGroupBody:
		if err := bw.asciiString(b.Name); err != nil {
			return nil, err
		}
		bw.bool8(b.Active)
		if c.Version >= 2 {
			bw.bool8(b.Subroutine)
		}
		for i, child := range b.Children {
			if err := writeChunk(bw, child, syms); err != nil {
				return nil, fmt.Errorf("child[%d] %q: %w", i, child.Label, err)
			}
		}
	case *ConditionBody:
		if err := writeConditionLike(bw, b.Type, b.NameSymID, b.Params); err != nil {
			return nil, err
		}
	case *ScriptActionBody:
		if err := writeConditionLike(bw, b.Type, b.NameSymID, b.Params); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("scbedit: unknown body type %T for chunk %q", c.Body, c.Label)
	}
	return bw.bytes(), nil
}

func writeConditionLike(bw *writer, typ int32, nameSymID uint32, params []Parameter) error {
	bw.i32(typ)
	bw.u32((nameSymID << 8) | uint32(nameKeyTypeByte))
	bw.i32(int32(len(params)))
	for i, p := range params {
		if err := writeParameter(bw, p); err != nil {
			return fmt.Errorf("param[%d]: %w", i, err)
		}
	}
	return nil
}

func writeParameter(bw *writer, p Parameter) error {
	bw.i32(p.Type)
	if p.Type == Coord3DParamType {
		bw.f32(p.X)
		bw.f32(p.Y)
		bw.f32(p.Z)
		return nil
	}
	bw.i32(p.Int)
	bw.f32(p.Real)
	return bw.asciiString(p.String)
}

func writeDict(bw *writer, d *Dict, syms *SymbolTable) error {
	if len(d.Pairs) > 0xFFFF {
		return fmt.Errorf("dict has %d pairs (max 65535)", len(d.Pairs))
	}
	bw.u16(uint16(len(d.Pairs)))
	for i, p := range d.Pairs {
		if err := writeDictPair(bw, p, syms); err != nil {
			return fmt.Errorf("pair[%d] %q: %w", i, p.Key, err)
		}
	}
	return nil
}

func writeDictPair(bw *writer, p *DictPair, syms *SymbolTable) error {
	sid, ok := syms.IDOf(p.Key)
	if !ok {
		return fmt.Errorf("dict pair key %q not in symbol table", p.Key)
	}
	bw.u32((sid << 8) | uint32(p.Type))
	switch p.Type {
	case DictBool:
		bw.bool8(p.BoolVal)
	case DictInt:
		bw.i32(p.IntVal)
	case DictReal:
		bw.f32(p.RealVal)
	case DictAsciiString:
		return bw.asciiString(p.StrVal)
	case DictUnicodeString:
		return bw.unicodeString(p.WStrVal)
	default:
		return fmt.Errorf("unknown dict pair type %d", p.Type)
	}
	return nil
}
