//go:build nanolize

package sql_support_test

import (
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/google/uuid"
)

// Value returns the String form of the UUID and a nil error.
func TestValueReturnsStringForm(t *testing.T) {
	cases := []struct {
		u    uuid.UUID
		want string
	}{
		{uuid.Nil, "00000000-0000-0000-0000-000000000000"},
		{uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79},
			"f47ac10b-58cc-0372-8567-0e02b2c3d479"},
		{uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
			"ffffffff-ffff-ffff-ffff-ffffffffffff"},
		{uuid.UUID{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f},
			"00010203-0405-0607-0809-0a0b0c0d0e0f"},
	}
	for _, c := range cases {
		val, err := c.u.Value()
		if err != nil {
			t.Errorf("Value of %v returned error %v, want nil", [16]byte(c.u), err)
		}
		s, ok := val.(string)
		if !ok {
			t.Errorf("Value of %v is a %T, want a string", [16]byte(c.u), val)
			continue
		}
		if s != c.want {
			t.Errorf("Value of %v = %q, want %q", [16]byte(c.u), s, c.want)
		}
		if s != c.u.String() {
			t.Errorf("Value of %v = %q, String = %q", [16]byte(c.u), s, c.u.String())
		}
	}
}

// Value writes the canonical lower-case form, whatever form the UUID was read from.
func TestValueOfParsedFormsIsCanonical(t *testing.T) {
	const want = "f47ac10b-58cc-0372-8567-0e02b2c3d479"
	for _, src := range []string{
		"F47AC10B-58CC-0372-8567-0E02B2C3D479",
		"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
		"f47ac10b58cc037285670e02b2c3d479",
	} {
		val, err := uuid.MustParse(src).Value()
		if err != nil {
			t.Errorf("Value of %q returned error %v", src, err)
		}
		if val != driver.Value(want) {
			t.Errorf("Value of %q = %v, want %q", src, val, want)
		}
	}
}

// UUID is usable where database/sql asks for a Valuer and *UUID where it asks
// for a Scanner; the value a Valuer hands out is one a driver accepts.
func TestUUIDThroughSQLInterfaces(t *testing.T) {
	const text = "f47ac10b-58cc-0372-8567-0e02b2c3d479"
	src := uuid.MustParse(text)

	var valuer driver.Valuer = src
	val, err := valuer.Value()
	if err != nil {
		t.Fatalf("Value returned error %v", err)
	}
	if val != driver.Value(text) {
		t.Fatalf("Value = %v, want %q", val, text)
	}
	if !driver.IsValue(val) {
		t.Errorf("Value returned a %T, which is no driver value", val)
	}

	var ptrValuer driver.Valuer = &src
	pval, err := ptrValuer.Value()
	if err != nil {
		t.Fatalf("Value through a pointer returned error %v", err)
	}
	if pval != driver.Value(text) {
		t.Errorf("Value through a pointer = %v, want %q", pval, text)
	}

	var dst uuid.UUID
	var scanner sql.Scanner = &dst
	if err := scanner.Scan(val); err != nil {
		t.Fatalf("Scan of the written value returned error %v", err)
	}
	if dst != src {
		t.Errorf("Scan of the written value gave %v, want %v", [16]byte(dst), [16]byte(src))
	}
}

// What Value writes, Scan reads back, as a string and as the bytes of that string.
func TestValueThenScanRoundTrip(t *testing.T) {
	sources := []uuid.UUID{
		uuid.Nil,
		{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		{0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01},
	}
	for _, src := range sources {
		val, err := src.Value()
		if err != nil {
			t.Errorf("Value of %v returned error %v", [16]byte(src), err)
			continue
		}
		s, ok := val.(string)
		if !ok {
			t.Errorf("Value of %v is a %T, want a string", [16]byte(src), val)
			continue
		}
		if len(s) != 36 {
			t.Errorf("Value of %v = %q, %d characters, want 36", [16]byte(src), s, len(s))
		}

		fromString := uuid.UUID{0xaa, 0xbb}
		if err := fromString.Scan(s); err != nil {
			t.Errorf("Scan(%q) returned error %v", s, err)
		}
		if fromString != src {
			t.Errorf("Scan(%q) gave %v, want %v", s, [16]byte(fromString), [16]byte(src))
		}

		fromBytes := uuid.UUID{0xaa, 0xbb}
		if err := fromBytes.Scan([]byte(s)); err != nil {
			t.Errorf("Scan([]byte(%q)) returned error %v", s, err)
		}
		if fromBytes != src {
			t.Errorf("Scan([]byte(%q)) gave %v, want %v", s, [16]byte(fromBytes), [16]byte(src))
		}
	}
}

// Value does not change the UUID it is called on, and repeats its answer.
func TestValueRepeatsAndLeavesUUID(t *testing.T) {
	u := uuid.UUID{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}
	const want = "12345678-9abc-def0-1234-56789abcdef0"
	for i := 0; i < 3; i++ {
		val, err := u.Value()
		if err != nil {
			t.Fatalf("call %d: Value returned error %v", i, err)
		}
		if val != driver.Value(want) {
			t.Fatalf("call %d: Value = %v, want %q", i, val, want)
		}
	}
	if u != (uuid.UUID{0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0, 0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0}) {
		t.Errorf("Value changed the UUID to %v", [16]byte(u))
	}

	if err := u.Scan([]byte{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}); err != nil {
		t.Fatalf("Scan returned error %v", err)
	}
	val, err := u.Value()
	if err != nil {
		t.Fatalf("Value after Scan returned error %v", err)
	}
	if val != driver.Value("f47ac10b-58cc-0372-8567-0e02b2c3d479") {
		t.Errorf("Value after Scan = %v", val)
	}
}
