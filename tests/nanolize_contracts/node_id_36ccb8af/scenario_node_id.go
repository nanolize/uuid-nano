//go:build nanolize

package node_id_scenarios

import (
	"bytes"
	"fmt"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// state shows the package's node: its name and its six bytes.
func state() string {
	return fmt.Sprintf("name=%q id=%x", uuid.NodeInterface(), uuid.NodeID())
}

func init() {
	nanolize.Scenario("set_node_id_six_bytes", func() string {
		ok := uuid.SetNodeID([]byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab})
		return fmt.Sprintf("ok=%v %s", ok, state())
	})
	nanolize.Scenario("set_node_id_seven_bytes", func() string {
		ok := uuid.SetNodeID([]byte{0xa1, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7})
		return fmt.Sprintf("ok=%v %s", ok, state())
	})
	nanolize.Scenario("set_node_id_sixty_four_bytes", func() string {
		id := make([]byte, 64)
		for i := range id {
			id[i] = byte(0xc0 + i)
		}
		ok := uuid.SetNodeID(id)
		return fmt.Sprintf("ok=%v %s", ok, state())
	})
	nanolize.Scenario("set_node_id_five_bytes_on_fresh_state", func() string {
		ok := uuid.SetNodeID([]byte{1, 2, 3, 4, 5})
		return fmt.Sprintf("ok=%v name=%q", ok, uuid.NodeInterface())
	})
	nanolize.Scenario("set_node_id_nil_on_fresh_state", func() string {
		ok := uuid.SetNodeID(nil)
		return fmt.Sprintf("ok=%v name=%q", ok, uuid.NodeInterface())
	})
	nanolize.Scenario("set_node_id_each_short_length_after_a_valid_one", func() string {
		var out []string
		out = append(out, fmt.Sprintf("set ok=%v %s", uuid.SetNodeID([]byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}), state()))
		for n := 0; n < 6; n++ {
			id := bytes.Repeat([]byte{0xee}, n)
			out = append(out, fmt.Sprintf("len=%d ok=%v %s", n, uuid.SetNodeID(id), state()))
		}
		return strings.Join(out, "\n")
	})
	nanolize.Scenario("set_node_id_twice_then_short", func() string {
		var out []string
		out = append(out, fmt.Sprintf("first ok=%v %s", uuid.SetNodeID([]byte{1, 1, 1, 1, 1, 1}), state()))
		out = append(out, fmt.Sprintf("second ok=%v %s", uuid.SetNodeID([]byte{2, 3, 4, 5, 6, 7, 8}), state()))
		out = append(out, fmt.Sprintf("short ok=%v %s", uuid.SetNodeID([]byte{9, 9, 9}), state()))
		return strings.Join(out, "\n")
	})
	nanolize.Scenario("set_node_id_argument_overwritten_afterwards", func() string {
		id := []byte{0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}
		ok := uuid.SetNodeID(id)
		for i := range id {
			id[i] = 0x77
		}
		return fmt.Sprintf("ok=%v %s", ok, state())
	})
	nanolize.Scenario("node_id_result_overwritten_then_read_again", func() string {
		uuid.SetNodeID([]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66})
		first := uuid.NodeID()
		for i := range first {
			first[i] = 0x99
		}
		return fmt.Sprintf("len=%d overwritten=%x %s", len(first), first, state())
	})
	nanolize.Scenario("node_id_with_only_last_bit_set", func() string {
		ok := uuid.SetNodeID([]byte{0, 0, 0, 0, 0, 1})
		return fmt.Sprintf("ok=%v %s again %s", ok, state(), state())
	})
	nanolize.Scenario("node_interface_on_fresh_state", func() string {
		return fmt.Sprintf("name=%q", uuid.NodeInterface())
	})
	nanolize.Scenario("set_node_interface_unknown_name_on_fresh_state", func() string {
		ok := uuid.SetNodeInterface("nanolize-no-such-interface-xyzzy")
		return fmt.Sprintf("ok=%v name=%q", ok, uuid.NodeInterface())
	})
	nanolize.Scenario("set_node_interface_unknown_name_after_set_node_id", func() string {
		uuid.SetNodeID([]byte{0xca, 0xfe, 0xba, 0xbe, 0x00, 0x01})
		first := uuid.SetNodeInterface("nanolize-no-such-interface-xyzzy")
		second := uuid.SetNodeInterface("nanolize-no-such-interface-xyzzy")
		return fmt.Sprintf("first=%v second=%v %s", first, second, state())
	})
	nanolize.Scenario("set_node_interface_empty_name", func() string {
		// Which node is chosen is the machine's: only what holds on each is shown.
		ok := uuid.SetNodeInterface("")
		name := uuid.NodeInterface()
		id := uuid.NodeID()
		return fmt.Sprintf("ok=%v name_empty=%v id_len=%d name_kept=%v id_kept=%v",
			ok, name == "", len(id), uuid.NodeInterface() == name, bytes.Equal(uuid.NodeID(), id))
	})
	nanolize.Scenario("set_node_interface_empty_name_after_set_node_id", func() string {
		first := uuid.SetNodeInterface("")
		chosen := uuid.NodeInterface()
		set := uuid.SetNodeID([]byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x02})
		user := uuid.NodeInterface()
		second := uuid.SetNodeInterface("")
		return fmt.Sprintf("first=%v set=%v user_name=%q second=%v same_name_as_first=%v",
			first, set, user, second, uuid.NodeInterface() == chosen)
	})
	nanolize.Scenario("node_id_on_fresh_state_chooses_a_node", func() string {
		before := uuid.NodeInterface()
		id := uuid.NodeID()
		name := uuid.NodeInterface()
		ok := uuid.SetNodeInterface("")
		return fmt.Sprintf("before=%q id_len=%d name_empty=%v set_ok=%v same_name_as_set_node_interface=%v",
			before, len(id), name == "", ok, uuid.NodeInterface() == name)
	})
	nanolize.Scenario("node_id_after_set_node_id_all_zero", func() string {
		uuid.SetNodeInterface("")
		chosen := uuid.NodeInterface()
		ok := uuid.SetNodeID([]byte{0, 0, 0, 0, 0, 0})
		user := uuid.NodeInterface()
		id := uuid.NodeID()
		return fmt.Sprintf("ok=%v user_name=%q id_len=%d same_name_as_set_node_interface=%v",
			ok, user, len(id), uuid.NodeInterface() == chosen)
	})
	nanolize.Scenario("uuid_node_id_of_nil_uuid", func() string {
		id := uuid.Nil.NodeID()
		return fmt.Sprintf("len=%d id=%x", len(id), id)
	})
	nanolize.Scenario("uuid_node_id_of_max_uuid", func() string {
		id := uuid.Max.NodeID()
		return fmt.Sprintf("len=%d id=%x", len(id), id)
	})
	nanolize.Scenario("uuid_node_id_of_bytes_zero_to_fifteen", func() string {
		u := uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
		id := u.NodeID()
		return fmt.Sprintf("len=%d id=%v", len(id), id)
	})
	nanolize.Scenario("uuid_node_id_of_versions_one_to_eight", func() string {
		var out []string
		for v := 1; v <= 8; v++ {
			s := fmt.Sprintf("6ba7b810-9dad-%d1d1-80b4-0%dc04fd430c8", v, v)
			out = append(out, fmt.Sprintf("%s -> %x", s, uuid.MustParse(s).NodeID()))
		}
		return strings.Join(out, "\n")
	})
	nanolize.Scenario("uuid_node_id_result_overwritten", func() string {
		u := uuid.MustParse("f47ac10b-58cc-1372-8567-0e02b2c3d479")
		id := u.NodeID()
		for i := range id {
			id[i] = 0xee
		}
		return fmt.Sprintf("overwritten=%x uuid=%s again=%x", id, u, u.NodeID())
	})
	nanolize.Scenario("new_uuid_and_new_v6_after_set_node_id", func() string {
		ok := uuid.SetNodeID([]byte{0x02, 0x42, 0xac, 0x11, 0x00, 0x09})
		v1, err1 := uuid.NewUUID()
		v6, err6 := uuid.NewV6()
		return fmt.Sprintf("ok=%v v1_err=%v v1_node=%x v6_err=%v v6_node=%x %s",
			ok, err1, v1.NodeID(), err6, v6.NodeID(), state())
	})
}
