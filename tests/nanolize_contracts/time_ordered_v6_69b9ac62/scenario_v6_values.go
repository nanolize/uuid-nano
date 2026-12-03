//go:build nanolize

package v6scenarios

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"nanolize"
)

func setup(node []byte, seq int) {
	uuid.SetNodeID(node)
	uuid.SetClockSequence(seq)
}

var node = []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}

// show writes what a caller sees of one version 6 UUID made for a time.
func show(at time.Time) string {
	id, err := uuid.NewV6WithTime(&at)
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("%s version=%d variant=%s time=%d seq=%d node=%x",
		id.String(), int(id.Version()), id.Variant().String(), int64(id.Time()), id.ClockSequence(), id.NodeID())
}

func showAll(times ...time.Time) string {
	lines := make([]string, 0, len(times))
	for _, at := range times {
		lines = append(lines, show(at))
	}
	return strings.Join(lines, "\n")
}

// current writes the parts of a UUID for the current time that do not
// change from run to run.
func current(id uuid.UUID, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	s := id.String()
	return fmt.Sprintf("version=%d variant=%s version_digit=%s tail=%s seq=%d node=%x",
		int(id.Version()), id.Variant().String(), s[14:15], s[19:], id.ClockSequence(), id.NodeID())
}

func init() {
	nanolize.Scenario("with_time_unix_epoch", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, 0))
	})
	nanolize.Scenario("with_time_one_nanosecond_before_unix_epoch", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, -1))
	})
	nanolize.Scenario("with_time_150ns_before_unix_epoch", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, -150))
	})
	nanolize.Scenario("with_time_one_tick_before_unix_epoch", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, -100))
	})
	nanolize.Scenario("with_time_99ns_then_100ns_then_199ns_after_epoch", func() string {
		setup(node, 0x1234)
		return showAll(time.Unix(0, 99), time.Unix(0, 100), time.Unix(0, 199))
	})
	nanolize.Scenario("with_time_largest_unix_nanosecond", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, math.MaxInt64))
	})
	nanolize.Scenario("with_time_smallest_unix_nanosecond", func() string {
		setup(node, 0x1234)
		return show(time.Unix(0, math.MinInt64))
	})
	nanolize.Scenario("with_time_year_1700", func() string {
		setup(node, 0x1234)
		return show(time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC))
	})
	nanolize.Scenario("with_time_year_2000_and_2200", func() string {
		setup(node, 0x1234)
		return showAll(
			time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2200, 12, 31, 23, 59, 59, 999999999, time.UTC),
		)
	})
	nanolize.Scenario("with_time_same_instant_in_three_zones", func() string {
		setup(node, 0x1234)
		return showAll(
			time.Date(2021, 9, 1, 12, 0, 0, 0, time.UTC),
			time.Date(2021, 9, 1, 16, 0, 0, 0, time.FixedZone("east", 4*3600)),
			time.Date(2021, 9, 1, 0, 0, 0, 0, time.FixedZone("west", -12*3600)),
		)
	})
	nanolize.Scenario("with_time_same_time_three_times", func() string {
		setup(node, 0x1234)
		at := time.Unix(1630497600, 0)
		return showAll(at, at, at)
	})
	nanolize.Scenario("with_time_rising_then_falling_then_rising", func() string {
		setup(node, 0x1234)
		base := time.Unix(1630497600, 0)
		return showAll(base, base.Add(time.Second), base.Add(-time.Second), base.Add(-2*time.Second), base, base.Add(2*time.Second))
	})
	nanolize.Scenario("with_time_times_within_one_tick", func() string {
		setup(node, 0x1234)
		return showAll(time.Unix(1630497600, 100), time.Unix(1630497600, 150), time.Unix(1630497600, 199), time.Unix(1630497600, 200))
	})
	nanolize.Scenario("with_time_same_time_16385_times", func() string {
		setup(node, 0x3ffe)
		at := time.Unix(1630497600, 0)
		lines := []string{}
		different := map[string]bool{}
		for i := 0; i < 16385; i++ {
			line := show(at)
			different[line] = true
			if i < 3 || i > 16382 {
				lines = append(lines, fmt.Sprintf("%d: %s", i, line))
			}
		}
		lines = append(lines, fmt.Sprintf("different: %d", len(different)))
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("clock_sequence_zero", func() string {
		setup(node, 0)
		return show(time.Unix(1630497600, 0))
	})
	nanolize.Scenario("clock_sequence_wider_than_14_bits", func() string {
		setup(node, 0xffff)
		at := time.Unix(1630497600, 0)
		return showAll(at, at)
	})
	nanolize.Scenario("clock_sequence_set_again_between_uuids_of_one_time", func() string {
		setup(node, 0x0010)
		at := time.Unix(1630497600, 0)
		a := show(at)
		uuid.SetClockSequence(0x0020)
		b := show(at)
		uuid.SetClockSequence(0x0020)
		c := show(at)
		return strings.Join([]string{a, b, c}, "\n")
	})
	nanolize.Scenario("clock_sequence_unset_taken_from_rand_reader", func() string {
		uuid.SetRand(strings.NewReader("\x12\x34\x56\x78\x9a\xbc\xde\xf0"))
		uuid.SetNodeID(node)
		out := show(time.Unix(1630497600, 0))
		return fmt.Sprintf("%s\npackage clock sequence: %d", out, uuid.ClockSequence())
	})
	nanolize.Scenario("node_id_of_eight_bytes", func() string {
		setup([]byte{0xa1, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8}, 7)
		return show(time.Unix(1630497600, 0))
	})
	nanolize.Scenario("node_id_too_short_then_valid", func() string {
		uuid.SetClockSequence(7)
		ok1 := uuid.SetNodeID(node)
		ok2 := uuid.SetNodeID([]byte{9, 9, 9})
		return fmt.Sprintf("%v %v\n%s", ok1, ok2, show(time.Unix(1630497600, 0)))
	})
	nanolize.Scenario("node_id_changed_between_uuids", func() string {
		setup(node, 7)
		a := show(time.Unix(1630497600, 0))
		uuid.SetNodeID([]byte{0xff, 0xfe, 0xfd, 0xfc, 0xfb, 0xfa})
		b := show(time.Unix(1630497601, 0))
		return a + "\n" + b + "\ninterface: " + uuid.NodeInterface()
	})
	nanolize.Scenario("node_id_unset_matches_package_node_id", func() string {
		uuid.SetClockSequence(7)
		at := time.Unix(1630497600, 0)
		id, err := uuid.NewV6WithTime(&at)
		if err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("%s node_matches=%v interface_set=%v",
			id.String()[:23], string(id.NodeID()) == string(uuid.NodeID()), uuid.NodeInterface() != "")
	})
	nanolize.Scenario("new_v6_first_call_fixed_node_and_sequence", func() string {
		setup(node, 0x0abc)
		return current(uuid.NewV6())
	})
	nanolize.Scenario("with_nil_time_first_call_fixed_node_and_sequence", func() string {
		setup(node, 0x0abc)
		return current(uuid.NewV6WithTime(nil))
	})
	nanolize.Scenario("new_v6_after_uuid_for_the_largest_time", func() string {
		// The time before was later than now, so the clock sequence steps.
		setup(node, 0x0abc)
		first := show(time.Unix(0, math.MaxInt64))
		return first + "\n" + current(uuid.NewV6())
	})
	nanolize.Scenario("with_time_text_forms_of_one_uuid", func() string {
		setup(node, 0x1234)
		at := time.Unix(1630497600, 123456789)
		id, err := uuid.NewV6WithTime(&at)
		if err != nil {
			return "error: " + err.Error()
		}
		text, terr := id.MarshalText()
		parsed, perr := uuid.Parse(id.String())
		return fmt.Sprintf("%s\n%s\n%s %v\n%x\nparsed_equal=%v %v version=%s",
			id.String(), id.URN(), text, terr, id[:], parsed == id, perr, id.Version().String())
	})
}
