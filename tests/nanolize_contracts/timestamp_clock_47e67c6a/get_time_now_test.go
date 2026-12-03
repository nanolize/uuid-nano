//go:build nanolize

package timestamp_clock_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// Number of 100 nanosecond intervals between 15 October 1582 and the Unix
// epoch, as the contract states it.
const intervalsToUnixEpoch = 122192928000000000

// asIntervals counts the 100 nanosecond intervals from 15 October 1582 to at.
func asIntervals(at time.Time) int64 {
	return at.UnixNano()/100 + intervalsToUnixEpoch
}

func TestGetTimeIsBetweenTheInstantsAroundTheCall(t *testing.T) {
	uuid.SetClockSequence(0x0a0a)
	before := time.Now()
	now, seq, err := uuid.GetTime()
	after := time.Now()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if int64(now) < asIntervals(before) || int64(now) > asIntervals(after) {
		t.Errorf("GetTime time = %d, want between %d and %d", int64(now), asIntervals(before), asIntervals(after))
	}
	if seq&0x8000 == 0 {
		t.Errorf("GetTime sequence = %#x, want the variant bit 0x8000 set", seq)
	}
}

func TestGetTimeConvertsBackToTheUnixTimeOfTheCall(t *testing.T) {
	before := time.Now()
	now, _, err := uuid.GetTime()
	after := time.Now()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	sec, nsec := now.UnixTime()
	if nsec < 0 || nsec > 999999900 || nsec%100 != 0 {
		t.Errorf("UnixTime nanoseconds = %d, want a multiple of 100 below one second", nsec)
	}
	got := sec*1000000000 + nsec
	// GetTime drops what does not fill a 100ns interval.
	lo := before.UnixNano() / 100 * 100
	hi := after.UnixNano()
	if got < lo || got > hi {
		t.Errorf("UnixTime of GetTime = %dns, want between %dns and %dns", got, lo, hi)
	}
}

func TestSecondGetTimeAdvancesSequenceOnlyWhenTimeIsNotLater(t *testing.T) {
	uuid.SetClockSequence(0x0b0b)
	uuid.SetClockSequence(0x0c0c)
	t1, s1, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if s1 != 0x8c0c {
		t.Fatalf("first GetTime sequence = %#x, want 0x8c0c", s1)
	}
	t2, s2, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("second GetTime failed: %v", err)
	}
	if t2 > t1 {
		if s2 != 0x8c0c {
			t.Errorf("later time %d after %d: sequence = %#x, want 0x8c0c", int64(t2), int64(t1), s2)
		}
	} else {
		if s2 != 0x8c0d {
			t.Errorf("time %d not later than %d: sequence = %#x, want 0x8c0d", int64(t2), int64(t1), s2)
		}
	}
	if got := uuid.ClockSequence(); got != int(s2&0x3fff) {
		t.Errorf("ClockSequence() = %#x, want %#x", got, s2&0x3fff)
	}
}
