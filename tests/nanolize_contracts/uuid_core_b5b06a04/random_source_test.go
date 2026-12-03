//go:build nanolize

package uuid_core_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// countingSource gives the bytes 0, 1, 2, ... (mod 256) and counts what it gave.
type countingSource struct {
	given int
}

func (c *countingSource) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(c.given)
		c.given++
	}
	return len(p), nil
}

type failingSource struct{}

func (failingSource) Read(p []byte) (int, error) {
	return 0, errors.New("entropy well is dry")
}

// wantRandom is the version 4 UUID made of the sixteen bytes that start at first.
func wantRandom(first int) uuid.UUID {
	var u uuid.UUID
	for i := range u {
		u[i] = byte(first + i)
	}
	u[6] = (u[6] & 0x0f) | 0x40
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

func TestSetRandReplacesTheSourceAndNilRestoresIt(t *testing.T) {
	uuid.DisableRandPool()
	src := &countingSource{}
	uuid.SetRand(src)
	defer uuid.SetRand(nil)
	for k := 0; k < 3; k++ {
		got, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("NewRandom error %v", err)
		}
		if want := wantRandom(16 * k); got != want {
			t.Errorf("UUID %d = %v, want %v", k, got, want)
		}
		if src.given != 16*(k+1) {
			t.Errorf("after UUID %d the source gave %d bytes, want %d", k, src.given, 16*(k+1))
		}
	}
	// Another source takes over at once.
	other := &countingSource{given: 100}
	uuid.SetRand(other)
	got, err := uuid.NewRandom()
	if err != nil || got != wantRandom(100) {
		t.Errorf("after the second SetRand: %v, %v, want %v", got, err, wantRandom(100))
	}
	if src.given != 48 {
		t.Errorf("the replaced source was read again: gave %d bytes, want 48", src.given)
	}
	// A failing source is reported by NewRandom.
	uuid.SetRand(failingSource{})
	if _, err := uuid.NewRandom(); err == nil || err.Error() != "entropy well is dry" {
		t.Errorf("NewRandom with a failing source: error %v", err)
	}
	// nil restores the default source: no error, and none of ours is read.
	uuid.SetRand(nil)
	fresh, err := uuid.NewRandom()
	if err != nil {
		t.Fatalf("NewRandom after SetRand(nil) error %v", err)
	}
	if fresh.Version() != 4 || fresh.Variant() != uuid.RFC4122 {
		t.Errorf("NewRandom after SetRand(nil): version %d, variant %v", fresh.Version(), fresh.Variant())
	}
	if src.given != 48 || other.given != 116 {
		t.Errorf("after SetRand(nil) the old sources gave %d and %d bytes, want 48 and 116", src.given, other.given)
	}
}

func TestRandomClockSequenceReadsTheSource(t *testing.T) {
	src := &countingSource{given: 0xab}
	uuid.SetRand(src)
	defer uuid.SetRand(nil)
	uuid.SetClockSequence(-1)
	// Bytes 0xab, 0xac: the low 14 bits of 0xabac.
	if got := uuid.ClockSequence(); got != 0x2bac {
		t.Errorf("ClockSequence() = %#x, want 0x2bac", got)
	}
	if src.given != 0xab+2 {
		t.Errorf("the source gave %d bytes, want 2", src.given-0xab)
	}
	uuid.SetClockSequence(-1)
	// Bytes 0xad, 0xae.
	if got := uuid.ClockSequence(); got != 0x2dae {
		t.Errorf("second ClockSequence() = %#x, want 0x2dae", got)
	}
	// A sequence given by the caller reads nothing.
	uuid.SetClockSequence(0x1234)
	if got := uuid.ClockSequence(); got != 0x1234 {
		t.Errorf("ClockSequence() = %#x, want 0x1234", got)
	}
	if src.given != 0xab+4 {
		t.Errorf("the source gave %d bytes, want 4", src.given-0xab)
	}
}

func clockSequencePanic() (text string, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprint(r)
			panicked = true
		}
	}()
	uuid.SetClockSequence(-1)
	return "", false
}

