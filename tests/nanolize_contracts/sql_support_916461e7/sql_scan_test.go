//go:build nanolize

package sql_support_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

const scanCanonical = "f47ac10b-58cc-0372-8567-0e02b2c3d479"

var scanCanonicalBytes = [16]byte{
	0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72,
	0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79,
}

var scanOtherBytes = [16]byte{
	0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
	0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10,
}

// A nil source, the empty string and an empty byte slice (nil or not)
// succeed and leave a UUID that already holds a value as it was.
func TestScanEmptySourcesLeaveUUIDUnchanged(t *testing.T) {
	var nilSlice []byte
	cases := []struct {
		name string
		src  interface{}
	}{
		{"nil", nil},
		{"empty string", ""},
		{"empty byte slice", []byte{}},
		{"nil byte slice", nilSlice},
	}
	for _, c := range cases {
		u := uuid.UUID(scanOtherBytes)
		if err := u.Scan(c.src); err != nil {
			t.Errorf("%s: Scan returned error %v, want nil", c.name, err)
		}
		if u != uuid.UUID(scanOtherBytes) {
			t.Errorf("%s: UUID changed to %v", c.name, [16]byte(u))
		}

		var zero uuid.UUID
		if err := zero.Scan(c.src); err != nil {
			t.Errorf("%s: Scan into zero UUID returned error %v, want nil", c.name, err)
		}
		if zero != (uuid.UUID{}) {
			t.Errorf("%s: zero UUID changed to %v", c.name, [16]byte(zero))
		}
	}
}

// A string source is parsed with Parse, in every form Parse accepts.
func TestScanStringIsParsed(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"canonical", "f47ac10b-58cc-0372-8567-0e02b2c3d479"},
		{"upper case", "F47AC10B-58CC-0372-8567-0E02B2C3D479"},
		{"urn", "urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479"},
		{"braces", "{f47ac10b-58cc-0372-8567-0e02b2c3d479}"},
		{"raw hex", "f47ac10b58cc037285670e02b2c3d479"},
	}
	for _, c := range cases {
		u := uuid.UUID(scanOtherBytes)
		if err := u.Scan(c.src); err != nil {
			t.Errorf("%s: Scan(%q) returned error %v", c.name, c.src, err)
			continue
		}
		if u != uuid.UUID(scanCanonicalBytes) {
			t.Errorf("%s: Scan(%q) gave %v, want %v", c.name, c.src, [16]byte(u), scanCanonicalBytes)
		}
		want, err := uuid.Parse(c.src)
		if err != nil {
			t.Errorf("%s: Parse(%q) returned error %v", c.name, c.src, err)
		}
		if u != want {
			t.Errorf("%s: Scan(%q) gave %v, Parse gave %v", c.name, c.src, [16]byte(u), [16]byte(want))
		}
	}
}

// A byte slice of exactly 16 bytes is copied as it is, whatever it holds:
// 16 bytes of text are not parsed, and the UUID keeps no tie to the slice.
func TestScanSixteenBytesAreCopied(t *testing.T) {
	src := make([]byte, 16)
	copy(src, scanCanonicalBytes[:])
	var u uuid.UUID
	if err := u.Scan(src); err != nil {
		t.Fatalf("Scan(16 bytes) returned error %v", err)
	}
	if u != uuid.UUID(scanCanonicalBytes) {
		t.Fatalf("Scan(16 bytes) gave %v, want %v", [16]byte(u), scanCanonicalBytes)
	}
	for i := range src {
		src[i] = 0xff
	}
	if u != uuid.UUID(scanCanonicalBytes) {
		t.Errorf("UUID followed a change of the scanned slice: %v", [16]byte(u))
	}

	text := []byte("0123456789abcdef")
	if err := u.Scan(text); err != nil {
		t.Fatalf("Scan(16 text bytes) returned error %v", err)
	}
	var wantText uuid.UUID
	copy(wantText[:], "0123456789abcdef")
	if u != wantText {
		t.Errorf("Scan(16 text bytes) gave %v, want the bytes themselves %v", [16]byte(u), [16]byte(wantText))
	}
	if got := u.String(); got != "30313233-3435-3637-3839-616263646566" {
		t.Errorf("String after Scan(16 text bytes) = %q", got)
	}

	zeros := make([]byte, 16)
	if err := u.Scan(zeros); err != nil {
		t.Fatalf("Scan(16 zero bytes) returned error %v", err)
	}
	if u != uuid.Nil {
		t.Errorf("Scan(16 zero bytes) gave %v, want Nil", [16]byte(u))
	}
}

// A byte slice of any other length is scanned as its string.
func TestScanBytesOfOtherLengthAreScannedAsString(t *testing.T) {
	good := []string{
		"f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"f47ac10b58cc037285670e02b2c3d479",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
		"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
	}
	for _, s := range good {
		var u uuid.UUID
		if err := u.Scan([]byte(s)); err != nil {
			t.Errorf("Scan([]byte(%q)) returned error %v", s, err)
			continue
		}
		if u != uuid.UUID(scanCanonicalBytes) {
			t.Errorf("Scan([]byte(%q)) gave %v, want %v", s, [16]byte(u), scanCanonicalBytes)
		}
	}

	bad := []struct {
		src  []byte
		want string
	}{
		{scanCanonicalBytes[:15], "Scan: invalid UUID length: 15"},
		{append(append([]byte{}, scanCanonicalBytes[:]...), 0x00), "Scan: invalid UUID length: 17"},
		{[]byte{0x41}, "Scan: invalid UUID length: 1"},
		{[]byte("f47ac10b-58cc-0372-8567-0e02b2c3d4"), "Scan: invalid UUID length: 34"},
		{[]byte("f47ac10b-58cc-0372-8567-0e02b2c3d47g"), "Scan: invalid UUID format"},
		{[]byte("f47ac10b58cc037285670e02b2c3d47z"), "Scan: invalid UUID format"},
	}
	for _, c := range bad {
		var u uuid.UUID
		err := u.Scan(c.src)
		if err == nil {
			t.Errorf("Scan(%d bytes %q) returned no error, UUID %v", len(c.src), c.src, [16]byte(u))
			continue
		}
		if err.Error() != c.want {
			t.Errorf("Scan(%d bytes %q) error = %q, want %q", len(c.src), c.src, err.Error(), c.want)
		}
	}
}

