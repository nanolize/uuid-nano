//go:build nanolize

package dce_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/google/uuid"
)

// fixNode gives the version 1 generator a known node id and clock sequence,
// so that everything of a new UUID but its timestamp is determined.
func fixNode(t *testing.T) {
	t.Helper()
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x1234)
}

func TestNewDCESecurityTypical(t *testing.T) {
	fixNode(t)
	u, err := uuid.NewDCESecurity(uuid.Org, 12345678)
	if err != nil {
		t.Fatalf("NewDCESecurity: unexpected error %v", err)
	}
	if v := u.Version(); v != uuid.Version(2) {
		t.Errorf("Version() = %d, want 2", v)
	}
	if v := u.Version().String(); v != "VERSION_2" {
		t.Errorf("Version().String() = %q, want VERSION_2", v)
	}
	if v := u.Variant(); v != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", v)
	}
	if d := u.Domain(); d != uuid.Org {
		t.Errorf("Domain() = %d, want %d", d, uuid.Org)
	}
	if id := u.ID(); id != 12345678 {
		t.Errorf("ID() = %d, want 12345678", id)
	}
	// 12345678 == 0x00bc614e, stored big-endian in the first four bytes.
	if !bytes.Equal(u[0:4], []byte{0x00, 0xbc, 0x61, 0x4e}) {
		t.Errorf("first four bytes = %x, want 00bc614e", u[0:4])
	}
	if u[9] != 2 {
		t.Errorf("byte 9 = %#x, want 0x02 (Org)", u[9])
	}
	if u[6]>>4 != 2 {
		t.Errorf("high nibble of byte 6 = %#x, want 2", u[6]>>4)
	}
}

func TestNewDCESecurityKeepsVersion1NodeAndClockHigh(t *testing.T) {
	fixNode(t)
	u, err := uuid.NewDCESecurity(uuid.Org, 0x01020304)
	if err != nil {
		t.Fatalf("NewDCESecurity: unexpected error %v", err)
	}
	if got := u.NodeID(); !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Errorf("NodeID() = %x, want 010203040506", got)
	}
	// Clock sequence 0x1234 with the RFC 4122 variant gives byte 8 = 0x92;
	// its low byte is replaced by the domain.
	if u[8] != 0x92 {
		t.Errorf("byte 8 = %#x, want 0x92", u[8])
	}
	if cs := u.ClockSequence(); cs != 0x1202 {
		t.Errorf("ClockSequence() = %#x, want 0x1202", cs)
	}
	s := u.String()
	if len(s) != 36 {
		t.Fatalf("String() = %q, length %d, want 36", s, len(s))
	}
	if s[0:9] != "01020304-" {
		t.Errorf("String() = %q, want prefix 01020304-", s)
	}
	if s[13:15] != "-2" {
		t.Errorf("String() = %q, want version digit 2 at offset 14", s)
	}
	if s[18:] != "-9202-010203040506" {
		t.Errorf("String() = %q, want suffix -9202-010203040506", s)
	}
	// The low 32 bits of the timestamp are the id.
	if low := uint32(uint64(u.Time()) & 0xffffffff); low != 0x01020304 {
		t.Errorf("low 32 bits of Time() = %#x, want 0x01020304", low)
	}
}

func TestNewDCESecurityIDEdges(t *testing.T) {
	fixNode(t)
	cases := []struct {
		id    uint32
		bytes []byte
	}{
		{0, []byte{0x00, 0x00, 0x00, 0x00}},
		{1, []byte{0x00, 0x00, 0x00, 0x01}},
		{0x80000000, []byte{0x80, 0x00, 0x00, 0x00}},
		{0xdeadbeef, []byte{0xde, 0xad, 0xbe, 0xef}},
		{0xffffffff, []byte{0xff, 0xff, 0xff, 0xff}},
	}
	for _, c := range cases {
		u, err := uuid.NewDCESecurity(uuid.Person, c.id)
		if err != nil {
			t.Fatalf("NewDCESecurity(Person, %#x): unexpected error %v", c.id, err)
		}
		if got := u.ID(); got != c.id {
			t.Errorf("id %#x: ID() = %#x", c.id, got)
		}
		if !bytes.Equal(u[0:4], c.bytes) {
			t.Errorf("id %#x: first four bytes = %x, want %x", c.id, u[0:4], c.bytes)
		}
		if d := u.Domain(); d != uuid.Person {
			t.Errorf("id %#x: Domain() = %d, want Person", c.id, d)
		}
		if u[9] != 0 {
			t.Errorf("id %#x: byte 9 = %#x, want 0", c.id, u[9])
		}
		if v := u.Version(); v != 2 {
			t.Errorf("id %#x: Version() = %d, want 2", c.id, v)
		}
	}
}

func TestNewDCESecurityDomainEdges(t *testing.T) {
	fixNode(t)
	for _, d := range []uuid.Domain{uuid.Person, uuid.Group, uuid.Org, 3, 42, 0x7f, 0x80, 0xff} {
		u, err := uuid.NewDCESecurity(d, 7)
		if err != nil {
			t.Fatalf("NewDCESecurity(%d, 7): unexpected error %v", d, err)
		}
		if got := u.Domain(); got != d {
			t.Errorf("domain %d: Domain() = %d", d, got)
		}
		if u[9] != byte(d) {
			t.Errorf("domain %d: byte 9 = %#x", d, u[9])
		}
		if got := u.ID(); got != 7 {
			t.Errorf("domain %d: ID() = %d, want 7", d, got)
		}
		if v := u.Version(); v != 2 {
			t.Errorf("domain %d: Version() = %d, want 2", d, v)
		}
		if v := u.Variant(); v != uuid.RFC4122 {
			t.Errorf("domain %d: Variant() = %v, want RFC4122", d, v)
		}
		if u[8] != 0x92 {
			t.Errorf("domain %d: byte 8 = %#x, want 0x92", d, u[8])
		}
	}
}

