//go:build nanolize

package dcescenario

import (
	"fmt"
	"os"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// fixed gives the version 1 generator a known node id and clock sequence.
func fixed() {
	uuid.SetNodeID([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
	uuid.SetClockSequence(0x1234)
}

// show writes what of a version 2 UUID does not follow the clock: its text
// with the timestamp's middle and high fields masked, and its fields.
func show(u uuid.UUID, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	s := []byte(u.String())
	for _, i := range []int{9, 10, 11, 12, 15, 16, 17} {
		s[i] = 'x'
	}
	return fmt.Sprintf("%s version=%s variant=%s domain=%s(%d) id=%d clockseq=%#x node=%x",
		s, u.Version(), u.Variant(), u.Domain(), byte(u.Domain()), u.ID(), u.ClockSequence(), u.NodeID())
}

func init() {
	nanolize.Scenario("new_person_id_zero", func() string {
		fixed()
		return show(uuid.NewDCESecurity(uuid.Person, 0))
	})
	nanolize.Scenario("new_group_id_501", func() string {
		fixed()
		return show(uuid.NewDCESecurity(uuid.Group, 501))
	})
	nanolize.Scenario("new_org_id_max_uint32", func() string {
		fixed()
		return show(uuid.NewDCESecurity(uuid.Org, 0xffffffff))
	})
	nanolize.Scenario("new_unnamed_domain_255", func() string {
		fixed()
		return show(uuid.NewDCESecurity(uuid.Domain(255), 0x80000000))
	})
	nanolize.Scenario("new_unnamed_domain_3_id_one", func() string {
		fixed()
		return show(uuid.NewDCESecurity(uuid.Domain(3), 1))
	})
	nanolize.Scenario("new_same_pair_three_times", func() string {
		fixed()
		var lines []string
		for i := 0; i < 3; i++ {
			lines = append(lines, show(uuid.NewDCESecurity(uuid.Org, 77)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("new_after_clock_sequence_change", func() string {
		fixed()
		first := show(uuid.NewDCESecurity(uuid.Group, 5))
		uuid.SetClockSequence(0x3fff)
		second := show(uuid.NewDCESecurity(uuid.Group, 5))
		return first + "\n" + second
	})
	nanolize.Scenario("new_after_node_id_change", func() string {
		fixed()
		first := show(uuid.NewDCESecurity(uuid.Person, 6))
		uuid.SetNodeID([]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x11})
		second := show(uuid.NewDCESecurity(uuid.Person, 6))
		return first + "\n" + second
	})
	nanolize.Scenario("new_person_of_process", func() string {
		fixed()
		u, err := uuid.NewDCEPerson()
		if err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("version=%s variant=%s domain=%s id_is_uid=%t byte9=%d node=%x",
			u.Version(), u.Variant(), u.Domain(), u.ID() == uint32(os.Getuid()), u[9], u.NodeID())
	})
	nanolize.Scenario("new_group_of_process", func() string {
		fixed()
		u, err := uuid.NewDCEGroup()
		if err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("version=%s variant=%s domain=%s id_is_gid=%t byte9=%d node=%x",
			u.Version(), u.Variant(), u.Domain(), u.ID() == uint32(os.Getgid()), u[9], u.NodeID())
	})
	nanolize.Scenario("accessors_on_other_versions", func() string {
		var lines []string
		for _, text := range []string{
			"00000000-0000-0000-0000-000000000000",
			"7d444840-9dc0-11d1-b245-5ffdce74fad2",
			"000003e8-9dc0-21d1-b200-5ffdce74fad2",
			"6ba7b810-9dad-31d1-80b4-00c04fd430c8",
			"f47ac10b-58cc-4372-a567-0e02b2c3d479",
			"1ec9414c-232a-6b00-b3c8-9e6bdeced846",
			"017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
			"ffffffff-ffff-ffff-ffff-ffffffffffff",
		} {
			u := uuid.MustParse(text)
			lines = append(lines, fmt.Sprintf("%s domain=%s(%d) id=%d", text, u.Domain(), byte(u.Domain()), u.ID()))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("domain_string_all_values", func() string {
		var names []string
		for i := 0; i <= 255; i++ {
			names = append(names, uuid.Domain(i).String())
		}
		return strings.Join(names, ",")
	})
	nanolize.Scenario("domain_fmt_verbs", func() string {
		return fmt.Sprintf("%v|%s|%d|%x|%q|%v|%5s|", uuid.Person, uuid.Group, uuid.Org, uuid.Domain(200), uuid.Org, uuid.Domain(200), uuid.Org)
	})
}
