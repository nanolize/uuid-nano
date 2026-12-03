//go:build nanolize

package v1scenarios

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"nanolize"

	"github.com/google/uuid"
)

// fixed shows of a version 1 UUID what does not follow the clock: the
// error, the version bits, the sequence field and the node field.
func fixed(u uuid.UUID, err error) string {
	return fmt.Sprintf("err=%v version_bits=%x sequence=%04x node=%x",
		err, u[6]>>4, binary.BigEndian.Uint16(u[8:10]), u[10:16])
}

// tail shows the same of the UUID's text form: its length, the places of
// its dashes, the version digit and everything after the time fields.
func tail(u uuid.UUID) string {
	s := u.String()
	if len(s) != 36 {
		return fmt.Sprintf("len=%d", len(s))
	}
	return fmt.Sprintf("len=%d dashes=%c%c%c%c version_digit=%c tail=%s",
		len(s), s[8], s[13], s[18], s[23], s[14], s[19:])
}

func init() {
	nanolize.Scenario("node_010203040506_sequence_0x1234", func() string {
		ok := uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		uuid.SetClockSequence(0x1234)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("set=%t %s | %s", ok, fixed(u, err), tail(u))
	})

	nanolize.Scenario("sequence_0", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(0)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_1", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(1)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_0x3fff_largest_of_14_bits", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(0x3fff)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_0x4000_one_above_14_bits", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(0x4000)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_0xffff", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(0xffff)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_0x12345678_wider_than_16_bits", func() string {
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff})
		uuid.SetClockSequence(0x12345678)
		return fixed(uuid.NewUUID())
	})

	nanolize.Scenario("sequence_changed_between_two_calls", func() string {
		uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		uuid.SetClockSequence(0x0101)
		first := fixed(uuid.NewUUID())
		uuid.SetClockSequence(0x2bcd)
		second := fixed(uuid.NewUUID())
		return first + " | " + second
	})

	nanolize.Scenario("node_of_eight_bytes", func() string {
		ok := uuid.SetNodeID([]byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60, 0x70, 0x80})
		uuid.SetClockSequence(0x0abc)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("set=%t %s", ok, fixed(u, err))
	})

	nanolize.Scenario("node_all_ff", func() string {
		ok := uuid.SetNodeID([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
		uuid.SetClockSequence(0x0abc)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("set=%t %s | %s", ok, fixed(u, err), tail(u))
	})

	nanolize.Scenario("node_000000000001_smallest_set_node", func() string {
		ok := uuid.SetNodeID([]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x01})
		uuid.SetClockSequence(0x0abc)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("set=%t %s", ok, fixed(u, err))
	})

	nanolize.Scenario("node_changed_between_two_calls", func() string {
		uuid.SetClockSequence(0x0002)
		uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		first, err1 := uuid.NewUUID()
		uuid.SetNodeID([]byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f})
		second, err2 := uuid.NewUUID()
		return fmt.Sprintf("first: err=%v version_bits=%x node=%x | second: err=%v version_bits=%x node=%x | same=%t",
			err1, first[6]>>4, first[10:16], err2, second[6]>>4, second[10:16], first == second)
	})

	nanolize.Scenario("five_byte_node_rejected_after_a_set_node", func() string {
		uuid.SetClockSequence(0x0003)
		uuid.SetNodeID([]byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01})
		first, err1 := uuid.NewUUID()
		ok := uuid.SetNodeID([]byte{0x09, 0x08, 0x07, 0x06, 0x05})
		second, err2 := uuid.NewUUID()
		return fmt.Sprintf("first: err=%v node=%x | short_set=%t | second: err=%v version_bits=%x node=%x | same=%t",
			err1, first[10:16], ok, err2, second[6]>>4, second[10:16], first == second)
	})

	nanolize.Scenario("no_node_set_before_first_call", func() string {
		uuid.SetClockSequence(0x0004)
		u, err := uuid.NewUUID()
		node := uuid.NodeID()
		again, err2 := uuid.NewUUID()
		return fmt.Sprintf("err=%v version_bits=%x sequence=%04x node_is_package_node=%t node_all_zero=%t source_named=%t | again: err=%v same_node=%t",
			err, u[6]>>4, binary.BigEndian.Uint16(u[8:10]), bytes.Equal(u[10:16], node),
			bytes.Equal(u[10:16], make([]byte, 6)), uuid.NodeInterface() != "",
			err2, bytes.Equal(again[10:16], node))
	})

	nanolize.Scenario("all_zero_node_set_before_call", func() string {
		ok := uuid.SetNodeID(make([]byte, 6))
		uuid.SetClockSequence(0x0005)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("set=%t err=%v version_bits=%x sequence=%04x node_all_zero=%t node_is_package_node=%t",
			ok, err, u[6]>>4, binary.BigEndian.Uint16(u[8:10]),
			bytes.Equal(u[10:16], make([]byte, 6)), bytes.Equal(u[10:16], uuid.NodeID()))
	})

	nanolize.Scenario("no_sequence_set_before_first_call", func() string {
		uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		u, err := uuid.NewUUID()
		field := binary.BigEndian.Uint16(u[8:10])
		return fmt.Sprintf("err=%v version_bits=%x variant_bits=%02b sequence_is_package_sequence=%t node=%x",
			err, u[6]>>4, u[8]>>6, int(field&0x3fff) == uuid.ClockSequence(), u[10:16])
	})

	nanolize.Scenario("version_and_variant_of_result", func() string {
		uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
		uuid.SetClockSequence(0x1234)
		u, err := uuid.NewUUID()
		return fmt.Sprintf("err=%v version=%v variant=%v clock_sequence=%d node=%x urn_prefix=%s",
			err, u.Version(), u.Variant(), u.ClockSequence(), u.NodeID(), u.URN()[:9])
	})

	nanolize.Scenario("thousand_calls_in_a_row", func() string {
		node := []byte{0x02, 0x00, 0x00, 0x00, 0x00, 0x07}
		uuid.SetNodeID(node)
		uuid.SetClockSequence(0x0010)
		seen := make(map[uuid.UUID]bool)
		errs, wrongVersion, wrongVariant, wrongNode := 0, 0, 0, 0
		for i := 0; i < 1000; i++ {
			u, err := uuid.NewUUID()
			if err != nil {
				errs++
			}
			if u[6]>>4 != 1 {
				wrongVersion++
			}
			if u[8]>>6 != 2 {
				wrongVariant++
			}
			if !bytes.Equal(u[10:16], node) {
				wrongNode++
			}
			seen[u] = true
		}
		return fmt.Sprintf("distinct=%d errors=%d wrong_version=%d wrong_variant=%d wrong_node=%d",
			len(seen), errs, wrongVersion, wrongVariant, wrongNode)
	})
}
