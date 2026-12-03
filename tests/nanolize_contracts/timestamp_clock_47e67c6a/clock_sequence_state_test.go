//go:build nanolize

package timestamp_clock_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// Number of 100 nanosecond intervals between 15 October 1582 and the Unix
// epoch, as the contract states it.
const unixEpochAsTime = 122192928000000000

// A fixed instant: 2024-10-15T09:32:23.123456789Z.
func fixedInstant() time.Time {
	return time.Date(2024, time.October, 15, 9, 32, 23, 123456789, time.UTC)
}

// startClock gives the package clock a known sequence and no last time. It
// sets another sequence first, so that the second call is a change whatever
// the sequence was before, and a change forgets the last returned time.
func startClock(t *testing.T, seq int) {
	t.Helper()
	if !uuid.SetNodeID([]byte{1, 2, 3, 4, 5, 6}) {
		t.Fatal("SetNodeID refused a 6 byte id")
	}
	uuid.SetClockSequence(seq ^ 1)
	uuid.SetClockSequence(seq)
}

// sequenceAt asks for a time based UUID at the given instant and returns the
// clock sequence that the package clock gave it.
func sequenceAt(t *testing.T, at time.Time) int {
	t.Helper()
	u, err := uuid.NewV6WithTime(&at)
	if err != nil {
		t.Fatalf("NewV6WithTime(%v) failed: %v", at, err)
	}
	return u.ClockSequence()
}

type constantReader byte

func (c constantReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(c)
	}
	return len(p), nil
}

func TestSetClockSequenceKeepsLowFourteenBits(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{0, 0},
		{1, 1},
		{0x1234, 0x1234},
		{0x3fff, 0x3fff},
		{0x4000, 0},
		{0x4001, 1},
		{0x8000, 0},
		{0xffff, 0x3fff},
		{0x12345, 0x2345},
		{-2, 0x3ffe},
	}
	for _, c := range cases {
		uuid.SetClockSequence(c.in)
		if got := uuid.ClockSequence(); got != c.want {
			t.Errorf("after SetClockSequence(%#x) ClockSequence() = %#x, want %#x", c.in, got, c.want)
		}
	}
}

func TestGetTimeReturnsSequenceWithVariantBit(t *testing.T) {
	startClock(t, 0x1234)
	_, seq, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if seq != 0x9234 {
		t.Errorf("GetTime sequence = %#x, want 0x9234", seq)
	}
	if got := uuid.ClockSequence(); got != 0x1234 {
		t.Errorf("ClockSequence() = %#x, want 0x1234", got)
	}
}

func TestGetTimeWithSequenceZeroReturnsVariantBitAlone(t *testing.T) {
	startClock(t, 0)
	_, seq, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if seq != 0x8000 {
		t.Errorf("GetTime sequence = %#x, want 0x8000", seq)
	}
	if got := uuid.ClockSequence(); got != 0 {
		t.Errorf("ClockSequence() = %#x, want 0", got)
	}
}

func TestRequestedTimeIsReturnedInHundredNanosecondIntervals(t *testing.T) {
	startClock(t, 0x0042)
	at := fixedInstant()
	u, err := uuid.NewV6WithTime(&at)
	if err != nil {
		t.Fatalf("NewV6WithTime failed: %v", err)
	}
	// 1728984743 seconds and 1234567 intervals after the Unix epoch; the
	// last 89 nanoseconds do not fill an interval.
	want := uuid.Time(1728984743*10000000 + 1234567 + unixEpochAsTime)
	if got := u.Time(); got != want {
		t.Errorf("Time() = %d, want %d", int64(got), int64(want))
	}
	sec, nsec := u.Time().UnixTime()
	if sec != 1728984743 || nsec != 123456700 {
		t.Errorf("UnixTime() = (%d, %d), want (1728984743, 123456700)", sec, nsec)
	}
	if got := u.ClockSequence(); got != 0x0042 {
		t.Errorf("ClockSequence() = %#x, want 0x42", got)
	}
}

func TestUnixEpochIsRequestedAsItsGregorianCount(t *testing.T) {
	startClock(t, 7)
	at := time.Unix(0, 0)
	u, err := uuid.NewV6WithTime(&at)
	if err != nil {
		t.Fatalf("NewV6WithTime failed: %v", err)
	}
	if got := u.Time(); got != uuid.Time(unixEpochAsTime) {
		t.Errorf("Time() = %d, want %d", int64(got), int64(unixEpochAsTime))
	}
	sec, nsec := u.Time().UnixTime()
	if sec != 0 || nsec != 0 {
		t.Errorf("UnixTime() = (%d, %d), want (0, 0)", sec, nsec)
	}
}

