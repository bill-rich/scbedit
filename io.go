package scbedit

import (
	"encoding/binary"
	"fmt"
	"math"
	"unicode/utf16"
)

// reader walks a byte slice, returning typed values in little-endian.
type reader struct {
	data []byte
	pos  int
}

func newReader(data []byte) *reader { return &reader{data: data} }

func (r *reader) remaining() int { return len(r.data) - r.pos }

func (r *reader) read(n int) ([]byte, error) {
	if r.pos+n > len(r.data) {
		return nil, fmt.Errorf("scbedit: short read at byte %d (need %d, have %d)", r.pos, n, r.remaining())
	}
	b := r.data[r.pos : r.pos+n]
	r.pos += n
	return b, nil
}

func (r *reader) u8() (uint8, error) {
	b, err := r.read(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

func (r *reader) u16() (uint16, error) {
	b, err := r.read(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(b), nil
}

func (r *reader) u32() (uint32, error) {
	b, err := r.read(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(b), nil
}

func (r *reader) i32() (int32, error) {
	v, err := r.u32()
	return int32(v), err
}

func (r *reader) f32() (float32, error) {
	b, err := r.read(4)
	if err != nil {
		return 0, err
	}
	return math.Float32frombits(binary.LittleEndian.Uint32(b)), nil
}

func (r *reader) bool8() (bool, error) {
	b, err := r.u8()
	if err != nil {
		return false, err
	}
	return b != 0, nil
}

// asciiString reads a uint16-prefixed byte string. Bytes are passed through
// as-is and stored in a Go string (Go strings are arbitrary byte sequences),
// so round-trip is byte-exact regardless of charset.
func (r *reader) asciiString() (string, error) {
	n, err := r.u16()
	if err != nil {
		return "", err
	}
	b, err := r.read(int(n))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// unicodeString reads a uint16-prefixed UTF-16LE string and decodes it.
func (r *reader) unicodeString() (string, error) {
	n, err := r.u16()
	if err != nil {
		return "", err
	}
	b, err := r.read(int(n) * 2)
	if err != nil {
		return "", err
	}
	u16s := make([]uint16, n)
	for i := range u16s {
		u16s[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return string(utf16.Decode(u16s)), nil
}

// writer accumulates output bytes.
type writer struct {
	buf []byte
}

func newWriter() *writer { return &writer{} }

func (w *writer) bytes() []byte { return w.buf }
func (w *writer) len() int      { return len(w.buf) }

func (w *writer) writeRaw(b []byte) { w.buf = append(w.buf, b...) }

func (w *writer) u8(v uint8)  { w.buf = append(w.buf, v) }
func (w *writer) u16(v uint16) {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], v)
	w.buf = append(w.buf, b[:]...)
}
func (w *writer) u32(v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	w.buf = append(w.buf, b[:]...)
}
func (w *writer) i32(v int32) { w.u32(uint32(v)) }
func (w *writer) f32(v float32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
	w.buf = append(w.buf, b[:]...)
}
func (w *writer) bool8(v bool) {
	if v {
		w.u8(1)
	} else {
		w.u8(0)
	}
}

// asciiString writes a uint16-prefixed raw byte string. The Go string's bytes
// are emitted as-is.
func (w *writer) asciiString(s string) error {
	if len(s) > 0xFFFF {
		return fmt.Errorf("scbedit: ascii string too long (%d bytes; max 65535)", len(s))
	}
	w.u16(uint16(len(s)))
	w.writeRaw([]byte(s))
	return nil
}

// unicodeString encodes a Go string as UTF-16LE with a uint16 code-unit count
// prefix.
func (w *writer) unicodeString(s string) error {
	u16s := utf16.Encode([]rune(s))
	if len(u16s) > 0xFFFF {
		return fmt.Errorf("scbedit: unicode string too long (%d code units; max 65535)", len(u16s))
	}
	w.u16(uint16(len(u16s)))
	for _, c := range u16s {
		w.u16(c)
	}
	return nil
}
