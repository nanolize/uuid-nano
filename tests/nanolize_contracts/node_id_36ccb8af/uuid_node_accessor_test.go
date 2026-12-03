//go:build nanolize

package node_id_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
)

func TestUUIDNodeIDOfParsedUUID(t *testing.T) {
	u := uuid.MustParse("f47ac10b-58cc-1372-8567-0e02b2c3d479")
	got := u.NodeID()
	want := []byte{0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}
	if len(got) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(got))
	}
	if !bytes.Equal(got, want) {
		t.Errorf("NodeID() = %x, want %x", got, want)
	}
}

func TestUUIDNodeIDIsBytesTenToFifteen(t *testing.T) {
	u := uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	got := u.NodeID()
	want := []byte{10, 11, 12, 13, 14, 15}
	if !bytes.Equal(got, want) {
		t.Errorf("NodeID() = %v, want %v", got, want)
	}
}

func TestUUIDNodeIDOfNilAndMax(t *testing.T) {
	if got := uuid.Nil.NodeID(); !bytes.Equal(got, []byte{0, 0, 0, 0, 0, 0}) {
		t.Errorf("Nil.NodeID() = %x, want 000000000000", got)
	}
	if got := uuid.Max.NodeID(); !bytes.Equal(got, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}) {
		t.Errorf("Max.NodeID() = %x, want ffffffffffff", got)
	}
}

func TestUUIDNodeIDIgnoresVersionAndVariant(t *testing.T) {
	cases := []struct {
		in   string
		want []byte
	}{
		{"6ba7b810-9dad-11d1-80b4-00c04fd430c8", []byte{0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}},
		{"6ba7b810-9dad-41d1-80b4-00c04fd430c8", []byte{0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}},
		{"00000000-0000-0000-0000-000000000001", []byte{0, 0, 0, 0, 0, 1}},
		{"ffffffff-ffff-ffff-ffff-800000000000", []byte{0x80, 0, 0, 0, 0, 0}},
		{"00000000-0000-0000-ffff-000000000000", []byte{0, 0, 0, 0, 0, 0}},
	}
	for _, c := range cases {
		got := uuid.MustParse(c.in).NodeID()
		if !bytes.Equal(got, c.want) {
			t.Errorf("MustParse(%q).NodeID() = %x, want %x", c.in, got, c.want)
		}
	}
}

func TestUUIDNodeIDReturnsACopy(t *testing.T) {
	u := uuid.MustParse("f47ac10b-58cc-1372-8567-0e02b2c3d479")
	got := u.NodeID()
	if len(got) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(got))
	}
	for i := range got {
		got[i] = 0xee
	}
	if s := u.String(); s != "f47ac10b-58cc-1372-8567-0e02b2c3d479" {
		t.Errorf("UUID after its NodeID() was overwritten = %s, want f47ac10b-58cc-1372-8567-0e02b2c3d479", s)
	}
	again := u.NodeID()
	if !bytes.Equal(again, []byte{0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}) {
		t.Errorf("second NodeID() = %x, want 0e02b2c3d479", again)
	}
}

func TestUUIDNodeIDDoesNotReadThePackageNodeID(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x31, 0x32, 0x33, 0x34, 0x35, 0x36}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	u := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	if got := u.NodeID(); !bytes.Equal(got, []byte{0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}) {
		t.Errorf("UUID.NodeID() = %x, want 00c04fd430c8", got)
	}
	if got := uuid.NodeID(); !bytes.Equal(got, []byte{0x31, 0x32, 0x33, 0x34, 0x35, 0x36}) {
		t.Errorf("package NodeID() = %x, want 313233343536", got)
	}
}

func TestTimeBasedUUIDsCarryTheSetNodeID(t *testing.T) {
	want := []byte{0x02, 0x42, 0xac, 0x11, 0x00, 0x09}
	if !uuid.SetNodeID([]byte{0x02, 0x42, 0xac, 0x11, 0x00, 0x09, 0xff, 0xff}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	v1, err := uuid.NewUUID()
	if err != nil {
		t.Fatalf("NewUUID: %v", err)
	}
	if got := v1.NodeID(); !bytes.Equal(got, want) {
		t.Errorf("NewUUID().NodeID() = %x, want %x", got, want)
	}
	v6, err := uuid.NewV6()
	if err != nil {
		t.Fatalf("NewV6: %v", err)
	}
	if got := v6.NodeID(); !bytes.Equal(got, want) {
		t.Errorf("NewV6().NodeID() = %x, want %x", got, want)
	}
	// A new node ID shows in the UUIDs made after it, not in the ones made before.
	if !uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
		t.Fatal("second SetNodeID returned false, want true")
	}
	next, err := uuid.NewUUID()
	if err != nil {
		t.Fatalf("NewUUID: %v", err)
	}
	if got := next.NodeID(); !bytes.Equal(got, []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}) {
		t.Errorf("NewUUID().NodeID() after the second SetNodeID = %x, want aabbccddeeff", got)
	}
	if got := v1.NodeID(); !bytes.Equal(got, want) {
		t.Errorf("earlier UUID's NodeID() = %x, want %x", got, want)
	}
}