func TestSameTimeAdvancesSequenceByOneEachCall(t *testing.T) {
	startClock(t, 0x1234)
	at := fixedInstant()
	for i, want := range []int{0x1234, 0x1235, 0x1236, 0x1237} {
		if got := sequenceAt(t, at); got != want {
			t.Errorf("call %d at the same time: sequence = %#x, want %#x", i+1, got, want)
		}
	}
	if got := uuid.ClockSequence(); got != 0x1237 {
		t.Errorf("ClockSequence() = %#x, want 0x1237", got)
	}
}

func TestLaterTimeKeepsSequenceAndEarlierTimeAdvancesIt(t *testing.T) {
	startClock(t, 0x0100)
	at := fixedInstant()
	if got := sequenceAt(t, at); got != 0x0100 {
		t.Errorf("first call: sequence = %#x, want 0x100", got)
	}
	// One interval later: the sequence stays.
	if got := sequenceAt(t, at.Add(100*time.Nanosecond)); got != 0x0100 {
		t.Errorf("one interval later: sequence = %#x, want 0x100", got)
	}
	// An hour later: the sequence stays.
	if got := sequenceAt(t, at.Add(time.Hour)); got != 0x0100 {
		t.Errorf("an hour later: sequence = %#x, want 0x100", got)
	}
	// Back to the first instant, which is earlier than the last one.
	if got := sequenceAt(t, at); got != 0x0101 {
		t.Errorf("earlier time: sequence = %#x, want 0x101", got)
	}
	// One interval before that.
	if got := sequenceAt(t, at.Add(-100*time.Nanosecond)); got != 0x0102 {
		t.Errorf("one interval earlier: sequence = %#x, want 0x102", got)
	}
	// Later than the last returned time again, though earlier than the
	// latest time ever returned: only the last one counts.
	if got := sequenceAt(t, at); got != 0x0102 {
		t.Errorf("later than the last time: sequence = %#x, want 0x102", got)
	}
}

func TestTimeWithinTheSameIntervalIsNotLater(t *testing.T) {
	startClock(t, 0x0200)
	// 123456700 and 123456799 nanoseconds are the same 100ns interval.
	at := time.Date(2024, time.October, 15, 9, 32, 23, 123456700, time.UTC)
	if got := sequenceAt(t, at); got != 0x0200 {
		t.Errorf("first call: sequence = %#x, want 0x200", got)
	}
	if got := sequenceAt(t, at.Add(99*time.Nanosecond)); got != 0x0201 {
		t.Errorf("99ns later, same interval: sequence = %#x, want 0x201", got)
	}
	if got := sequenceAt(t, at.Add(100*time.Nanosecond)); got != 0x0201 {
		t.Errorf("next interval: sequence = %#x, want 0x201", got)
	}
}

func TestSequenceWrapsWithinFourteenBits(t *testing.T) {
	startClock(t, 0x3ffe)
	at := fixedInstant()
	for i, want := range []int{0x3ffe, 0x3fff, 0, 1} {
		u, err := uuid.NewV6WithTime(&at)
		if err != nil {
			t.Fatalf("NewV6WithTime failed: %v", err)
		}
		if got := u.ClockSequence(); got != want {
			t.Errorf("call %d: sequence = %#x, want %#x", i+1, got, want)
		}
		// The variant bit stays set through the wrap.
		if u[8]&0xc0 != 0x80 {
			t.Errorf("call %d: byte 8 = %#x, want the variant bits 10", i+1, u[8])
		}
	}
	if got := uuid.ClockSequence(); got != 1 {
		t.Errorf("ClockSequence() = %#x, want 1", got)
	}
}

func TestChangingSequenceForgetsLastTime(t *testing.T) {
	startClock(t, 5)
	at := fixedInstant()
	if got := sequenceAt(t, at); got != 5 {
		t.Errorf("first call: sequence = %d, want 5", got)
	}
	uuid.SetClockSequence(9)
	// The same time again is not counted as going backwards.
	if got := sequenceAt(t, at); got != 9 {
		t.Errorf("after SetClockSequence(9): sequence = %d, want 9", got)
	}
	// Now it is the last returned time.
	if got := sequenceAt(t, at); got != 10 {
		t.Errorf("same time once more: sequence = %d, want 10", got)
	}
}

