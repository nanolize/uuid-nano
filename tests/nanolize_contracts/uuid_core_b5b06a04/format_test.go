//go:build nanolize

package uuid_core_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func fmtSeq() uuid.UUID {
	var u uuid.UUID
	for i := range u {
		u[i] = byte(i)
	}
	return u
}

func TestStringIsLowerCaseCanonicalForm(t *testing.T) {
	cases := []struct {
		u    uuid.UUID
		want string
	}{
		{uuid.UUID{}, "00000000-0000-0000-0000-000000000000"},
		{fmtSeq(), "00010203-0405-0607-0809-0a0b0c0d0e0f"},
		{
			uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x43, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79},
			"f47ac10b-58cc-4372-8567-0e02b2c3d479",
		},
		{
			uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
			"ffffffff-ffff-ffff-ffff-ffffffffffff",
		},
		{
			uuid.UUID{0xAB, 0xCD, 0xEF, 0x01, 0x23, 0x45, 0x67, 0x89, 0xAB, 0xCD, 0xEF, 0x01, 0x23, 0x45, 0x67, 0x89},
			"abcdef01-2345-6789-abcd-ef0123456789",
		},
	}
	for _, c := range cases {
		got := c.u.String()
		if got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
		if len(got) != 36 {
			t.Errorf("String() has %d bytes, want 36", len(got))
		}
		if urn := c.u.URN(); urn != "urn:uuid:"+c.want {
			t.Errorf("URN() = %q, want %q", urn, "urn:uuid:"+c.want)
		}
		if s := fmt.Sprintf("%s|%v", c.u, c.u); s != c.want+"|"+c.want {
			t.Errorf("fmt prints %q", s)
		}
	}
}

func TestStringOfParsedUpperCaseInputIsLowerCase(t *testing.T) {
	const want = "f47ac10b-58cc-4372-8567-0e02b2c3d479"
	for _, in := range []string{
		"F47AC10B-58CC-4372-8567-0E02B2C3D479",
		"URN:UUID:F47AC10B-58CC-4372-8567-0E02B2C3D479",
		"{F47AC10B-58CC-4372-8567-0E02B2C3D479}",
		"F47AC10B58CC437285670E02B2C3D479",
	} {
		u, err := uuid.Parse(in)
		if err != nil {
			t.Errorf("Parse(%q) error %v", in, err)
			continue
		}
		if got := u.String(); got != want {
			t.Errorf("Parse(%q).String() = %q, want %q", in, got, want)
		}
		if got := u.URN(); got != "urn:uuid:"+want {
			t.Errorf("Parse(%q).URN() = %q", in, got)
		}
		// What String and URN print parses back to the same value.
		back, err := uuid.Parse(u.URN())
		if err != nil || back != u {
			t.Errorf("Parse(URN()) = %v, %v", back, err)
		}
	}
}

func TestVersionIsHighNibbleOfByteSix(t *testing.T) {
	for v := 0; v < 16; v++ {
		u := fmtSeq()
		u[6] = byte(v<<4) | 0x0f
		if got := u.Version(); got != uuid.Version(v) {
			t.Errorf("byte 6 = %#x: Version() = %d, want %d", u[6], got, v)
		}
		u[6] = byte(v << 4)
		if got := u.Version(); got != uuid.Version(v) {
			t.Errorf("byte 6 = %#x: Version() = %d, want %d", u[6], got, v)
		}
		// No other byte takes part.
		var w uuid.UUID
		for i := range w {
			w[i] = 0xff
		}
		w[6] = byte(v << 4)
		if got := w.Version(); got != uuid.Version(v) {
			t.Errorf("all ff but byte 6 = %#x: Version() = %d, want %d", w[6], got, v)
		}
	}
	u := uuid.MustParse("f47ac10b-58cc-7372-8567-0e02b2c3d479")
	if got := u.Version(); got != 7 {
		t.Errorf("Version() = %d, want 7", got)
	}
}

