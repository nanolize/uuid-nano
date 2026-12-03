//go:build nanolize

package uuid_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
)

// gregorianToUnix is the number of 100ns ticks between 15 Oct 1582 and
// 1 Jan 1970, the offset between a version 1/6 timestamp and Unix time.
const gregorianToUnix = 122192928000000000

var fixedNode = []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}

// fixState gives the generator a known node ID and clock sequence, so that
// a UUID made for a given time is fully determined.
func fixState(t *testing.T, seq int) {
	t.Helper()
	if !uuid.SetNodeID(fixedNode) {
		t.Fatal("SetNodeID refused a six byte node ID")
	}
	uuid.SetClockSequence(seq)
}

func mustV6At(t *testing.T, at time.Time) uuid.UUID {
	t.Helper()
	id, err := uuid.NewV6WithTime(&at)
	if err != nil {
		t.Fatalf("NewV6WithTime(%v) returned error %v", at, err)
	}
	return id
}

func TestV6WithTimeUnixEpochExactValue(t *testing.T) {
	fixState(t, 0x1234)
	id := mustV6At(t, time.Unix(0, 0))
	if got, want := id.String(), "1b21dd21-3814-6000-9234-010203040506"; got != want {
		t.Errorf("NewV6WithTime(unix epoch) = %s, want %s", got, want)
	}
	if got := id.Version(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
	if got := id.Variant(); got != uuid.RFC4122 {
		t.Errorf("variant = %v, want RFC4122", got)
	}
}

func TestV6WithTimeExactValues(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		want string
	}{
		{"2021-09-01T12:00:00Z", time.Unix(1630497600, 0), "1ec0b1c2-20e6-6000-9234-010203040506"},
		{"2021 with nanoseconds", time.Unix(1630497600, 123456789), "1ec0b1c2-2213-6687-9234-010203040506"},
		{"2124-09-23T03:43:30Z", time.Unix(4883262210, 0), "25f9ad4e-939e-6d00-9234-010203040506"},
		{"one tick after unix epoch", time.Unix(0, 100), "1b21dd21-3814-6001-9234-010203040506"},
		{"largest time with a nanosecond count", time.Unix(0, math.MaxInt64), "2f9cbe68-e628-67ae-9234-010203040506"},
	}
	// The times rise from case to case, so the clock sequence stays as set.
	fixState(t, 0x1234)
	order := []int{3, 0, 1, 4}
	for _, i := range order {
		c := cases[i]
		if got := mustV6At(t, c.at).String(); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
	// A fresh clock sequence for the remaining case, which lies before the last one.
	uuid.SetClockSequence(0x0001)
	uuid.SetClockSequence(0x1234)
	c := cases[2]
	if got := mustV6At(t, c.at).String(); got != c.want {
		t.Errorf("%s: got %s, want %s", c.name, got, c.want)
	}
}

func TestV6LayoutFieldsMostSignificantFirst(t *testing.T) {
	fixState(t, 0x2abc)
	at := time.Unix(1630497600, 123456700)
	id := mustV6At(t, at)

	ts := uint64(at.UnixNano()/100) + gregorianToUnix // 60 bit timestamp, as in version 1
	if got, want := binary.BigEndian.Uint32(id[0:4]), uint32(ts>>28); got != want {
		t.Errorf("time high = %#08x, want %#08x", got, want)
	}
	if got, want := binary.BigEndian.Uint16(id[4:6]), uint16(ts>>12); got != want {
		t.Errorf("time mid = %#04x, want %#04x", got, want)
	}
	if got, want := binary.BigEndian.Uint16(id[6:8]), uint16(ts&0x0fff)|0x6000; got != want {
		t.Errorf("version and time low = %#04x, want %#04x", got, want)
	}
	if got, want := binary.BigEndian.Uint16(id[8:10]), uint16(0x2abc|0x8000); got != want {
		t.Errorf("clock sequence field = %#04x, want %#04x", got, want)
	}
	if got := id[10:16]; !bytes.Equal(got, fixedNode) {
		t.Errorf("node field = %x, want %x", got, fixedNode)
	}
	if got, want := id.Time(), uuid.Time(ts); got != want {
		t.Errorf("Time() = %d, want %d", got, want)
	}
	if got := id.ClockSequence(); got != 0x2abc {
		t.Errorf("ClockSequence() = %#x, want 0x2abc", got)
	}
	if got := id.NodeID(); !bytes.Equal(got, fixedNode) {
		t.Errorf("NodeID() = %x, want %x", got, fixedNode)
	}
}

// The same 60 bit timestamp, clock sequence and node as a version 1 UUID:
// rearranging the timestamp into the version 1 layout gives a version 1
// UUID that reports the same time, clock sequence and node.
func TestV6FieldsRearrangedAreVersion1(t *testing.T) {
	fixState(t, 0x0777)
	at := time.Unix(1700000000, 987654300)
	v6 := mustV6At(t, at)

	ts := uint64(binary.BigEndian.Uint32(v6[0:4]))<<28 |
		uint64(binary.BigEndian.Uint16(v6[4:6]))<<12 |
		uint64(binary.BigEndian.Uint16(v6[6:8])&0x0fff)
	var v1 uuid.UUID
	binary.BigEndian.PutUint32(v1[0:], uint32(ts))
	binary.BigEndian.PutUint16(v1[4:], uint16(ts>>32))
	binary.BigEndian.PutUint16(v1[6:], uint16(ts>>48)&0x0fff|0x1000)
	copy(v1[8:], v6[8:])

	if v1.Version() != 1 {
		t.Fatalf("rearranged UUID has version %d, want 1", v1.Version())
	}
	if got, want := v1.Time(), v6.Time(); got != want {
		t.Errorf("version 1 time = %d, version 6 time = %d", got, want)
	}
	sec, nsec := v6.Time().UnixTime()
	if sec != 1700000000 || nsec != 987654300 {
		t.Errorf("UnixTime() = %d, %d, want 1700000000, 987654300", sec, nsec)
	}
	if v1.ClockSequence() != 0x0777 || v6.ClockSequence() != 0x0777 {
		t.Errorf("clock sequences = %#x and %#x, want 0x777", v1.ClockSequence(), v6.ClockSequence())
	}
	if !bytes.Equal(v1.NodeID(), fixedNode) || !bytes.Equal(v6.NodeID(), fixedNode) {
		t.Errorf("node IDs = %x and %x, want %x", v1.NodeID(), v6.NodeID(), fixedNode)
	}
}

func TestV6SubTickNanosecondsAreDropped(t *testing.T) {
	fixState(t, 0x1234)
	// 99ns is less than one 100ns tick, 199ns is one tick.
	a := mustV6At(t, time.Unix(1630497600, 99))
	if got, want := a.String(), "1ec0b1c2-20e6-6000-9234-010203040506"; got != want {
		t.Errorf("99ns past the second: got %s, want %s", got, want)
	}
	b := mustV6At(t, time.Unix(1630497600, 199))
	if got, want := b.String(), "1ec0b1c2-20e6-6001-9234-010203040506"; got != want {
		t.Errorf("199ns past the second: got %s, want %s", got, want)
	}
}

func TestV6TimeZoneDoesNotChangeTimestamp(t *testing.T) {
	fixState(t, 0x1234)
	plus4 := time.Date(2021, 9, 1, 16, 0, 0, 0, time.FixedZone("plus4", 4*3600))
	id := mustV6At(t, plus4)
	// 16:00 at +04:00 is 12:00 UTC.
	if got, want := id.String(), "1ec0b1c2-20e6-6000-9234-010203040506"; got != want {
		t.Errorf("16:00+04:00: got %s, want %s", got, want)
	}
	minus12 := time.Date(2021, 9, 1, 0, 0, 0, 0, time.FixedZone("minus12", -12*3600))
	id2 := mustV6At(t, minus12)
	if got, want := id2.Time(), id.Time(); got != want {
		t.Errorf("00:00-12:00 has time %d, want %d as for 12:00 UTC", got, want)
	}
}

// Version 6 UUIDs sort by time: for rising times the UUIDs rise too, as
// bytes and as text, also where the low bits of the time fall.
func TestV6SortsByTime(t *testing.T) {
	fixState(t, 0x3fff)
	times := []time.Time{
		time.Unix(0, 0),
		time.Unix(0, 100),
		time.Unix(0, 409500),     // low 12 bits all set
		time.Unix(0, 409600),     // carry into time mid, low 12 bits zero
		time.Unix(20, 963327900), // one tick below a carry into time high
		time.Unix(20, 963328000), // carry into time high, mid and low zero
		time.Unix(1630497600, 0),
		time.Unix(1630497600, 100),
		time.Unix(4883262210, 0),
		time.Unix(0, math.MaxInt64),
	}
	ids := make([]uuid.UUID, 0, len(times))
	for _, at := range times {
		ids = append(ids, mustV6At(t, at))
	}
	if len(ids) != len(times) {
		t.Fatalf("made %d UUIDs for %d times", len(ids), len(times))
	}
	for i := 1; i < len(ids); i++ {
		if c := bytes.Compare(ids[i-1][:], ids[i][:]); c >= 0 {
			t.Errorf("UUID %d (%s) does not sort before UUID %d (%s) as bytes", i-1, ids[i-1], i, ids[i])
		}
		if !(ids[i-1].String() < ids[i].String()) {
			t.Errorf("UUID %d (%s) does not sort before UUID %d (%s) as text", i-1, ids[i-1], i, ids[i])
		}
		if c := uuid.Compare(ids[i-1], ids[i]); c != -1 {
			t.Errorf("Compare(UUID %d, UUID %d) = %d, want -1", i-1, i, c)
		}
		if !(ids[i-1].Time() < ids[i].Time()) {
			t.Errorf("Time() of UUID %d is %d, of UUID %d is %d: not rising", i-1, ids[i-1].Time(), i, ids[i].Time())
		}
	}
	if got, want := ids[3].String(), "1b21dd21-3815-6000-bfff-010203040506"; got != want {
		t.Errorf("carry into time mid: got %s, want %s", got, want)
	}
	if got, want := ids[4].String(), "1b21dd21-ffff-6fff-bfff-010203040506"; got != want {
		t.Errorf("below carry into time high: got %s, want %s", got, want)
	}
	if got, want := ids[5].String(), "1b21dd22-0000-6000-bfff-010203040506"; got != want {
		t.Errorf("carry into time high: got %s, want %s", got, want)
	}
}

// The clock sequence is the version 1 one: it stays while the time rises and
// steps by one when the time stands still or goes back.
func TestV6ClockSequenceStepsWhenTimeDoesNotRise(t *testing.T) {
	fixState(t, 0x1234)
	base := time.Unix(1630497600, 0)

	first := mustV6At(t, base)
	if got, want := first.String(), "1ec0b1c2-20e6-6000-9234-010203040506"; got != want {
		t.Errorf("first: got %s, want %s", got, want)
	}
	same := mustV6At(t, base)
	if got, want := same.String(), "1ec0b1c2-20e6-6000-9235-010203040506"; got != want {
		t.Errorf("same time again: got %s, want %s", got, want)
	}
	later := mustV6At(t, base.Add(100*time.Nanosecond))
	if got, want := later.String(), "1ec0b1c2-20e6-6001-9235-010203040506"; got != want {
		t.Errorf("one tick later: got %s, want %s", got, want)
	}
	earlier := mustV6At(t, base.Add(-time.Hour))
	if got, want := earlier.ClockSequence(), 0x1236; got != want {
		t.Errorf("an hour earlier: clock sequence %#x, want %#x", got, want)
	}
	if got, want := earlier.Time(), first.Time()-36000000000; got != want {
		t.Errorf("an hour earlier: time %d, want %d", got, want)
	}
	if got := uuid.ClockSequence(); got != 0x1236 {
		t.Errorf("package clock sequence after the calls = %#x, want 0x1236", got)
	}
}

func TestV6ClockSequenceWrapsWithin14Bits(t *testing.T) {
	fixState(t, 0x3fff)
	at := time.Unix(1630497600, 0)
	a := mustV6At(t, at)
	if got, want := a.String(), "1ec0b1c2-20e6-6000-bfff-010203040506"; got != want {
		t.Errorf("clock sequence 0x3fff: got %s, want %s", got, want)
	}
	b := mustV6At(t, at)
	if got, want := b.String(), "1ec0b1c2-20e6-6000-8000-010203040506"; got != want {
		t.Errorf("same time after clock sequence 0x3fff: got %s, want %s", got, want)
	}
	if got := b.Variant(); got != uuid.RFC4122 {
		t.Errorf("variant after the wrap = %v, want RFC4122", got)
	}
}

// For one time there are 16384 different UUIDs, one for each clock sequence.
func TestV6SameTimeGivesOneUUIDPerClockSequence(t *testing.T) {
	fixState(t, 0)
	at := time.Unix(1630497600, 0)
	seen := make(map[uuid.UUID]bool)
	seqs := make(map[int]bool)
	for i := 0; i < 16384; i++ {
		id := mustV6At(t, at)
		if id.Version() != 6 {
			t.Fatalf("UUID %d has version %d, want 6", i, id.Version())
		}
		if got := id.ClockSequence(); got != i {
			t.Fatalf("UUID %d has clock sequence %d, want %d", i, got, i)
		}
		seen[id] = true
		seqs[id.ClockSequence()] = true
	}
	if len(seen) != 16384 {
		t.Errorf("got %d different UUIDs for one time, want 16384", len(seen))
	}
	if len(seqs) != 16384 {
		t.Errorf("got %d different clock sequences, want 16384", len(seqs))
	}
}

func TestV6UsesNodeIDSetByCaller(t *testing.T) {
	uuid.SetClockSequence(0x0042)
	if !uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11, 0x22}) {
		t.Fatal("SetNodeID refused an eight byte node ID")
	}
	a := mustV6At(t, time.Unix(1630497600, 0))
	if got, want := a.String(), "1ec0b1c2-20e6-6000-8042-aabbccddeeff"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// A new node ID shows in the next UUID.
	if !uuid.SetNodeID([]byte{0, 0, 0, 0, 0, 1}) {
		t.Fatal("SetNodeID refused a six byte node ID")
	}
	b := mustV6At(t, time.Unix(1630497601, 0))
	if got, want := b.String(), "1ec0b1c2-2a6f-6680-8042-000000000001"; got != want {
		t.Errorf("after a new node ID: got %s, want %s", got, want)
	}
}

