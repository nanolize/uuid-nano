//go:build nanolize

package timestamp_clock_scenarios

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"nanolize"

	"github.com/google/uuid"
)

// sequenceAt asks for a time based UUID at the given instant and shows the
// time and the clock sequence that the package clock gave it.
func sequenceAt(b *strings.Builder, label string, at time.Time) {
	u, err := uuid.NewV6WithTime(&at)
	if err != nil {
		fmt.Fprintf(b, "%s error: %v\n", label, err)
		return
	}
	sec, nsec := u.Time().UnixTime()
	fmt.Fprintf(b, "%s time=%d unix_sec=%d unix_nsec=%d uuid_sequence=%d package_sequence=%d\n",
		label, int64(u.Time()), sec, nsec, u.ClockSequence(), uuid.ClockSequence())
}

// firstClockSequenceOrPanic shows the package's clock sequence, or the
// message of the panic that asking for it ended with.
func firstClockSequenceOrPanic() (shown string) {
	defer func() {
		if r := recover(); r != nil {
			shown = fmt.Sprintf("panic: %v", r)
		}
	}()
	return fmt.Sprintf("clock_sequence=%d", uuid.ClockSequence())
}

func init() {
	nanolize.Scenario("first_clock_sequence_with_fixed_random_bytes", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(bytes.NewReader([]byte{0xab, 0xcd, 0x11, 0x22}))
		first := uuid.ClockSequence()
		second := uuid.ClockSequence()
		return fmt.Sprintf("first=%d second=%d", first, second)
	})

	nanolize.Scenario("first_get_time_with_fixed_random_bytes", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(bytes.NewReader([]byte{0x12, 0x34, 0x56, 0x78}))
		_, seq, err := uuid.GetTime()
		return fmt.Sprintf("get_time_sequence=%d err=%v clock_sequence=%d", seq, err, uuid.ClockSequence())
	})

	nanolize.Scenario("set_minus_one_three_times_with_fixed_random_bytes", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(bytes.NewReader([]byte{0x01, 0x02, 0xfe, 0xff, 0x40, 0x00, 0x99, 0x99}))
		var b strings.Builder
		for i := 1; i <= 3; i++ {
			uuid.SetClockSequence(-1)
			fmt.Fprintf(&b, "draw %d: clock_sequence=%d\n", i, uuid.ClockSequence())
		}
		return b.String()
	})

	nanolize.Scenario("first_clock_sequence_with_empty_random_source", func() string {
		defer uuid.SetRand(nil)
		uuid.SetRand(bytes.NewReader(nil))
		return firstClockSequenceOrPanic()
	})

	nanolize.Scenario("set_clock_sequence_extreme_values", func() string {
		var b strings.Builder
		for _, in := range []int{
			-2147483648,
			-16385,
			-16384,
			-16383,
			-3,
			-2,
			0,
			1,
			16383,
			16384,
			16385,
			32767,
			32768,
			65535,
			65536,
			1073741829,
			2147483647,
		} {
			uuid.SetClockSequence(in)
			_, seq, err := uuid.GetTime()
			fmt.Fprintf(&b, "set %d: clock_sequence=%d get_time_sequence=%d err=%v\n", in, uuid.ClockSequence(), seq, err)
		}
		return b.String()
	})

	nanolize.Scenario("requested_times_before_and_around_unix_epoch", func() string {
		uuid.SetNodeID([]byte{1, 2, 3, 4, 5, 6})
		uuid.SetClockSequence(100)
		var b strings.Builder
		sequenceAt(&b, "1960-01-01", time.Date(1960, time.January, 1, 0, 0, 0, 0, time.UTC))
		sequenceAt(&b, "epoch-250ns", time.Unix(0, -250))
		sequenceAt(&b, "epoch-200ns", time.Unix(0, -200))
		sequenceAt(&b, "epoch-150ns", time.Unix(0, -150))
		sequenceAt(&b, "epoch-100ns", time.Unix(0, -100))
		sequenceAt(&b, "epoch-99ns", time.Unix(0, -99))
		sequenceAt(&b, "epoch-1ns", time.Unix(0, -1))
		sequenceAt(&b, "epoch", time.Unix(0, 0))
		sequenceAt(&b, "epoch+1ns", time.Unix(0, 1))
		sequenceAt(&b, "epoch+99ns", time.Unix(0, 99))
		sequenceAt(&b, "epoch+100ns", time.Unix(0, 100))
		return b.String()
	})

	nanolize.Scenario("sequence_over_mixed_requested_times_with_wrap", func() string {
		uuid.SetNodeID([]byte{1, 2, 3, 4, 5, 6})
		uuid.SetClockSequence(16381)
		base := time.Date(2024, time.October, 15, 9, 32, 23, 500, time.UTC)
		var b strings.Builder
		for i, step := range []time.Duration{0, 0, 100, 50, -100, 1000, 1000, 999, 1099, 1100, -1000000000, 0} {
			sequenceAt(&b, fmt.Sprintf("call %d base%+dns", i+1, int64(step)), base.Add(step))
		}
		return b.String()
	})

	nanolize.Scenario("set_clock_sequence_between_requests_at_one_time", func() string {
		uuid.SetNodeID([]byte{1, 2, 3, 4, 5, 6})
		at := time.Date(2001, time.February, 3, 4, 5, 6, 700, time.UTC)
		var b strings.Builder
		for _, set := range []int{20, 20, 21, 22, 16384 + 23, 30, 30, 0, 0} {
			uuid.SetClockSequence(set)
			fmt.Fprintf(&b, "set %d: ", set)
			sequenceAt(&b, "request", at)
		}
		return b.String()
	})

	nanolize.Scenario("version_1_uuid_after_a_far_future_request", func() string {
		uuid.SetNodeID([]byte{1, 2, 3, 4, 5, 6})
		uuid.SetClockSequence(768)
		var b strings.Builder
		sequenceAt(&b, "2200-01-01", time.Date(2200, time.January, 1, 0, 0, 0, 0, time.UTC))
		// Now is not later than the year 2200: the sequence advances once.
		u, err := uuid.NewUUID()
		if err != nil {
			fmt.Fprintf(&b, "NewUUID error: %v\n", err)
		} else {
			fmt.Fprintf(&b, "NewUUID: version=%d uuid_sequence=%d package_sequence=%d\n",
				int(u.Version()), u.ClockSequence(), uuid.ClockSequence())
		}
		// The year 1971 is not later than now, which is the last returned time.
		sequenceAt(&b, "1971-01-01", time.Date(1971, time.January, 1, 0, 0, 0, 0, time.UTC))
		return b.String()
	})
}