func TestNewDCESecurityRepeatedCalls(t *testing.T) {
	fixNode(t)
	first, err := uuid.NewDCESecurity(uuid.Person, 100)
	if err != nil {
		t.Fatalf("first call: unexpected error %v", err)
	}
	second, err := uuid.NewDCESecurity(uuid.Group, 200)
	if err != nil {
		t.Fatalf("second call: unexpected error %v", err)
	}
	third, err := uuid.NewDCESecurity(uuid.Person, 100)
	if err != nil {
		t.Fatalf("third call: unexpected error %v", err)
	}
	// A later call leaves an earlier result as it was.
	if first.ID() != 100 || first.Domain() != uuid.Person {
		t.Errorf("first = %v: ID %d Domain %d, want 100 and Person", first, first.ID(), first.Domain())
	}
	if second.ID() != 200 || second.Domain() != uuid.Group {
		t.Errorf("second = %v: ID %d Domain %d, want 200 and Group", second, second.ID(), second.Domain())
	}
	if third.ID() != 100 || third.Domain() != uuid.Person {
		t.Errorf("third = %v: ID %d Domain %d, want 100 and Person", third, third.ID(), third.Domain())
	}
	for i, u := range []uuid.UUID{first, second, third} {
		if u.Version() != 2 {
			t.Errorf("call %d: Version() = %d, want 2", i+1, u.Version())
		}
		if !bytes.Equal(u.NodeID(), []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
			t.Errorf("call %d: NodeID() = %x, want 010203040506", i+1, u.NodeID())
		}
	}
	if first == second {
		t.Errorf("UUIDs for different domain and id are equal: %v", first)
	}
}

func TestNewDCESecurityFollowsNodeIDChange(t *testing.T) {
	fixNode(t)
	a, err := uuid.NewDCESecurity(uuid.Org, 9)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	b, err := uuid.NewDCESecurity(uuid.Org, 9)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !bytes.Equal(a.NodeID(), []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Errorf("before change: NodeID() = %x, want 010203040506", a.NodeID())
	}
	if !bytes.Equal(b.NodeID(), []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
		t.Errorf("after change: NodeID() = %x, want aabbccddeeff", b.NodeID())
	}
	if b.ID() != 9 || b.Domain() != uuid.Org || b.Version() != 2 {
		t.Errorf("after change: ID %d Domain %d Version %d, want 9, Org, 2", b.ID(), b.Domain(), b.Version())
	}
}

func TestNewDCEPerson(t *testing.T) {
	fixNode(t)
	u, err := uuid.NewDCEPerson()
	if err != nil {
		t.Fatalf("NewDCEPerson: unexpected error %v", err)
	}
	if v := u.Version(); v != 2 {
		t.Errorf("Version() = %d, want 2", v)
	}
	if v := u.Variant(); v != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", v)
	}
	if d := u.Domain(); d != uuid.Person {
		t.Errorf("Domain() = %d, want Person", d)
	}
	if u[9] != 0 {
		t.Errorf("byte 9 = %#x, want 0", u[9])
	}
	if want := uint32(os.Getuid()); u.ID() != want {
		t.Errorf("ID() = %d, want the process's user id %d", u.ID(), want)
	}
	if !bytes.Equal(u.NodeID(), []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Errorf("NodeID() = %x, want 010203040506", u.NodeID())
	}
}

func TestNewDCEGroup(t *testing.T) {
	fixNode(t)
	u, err := uuid.NewDCEGroup()
	if err != nil {
		t.Fatalf("NewDCEGroup: unexpected error %v", err)
	}
	if v := u.Version(); v != 2 {
		t.Errorf("Version() = %d, want 2", v)
	}
	if v := u.Variant(); v != uuid.RFC4122 {
		t.Errorf("Variant() = %v, want RFC4122", v)
	}
	if d := u.Domain(); d != uuid.Group {
		t.Errorf("Domain() = %d, want Group", d)
	}
	if u[9] != 1 {
		t.Errorf("byte 9 = %#x, want 1", u[9])
	}
	if want := uint32(os.Getgid()); u.ID() != want {
		t.Errorf("ID() = %d, want the process's group id %d", u.ID(), want)
	}
	if !bytes.Equal(u.NodeID(), []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Errorf("NodeID() = %x, want 010203040506", u.NodeID())
	}
}

func TestNewDCESecurityRoundTripsThroughText(t *testing.T) {
	fixNode(t)
	u, err := uuid.NewDCESecurity(uuid.Group, 0xcafef00d)
	if err != nil {
		t.Fatalf("NewDCESecurity: unexpected error %v", err)
	}
	back, err := uuid.Parse(u.String())
	if err != nil {
		t.Fatalf("Parse(%q): unexpected error %v", u.String(), err)
	}
	if back != u {
		t.Errorf("Parse(String()) = %v, want %v", back, u)
	}
	if back.ID() != 0xcafef00d {
		t.Errorf("parsed ID() = %#x, want 0xcafef00d", back.ID())
	}
	if back.Domain() != uuid.Group {
		t.Errorf("parsed Domain() = %d, want Group", back.Domain())
	}
	if back.Version() != 2 {
		t.Errorf("parsed Version() = %d, want 2", back.Version())
	}
}
