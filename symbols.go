package scbedit

import "fmt"

// NewSymbolTable returns an empty symbol table.
func NewSymbolTable() *SymbolTable {
	return &SymbolTable{
		nameToID: make(map[string]uint32),
		idToName: make(map[uint32]string),
	}
}

// Add appends a symbol with an explicit id. Used by the parser to mirror the
// on-disk order. Returns an error if id or name is already present.
func (s *SymbolTable) Add(name string, id uint32) error {
	if _, ok := s.nameToID[name]; ok {
		return fmt.Errorf("symbol %q already in table", name)
	}
	if _, ok := s.idToName[id]; ok {
		return fmt.Errorf("symbol id %d already in table", id)
	}
	s.entries = append(s.entries, symbolEntry{ID: id, Name: name})
	s.nameToID[name] = id
	s.idToName[id] = name
	return nil
}

// EnsureSymbol returns the id for name, allocating a new id (max+1) if the
// name isn't already in the table. Allocated symbols are appended at the end
// so previously-assigned ids never shift.
func (s *SymbolTable) EnsureSymbol(name string) uint32 {
	if id, ok := s.nameToID[name]; ok {
		return id
	}
	var maxID uint32
	for _, e := range s.entries {
		if e.ID > maxID {
			maxID = e.ID
		}
	}
	id := maxID + 1
	s.entries = append(s.entries, symbolEntry{ID: id, Name: name})
	s.nameToID[name] = id
	s.idToName[id] = name
	return id
}

// IDOf returns (id, true) if name is present.
func (s *SymbolTable) IDOf(name string) (uint32, bool) {
	id, ok := s.nameToID[name]
	return id, ok
}

// NameOf returns (name, true) if id is present.
func (s *SymbolTable) NameOf(id uint32) (string, bool) {
	name, ok := s.idToName[id]
	return name, ok
}

// Len returns the number of symbols in the table.
func (s *SymbolTable) Len() int { return len(s.entries) }

// Entries returns the symbols in their on-disk order. The slice is a copy.
func (s *SymbolTable) Entries() []struct {
	ID   uint32
	Name string
} {
	out := make([]struct {
		ID   uint32
		Name string
	}, len(s.entries))
	for i, e := range s.entries {
		out[i].ID = e.ID
		out[i].Name = e.Name
	}
	return out
}
