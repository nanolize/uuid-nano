//go:build nanolize

package uuid_test

import (
	"bytes"
	"encoding"
	"errors"
	"testing"

	"github.com/google/uuid"
)

const sampleText = "f47ac10b-58cc-0372-8567-0e02b2c3d479"

var sampleBytes = [16]byte{
	0xf4, 0x7a, 0xc1, 0x0b,
	0x58, 0xcc,
	0x03, 0x72,
	0x85, 0x67,
	0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79,
}

func TestMarshalTextGivesCanonical36Bytes(t *testing.T) {
	cases := []struct {
		name string
		id   uuid.UUID
		want string
	}{
		{"zero", uuid.UUID{}, "00000000-0000-0000-0000-000000000000"},
		{"all ones", uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, "ffffffff-ffff-ffff-ffff-ffffffffffff"},
		{"sample", uuid.UUID(sampleBytes), sampleText},
		{"counting", uuid.UUID{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}, "00010203-0405-0607-0809-0a0b0c0d0e0f"},
		{"upper nibbles are written in lower case", uuid.UUID{0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF, 0xAB, 0xCD, 0xEF, 0xAB}, "abcdefab-cdef-abcd-efab-cdefabcdefab"},
	}
	for _, tc := range cases {
		got, err := tc.id.MarshalText()
		if err != nil {
			t.Errorf("%s: MarshalText error = %v, want nil", tc.name, err)
		}
		if len(got) != 36 {
			t.Errorf("%s: MarshalText gave %d bytes, want 36", tc.name, len(got))
		}
		if string(got) != tc.want {
			t.Errorf("%s: MarshalText = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestMarshalTextThroughInterface(t *testing.T) {
	var m encoding.TextMarshaler = uuid.UUID(sampleBytes)
	got, err := m.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	if string(got) != sampleText {
		t.Fatalf("MarshalText = %q, want %q", got, sampleText)
	}

	var id uuid.UUID
	var u encoding.TextUnmarshaler = &id
	if err := u.UnmarshalText(got); err != nil {
		t.Fatalf("UnmarshalText(%q) error = %v, want nil", got, err)
	}
	if id != uuid.UUID(sampleBytes) {
		t.Fatalf("UnmarshalText(%q) gave %v, want %v", got, id[:], sampleBytes[:])
	}
}

func TestMarshalTextRepeatedCallsAreIndependent(t *testing.T) {
	id := uuid.UUID(sampleBytes)
	first, err := id.MarshalText()
	if err != nil {
		t.Fatalf("first MarshalText error = %v", err)
	}
	for i := range first {
		first[i] = 'x'
	}
	second, err := id.MarshalText()
	if err != nil {
		t.Fatalf("second MarshalText error = %v", err)
	}
	if string(second) != sampleText {
		t.Errorf("second MarshalText = %q after the first result was overwritten, want %q", second, sampleText)
	}
	if id != uuid.UUID(sampleBytes) {
		t.Errorf("UUID changed to %v after the marshaled text was overwritten", id[:])
	}
}

func TestUnmarshalTextAcceptedForms(t *testing.T) {
	want := uuid.UUID(sampleBytes)
	inputs := []string{
		"f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"F47AC10B-58CC-0372-8567-0E02B2C3D479",
		"f47AC10b-58cC-0372-8567-0e02B2c3D479",
		"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"URN:UUID:F47AC10B-58CC-0372-8567-0E02B2C3D479",
		"Urn:Uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
		"f47ac10b58cc037285670e02b2c3d479",
		"F47AC10B58CC037285670E02B2C3D479",
	}
	for _, in := range inputs {
		// Start from a different value so that an untouched receiver is noticed.
		id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
		data := []byte(in)
		if err := id.UnmarshalText(data); err != nil {
			t.Errorf("UnmarshalText(%q) error = %v, want nil", in, err)
			continue
		}
		if id != want {
			t.Errorf("UnmarshalText(%q) gave %v, want %v", in, id[:], want[:])
		}
		if string(data) != in {
			t.Errorf("UnmarshalText changed its input from %q to %q", in, data)
		}
	}
}

func TestUnmarshalTextBoundaryValues(t *testing.T) {
	var id uuid.UUID
	if err := id.UnmarshalText([]byte("ffffffff-ffff-ffff-ffff-ffffffffffff")); err != nil {
		t.Fatalf("UnmarshalText(all f) error = %v", err)
	}
	for i, b := range id {
		if b != 0xff {
			t.Fatalf("byte %d = %#x after UnmarshalText(all f), want 0xff", i, b)
		}
	}
	if err := id.UnmarshalText([]byte("00000000-0000-0000-0000-000000000000")); err != nil {
		t.Fatalf("UnmarshalText(all 0) error = %v", err)
	}
	if id != (uuid.UUID{}) {
		t.Fatalf("UnmarshalText(all 0) gave %v, want the zero UUID", id[:])
	}
	if err := id.UnmarshalText([]byte("00010203-0405-0607-0809-0a0b0c0d0e0f")); err != nil {
		t.Fatalf("UnmarshalText(counting) error = %v", err)
	}
	for i, b := range id {
		if int(b) != i {
			t.Fatalf("byte %d = %#x after UnmarshalText(counting), want %#x", i, b, i)
		}
	}
}

func TestUnmarshalTextWrongLength(t *testing.T) {
	cases := []struct {
		in   []byte
		want string
	}{
		{nil, "invalid UUID length: 0"},
		{[]byte{}, "invalid UUID length: 0"},
		{[]byte("f"), "invalid UUID length: 1"},
		{[]byte("f47ac10b58cc037285670e02b2c3d47"), "invalid UUID length: 31"},
		{[]byte("f47ac10b58cc037285670e02b2c3d4790"), "invalid UUID length: 33"},
		{[]byte("f47ac10b-58cc-0372-8567-0e02b2c3d47"), "invalid UUID length: 35"},
		{[]byte("f47ac10b-58cc-0372-8567-0e02b2c3d4790"), "invalid UUID length: 37"},
		{[]byte("{f47ac10b-58cc-0372-8567-0e02b2c3d479}}"), "invalid UUID length: 39"},
		{[]byte("urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d47"), "invalid UUID length: 44"},
		{[]byte("urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d4790"), "invalid UUID length: 46"},
	}
	before := uuid.UUID(sampleBytes)
	for _, tc := range cases {
		id := before
		err := id.UnmarshalText(tc.in)
		if err == nil {
			t.Errorf("UnmarshalText(%q) error = nil, want %q", tc.in, tc.want)
			continue
		}
		if err.Error() != tc.want {
			t.Errorf("UnmarshalText(%q) error = %q, want %q", tc.in, err.Error(), tc.want)
		}
		if !uuid.IsInvalidLengthError(err) {
			t.Errorf("IsInvalidLengthError(%q) = false for UnmarshalText(%q)", err.Error(), tc.in)
		}
		if !errors.Is(err, uuid.ErrInvalidLength) {
			t.Errorf("errors.Is(%q, ErrInvalidLength) = false for UnmarshalText(%q)", err.Error(), tc.in)
		}
		if id != before {
			t.Errorf("UnmarshalText(%q) failed and changed the receiver to %v", tc.in, id[:])
		}
	}
}

func TestUnmarshalTextInvalidFormat(t *testing.T) {
	inputs := []string{
		"f47ac10b-58cc-0372-8567-0e02b2c3d47g",
		"g47ac10b-58cc-0372-8567-0e02b2c3d479",
		"f47ac10b+58cc-0372-8567-0e02b2c3d479",
		"f47ac10b-58cc+0372-8567-0e02b2c3d479",
		"f47ac10b-58cc-0372+8567-0e02b2c3d479",
		"f47ac10b-58cc-0372-8567+0e02b2c3d479",
		"f47ac10b58cc-0372-8567-0e02b2c3d4790",
		"f47ac10b58cc037285670e02b2c3d47z",
		"z47ac10b58cc037285670e02b2c3d479",
		"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d47x",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d47x}",
		"{f47ac10b_58cc-0372-8567-0e02b2c3d479}",
	}
	before := uuid.UUID(sampleBytes)
	for _, in := range inputs {
		id := before
		err := id.UnmarshalText([]byte(in))
		if err == nil {
			t.Errorf("UnmarshalText(%q) error = nil, want invalid UUID format", in)
			continue
		}
		if _, parseErr := uuid.ParseBytes([]byte(in)); err != parseErr {
			t.Errorf("UnmarshalText(%q) error = %v, want the value ParseBytes returns, %v", in, err, parseErr)
		}
		if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
			t.Errorf("errors.Is(%q, ErrInvalidUUIDFormat) = false for UnmarshalText(%q)", err.Error(), in)
		}
		if err.Error() != "invalid UUID format" {
			t.Errorf("UnmarshalText(%q) error = %q, want %q", in, err.Error(), "invalid UUID format")
		}
		if id != before {
			t.Errorf("UnmarshalText(%q) failed and changed the receiver to %v", in, id[:])
		}
	}
}

func TestUnmarshalTextBadURNPrefix(t *testing.T) {
	before := uuid.UUID(sampleBytes)
	id := before
	err := id.UnmarshalText([]byte("urn:uuix:00000000-0000-0000-0000-000000000000"))
	if err == nil {
		t.Fatal("UnmarshalText with the prefix urn:uuix: gave no error")
	}
	if want := `invalid urn prefix: "urn:uuix:"`; err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
	if !errors.Is(err, uuid.ErrInvalidURNPrefix) {
		t.Errorf("errors.Is(%q, ErrInvalidURNPrefix) = false", err.Error())
	}
	if id != before {
		t.Errorf("failed UnmarshalText changed the receiver to %v", id[:])
	}
}

func TestUnmarshalTextMatchesParseBytes(t *testing.T) {
	inputs := []string{
		"",
		"x",
		"f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"F47AC10B-58CC-0372-8567-0E02B2C3D479",
		"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"URN:UUID:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"urn:uuix:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		"xxxxxxxxxf47ac10b-58cc-0372-8567-0e02b2c3d479",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
		"[f47ac10b-58cc-0372-8567-0e02b2c3d479]",
		"{f47ac10b-58cc-0372-8567-0e02b2c3d47x}",
		"f47ac10b58cc037285670e02b2c3d479",
		"f47ac10b58cc037285670e02b2c3d47x",
		"f47ac10b-58cc-0372-8567-0e02b2c3d47x",
		"f47ac10b 58cc-0372-8567-0e02b2c3d479",
		"f47ac10b-58cc-0372-8567-0e02b2c3d4790",
		"f47ac10b-58cc-0372-8567-0e02b2c3d47",
	}
	before := uuid.UUID{0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22, 0x22}
	accepted, rejected := 0, 0
	for _, in := range inputs {
		want, wantErr := uuid.ParseBytes([]byte(in))
		id := before
		err := id.UnmarshalText([]byte(in))
		if wantErr == nil {
			accepted++
			if err != nil {
				t.Errorf("UnmarshalText(%q) error = %v, but ParseBytes accepts it", in, err)
				continue
			}
			if id != want {
				t.Errorf("UnmarshalText(%q) gave %v, ParseBytes gave %v", in, id[:], want[:])
			}
			continue
		}
		rejected++
		if err == nil {
			t.Errorf("UnmarshalText(%q) error = nil, but ParseBytes fails with %v", in, wantErr)
			continue
		}
		if err != wantErr {
			t.Errorf("UnmarshalText(%q) error = %v, want the value ParseBytes returns, %v", in, err, wantErr)
		}
		if err.Error() != wantErr.Error() {
			t.Errorf("UnmarshalText(%q) error = %q, ParseBytes says %q", in, err.Error(), wantErr.Error())
		}
		if id != before {
			t.Errorf("UnmarshalText(%q) failed and changed the receiver to %v", in, id[:])
		}
	}
	if accepted != 7 || rejected != 10 {
		t.Errorf("ParseBytes accepted %d and rejected %d of the inputs, want 7 and 10", accepted, rejected)
	}
}

func TestTextRoundTripAndSequence(t *testing.T) {
	var id uuid.UUID

	// A success sets the receiver.
	if err := id.UnmarshalText([]byte("urn:uuid:" + sampleText)); err != nil {
		t.Fatalf("first UnmarshalText error = %v", err)
	}
	if id != uuid.UUID(sampleBytes) {
		t.Fatalf("after the first UnmarshalText the UUID is %v, want %v", id[:], sampleBytes[:])
	}

	// A failure keeps what the success set.
	if err := id.UnmarshalText([]byte("not a uuid")); err == nil {
		t.Fatal("UnmarshalText(\"not a uuid\") gave no error")
	}
	text, err := id.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText after a failed UnmarshalText: error = %v", err)
	}
	if string(text) != sampleText {
		t.Fatalf("MarshalText after a failed UnmarshalText = %q, want %q", text, sampleText)
	}

	// A later success overwrites it.
	if err := id.UnmarshalText([]byte("00010203-0405-0607-0809-0a0b0c0d0e0f")); err != nil {
		t.Fatalf("second UnmarshalText error = %v", err)
	}
	text, err = id.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText after the second UnmarshalText: error = %v", err)
	}
	if string(text) != "00010203-0405-0607-0809-0a0b0c0d0e0f" {
		t.Fatalf("MarshalText after the second UnmarshalText = %q", text)
	}

	// What MarshalText gives reads back as the same UUID.
	var back uuid.UUID
	if err := back.UnmarshalText(text); err != nil {
		t.Fatalf("UnmarshalText of MarshalText's result: error = %v", err)
	}
	if back != id {
		t.Fatalf("round trip gave %v, want %v", back[:], id[:])
	}
	if !bytes.Equal(text, []byte(id.String())) {
		t.Fatalf("MarshalText = %q, String = %q", text, id.String())
	}
}