func TestSettingTheCurrentSequenceKeepsLastTime(t *testing.T) {
	startClock(t, 5)
	at := fixedInstant()
	if got := sequenceAt(t, at); got != 5 {
		t.Errorf("first call: sequence = %d, want 5", got)
	}
	// No change of the sequence: the last time is remembered.
	uuid.SetClockSequence(5)
	if got := sequenceAt(t, at); got != 6 {
		t.Errorf("after setting the same sequence: sequence = %d, want 6", got)
	}
	// 0x4006 has the low 14 bits of the current sequence 6: no change either.
	uuid.SetClockSequence(0x4006)
	if got := sequenceAt(t, at); got != 7 {
		t.Errorf("after setting the same low 14 bits: sequence = %d, want 7", got)
	}
}

func TestGetTimeAfterALaterRequestedTimeAdvancesSequence(t *testing.T) {
	startClock(t, 0x0300)
	// A requested time far after now: every GetTime that follows is not
	// later than the last returned time.
	future := time.Date(2200, time.January, 1, 0, 0, 0, 0, time.UTC)
	if got := sequenceAt(t, future); got != 0x0300 {
		t.Errorf("first call: sequence = %#x, want 0x300", got)
	}
	_, seq, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if seq != 0x8301 {
		t.Errorf("GetTime sequence = %#x, want 0x8301", seq)
	}
	if got := uuid.ClockSequence(); got != 0x0301 {
		t.Errorf("ClockSequence() = %#x, want 0x301", got)
	}
}

func TestGetTimeBecomesTheLastReturnedTime(t *testing.T) {
	startClock(t, 0x0400)
	_, seq, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if seq != 0x8400 {
		t.Errorf("GetTime sequence = %#x, want 0x8400", seq)
	}
	// One second after the Unix epoch is not later than what GetTime returned.
	past := time.Unix(1, 0)
	if got := sequenceAt(t, past); got != 0x0401 {
		t.Errorf("past time after GetTime: sequence = %#x, want 0x401", got)
	}
	// And now is later than that past time: the sequence stays.
	_, seq, err = uuid.GetTime()
	if err != nil {
		t.Fatalf("second GetTime failed: %v", err)
	}
	if seq != 0x8401 {
		t.Errorf("second GetTime sequence = %#x, want 0x8401", seq)
	}
}

func TestSetClockSequenceMinusOneDrawsFromTheRandomSource(t *testing.T) {
	defer uuid.SetRand(nil)
	startClock(t, 0x0155)
	// Every random bit is one: so is every bit of the 14 bit sequence.
	uuid.SetRand(constantReader(0xff))
	uuid.SetClockSequence(-1)
	if got := uuid.ClockSequence(); got != 0x3fff {
		t.Errorf("with random bits all one: ClockSequence() = %#x, want 0x3fff", got)
	}
	// Every random bit is zero: the sequence is 0, and it stays 0 when read.
	uuid.SetRand(constantReader(0))
	uuid.SetClockSequence(-1)
	if got := uuid.ClockSequence(); got != 0 {
		t.Errorf("with random bits all zero: ClockSequence() = %#x, want 0", got)
	}
	_, seq, err := uuid.GetTime()
	if err != nil {
		t.Fatalf("GetTime failed: %v", err)
	}
	if seq != 0x8000 {
		t.Errorf("GetTime sequence = %#x, want 0x8000", seq)
	}
}

func TestRandomSequenceIsFourteenBitsAndStable(t *testing.T) {
	startClock(t, 0x0155)
	uuid.SetClockSequence(-1)
	first := uuid.ClockSequence()
	if first < 0 || first > 0x3fff {
		t.Fatalf("ClockSequence() = %#x, want a 14 bit number", first)
	}
	if again := uuid.ClockSequence(); again != first {
		t.Errorf("ClockSequence() changed without a request: %#x then %#x", first, again)
	}
	at := fixedInstant()
	if got := sequenceAt(t, at); got != first {
		t.Errorf("sequence of the first UUID = %#x, want %#x", got, first)
	}
	if got, want := sequenceAt(t, at), (first+1)&0x3fff; got != want {
		t.Errorf("sequence at the same time = %#x, want %#x", got, want)
	}
}
