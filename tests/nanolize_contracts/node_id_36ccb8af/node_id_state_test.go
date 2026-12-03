//go:build nanolize

package node_id_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
)

// noSuchInterface is a name no network interface carries.
const noSuchInterface = "nanolize-no-such-interface-xyzzy"

func wantNode(t *testing.T, step string, wantName string, wantID []byte) {
	t.Helper()
	if got := uuid.NodeInterface(); got != wantName {
		t.Errorf("%s: NodeInterface() = %q, want %q", step, got, wantName)
	}
	got := uuid.NodeID()
	if len(got) != 6 {
		t.Fatalf("%s: len(NodeID()) = %d, want 6", step, len(got))
	}
	if !bytes.Equal(got, wantID) {
		t.Errorf("%s: NodeID() = %x, want %x", step, got, wantID)
	}
}

func TestSetNodeIDSixBytes(t *testing.T) {
	id := []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab}
	if !uuid.SetNodeID(id) {
		t.Fatal("SetNodeID with six bytes returned false, want true")
	}
	wantNode(t, "after SetNodeID", "user", []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab})
}

func TestSetNodeIDTakesFirstSixBytesOfLongerArgument(t *testing.T) {
	seven := []byte{0xa1, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7}
	if !uuid.SetNodeID(seven) {
		t.Fatal("SetNodeID with seven bytes returned false, want true")
	}
	wantNode(t, "seven bytes", "user", []byte{0xa1, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6})

	sixteen := []byte{0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa, 0xfb, 0xfc, 0xfd, 0xfe, 0xff}
	if !uuid.SetNodeID(sixteen) {
		t.Fatal("SetNodeID with sixteen bytes returned false, want true")
	}
	wantNode(t, "sixteen bytes", "user", []byte{0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5})
}

func TestSetNodeIDTooShortReturnsFalseAndChangesNothing(t *testing.T) {
	keep := []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
	if !uuid.SetNodeID(keep) {
		t.Fatal("SetNodeID with six bytes returned false, want true")
	}
	short := [][]byte{
		nil,
		{},
		{0xee},
		{0xe1, 0xe2, 0xe3, 0xe4, 0xe5},
	}
	for _, id := range short {
		if uuid.SetNodeID(id) {
			t.Errorf("SetNodeID with %d bytes returned true, want false", len(id))
		}
		wantNode(t, "after a too short argument", "user", []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60})
	}
}

func TestSetNodeIDTooShortOnFreshStateLeavesNameEmpty(t *testing.T) {
	if got := uuid.NodeInterface(); got != "" {
		t.Fatalf("NodeInterface() before any node was chosen = %q, want \"\"", got)
	}
	if uuid.SetNodeID([]byte{1, 2, 3, 4, 5}) {
		t.Error("SetNodeID with five bytes returned true, want false")
	}
	if got := uuid.NodeInterface(); got != "" {
		t.Errorf("NodeInterface() after a refused SetNodeID = %q, want \"\"", got)
	}
}

func TestSetNodeIDKeepsItsOwnCopyOfTheArgument(t *testing.T) {
	id := []byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}
	if !uuid.SetNodeID(id) {
		t.Fatal("SetNodeID with six bytes returned false, want true")
	}
	for i := range id {
		id[i] = 0x77
	}
	wantNode(t, "after the argument was overwritten", "user", []byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f})
}

func TestNodeIDReturnsACopy(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66}) {
		t.Fatal("SetNodeID with six bytes returned false, want true")
	}
	first := uuid.NodeID()
	if len(first) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(first))
	}
	for i := range first {
		first[i] = 0x99
	}
	wantNode(t, "after the returned slice was overwritten", "user", []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66})
	second := uuid.NodeID()
	second[0] = 0x00
	third := uuid.NodeID()
	if !bytes.Equal(third, []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66}) {
		t.Errorf("third NodeID() = %x, want 112233445566", third)
	}
}

