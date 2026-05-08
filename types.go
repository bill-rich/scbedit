package scbedit

// File is a parsed .scb (or embedded .map script chunks) file.
type File struct {
	Symbols *SymbolTable
	Chunks  []*Chunk
}

// SymbolTable preserves the original order and IDs of symbols. New symbols
// can be appended via EnsureSymbol; original IDs never change.
type SymbolTable struct {
	entries  []symbolEntry
	nameToID map[string]uint32
	idToName map[uint32]string
}

type symbolEntry struct {
	ID   uint32
	Name string
}

// Chunk is a single chunk in the file. Body is one of the *Body types below
// or *RawBody for unknown chunks.
type Chunk struct {
	Label   string
	Version uint16
	Body    ChunkBody
}

// ChunkBody is implemented by every body type. The marker method keeps the
// type set closed so round-trip serializers can switch over them safely.
type ChunkBody interface {
	chunkBody()
}

// RawBody preserves unknown chunk bodies byte-for-byte.
type RawBody struct {
	Data []byte
}

func (*RawBody) chunkBody() {}

// NestedBody is for container chunks (PlayerScriptsList, ScriptList, OrCondition)
// whose body is a flat sequence of nested chunks.
type NestedBody struct {
	Children []*Chunk
}

func (*NestedBody) chunkBody() {}

// TeamsBody is the body of a ScriptTeams chunk: a sequence of team dicts.
type TeamsBody struct {
	Teams []*Dict
}

func (*TeamsBody) chunkBody() {}

// ScriptsPlayersBody is the body of a ScriptsPlayers chunk.
//   v >= 2: int32 readDicts (0/1) + int32 numPlayers + per-player (name + dict?)
//   v <  2: int32 numPlayers + per-player name
type ScriptsPlayersBody struct {
	ReadDicts bool
	Players   []*PlayerEntry
}

func (*ScriptsPlayersBody) chunkBody() {}

// PlayerEntry is one entry inside ScriptsPlayers.
type PlayerEntry struct {
	Name string
	Dict *Dict // nil when ScriptsPlayersBody.ReadDicts is false
}

// ScriptBody is the body of a Script chunk. DelaySeconds is only meaningful
// when the chunk version >= 2; serializer respects that.
type ScriptBody struct {
	Name             string
	Comment          string
	ConditionComment string
	ActionComment    string
	Active           bool
	OneShot          bool
	Easy             bool
	Normal           bool
	Hard             bool
	Subroutine       bool
	DelaySeconds     int32
	Children         []*Chunk
}

func (*ScriptBody) chunkBody() {}

// ScriptGroupBody is the body of a ScriptGroup chunk. Subroutine is only
// meaningful when chunk version >= 2.
type ScriptGroupBody struct {
	Name       string
	Active     bool
	Subroutine bool
	Children   []*Chunk
}

func (*ScriptGroupBody) chunkBody() {}

// ConditionBody is the body of a Condition chunk.
//   int32 conditionType
//   uint32 packed-name-key (high 24 = symbol id, low 8 = ASCIISTRING type tag = 3)
//   int32 numParams
//   <numParams> Parameter records
type ConditionBody struct {
	Type      int32
	NameSymID uint32
	Params    []Parameter
}

func (*ConditionBody) chunkBody() {}

// ScriptActionBody is the body of ScriptAction or ScriptActionFalse chunks.
// Layout matches ConditionBody.
type ScriptActionBody struct {
	Type      int32
	NameSymID uint32
	Params    []Parameter
}

func (*ScriptActionBody) chunkBody() {}

// Coord3DParamType is the parameter type code that selects the (x,y,z) layout
// instead of the int+real+string layout. Value comes from the engine's
// Parameter::ParameterType enum (Scripts.h).
const Coord3DParamType = 16

// Parameter is one parameter inside a Condition or ScriptAction.
//   int32 paramType
//   if paramType == 13 (COORD3D): float32 x + float32 y + float32 z
//   else:                          int32 int + float32 real + ASCIISTRING string
type Parameter struct {
	Type   int32
	X, Y, Z float32 // valid when Type == Coord3DParamType
	Int    int32
	Real   float32
	String string
}

// Dict pair type codes.
const (
	DictBool          uint8 = 0
	DictInt           uint8 = 1
	DictReal          uint8 = 2
	DictAsciiString   uint8 = 3
	DictUnicodeString uint8 = 4
)

// Dict is a key/value table used by ScriptTeams entries and ScriptsPlayers
// entries. The value type for each key is fixed by the engine's data layout.
type Dict struct {
	Pairs []*DictPair
}

// DictPair holds one key/value pair. Only the field corresponding to Type is
// meaningful.
type DictPair struct {
	Key      string
	Type     uint8
	BoolVal  bool
	IntVal   int32
	RealVal  float32
	StrVal   string
	WStrVal  string // decoded from UTF-16LE on read; re-encoded on write
}

// nameKeyTypeByte is the low byte of a Condition / ScriptAction name key.
// Observed empirically as DictAsciiString (3) across the engine's output;
// the high 24 bits hold the symbol id of the primitive's name.
const nameKeyTypeByte uint8 = DictAsciiString
