//go:build nanolize

package uuid_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
)

var nowNode = []byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}

func fixNowState(t *testing.T, seq int) {
	t.Helper()
	if !uuid.SetNodeID(nowNode) {
		t.Fatal("SetNodeID refused a six byte node ID")
	}
	uuid.SetClockSequence(seq)
}

// NewV6 takes its time from GetTime: its timestamp lies between the ones
// GetTime gives before and after it.
func TestNewV6TimeIsCurrentTime(t *testing.T) {
	fixNowState(t, 0x0001)
	before, _, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime returned error %v", err)
	}
	id, err := uuid.NewV6()
	if err != nil {
		t.Fatalf("NewV6 returned error %v", err)
	}
	after, _, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime returned error %v", err)
	}
	if got := id.Time(); got < before || got > after {
		t.Errorf("NewV6 time %d is not between GetTime before (%d) and after (%d)", got, before, after)
	}
	if got := id.Version(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
}

func TestNewV6WithNilTimeIsCurrentTime(t *testing.T) {
	fixNowState(t, 0x0001)
	before, _, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime returned error %v", err)
	}
	id, err := uuid.NewV6WithTime(nil)
	if err != nil {
		t.Fatalf("NewV6WithTime(nil) returned error %v", err)
	}
	after, _, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime returned error %v", err)
	}
	if got := id.Time(); got < before || got > after {
		t.Errorf("NewV6WithTime(nil) time %d is not between GetTime before (%d) and after (%d)", got, before, after)
	}
	if got := id.Version(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
	if got := id.NodeID(); !bytes.Equal(got, nowNode) {
		t.Errorf("NodeID() = %x, want %x", got, nowNode)
	}
}