func TestVersionString(t *testing.T) {
	cases := []struct {
		v    uuid.Version
		want string
	}{
		{0, "VERSION_0"},
		{1, "VERSION_1"},
		{4, "VERSION_4"},
		{7, "VERSION_7"},
		{15, "VERSION_15"},
		{16, "BAD_VERSION_16"},
		{255, "BAD_VERSION_255"},
	}
	for _, c := range cases {
		if got := c.v.String(); got != c.want {
			t.Errorf("Version(%d).String() = %q, want %q", byte(c.v), got, c.want)
		}
	}
	u := uuid.MustParse("f47ac10b-58cc-4372-8567-0e02b2c3d479")
	if got := u.Version().String(); got != "VERSION_4" {
		t.Errorf("Version().String() = %q", got)
	}
	if got := fmt.Sprint(u.Version()); got != "VERSION_4" {
		t.Errorf("fmt prints the version as %q", got)
	}
}

func TestVariantReadsTopBitsOfByteEight(t *testing.T) {
	cases := []struct {
		b    byte
		want uuid.Variant
	}{
		{0x00, uuid.Reserved},
		{0x01, uuid.Reserved},
		{0x40, uuid.Reserved},
		{0x7f, uuid.Reserved},
		{0x80, uuid.RFC4122},
		{0x9a, uuid.RFC4122},
		{0xbf, uuid.RFC4122},
		{0xc0, uuid.Microsoft},
		{0xdf, uuid.Microsoft},
		{0xe0, uuid.Future},
		{0xf0, uuid.Future},
		{0xff, uuid.Future},
	}
	for _, c := range cases {
		u := fmtSeq()
		u[8] = c.b
		if got := u.Variant(); got != c.want {
			t.Errorf("byte 8 = %#x: Variant() = %v, want %v", c.b, got, c.want)
		}
	}
	counts := map[uuid.Variant]int{}
	for b := 0; b < 256; b++ {
		var u uuid.UUID
		u[8] = byte(b)
		v := u.Variant()
		if v == uuid.Invalid {
			t.Errorf("byte 8 = %#x: Variant() = Invalid", b)
		}
		counts[v]++
	}
	if len(counts) != 4 || counts[uuid.Reserved] != 128 || counts[uuid.RFC4122] != 64 ||
		counts[uuid.Microsoft] != 32 || counts[uuid.Future] != 32 {
		t.Errorf("variants over all values of byte 8: Reserved %d, RFC4122 %d, Microsoft %d, Future %d, kinds %d",
			counts[uuid.Reserved], counts[uuid.RFC4122], counts[uuid.Microsoft], counts[uuid.Future], len(counts))
	}
	// No other byte takes part.
	var ff uuid.UUID
	for i := range ff {
		ff[i] = 0xff
	}
	ff[8] = 0x00
	if got := ff.Variant(); got != uuid.Reserved {
		t.Errorf("all ff but byte 8 = 0: Variant() = %v, want Reserved", got)
	}
}

func TestVariantStringAndValues(t *testing.T) {
	cases := []struct {
		v    uuid.Variant
		num  byte
		want string
	}{
		{uuid.Invalid, 0, "Invalid"},
		{uuid.RFC4122, 1, "RFC4122"},
		{uuid.Reserved, 2, "Reserved"},
		{uuid.Microsoft, 3, "Microsoft"},
		{uuid.Future, 4, "Future"},
		{uuid.Variant(5), 5, "BadVariant5"},
		{uuid.Variant(42), 42, "BadVariant42"},
		{uuid.Variant(255), 255, "BadVariant255"},
	}
	for _, c := range cases {
		if byte(c.v) != c.num {
			t.Errorf("variant %q has value %d, want %d", c.want, byte(c.v), c.num)
		}
		if got := c.v.String(); got != c.want {
			t.Errorf("Variant(%d).String() = %q, want %q", c.num, got, c.want)
		}
	}
	if uuid.Standard != uuid.RFC4122 {
		t.Errorf("Standard = %d, want RFC4122", byte(uuid.Standard))
	}
	u := uuid.MustParse("f47ac10b-58cc-4372-c567-0e02b2c3d479")
	if got := u.Variant().String(); got != "Microsoft" {
		t.Errorf("Variant().String() = %q, want Microsoft", got)
	}
	if got := fmt.Sprint(u.Variant()); got != "Microsoft" {
		t.Errorf("fmt prints the variant as %q", got)
	}
}