// A string that Parse refuses is reported as "Scan: " and the parse error's text.
func TestScanParseFailureMessage(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"f47ac10b-58cc-0372-8567-0e02b2c3d4", "Scan: invalid UUID length: 34"},
		{"x", "Scan: invalid UUID length: 1"},
		{"f47ac10b-58cc-0372-8567-0e02b2c3d4790", "Scan: invalid UUID length: 37"},
		{"f47ac10b-58cc-0372-8567-0e02b2c3d47g", "Scan: invalid UUID format"},
		{"f47ac10b058cc-0372-8567-0e02b2c3d479", "Scan: invalid UUID format"},
		{"g47ac10b58cc037285670e02b2c3d479", "Scan: invalid UUID format"},
		{"urn:xxid:f47ac10b-58cc-0372-8567-0e02b2c3d479", `Scan: invalid urn prefix: "urn:xxid:"`},
	}
	for _, c := range cases {
		var u uuid.UUID
		err := u.Scan(c.src)
		if err == nil {
			t.Errorf("Scan(%q) returned no error, UUID %v", c.src, [16]byte(u))
			continue
		}
		if err.Error() != c.want {
			t.Errorf("Scan(%q) error = %q, want %q", c.src, err.Error(), c.want)
		}
		perr := func() error { _, e := uuid.Parse(c.src); return e }()
		if perr == nil {
			t.Errorf("Parse(%q) returned no error", c.src)
			continue
		}
		if err.Error() != "Scan: "+perr.Error() {
			t.Errorf("Scan(%q) error = %q, want Scan: and Parse's %q", c.src, err.Error(), perr.Error())
		}
	}
}

// Any source that is not nil, a string or a byte slice is refused, and the
// message names its type as %T prints it.
func TestScanUnsupportedTypeMessage(t *testing.T) {
	s := scanCanonical
	cases := []struct {
		src  interface{}
		want string
	}{
		{6, "Scan: unable to scan type int into UUID"},
		{int64(6), "Scan: unable to scan type int64 into UUID"},
		{3.5, "Scan: unable to scan type float64 into UUID"},
		{true, "Scan: unable to scan type bool into UUID"},
		{time.Unix(0, 0), "Scan: unable to scan type time.Time into UUID"},
		{&s, "Scan: unable to scan type *string into UUID"},
		{scanCanonicalBytes, "Scan: unable to scan type [16]uint8 into UUID"},
		{uuid.UUID(scanCanonicalBytes), "Scan: unable to scan type uuid.UUID into UUID"},
		{[]string{scanCanonical}, "Scan: unable to scan type []string into UUID"},
		{'f', "Scan: unable to scan type int32 into UUID"},
	}
	for _, c := range cases {
		u := uuid.UUID(scanOtherBytes)
		err := u.Scan(c.src)
		if err == nil {
			t.Errorf("Scan(%T) returned no error, want %q", c.src, c.want)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("Scan(%T) error = %q, want %q", c.src, err.Error(), c.want)
		}
	}
}

// One UUID scanned again and again: every successful scan replaces the value,
// and an empty source in between keeps the value of the scan before it.
func TestScanSequenceOnOneUUID(t *testing.T) {
	var u uuid.UUID
	var scanner sql.Scanner = &u

	if err := scanner.Scan(scanCanonical); err != nil {
		t.Fatalf("first Scan returned error %v", err)
	}
	if u != uuid.UUID(scanCanonicalBytes) {
		t.Fatalf("after first Scan UUID = %v", [16]byte(u))
	}

	if err := scanner.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) returned error %v", err)
	}
	if u != uuid.UUID(scanCanonicalBytes) {
		t.Fatalf("Scan(nil) changed UUID to %v", [16]byte(u))
	}

	if err := scanner.Scan(scanOtherBytes[:]); err != nil {
		t.Fatalf("Scan(16 bytes) returned error %v", err)
	}
	if u != uuid.UUID(scanOtherBytes) {
		t.Fatalf("after Scan(16 bytes) UUID = %v", [16]byte(u))
	}

	if err := scanner.Scan(""); err != nil {
		t.Fatalf("Scan(\"\") returned error %v", err)
	}
	if err := scanner.Scan([]byte{}); err != nil {
		t.Fatalf("Scan(empty bytes) returned error %v", err)
	}
	if u != uuid.UUID(scanOtherBytes) {
		t.Fatalf("empty sources changed UUID to %v", [16]byte(u))
	}

	if err := scanner.Scan(scanCanonical); err != nil {
		t.Fatalf("repeated Scan returned error %v", err)
	}
	if err := scanner.Scan(scanCanonical); err != nil {
		t.Fatalf("repeated Scan returned error %v", err)
	}
	if u != uuid.UUID(scanCanonicalBytes) {
		t.Fatalf("after repeated Scan UUID = %v", [16]byte(u))
	}

	if err := scanner.Scan("00000000-0000-0000-0000-000000000000"); err != nil {
		t.Fatalf("Scan(nil UUID text) returned error %v", err)
	}
	if u != uuid.Nil {
		t.Errorf("after Scan(nil UUID text) UUID = %v, want Nil", [16]byte(u))
	}
}