// Without a node ID or a clock sequence set, the first UUID sets both, and
// the package reports the ones the UUID holds.
func TestV6SetsNodeAndClockSequenceWhenUnset(t *testing.T) {
	at := time.Unix(1630497600, 0)
	id, err := uuid.NewV6WithTime(&at)
	if err != nil {
		t.Fatalf("NewV6WithTime returned error %v", err)
	}
	if got := id.Version(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
	if got := id.Variant(); got != uuid.RFC4122 {
		t.Errorf("variant = %v, want RFC4122", got)
	}
	if got, want := id.Time(), uuid.Time(138497904000000000); got != want {
		t.Errorf("Time() = %d, want %d", got, want)
	}
	if got, want := id.String()[:19], "1ec0b1c2-20e6-6000-"; got != want {
		t.Errorf("time fields = %s, want %s", got, want)
	}
	if got, want := id.NodeID(), uuid.NodeID(); !bytes.Equal(got, want) {
		t.Errorf("node of the UUID = %x, package node ID = %x", got, want)
	}
	if uuid.NodeInterface() == "" {
		t.Error("NodeInterface() is empty after a version 6 UUID was made")
	}
	if got, want := id.ClockSequence(), uuid.ClockSequence(); got != want {
		t.Errorf("clock sequence of the UUID = %#x, package clock sequence = %#x", got, want)
	}
}

func TestNewV6FieldsFromPackageState(t *testing.T) {
	fixState(t, 0x1234)
	id, err := uuid.NewV6()
	if err != nil {
		t.Fatalf("NewV6 returned error %v", err)
	}
	if got := id.Version(); got != 6 {
		t.Errorf("version = %d, want 6", got)
	}
	if got := id.Variant(); got != uuid.RFC4122 {
		t.Errorf("variant = %v, want RFC4122", got)
	}
	if got, want := id.String()[19:], "9234-010203040506"; got != want {
		t.Errorf("clock sequence and node = %s, want %s", got, want)
	}
	if got, want := id[6]&0xf0, byte(0x60); got != want {
		t.Errorf("high nibble of byte 6 = %#x, want %#x", got, want)
	}
}

// Two UUIDs made one after the other are different, hold the same node and
// differ in time or in clock sequence.
func TestNewV6TwiceGivesDifferentUUIDs(t *testing.T) {
	fixState(t, 0x0001)
	a, err := uuid.NewV6()
	if err != nil {
		t.Fatalf("first NewV6 returned error %v", err)
	}
	b, err := uuid.NewV6()
	if err != nil {
		t.Fatalf("second NewV6 returned error %v", err)
	}
	if a == b {
		t.Errorf("two calls of NewV6 gave the same UUID %s", a)
	}
	if a.Version() != 6 || b.Version() != 6 {
		t.Errorf("versions = %d and %d, want 6 and 6", a.Version(), b.Version())
	}
	if !bytes.Equal(a.NodeID(), fixedNode) || !bytes.Equal(b.NodeID(), fixedNode) {
		t.Errorf("node IDs = %x and %x, want %x", a.NodeID(), b.NodeID(), fixedNode)
	}
	if a.Time() == b.Time() && a.ClockSequence() == b.ClockSequence() {
		t.Errorf("same time %d and same clock sequence %#x in two UUIDs", a.Time(), a.ClockSequence())
	}
}
