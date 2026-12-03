//go:build nanolize

package uuid_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/google/uuid"
)

// newV1 calls NewUUID and fails the case when it reports an error.
func newV1(t *testing.T) uuid.UUID {
	t.Helper()
	u, err := uuid.NewUUID()
	if err != nil {
		t.Fatalf("NewUUID() error = %v, want nil", err)
	}
	return u
}

func TestNewUUIDVersionAndVariantBits(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x1234)
	u := newV1(t)

	if got := u[6] >> 4; got != 1 {
		t.Errorf("top four bits of byte 6 = %#x, want 0x1", got)
	}
	if got := u[8] >> 6; got != 2 {
		t.Errorf("top two bits of byte 8 = %#b, want 0b10", got)
	}
	if got := u.Version(); got != uuid.Version(1) {
		t.Errorf("Version() = %d, want 1", got)
	}
	if got := u.Variant(); got != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", got)
	}
	s := u.String()
	if len(s) != 36 {
		t.Fatalf("String() = %q, length %d, want 36", s, len(s))
	}
	if s[14] != '1' {
		t.Errorf("String() = %q, version digit %q, want '1'", s, s[14])
	}
	if got, want := s[18:], "-9234-010203040506"; got != want {
		t.Errorf("String() ends with %q, want %q", got, want)
	}
}

func TestNewUUIDLaysOutSequenceBigEndianWithVariant(t *testing.T) {
	if !uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	// Every sequence differs from the one before it, so each call of
	// NewUUID is the first one made with its sequence.
	cases := []struct {
		seq  int
		want [2]byte
	}{
		{0x1234, [2]byte{0x92, 0x34}},
		{0, [2]byte{0x80, 0x00}},
		{1, [2]byte{0x80, 0x01}},
		{0x3fff, [2]byte{0xbf, 0xff}},
		{0x4000, [2]byte{0x80, 0x00}},
		{0xffff, [2]byte{0xbf, 0xff}},
		{0x7abc, [2]byte{0xba, 0xbc}},
		{0x00ff, [2]byte{0x80, 0xff}},
		{0x3f00, [2]byte{0xbf, 0x00}},
	}
	for _, c := range cases {
		uuid.SetClockSequence(c.seq)
		u := newV1(t)
		if u[8] != c.want[0] || u[9] != c.want[1] {
			t.Errorf("SetClockSequence(%#x): bytes 8..9 = %02x %02x, want %02x %02x",
				c.seq, u[8], u[9], c.want[0], c.want[1])
		}
		if got, want := u.ClockSequence(), c.seq&0x3fff; got != want {
			t.Errorf("SetClockSequence(%#x): ClockSequence() = %#x, want %#x", c.seq, got, want)
		}
		if got := u[6] >> 4; got != 1 {
			t.Errorf("SetClockSequence(%#x): version bits = %#x, want 0x1", c.seq, got)
		}
		if !bytes.Equal(u[10:], []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
			t.Errorf("SetClockSequence(%#x): node bytes = %x, want aabbccddeeff", c.seq, u[10:])
		}
	}
}

func TestNewUUIDCopiesNodeIDIntoLastSixBytes(t *testing.T) {
	uuid.SetClockSequence(0x0abc)
	cases := []struct {
		id   []byte
		want []byte
	}{
		{[]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}},
		{[]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
		{[]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x01}, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x01}},
		{[]byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00}, []byte{0x80, 0x00, 0x00, 0x00, 0x00, 0x00}},
		// Only the first six bytes of a longer ID are the node.
		{[]byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60, 0x70, 0x80}, []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}},
	}
	for _, c := range cases {
		if !uuid.SetNodeID(c.id) {
			t.Fatalf("SetNodeID(%x) returned false", c.id)
		}
		u := newV1(t)
		if !bytes.Equal(u[10:16], c.want) {
			t.Errorf("after SetNodeID(%x): bytes 10..15 = %x, want %x", c.id, u[10:16], c.want)
		}
		if got := u.NodeID(); !bytes.Equal(got, c.want) {
			t.Errorf("after SetNodeID(%x): NodeID() = %x, want %x", c.id, got, c.want)
		}
		if got := u[6] >> 4; got != 1 {
			t.Errorf("after SetNodeID(%x): version bits = %#x, want 0x1", c.id, got)
		}
		if got := u[8] >> 6; got != 2 {
			t.Errorf("after SetNodeID(%x): variant bits = %#b, want 0b10", c.id, got)
		}
	}
}