func TestSetNodeIDReplacesAnEarlierNodeID(t *testing.T) {
	if !uuid.SetNodeID([]byte{1, 1, 1, 1, 1, 1}) {
		t.Fatal("first SetNodeID returned false, want true")
	}
	wantNode(t, "first", "user", []byte{1, 1, 1, 1, 1, 1})
	if !uuid.SetNodeID([]byte{2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal("second SetNodeID returned false, want true")
	}
	wantNode(t, "second", "user", []byte{2, 3, 4, 5, 6, 7})
	if uuid.SetNodeID([]byte{9, 9, 9}) {
		t.Error("SetNodeID with three bytes returned true, want false")
	}
	wantNode(t, "after a refused third", "user", []byte{2, 3, 4, 5, 6, 7})
	if !uuid.SetNodeID([]byte{2, 3, 4, 5, 6, 7}) {
		t.Fatal("SetNodeID with the same node ID again returned false, want true")
	}
	wantNode(t, "same node ID again", "user", []byte{2, 3, 4, 5, 6, 7})
}

func TestNodeIDKeepsANodeIDThatIsNotAllZero(t *testing.T) {
	// One bit away from the all zero node ID, which NodeID would replace.
	if !uuid.SetNodeID([]byte{0, 0, 0, 0, 0, 1}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	wantNode(t, "last byte set", "user", []byte{0, 0, 0, 0, 0, 1})
	if !uuid.SetNodeID([]byte{0x80, 0, 0, 0, 0, 0}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	wantNode(t, "first byte set", "user", []byte{0x80, 0, 0, 0, 0, 0})
	wantNode(t, "read again", "user", []byte{0x80, 0, 0, 0, 0, 0})
}

func TestSetNodeInterfaceUnknownNameOnFreshState(t *testing.T) {
	if uuid.SetNodeInterface(noSuchInterface) {
		t.Fatalf("SetNodeInterface(%q) returned true, want false", noSuchInterface)
	}
	if got := uuid.NodeInterface(); got != "" {
		t.Errorf("NodeInterface() after a refused SetNodeInterface = %q, want \"\"", got)
	}
	if uuid.SetNodeInterface(noSuchInterface) {
		t.Errorf("second SetNodeInterface(%q) returned true, want false", noSuchInterface)
	}
}

func TestSetNodeInterfaceUnknownNameChangesNothing(t *testing.T) {
	if !uuid.SetNodeID([]byte{0xca, 0xfe, 0xba, 0xbe, 0x00, 0x01}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	if uuid.SetNodeInterface(noSuchInterface) {
		t.Errorf("SetNodeInterface(%q) returned true, want false", noSuchInterface)
	}
	wantNode(t, "after an unknown interface name", "user", []byte{0xca, 0xfe, 0xba, 0xbe, 0x00, 0x01})
}

func TestSetNodeInterfaceEmptyNameAlwaysChoosesANode(t *testing.T) {
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	name := uuid.NodeInterface()
	if name == "" {
		t.Fatal("NodeInterface() after SetNodeInterface(\"\") is empty")
	}
	id := uuid.NodeID()
	if len(id) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(id))
	}
	// The chosen node stays: reading it does not choose again.
	wantNode(t, "read again", name, id)
}

func TestSetNodeInterfaceEmptyNameReplacesAUserNodeID(t *testing.T) {
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	chosen := uuid.NodeInterface()
	if chosen == "" {
		t.Fatal("NodeInterface() after SetNodeInterface(\"\") is empty")
	}
	if !uuid.SetNodeID([]byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02}) {
		t.Fatal("SetNodeID returned false, want true")
	}
	wantNode(t, "user node ID", "user", []byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02})
	if !uuid.SetNodeInterface("") {
		t.Fatal("second SetNodeInterface(\"\") returned false, want true")
	}
	if got := uuid.NodeInterface(); got != chosen {
		t.Errorf("NodeInterface() after the second SetNodeInterface(\"\") = %q, want %q as after the first", got, chosen)
	}
}

func TestSetNodeInterfaceByTheChosenNameKeepsTheNode(t *testing.T) {
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	name := uuid.NodeInterface()
	id := uuid.NodeID()
	// With an interface found, its name selects the same address again; with
	// the random fallback no interface is found and nothing changes.
	uuid.SetNodeInterface(name)
	wantNode(t, "after SetNodeInterface with the chosen name", name, id)
}

func TestSetNodeInterfaceEmptyNameFallsBackToRandomSource(t *testing.T) {
	if uuid.SetNodeInterface("random") {
		// This machine has an interface that is itself called random.
		if got := uuid.NodeInterface(); got != "random" {
			t.Errorf("NodeInterface() = %q, want \"random\"", got)
		}
		return
	}
	src := []byte{0x5a, 0x4b, 0x3c, 0x2d, 0x1e, 0x0f, 0x71, 0x72, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a}
	uuid.SetRand(bytes.NewReader(src))
	defer uuid.SetRand(nil)
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	name := uuid.NodeInterface()
	if name == "" {
		t.Fatal("NodeInterface() after SetNodeInterface(\"\") is empty")
	}
	if name == "random" {
		// No interface with a hardware address: six bytes of the random source.
		wantNode(t, "random fallback", "random", []byte{0x5a, 0x4b, 0x3c, 0x2d, 0x1e, 0x0f})
		return
	}
	// An interface was found: it can be selected by its name, with the same address.
	id := uuid.NodeID()
	if !uuid.SetNodeInterface(name) {
		t.Errorf("SetNodeInterface(%q) returned false for the interface SetNodeInterface(\"\") chose", name)
	}
	wantNode(t, "selected by name", name, id)
}

func TestNodeIDChoosesANodeWhileNoneIsSet(t *testing.T) {
	if got := uuid.NodeInterface(); got != "" {
		t.Fatalf("NodeInterface() before any node was chosen = %q, want \"\"", got)
	}
	id := uuid.NodeID()
	if len(id) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(id))
	}
	name := uuid.NodeInterface()
	if name == "" {
		t.Fatal("NodeInterface() after NodeID() is empty: no node was chosen")
	}
	// It chose as SetNodeInterface("") does.
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	if got := uuid.NodeInterface(); got != name {
		t.Errorf("NodeInterface() after SetNodeInterface(\"\") = %q, after NodeID() it was %q", got, name)
	}
}

func TestNodeIDChoosesAgainWhenNodeIDIsAllZero(t *testing.T) {
	if !uuid.SetNodeInterface("") {
		t.Fatal("SetNodeInterface(\"\") returned false, want true")
	}
	chosen := uuid.NodeInterface()
	if chosen == "" {
		t.Fatal("NodeInterface() after SetNodeInterface(\"\") is empty")
	}
	if !uuid.SetNodeID([]byte{0, 0, 0, 0, 0, 0}) {
		t.Fatal("SetNodeID with six zero bytes returned false, want true")
	}
	if got := uuid.NodeInterface(); got != "user" {
		t.Fatalf("NodeInterface() after SetNodeID = %q, want \"user\"", got)
	}
	id := uuid.NodeID()
	if len(id) != 6 {
		t.Fatalf("len(NodeID()) = %d, want 6", len(id))
	}
	if got := uuid.NodeInterface(); got != chosen {
		t.Errorf("NodeInterface() after NodeID() on an all zero node ID = %q, want %q as SetNodeInterface(\"\") chose", got, chosen)
	}
}
