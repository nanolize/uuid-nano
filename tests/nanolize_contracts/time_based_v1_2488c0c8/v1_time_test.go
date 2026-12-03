//go:build nanolize

package uuid_test

import (
	"encoding/binary"
	"testing"

	"github.com/google/uuid"
)

// v1Time puts the time of a version 1 UUID together from its fields: time
// low in bytes 0..3, time mid in bytes 4..5 and the 12 bits of time high
// below the version in bytes 6..7, all big endian.
func v1Time(u uuid.UUID) uuid.Time {
	low := int64(binary.BigEndian.Uint32(u[0:4]))
	mid := int64(binary.BigEndian.Uint16(u[4:6]))
	high := int64(binary.BigEndian.Uint16(u[6:8]) & 0x0fff)
	return uuid.Time(low | mid<<32 | high<<48)
}

// The case reads no clock of its own and asserts no time of day: it holds
// the time fields of the UUID against the two readings that the package's
// own GetTime gives directly before and directly after NewUUID.
func TestNewUUIDTimeFieldsLieBetweenGetTimeReadings(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x0123)
	for i := 0; i < 50; i++ {
		before, _, err := uuid.GetTime()
		if err != nil {
			t.Fatalf("GetTime() before: %v", err)
		}
		u, err := uuid.NewUUID()
		if err != nil {
			t.Fatalf("NewUUID() error = %v, want nil", err)
		}
		after, _, err := uuid.GetTime()
		if err != nil {
			t.Fatalf("GetTime() after: %v", err)
		}
		got := v1Time(u)
		if got < before || got > after {
			t.Fatalf("round %d: time fields of %v give %d, want a value from %d to %d",
				i, u, got, before, after)
		}
		if v := u[6] >> 4; v != 1 {
			t.Fatalf("round %d: top four bits of byte 6 = %#x, want 0x1", i, v)
		}
	}
}

// NewUUID takes the time and the sequence that GetTime gives: the sequence
// stays the one of the reading before while the time moves on, and is the
// next one of the 14 bit sequence when the time did not move on.
func TestNewUUIDSequenceGoesWithItsTime(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x3ffe)
	for i := 0; i < 200; i++ {
		before, seq, err := uuid.GetTime()
		if err != nil {
			t.Fatalf("GetTime(): %v", err)
		}
		u, err := uuid.NewUUID()
		if err != nil {
			t.Fatalf("NewUUID() error = %v, want nil", err)
		}
		got := binary.BigEndian.Uint16(u[8:10])
		want := seq
		if v1Time(u) <= before {
			want = (seq+1)&0x3fff | 0x8000
		}
		if got != want {
			t.Fatalf("round %d: bytes 8..9 = %#04x, want %#04x (GetTime gave %d and %#04x, the UUID holds %d)",
				i, got, want, before, seq, v1Time(u))
		}
	}
}

// Two UUIDs made one after the other differ in their time or, where the
// time did not move on, in their sequence.
func TestNewUUIDConsecutivePairDiffersInTimeOrSequence(t *testing.T) {
	if !uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}) {
		t.Fatal("SetNodeID with six bytes returned false")
	}
	uuid.SetClockSequence(0x0456)
	prev, err := uuid.NewUUID()
	if err != nil {
		t.Fatalf("NewUUID() error = %v, want nil", err)
	}
	if got := binary.BigEndian.Uint16(prev[8:10]); got != 0x8456 {
		t.Fatalf("first UUID bytes 8..9 = %#04x, want 0x8456", got)
	}
	for i := 0; i < 500; i++ {
		next, err := uuid.NewUUID()
		if err != nil {
			t.Fatalf("NewUUID() error = %v, want nil", err)
		}
		prevSeq := binary.BigEndian.Uint16(prev[8:10])
		nextSeq := binary.BigEndian.Uint16(next[8:10])
		if v1Time(next) > v1Time(prev) {
			if nextSeq != prevSeq {
				t.Fatalf("round %d: time moved on from %d to %d and the sequence changed from %#04x to %#04x",
					i, v1Time(prev), v1Time(next), prevSeq, nextSeq)
			}
		} else if want := (prevSeq+1)&0x3fff | 0x8000; nextSeq != want {
			t.Fatalf("round %d: time did not move on (%d, then %d): sequence %#04x, want %#04x",
				i, v1Time(prev), v1Time(next), nextSeq, want)
		}
		prev = next
	}
}
