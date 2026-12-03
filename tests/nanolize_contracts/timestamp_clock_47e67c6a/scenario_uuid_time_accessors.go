//go:build nanolize

package timestamp_clock_scenarios

import (
	"fmt"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

func showTime(b *strings.Builder, label string, in uuid.Time) {
	sec, nsec := in.UnixTime()
	fmt.Fprintf(b, "%s time=%d unix_sec=%d unix_nsec=%d\n", label, int64(in), sec, nsec)
}

func init() {
	nanolize.Scenario("time_and_clock_sequence_of_every_version_nibble", func() string {
		var b strings.Builder
		for v := 0; v < 16; v++ {
			u := uuid.UUID{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, byte(v<<4) | 0x0c, 0xde,
				0xb7, 0x65, 0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
			fmt.Fprintf(&b, "%s clock_sequence=%d ", u.String(), u.ClockSequence())
			showTime(&b, fmt.Sprintf("version=%d", v), u.Time())
		}
		return b.String()
	})

	nanolize.Scenario("unix_time_of_extreme_and_negative_times", func() string {
		var b strings.Builder
		for _, in := range []int64{
			-10000001,
			-10000000,
			-9999999,
			-1,
			0,
			1,
			9999999,
			10000000,
			122192927999999999,
			122192928000000000,
			122192928000000001,
			1152921504606846975,
			1152921504606846976,
			9223372036854775806,
			9223372036854775807,
		} {
			showTime(&b, "in", uuid.Time(in))
		}
		return b.String()
	})

	nanolize.Scenario("version_7_time_at_millisecond_edges", func() string {
		var b strings.Builder
		for _, s := range []string{
			"00000000-0000-7000-8000-000000000000",
			"00000000-0001-7000-8000-000000000000",
			"00000000-03e7-7fff-bfff-ffffffffffff",
			"00000000-03e8-7000-8000-000000000000",
			"0000ffff-ffff-7abc-9def-000000000000",
			"7fffffff-ffff-7000-8000-000000000000",
			"80000000-0000-7000-8000-000000000000",
			"ffffffff-ffff-7fff-bfff-ffffffffffff",
		} {
			u, err := uuid.Parse(s)
			if err != nil {
				fmt.Fprintf(&b, "%s parse error: %v\n", s, err)
				continue
			}
			fmt.Fprintf(&b, "clock_sequence=%d ", u.ClockSequence())
			showTime(&b, s, u.Time())
		}
		return b.String()
	})

	nanolize.Scenario("version_1_2_6_time_at_field_edges", func() string {
		var b strings.Builder
		for _, s := range []string{
			"00000000-0000-1000-8000-000000000000",
			"ffffffff-0000-1000-8000-000000000000",
			"00000000-ffff-1000-8000-000000000000",
			"00000000-0000-1fff-8000-000000000000",
			"ffffffff-ffff-1fff-bfff-ffffffffffff",
			"00000000-0000-2000-8000-000000000000",
			"ffffffff-ffff-2fff-ffff-ffffffffffff",
			"00000000-0000-6000-8000-000000000000",
			"ffffffff-0000-6000-8000-000000000000",
			"00000000-ffff-6000-8000-000000000000",
			"00000000-0000-6fff-8000-000000000000",
			"ffffffff-ffff-6fff-bfff-ffffffffffff",
		} {
			u, err := uuid.Parse(s)
			if err != nil {
				fmt.Fprintf(&b, "%s parse error: %v\n", s, err)
				continue
			}
			fmt.Fprintf(&b, "clock_sequence=%d ", u.ClockSequence())
			showTime(&b, s, u.Time())
		}
		return b.String()
	})
}
