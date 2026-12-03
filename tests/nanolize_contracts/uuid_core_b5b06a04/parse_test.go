//go:build nanolize

package uuid_core_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

var parseWant = uuid.UUID{
	0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x43, 0x72,
	0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79,
}

const parseCanon = "f47ac10b-58cc-4372-8567-0e02b2c3d479"

// parseBoth runs Parse and ParseBytes on the same input and requires that
// both agree on the value and on the error text.
func parseBoth(t *testing.T, in string) (uuid.UUID, error) {
	t.Helper()
	u1, err1 := uuid.Parse(in)
	raw := []byte(in)
	u2, err2 := uuid.ParseBytes(raw)
	if string(raw) != in {
		t.Errorf("ParseBytes(%q) changed its input to %q", in, raw)
	}
	if (err1 == nil) != (err2 == nil) {
		t.Fatalf("Parse(%q) error %v, ParseBytes error %v", in, err1, err2)
	}
	if err1 != nil {
		if err1.Error() != err2.Error() {
			t.Fatalf("Parse(%q) error %q, ParseBytes error %q", in, err1.Error(), err2.Error())
		}
		return u1, err1
	}
	if u1 != u2 {
		t.Fatalf("Parse(%q) = %v, ParseBytes = %v", in, u1, u2)
	}
	return u1, nil
}

func TestParseCanonicalForm(t *testing.T) {
	for _, in := range []string{
		parseCanon,
		"F47AC10B-58CC-4372-8567-0E02B2C3D479",
		"f47Ac10b-58cC-4372-8567-0E02b2c3D479",
	} {
		got, err := parseBoth(t, in)
		if err != nil {
			t.Errorf("Parse(%q) error %v", in, err)
			continue
		}
		if got != parseWant {
			t.Errorf("Parse(%q) = %v, want %v", in, [16]byte(got), [16]byte(parseWant))
		}
	}
	zero, err := parseBoth(t, "00000000-0000-0000-0000-000000000000")
	if err != nil || zero != (uuid.UUID{}) {
		t.Errorf("Parse(all zero) = %v, %v", [16]byte(zero), err)
	}
	var ff uuid.UUID
	for i := range ff {
		ff[i] = 0xff
	}
	high, err := parseBoth(t, "FFFFFFFF-ffff-FFFF-ffff-FFFFFFFFFFFF")
	if err != nil || high != ff {
		t.Errorf("Parse(all f) = %v, %v", [16]byte(high), err)
	}
	seq, err := parseBoth(t, "00010203-0405-0607-0809-0a0b0c0d0e0f")
	if err != nil {
		t.Fatalf("Parse(sequence) error %v", err)
	}
	for i := range seq {
		if seq[i] != byte(i) {
			t.Errorf("byte %d = %#x, want %#x", i, seq[i], i)
		}
	}
}

func TestParseURNForm(t *testing.T) {
	for _, in := range []string{
		"urn:uuid:" + parseCanon,
		"URN:UUID:" + parseCanon,
		"Urn:uuID:" + parseCanon,
	} {
		got, err := parseBoth(t, in)
		if err != nil {
			t.Errorf("Parse(%q) error %v", in, err)
			continue
		}
		if got != parseWant {
			t.Errorf("Parse(%q) = %v", in, [16]byte(got))
		}
	}
}

func TestParseURNFormRejectsOtherPrefix(t *testing.T) {
	cases := []struct{ in, msg string }{
		{"urn:uuix:" + parseCanon, `invalid urn prefix: "urn:uuix:"`},
		{"urn-uuid:" + parseCanon, `invalid urn prefix: "urn-uuid:"`},
		{"123456789" + parseCanon, `invalid urn prefix: "123456789"`},
		{"uuid:urn:" + parseCanon, `invalid urn prefix: "uuid:urn:"`},
	}
	for _, c := range cases {
		_, err := parseBoth(t, c.in)
		if err == nil {
			t.Errorf("Parse(%q) succeeded, want an error", c.in)
			continue
		}
		if err.Error() != c.msg {
			t.Errorf("Parse(%q) error %q, want %q", c.in, err.Error(), c.msg)
		}
	}
	// A right prefix does not excuse a wrong body.
	_, err := parseBoth(t, "urn:uuid:g47ac10b-58cc-4372-8567-0e02b2c3d479")
	if err == nil || err.Error() != "invalid UUID format" {
		t.Errorf("Parse(urn with bad digit) error %v, want invalid UUID format", err)
	}
}

func TestParseBracedFormIgnoresTheTwoOuterBytes(t *testing.T) {
	for _, in := range []string{
		"{" + parseCanon + "}",
		"(" + parseCanon + ")",
		"{" + parseCanon + ")",
		"x" + parseCanon + "y",
		" " + parseCanon + " ",
		"-" + parseCanon + "-",
	} {
		got, err := parseBoth(t, in)
		if err != nil {
			t.Errorf("Parse(%q) error %v", in, err)
			continue
		}
		if got != parseWant {
			t.Errorf("Parse(%q) = %v", in, [16]byte(got))
		}
	}
	_, err := parseBoth(t, "{f47ac10b-58cc-4372-8567-0e02b2c3d47z}")
	if err == nil || err.Error() != "invalid UUID format" {
		t.Errorf("Parse(braced with bad digit) error %v, want invalid UUID format", err)
	}
	_, err = parseBoth(t, "{f47ac10b558cc-4372-8567-0e02b2c3d479}")
	if err == nil || err.Error() != "invalid UUID format" {
		t.Errorf("Parse(braced with a missing dash) error %v, want invalid UUID format", err)
	}
}