func TestRandomClockSequencePanicsWithTheReadErrorText(t *testing.T) {
	uuid.SetClockSequence(0x0101)
	uuid.SetRand(failingSource{})
	defer uuid.SetRand(nil)
	text, panicked := clockSequencePanic()
	if !panicked {
		t.Fatalf("SetClockSequence(-1) with a failing source did not panic")
	}
	if text != "entropy well is dry" {
		t.Errorf("panic text %q, want %q", text, "entropy well is dry")
	}
	// The failure left the sequence as it was, and a working source works again.
	if got := uuid.ClockSequence(); got != 0x0101 {
		t.Errorf("ClockSequence() after the panic = %#x, want 0x0101", got)
	}
	uuid.SetRand(&countingSource{given: 0x10})
	if _, panicked := clockSequencePanic(); panicked {
		t.Fatalf("SetClockSequence(-1) with a working source panicked")
	}
	if got := uuid.ClockSequence(); got != 0x1011 {
		t.Errorf("ClockSequence() = %#x, want 0x1011", got)
	}
}

func TestRandPoolHoldsSixteenUUIDs(t *testing.T) {
	src := &countingSource{}
	uuid.SetRand(src)
	defer uuid.SetRand(nil)
	uuid.EnableRandPool()
	defer uuid.DisableRandPool()
	for k := 0; k < 16; k++ {
		got, err := uuid.NewRandom()
		if err != nil {
			t.Fatalf("NewRandom %d error %v", k, err)
		}
		if want := wantRandom(16 * k); got != want {
			t.Errorf("pooled UUID %d = %v, want %v", k, got, want)
		}
		if src.given != 256 {
			t.Errorf("after pooled UUID %d the source gave %d bytes, want 256", k, src.given)
		}
	}
	// The seventeenth finds the pool empty and refills it.
	got, err := uuid.NewRandom()
	if err != nil || got != wantRandom(0) {
		t.Errorf("pooled UUID 16 = %v, %v, want %v", got, err, wantRandom(0))
	}
	if src.given != 512 {
		t.Errorf("after the refill the source gave %d bytes, want 512", src.given)
	}
}

func TestDisableRandPoolDiscardsWhatIsLeft(t *testing.T) {
	src := &countingSource{}
	uuid.SetRand(src)
	defer uuid.SetRand(nil)
	uuid.EnableRandPool()
	defer uuid.DisableRandPool()
	first, err := uuid.NewRandom()
	if err != nil || first != wantRandom(0) {
		t.Fatalf("first pooled UUID = %v, %v", first, err)
	}
	if src.given != 256 {
		t.Fatalf("the source gave %d bytes, want 256", src.given)
	}
	// With the pool off each UUID reads its own sixteen bytes.
	uuid.DisableRandPool()
	direct, err := uuid.NewRandom()
	if err != nil || direct != wantRandom(256) {
		t.Errorf("unpooled UUID = %v, %v, want %v", direct, err, wantRandom(256))
	}
	if src.given != 272 {
		t.Errorf("the source gave %d bytes, want 272", src.given)
	}
	// Switched on again, the fifteen UUIDs left before are gone: a refill.
	uuid.EnableRandPool()
	again, err := uuid.NewRandom()
	if err != nil || again != wantRandom(272) {
		t.Errorf("pooled UUID after the switch = %v, %v, want %v", again, err, wantRandom(272))
	}
	if src.given != 528 {
		t.Errorf("the source gave %d bytes, want 528", src.given)
	}
	next, err := uuid.NewRandom()
	if err != nil || next != wantRandom(288) {
		t.Errorf("second pooled UUID after the switch = %v, %v, want %v", next, err, wantRandom(288))
	}
	if src.given != 528 {
		t.Errorf("the source gave %d bytes, want 528", src.given)
	}
	// Disabling twice is the same as once.
	uuid.DisableRandPool()
	uuid.DisableRandPool()
	last, err := uuid.NewRandom()
	if err != nil || last != wantRandom(528) {
		t.Errorf("unpooled UUID after two switches = %v, %v, want %v", last, err, wantRandom(528))
	}
}
