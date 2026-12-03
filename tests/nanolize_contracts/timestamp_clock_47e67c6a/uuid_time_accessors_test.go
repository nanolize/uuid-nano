//go:build nanolize

package timestamp_clock_test

import (
	"testing"

	"github.com/google/uuid"
)

// Number of 100 nanosecond intervals between 15 October 1582 and the Unix
// epoch, as the contract states it.
const gregorianToUnix = 122192928000000000

func mustParse(t *testing.T, s string) uuid.UUID {
	t.Helper()
	u, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q) failed: %v", s, err)
	}
	return u
}

func checkUnixTime(t *testing.T, in uuid.Time, wantSec, wantNsec int64) {
	t.Helper()
	sec, nsec := in.UnixTime()
	if sec != wantSec || nsec != wantNsec {
		t.Errorf("Time(%d).UnixTime() = (%d, %d), want (%d, %d)", int64(in), sec, nsec, wantSec, wantNsec)
	}
}

func TestUnixTimeOfUnixEpochIsZero(t *testing.T) {
	checkUnixTime(t, uuid.Time(gregorianToUnix), 0, 0)
}

func TestUnixTimeOneIntervalEitherSideOfUnixEpoch(t *testing.T) {
	// One 100ns interval after the Unix epoch.
	checkUnixTime(t, uuid.Time(gregorianToUnix+1), 0, 100)
	// One 100ns interval before it: the remainder keeps the sign.
	checkUnixTime(t, uuid.Time(gregorianToUnix-1), 0, -100)
	// Largest sub-second value and the first full second.
	checkUnixTime(t, uuid.Time(gregorianToUnix+9999999), 0, 999999900)
	checkUnixTime(t, uuid.Time(gregorianToUnix+10000000), 1, 0)
	checkUnixTime(t, uuid.Time(gregorianToUnix-10000000), -1, 0)
	checkUnixTime(t, uuid.Time(gregorianToUnix-10000001), -1, -100)
}

func TestUnixTimeOfZeroTimeIsGregorianEpoch(t *testing.T) {
	// Time 0 is 15 October 1582, 12219292800 seconds before 1 January 1970.
	checkUnixTime(t, uuid.Time(0), -12219292800, 0)
	checkUnixTime(t, uuid.Time(1), -12219292799, -999999900)
}

func TestUnixTimeTypicalAndLargestValues(t *testing.T) {
	checkUnixTime(t, uuid.Time(138648505420000000), 1645557742, 0)
	checkUnixTime(t, uuid.Time(138026754106196469), 1583382610, 619646900)
	// Largest time a 60 bit UUID timestamp can hold.
	checkUnixTime(t, uuid.Time(0x0fffffffffffffff), 103072857660, 684697500)
	// Largest value of the type.
	checkUnixTime(t, uuid.Time(0x7fffffffffffffff), 910117910885, 477580700)
}

func TestTimeOfVersion1UUID(t *testing.T) {
	u := mustParse(t, "c232ab00-9414-11ec-b3c8-9f6bdeced846")
	if got := u.Time(); got != uuid.Time(0x1ec9414c232ab00) {
		t.Errorf("Time() = %#x, want 0x1ec9414c232ab00", int64(got))
	}
	checkUnixTime(t, u.Time(), 1645557742, 0)
}

func TestTimeOfVersion6UUIDEqualsVersion1WithSameTimestamp(t *testing.T) {
	v6 := mustParse(t, "1ec9414c-232a-6b00-b3c8-9f6bdeced846")
	v1 := mustParse(t, "c232ab00-9414-11ec-b3c8-9f6bdeced846")
	if got := v6.Time(); got != uuid.Time(138648505420000000) {
		t.Errorf("v6 Time() = %d, want 138648505420000000", int64(got))
	}
	if v6.Time() != v1.Time() {
		t.Errorf("v6 Time() = %d, v1 Time() = %d, want equal", int64(v6.Time()), int64(v1.Time()))
	}
}

func TestTimeOfVersion6UUIDUsesAllSixtyBits(t *testing.T) {
	// time_high = 0x12345678, time_mid = 0x9abc, low 12 bits = 0xdef.
	u := mustParse(t, "12345678-9abc-6def-8000-000000000000")
	if got := u.Time(); got != uuid.Time(0x123456789abcdef) {
		t.Errorf("Time() = %#x, want 0x123456789abcdef", int64(got))
	}
	// The same bytes read as version 1 put the fields in the other order.
	u1 := mustParse(t, "12345678-9abc-1def-8000-000000000000")
	if got := u1.Time(); got != uuid.Time(0xdef9abc12345678) {
		t.Errorf("Time() = %#x, want 0xdef9abc12345678", int64(got))
	}
}