func TestNewUUIDKeepsNodeAfterRejectedShortNodeID(t *testing.T) {
	uuid.SetClockSequence(0x0001)
	want := []byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01}
	if !uuid.SetNodeID(want) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	first := newV1(t)
	if !bytes.Equal(first[10:], want) {
		t.Fatalf("first UUID node = %x, want %x", first[10:], want)
	}
	if uuid.SetNodeID([]byte{0x09, 0x08, 0x07, 0x06, 0x05}) {
		t.Fatal("SetNodeID with five bytes returned true")
	}
	second := newV1(t)
	if !bytes.Equal(second[10:], want) {
		t.Errorf("node after a rejected SetNodeID = %x, want %x", second[10:], want)
	}
	if first == second {
		t.Errorf("two calls returned the same UUID %v", first)
	}
}

func TestNewUUIDChoosesNodeWhenNoneSet(t *testing.T) {
	// No node is set in this process: NewUUID has to choose one, and the
	// package then reports that node as its own.
	first := newV1(t)
	node := uuid.NodeID()
	if len(node) != 6 {
		t.Fatalf("NodeID() has %d bytes, want 6", len(node))
	}
	if !bytes.Equal(first[10:], node) {
		t.Errorf("UUID node = %x, package NodeID() = %x, want them equal", first[10:], node)
	}
	if bytes.Equal(first[10:], make([]byte, 6)) {
		t.Errorf("UUID node is all zero, want a chosen node")
	}
	if got := uuid.NodeInterface(); got == "" {
		t.Errorf("NodeInterface() after NewUUID = %q, want the name of a chosen source", got)
	}
	second := newV1(t)
	if !bytes.Equal(second[10:], node) {
		t.Errorf("second UUID node = %x, want the node %x chosen by the first call", second[10:], node)
	}
	if got := first[6] >> 4; got != 1 {
		t.Errorf("version bits = %#x, want 0x1", got)
	}
}

func TestNewUUIDReplacesAllZeroNodeID(t *testing.T) {
	// An all-zero node counts as no node at all, so one is chosen.
	if !uuid.SetNodeID(make([]byte, 6)) {
		t.Fatal("SetNodeID with six zero bytes returned false")
	}
	u := newV1(t)
	if bytes.Equal(u[10:], make([]byte, 6)) {
		t.Errorf("UUID node is all zero, want a chosen node")
	}
	if node := uuid.NodeID(); !bytes.Equal(u[10:], node) {
		t.Errorf("UUID node = %x, package NodeID() = %x, want them equal", u[10:], node)
	}
}

func TestNewUUIDUsesPackageClockSequenceWhenNoneSet(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	// No sequence is set in this process: the one NewUUID used is the one
	// the package reports afterwards.
	u := newV1(t)
	seq := uuid.ClockSequence()
	if seq < 0 || seq > 0x3fff {
		t.Fatalf("ClockSequence() = %#x, want a 14 bit value", seq)
	}
	if got, want := binary.BigEndian.Uint16(u[8:10]), uint16(0x8000|seq); got != want {
		t.Errorf("bytes 8..9 = %#04x, want %#04x (variant bits over ClockSequence())", got, want)
	}
}

func TestNewUUIDSequenceChangedBetweenCalls(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x0101)
	first := newV1(t)
	uuid.SetClockSequence(0x2bcd)
	if !uuid.SetNodeID([]byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}) {
		t.Fatal("second SetNodeID with six bytes returned false")
	}
	second := newV1(t)

	if got, want := []byte(first[8:]), []byte{0x81, 0x01, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06}; !bytes.Equal(got, want) {
		t.Errorf("first UUID bytes 8..15 = %x, want %x", got, want)
	}
	if got, want := []byte(second[8:]), []byte{0xab, 0xcd, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}; !bytes.Equal(got, want) {
		t.Errorf("second UUID bytes 8..15 = %x, want %x", got, want)
	}
}

func TestNewUUIDRepeatedCallsAreDistinct(t *testing.T) {
	node := []byte{0x02, 0x00, 0x00, 0x00, 0x00, 0x07}
	if !uuid.SetNodeID(node) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x0010)
	const n = 2000
	seen := make(map[uuid.UUID]int, n)
	for i := 0; i < n; i++ {
		u := newV1(t)
		if j, dup := seen[u]; dup {
			t.Fatalf("call %d returned %v, which call %d returned already", i, u, j)
		}
		seen[u] = i
		if got := u[6] >> 4; got != 1 {
			t.Fatalf("call %d: version bits = %#x, want 0x1", i, got)
		}
		if got := u[8] >> 6; got != 2 {
			t.Fatalf("call %d: variant bits = %#b, want 0b10", i, got)
		}
		if !bytes.Equal(u[10:], node) {
			t.Fatalf("call %d: node = %x, want %x", i, u[10:], node)
		}
	}
	if len(seen) != n {
		t.Errorf("%d distinct UUIDs from %d calls", len(seen), n)
	}
}
