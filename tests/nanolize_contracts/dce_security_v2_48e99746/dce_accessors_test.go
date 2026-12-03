//go:build nanolize

package dce_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestDomainAndIDOfParsedUUIDs(t *testing.T) {
	cases := []struct {
		text   string
		id     uint32
		domain uuid.Domain
	}{
		// a version 1 UUID: the accessors read the fields of any UUID
		{"7d444840-9dc0-11d1-b245-5ffdce74fad2", 0x7d444840, 0x45},
		// version 2 UUIDs in the three named domains
		{"000003e8-9dc0-21d1-b200-5ffdce74fad2", 1000, uuid.Person},
		{"000001f5-9dc0-21d1-b201-5ffdce74fad2", 501, uuid.Group},
		{"0000002a-9dc0-21d1-b202-5ffdce74fad2", 42, uuid.Org},
		// a version 4 UUID
		{"f47ac10b-58cc-4372-a567-0e02b2c3d479", 0xf47ac10b, 0x67},
		// all bits clear and all bits set
		{"00000000-0000-0000-0000-000000000000", 0, uuid.Person},
		{"ffffffff-ffff-ffff-ffff-ffffffffffff", 0xffffffff, 0xff},
		// only the id's top bit, only byte 9's top bit
		{"80000000-0000-2000-8080-000000000000", 0x80000000, 0x80},
		// bytes next to the fields are not read
		{"00000000-ffff-ffff-ff00-ffffffffffff", 0, uuid.Person},
		{"ffffffff-0000-0000-00ff-000000000000", 0xffffffff, 0xff},
	}
	for _, c := range cases {
		u, err := uuid.Parse(c.text)
		if err != nil {
			t.Fatalf("Parse(%q): unexpected error %v", c.text, err)
		}
		if got := u.ID(); got != c.id {
			t.Errorf("%s: ID() = %#x, want %#x", c.text, got, c.id)
		}
		if got := u.Domain(); got != c.domain {
			t.Errorf("%s: Domain() = %d, want %d", c.text, got, c.domain)
		}
	}
}

func TestDomainAndIDOfNilUUID(t *testing.T) {
	if got := uuid.Nil.ID(); got != 0 {
		t.Errorf("Nil.ID() = %d, want 0", got)
	}
	if got := uuid.Nil.Domain(); got != uuid.Person {
		t.Errorf("Nil.Domain() = %d, want Person (0)", got)
	}
	var zero uuid.UUID
	if got := zero.ID(); got != 0 {
		t.Errorf("zero value ID() = %d, want 0", got)
	}
	if got := zero.Domain(); got != 0 {
		t.Errorf("zero value Domain() = %d, want 0", got)
	}
}

func TestIDIsBigEndianOfFirstFourBytes(t *testing.T) {
	u := uuid.UUID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
	if got := u.ID(); got != 0x01020304 {
		t.Errorf("ID() = %#x, want 0x01020304", got)
	}
	if got := u.Domain(); got != 0x0a {
		t.Errorf("Domain() = %#x, want 0x0a", got)
	}
	// Each of the first four bytes takes its own place in the id.
	for i, want := range []uint32{0xab000000, 0x00ab0000, 0x0000ab00, 0x000000ab} {
		var v uuid.UUID
		v[i] = 0xab
		if got := v.ID(); got != want {
			t.Errorf("byte %d set to 0xab: ID() = %#x, want %#x", i, got, want)
		}
		if got := v.Domain(); got != 0 {
			t.Errorf("byte %d set to 0xab: Domain() = %d, want 0", i, got)
		}
	}
	// Every other byte leaves the id alone, and only byte 9 is the domain.
	for i := 4; i < 16; i++ {
		var v uuid.UUID
		v[i] = 0xab
		if got := v.ID(); got != 0 {
			t.Errorf("byte %d set to 0xab: ID() = %#x, want 0", i, got)
		}
		want := uuid.Domain(0)
		if i == 9 {
			want = 0xab
		}
		if got := v.Domain(); got != want {
			t.Errorf("byte %d set to 0xab: Domain() = %#x, want %#x", i, got, want)
		}
	}
}

func TestDomainOfFromBytes(t *testing.T) {
	raw := []byte{0xde, 0xad, 0xbe, 0xef, 0, 0, 0x20, 0, 0x80, 0x01, 1, 2, 3, 4, 5, 6}
	u, err := uuid.FromBytes(raw)
	if err != nil {
		t.Fatalf("FromBytes: unexpected error %v", err)
	}
	if got := u.ID(); got != 0xdeadbeef {
		t.Errorf("ID() = %#x, want 0xdeadbeef", got)
	}
	if got := u.Domain(); got != uuid.Group {
		t.Errorf("Domain() = %d, want Group", got)
	}
	if got := u.Domain().String(); got != "Group" {
		t.Errorf("Domain().String() = %q, want Group", got)
	}
}

func TestDomainConstants(t *testing.T) {
	if byte(uuid.Person) != 0 || byte(uuid.Group) != 1 || byte(uuid.Org) != 2 {
		t.Errorf("Person, Group, Org = %d, %d, %d, want 0, 1, 2", byte(uuid.Person), byte(uuid.Group), byte(uuid.Org))
	}
	// The constants name what Domain reads from byte 9.
	for want, d := range []uuid.Domain{uuid.Person, uuid.Group, uuid.Org} {
		var u uuid.UUID
		u[9] = byte(want)
		if got := u.Domain(); got != d {
			t.Errorf("byte 9 = %d: Domain() = %d, want %d", want, got, d)
		}
	}
}

func TestDomainStringNamed(t *testing.T) {
	cases := []struct {
		d    uuid.Domain
		want string
	}{
		{uuid.Person, "Person"},
		{uuid.Group, "Group"},
		{uuid.Org, "Org"},
		{uuid.Domain(0), "Person"},
		{uuid.Domain(1), "Group"},
		{uuid.Domain(2), "Org"},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Errorf("Domain(%d).String() = %q, want %q", byte(c.d), got, c.want)
		}
	}
}

func TestDomainStringUnnamed(t *testing.T) {
	cases := []struct {
		d    uuid.Domain
		want string
	}{
		{uuid.Domain(3), "Domain3"},
		{uuid.Domain(17), "Domain17"},
		{uuid.Domain(127), "Domain127"},
		{uuid.Domain(128), "Domain128"},
		{uuid.Domain(255), "Domain255"},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Errorf("Domain(%d).String() = %q, want %q", byte(c.d), got, c.want)
		}
	}
	// Every value above Org prints as Domain and its decimal number.
	for i := 3; i <= 255; i++ {
		want := fmt.Sprintf("Domain%d", i)
		if got := uuid.Domain(i).String(); got != want {
			t.Errorf("Domain(%d).String() = %q, want %q", i, got, want)
		}
	}
}

func TestDomainFormatsThroughFmt(t *testing.T) {
	if got := fmt.Sprint(uuid.Org); got != "Org" {
		t.Errorf("fmt.Sprint(Org) = %q, want Org", got)
	}
	if got := fmt.Sprintf("%v/%s", uuid.Person, uuid.Domain(9)); got != "Person/Domain9" {
		t.Errorf("formatted = %q, want Person/Domain9", got)
	}
	if got := fmt.Sprintf("%d", uuid.Group); got != "1" {
		t.Errorf("%%d of Group = %q, want 1", got)
	}
	u := uuid.MustParse("000001f5-9dc0-21d1-b201-5ffdce74fad2")
	if got := fmt.Sprintf("%v %d", u.Domain(), u.ID()); got != "Group 501" {
		t.Errorf("formatted = %q, want %q", got, "Group 501")
	}
}