func TestTimeOfVersion7UUIDIsMillisecondsSinceUnixEpoch(t *testing.T) {
	u := mustParse(t, "017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	// 0x017f22e279b0 = 1645557742000 milliseconds since the Unix epoch.
	want := uuid.Time(1645557742000*10000 + gregorianToUnix)
	if got := u.Time(); got != want {
		t.Errorf("Time() = %d, want %d", int64(got), int64(want))
	}
	checkUnixTime(t, u.Time(), 1645557742, 0)
}

func TestTimeOfVersion7UUIDIgnoresBitsBelowTheMillisecond(t *testing.T) {
	// Only the first 48 bits are time: the 12 bits after the version do not count.
	a := mustParse(t, "00000000-0001-7000-8000-000000000000")
	b := mustParse(t, "00000000-0001-7fff-bfff-ffffffffffff")
	if got := a.Time(); got != uuid.Time(gregorianToUnix+10000) {
		t.Errorf("Time() = %d, want %d", int64(got), int64(gregorianToUnix+10000))
	}
	if a.Time() != b.Time() {
		t.Errorf("Time() differs with the bits after the version: %d and %d", int64(a.Time()), int64(b.Time()))
	}
	checkUnixTime(t, a.Time(), 0, 1000000)
	// Zero milliseconds is the Unix epoch itself.
	zero := mustParse(t, "00000000-0000-7000-8000-000000000000")
	checkUnixTime(t, zero.Time(), 0, 0)
}

func TestTimeOfLargestVersion7Timestamp(t *testing.T) {
	u := mustParse(t, "ffffffff-ffff-7000-8000-000000000000")
	want := uuid.Time(281474976710655*10000 + gregorianToUnix)
	if got := u.Time(); got != want {
		t.Errorf("Time() = %d, want %d", int64(got), int64(want))
	}
	checkUnixTime(t, u.Time(), 281474976710, 655000000)
}

func TestTimeOfVersion2UUIDReadsFieldsLikeVersion1(t *testing.T) {
	u := mustParse(t, "000001f5-5e9a-21ea-9e00-0242ac130003")
	if got := u.Time(); got != uuid.Time(0x1ea5e9a000001f5) {
		t.Errorf("Time() = %#x, want 0x1ea5e9a000001f5", int64(got))
	}
	if got := u.ClockSequence(); got != 0x1e00 {
		t.Errorf("ClockSequence() = %#x, want 0x1e00", got)
	}
}

func TestTimeAndClockSequenceOfNilUUIDAreZero(t *testing.T) {
	if got := uuid.Nil.Time(); got != 0 {
		t.Errorf("Nil.Time() = %d, want 0", int64(got))
	}
	if got := uuid.Nil.ClockSequence(); got != 0 {
		t.Errorf("Nil.ClockSequence() = %d, want 0", got)
	}
}

func TestTimeAndClockSequenceOfMaxUUID(t *testing.T) {
	// The version nibble is not part of the time: 60 bits remain.
	if got := uuid.Max.Time(); got != uuid.Time(0x0fffffffffffffff) {
		t.Errorf("Max.Time() = %#x, want 0x0fffffffffffffff", int64(got))
	}
	// The clock sequence is 14 bits.
	if got := uuid.Max.ClockSequence(); got != 0x3fff {
		t.Errorf("Max.ClockSequence() = %#x, want 0x3fff", got)
	}
}

func TestClockSequenceOfUUIDDropsVariantBits(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"c232ab00-9414-11ec-b3c8-9f6bdeced846", 0x33c8},
		{"1ec9414c-232a-6b00-b3c8-9f6bdeced846", 0x33c8},
		{"00000000-0000-1000-8000-000000000000", 0},
		{"00000000-0000-1000-8001-000000000000", 1},
		{"00000000-0000-1000-bfff-000000000000", 0x3fff},
		{"00000000-0000-1000-c000-000000000000", 0},
		{"00000000-0000-1000-7fff-000000000000", 0x3fff},
		{"00000000-0000-1000-1234-000000000000", 0x1234},
	}
	for _, c := range cases {
		u := mustParse(t, c.in)
		if got := u.ClockSequence(); got != c.want {
			t.Errorf("%s ClockSequence() = %#x, want %#x", c.in, got, c.want)
		}
	}
}