func TestParseRawHexForm(t *testing.T) {
	for _, in := range []string{
		"f47ac10b58cc437285670e02b2c3d479",
		"F47AC10B58CC437285670E02B2C3D479",
		"f47AC10b58cc437285670e02B2C3d479",
	} {
		got, err := parseBoth(t, in)
		if err != nil {
			t.Errorf("Parse(%q) error %v", in, err)
			continue
		}
		if got != parseWant {
			t.Errorf("Parse(%q) = %v", in, [16]byte(got))
		}
	}
	for _, in := range []string{
		"g47ac10b58cc437285670e02b2c3d479",
		"f47ac10b58cc437285670e02b2c3d47g",
		"f47ac10b-58cc437285670e02b2c3d47",
		"f47ac10b58cc4372 5670e02b2c3d479",
		"f47ac10b58cc437285670e02b2c3d4é",
	} {
		if len(in) != 32 {
			t.Fatalf("test input %q has %d bytes, want 32", in, len(in))
		}
		_, err := parseBoth(t, in)
		if err == nil || err.Error() != "invalid UUID format" {
			t.Errorf("Parse(%q) error %v, want invalid UUID format", in, err)
		}
	}
}

func TestParseCanonicalFormRejectsBadDashesAndDigits(t *testing.T) {
	for _, in := range []string{
		"f47ac10b158cc-4372-8567-0e02b2c3d479",
		"f47ac10b-58cc24372-8567-0e02b2c3d479",
		"f47ac10b-58cc-437238567-0e02b2c3d479",
		"f47ac10b-58cc-4372-856740e02b2c3d479",
		"f47ac10b-58cc-4372-8567-0e02-2c3d479",
		"g47ac10b-58cc-4372-8567-0e02b2c3d479",
		"f47ac10b-58cc-4372-8567-0e02b2c3d47G",
		"f47ac10b-58cc-4372-8567-0e02b2c3d4 9",
		"f47ac10b-58cc-4372-8567-0e02b2c3d4é",
		"f47ac10b58cc437285670e02b2c3d479----",
		"------------------------------------",
	} {
		if len(in) != 36 {
			t.Fatalf("test input %q has %d bytes, want 36", in, len(in))
		}
		_, err := parseBoth(t, in)
		if err == nil || err.Error() != "invalid UUID format" {
			t.Errorf("Parse(%q) error %v, want invalid UUID format", in, err)
		}
	}
}

func TestParseRejectsEveryOtherLength(t *testing.T) {
	const long = "urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d479-0123456789"
	accepted := map[int]bool{32: true, 36: true, 38: true, 45: true}
	seen := 0
	for n := 0; n <= len(long); n++ {
		if accepted[n] {
			continue
		}
		in := long[:n]
		_, err := parseBoth(t, in)
		want := fmt.Sprintf("invalid UUID length: %d", n)
		if err == nil || err.Error() != want {
			t.Errorf("Parse(%d bytes) error %v, want %q", n, err, want)
		}
		seen++
	}
	if seen != len(long)+1-4 {
		t.Errorf("checked %d lengths, want %d", seen, len(long)+1-4)
	}
	// The length counts bytes, not characters: 35 characters, 36 bytes.
	_, err := parseBoth(t, "f47ac10b-58cc-4372-8567-0e02b2c3dé7")
	if err == nil || err.Error() != "invalid UUID format" {
		t.Errorf("Parse(36 bytes with a two byte rune) error %v, want invalid UUID format", err)
	}
	if _, err := uuid.ParseBytes(nil); err == nil || err.Error() != "invalid UUID length: 0" {
		t.Errorf("ParseBytes(nil) error %v, want invalid UUID length: 0", err)
	}
}

func TestMustParseReturnsWhatParseReturns(t *testing.T) {
	for _, in := range []string{
		parseCanon,
		"urn:uuid:" + parseCanon,
		"{" + parseCanon + "}",
		"f47ac10b58cc437285670e02b2c3d479",
	} {
		if got := uuid.MustParse(in); got != parseWant {
			t.Errorf("MustParse(%q) = %v", in, [16]byte(got))
		}
	}
}

func mustParsePanic(in string) (text string, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			text = fmt.Sprint(r)
			panicked = true
		}
	}()
	uuid.MustParse(in)
	return "", false
}

func TestMustParsePanicsWithInputAndReason(t *testing.T) {
	cases := []struct{ in, msg string }{
		{"", "uuid: Parse(): invalid UUID length: 0"},
		{"abc", "uuid: Parse(abc): invalid UUID length: 3"},
		{
			"g47ac10b-58cc-4372-8567-0e02b2c3d479",
			"uuid: Parse(g47ac10b-58cc-4372-8567-0e02b2c3d479): invalid UUID format",
		},
		{
			"urn:uuix:" + parseCanon,
			`uuid: Parse(urn:uuix:f47ac10b-58cc-4372-8567-0e02b2c3d479): invalid urn prefix: "urn:uuix:"`,
		},
	}
	for _, c := range cases {
		text, panicked := mustParsePanic(c.in)
		if !panicked {
			t.Errorf("MustParse(%q) did not panic", c.in)
			continue
		}
		if text != c.msg {
			t.Errorf("MustParse(%q) panicked with %q, want %q", c.in, text, c.msg)
		}
	}
	// A failure does not spoil a later call.
	if got := uuid.MustParse(parseCanon); got != parseWant {
		t.Errorf("MustParse after a panic = %v", [16]byte(got))
	}
}