func TestCompareIsLexicographicOverBytes(t *testing.T) {
	a := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	b := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	hi := uuid.MustParse("80000000-0000-0000-0000-000000000000")
	lo := uuid.MustParse("7fffffff-ffff-ffff-ffff-ffffffffffff")
	first := uuid.MustParse("01000000-0000-0000-0000-000000000000")
	last := uuid.MustParse("00ffffff-ffff-ffff-ffff-ffffffffffff")
	var zero, max uuid.UUID
	for i := range max {
		max[i] = 0xff
	}
	cases := []struct {
		x, y uuid.UUID
		want int
	}{
		{a, a, 0},
		{zero, zero, 0},
		{max, max, 0},
		{a, b, -1},
		{b, a, 1},
		{zero, a, -1},
		{a, zero, 1},
		{zero, max, -1},
		{max, zero, 1},
		// Bytes compare unsigned.
		{hi, lo, 1},
		{lo, hi, -1},
		// The first byte that differs decides.
		{first, last, 1},
		{last, first, -1},
	}
	for _, c := range cases {
		if got := uuid.Compare(c.x, c.y); got != c.want {
			t.Errorf("Compare(%v, %v) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
	// A difference in each single byte is seen.
	for i := 0; i < 16; i++ {
		var x, y uuid.UUID
		y[i] = 1
		if got := uuid.Compare(x, y); got != -1 {
			t.Errorf("byte %d differs: Compare = %d, want -1", i, got)
		}
		if got := uuid.Compare(y, x); got != 1 {
			t.Errorf("byte %d differs: Compare = %d, want 1", i, got)
		}
	}
}

func TestUUIDsStrings(t *testing.T) {
	list := uuid.UUIDs{
		uuid.MustParse("F47AC10B-58CC-4372-8567-0E02B2C3D479"),
		{},
		fmtSeq(),
		uuid.MustParse("f47ac10b-58cc-4372-8567-0e02b2c3d479"),
	}
	want := []string{
		"f47ac10b-58cc-4372-8567-0e02b2c3d479",
		"00000000-0000-0000-0000-000000000000",
		"00010203-0405-0607-0809-0a0b0c0d0e0f",
		"f47ac10b-58cc-4372-8567-0e02b2c3d479",
	}
	got := list.Strings()
	if len(got) != len(want) {
		t.Fatalf("Strings() has %d items, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Strings()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if n := len(uuid.UUIDs{}.Strings()); n != 0 {
		t.Errorf("Strings() of an empty list has %d items", n)
	}
	var none uuid.UUIDs
	if n := len(none.Strings()); n != 0 {
		t.Errorf("Strings() of a nil list has %d items", n)
	}
	one := uuid.UUIDs{fmtSeq()}.Strings()
	if len(one) != 1 || one[0] != "00010203-0405-0607-0809-0a0b0c0d0e0f" {
		t.Errorf("Strings() of one item = %q", one)
	}
	// A plain slice of UUID converts to UUIDs.
	plain := []uuid.UUID{fmtSeq(), {}}
	conv := uuid.UUIDs(plain).Strings()
	if len(conv) != 2 || conv[0] != want[2] || conv[1] != want[1] {
		t.Errorf("UUIDs(slice).Strings() = %q", conv)
	}
}
