//go:build nanolize

package uuid_test

import (
	"bytes"
	"encoding"
	"testing"

	"github.com/google/uuid"
)

var binSample = []byte{
	0x7d, 0x44, 0x48, 0x40,
	0x9d, 0xc0,
	0x11, 0xd1,
	0xb2, 0x45,
	0x5f, 0xfd, 0xce, 0x74, 0xfa, 0xd2,
}

func filled(n int, b byte) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

func TestMarshalBinaryGivesThe16Bytes(t *testing.T) {
	cases := []struct {
		name string
		id   uuid.UUID
		want []byte
	}{
		{"zero", uuid.UUID{}, make([]byte, 16)},
		{"all ones", uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, filled(16, 0xff)},
		{"sample", uuid.UUID{0x7d, 0x44, 0x48, 0x40, 0x9d, 0xc0, 0x11, 0xd1, 0xb2, 0x45, 0x5f, 0xfd, 0xce, 0x74, 0xfa, 0xd2}, binSample},
		{"counting", uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}},
	}
	for _, tc := range cases {
		got, err := tc.id.MarshalBinary()
		if err != nil {
			t.Errorf("%s: MarshalBinary error = %v, want nil", tc.name, err)
		}
		if len(got) != 16 {
			t.Errorf("%s: MarshalBinary gave %d bytes, want 16", tc.name, len(got))
		}
		if !bytes.Equal(got, tc.want) {
			t.Errorf("%s: MarshalBinary = %x, want %x", tc.name, got, tc.want)
		}
	}
}

func TestMarshalBinaryOfParsedText(t *testing.T) {
	id := uuid.MustParse("7d444840-9dc0-11d1-b245-5ffdce74fad2")
	got, err := id.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	if !bytes.Equal(got, binSample) {
		t.Fatalf("MarshalBinary = %x, want %x", got, binSample)
	}
}

func TestMarshalBinaryResultDoesNotAliasTheUUID(t *testing.T) {
	var id uuid.UUID
	copy(id[:], binSample)
	first, err := id.MarshalBinary()
	if err != nil {
		t.Fatalf("first MarshalBinary error = %v", err)
	}
	for i := range first {
		first[i] = 0xee
	}
	if !bytes.Equal(id[:], binSample) {
		t.Errorf("UUID is %x after the marshaled bytes were overwritten, want %x", id[:], binSample)
	}
	second, err := id.MarshalBinary()
	if err != nil {
		t.Fatalf("second MarshalBinary error = %v", err)
	}
	if !bytes.Equal(second, binSample) {
		t.Errorf("second MarshalBinary = %x, want %x", second, binSample)
	}
}

func TestUnmarshalBinaryCopies16Bytes(t *testing.T) {
	data := append([]byte(nil), binSample...)
	id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	if err := id.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary(16 bytes) error = %v, want nil", err)
	}
	if !bytes.Equal(id[:], binSample) {
		t.Fatalf("UnmarshalBinary gave %x, want %x", id[:], binSample)
	}
	if id.String() != "7d444840-9dc0-11d1-b245-5ffdce74fad2" {
		t.Fatalf("String after UnmarshalBinary = %q", id.String())
	}
	if !bytes.Equal(data, binSample) {
		t.Fatalf("UnmarshalBinary changed its input to %x", data)
	}
	// The bytes are copied: the UUID does not follow the slice afterwards.
	for i := range data {
		data[i] = 0
	}
	if !bytes.Equal(id[:], binSample) {
		t.Fatalf("UUID is %x after the input slice was overwritten, want %x", id[:], binSample)
	}
}

func TestUnmarshalBinaryBoundaryValues(t *testing.T) {
	id := uuid.UUID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	if err := id.UnmarshalBinary(make([]byte, 16)); err != nil {
		t.Fatalf("UnmarshalBinary(16 zero bytes) error = %v", err)
	}
	if id != (uuid.UUID{}) {
		t.Fatalf("UnmarshalBinary(16 zero bytes) gave %x", id[:])
	}
	if err := id.UnmarshalBinary(filled(16, 0xff)); err != nil {
		t.Fatalf("UnmarshalBinary(16 0xff bytes) error = %v", err)
	}
	if id.String() != "ffffffff-ffff-ffff-ffff-ffffffffffff" {
		t.Fatalf("UnmarshalBinary(16 0xff bytes) gave %q", id.String())
	}
}

func TestUnmarshalBinaryWrongLength(t *testing.T) {
	cases := []struct {
		in   []byte
		want string
	}{
		{nil, "invalid UUID (got 0 bytes)"},
		{[]byte{}, "invalid UUID (got 0 bytes)"},
		{filled(1, 0xaa), "invalid UUID (got 1 bytes)"},
		{filled(15, 0xaa), "invalid UUID (got 15 bytes)"},
		{filled(17, 0xaa), "invalid UUID (got 17 bytes)"},
		{filled(32, 0xaa), "invalid UUID (got 32 bytes)"},
		{[]byte("7d444840-9dc0-11d1-b245-5ffdce74fad2"), "invalid UUID (got 36 bytes)"},
	}
	var before uuid.UUID
	copy(before[:], binSample)
	for _, tc := range cases {
		id := before
		err := id.UnmarshalBinary(tc.in)
		if err == nil {
			t.Errorf("UnmarshalBinary(%d bytes) error = nil, want %q", len(tc.in), tc.want)
			continue
		}
		if err.Error() != tc.want {
			t.Errorf("UnmarshalBinary(%d bytes) error = %q, want %q", len(tc.in), err.Error(), tc.want)
		}
		if id != before {
			t.Errorf("UnmarshalBinary(%d bytes) failed and changed the receiver to %x", len(tc.in), id[:])
		}
	}
}

func TestBinaryThroughInterfaces(t *testing.T) {
	var src uuid.UUID
	copy(src[:], binSample)
	var m encoding.BinaryMarshaler = src
	data, err := m.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v", err)
	}
	if !bytes.Equal(data, binSample) {
		t.Fatalf("MarshalBinary = %x, want %x", data, binSample)
	}
	var dst uuid.UUID
	var u encoding.BinaryUnmarshaler = &dst
	if err := u.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary error = %v", err)
	}
	if dst != src {
		t.Fatalf("binary round trip gave %x, want %x", dst[:], src[:])
	}
}

func TestBinarySequence(t *testing.T) {
	var id uuid.UUID

	if err := id.UnmarshalBinary(binSample); err != nil {
		t.Fatalf("first UnmarshalBinary error = %v", err)
	}

	// A failure keeps what the success set.
	err := id.UnmarshalBinary(binSample[:15])
	if err == nil || err.Error() != "invalid UUID (got 15 bytes)" {
		t.Fatalf("UnmarshalBinary(15 bytes) error = %v, want invalid UUID (got 15 bytes)", err)
	}
	got, err := id.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary after a failed UnmarshalBinary: error = %v", err)
	}
	if !bytes.Equal(got, binSample) {
		t.Fatalf("MarshalBinary after a failed UnmarshalBinary = %x, want %x", got, binSample)
	}

	// A later success overwrites every byte.
	next := []byte{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	if err := id.UnmarshalBinary(next); err != nil {
		t.Fatalf("second UnmarshalBinary error = %v", err)
	}
	got, err = id.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary after the second UnmarshalBinary: error = %v", err)
	}
	if !bytes.Equal(got, next) {
		t.Fatalf("MarshalBinary after the second UnmarshalBinary = %x, want %x", got, next)
	}

	// The same input again gives the same UUID.
	if err := id.UnmarshalBinary(next); err != nil {
		t.Fatalf("repeated UnmarshalBinary error = %v", err)
	}
	if id.String() != "0f0e0d0c-0b0a-0908-0706-050403020100" {
		t.Fatalf("String after the repeated UnmarshalBinary = %q", id.String())
	}
}

func TestFromBytesIsUnmarshalBinaryIntoNewUUID(t *testing.T) {
	data := append([]byte(nil), binSample...)
	id, err := uuid.FromBytes(data)
	if err != nil {
		t.Fatalf("FromBytes(16 bytes) error = %v, want nil", err)
	}
	if !bytes.Equal(id[:], binSample) {
		t.Fatalf("FromBytes = %x, want %x", id[:], binSample)
	}
	var viaMethod uuid.UUID
	if err := viaMethod.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary error = %v", err)
	}
	if id != viaMethod {
		t.Fatalf("FromBytes = %x, UnmarshalBinary = %x", id[:], viaMethod[:])
	}
	// The bytes are copied from the slice.
	for i := range data {
		data[i] = 0x33
	}
	if !bytes.Equal(id[:], binSample) {
		t.Fatalf("FromBytes result is %x after the input slice was overwritten", id[:])
	}
}

func TestFromBytesWrongLength(t *testing.T) {
	cases := []struct {
		in   []byte
		want string
	}{
		{nil, "invalid UUID (got 0 bytes)"},
		{[]byte{}, "invalid UUID (got 0 bytes)"},
		{filled(15, 0xaa), "invalid UUID (got 15 bytes)"},
		{filled(17, 0xaa), "invalid UUID (got 17 bytes)"},
	}
	for _, tc := range cases {
		id, err := uuid.FromBytes(tc.in)
		if err == nil {
			t.Errorf("FromBytes(%d bytes) error = nil, want %q", len(tc.in), tc.want)
			continue
		}
		if err.Error() != tc.want {
			t.Errorf("FromBytes(%d bytes) error = %q, want %q", len(tc.in), err.Error(), tc.want)
		}
		var viaMethod uuid.UUID
		methodErr := viaMethod.UnmarshalBinary(tc.in)
		if methodErr == nil || methodErr.Error() != err.Error() {
			t.Errorf("UnmarshalBinary(%d bytes) error = %v, FromBytes says %q", len(tc.in), methodErr, err.Error())
		}
		if id != (uuid.UUID{}) {
			t.Errorf("FromBytes(%d bytes) failed and returned %x, want the zero UUID", len(tc.in), id[:])
		}
	}
}

func TestTextAndBinaryAgree(t *testing.T) {
	var id uuid.UUID
	if err := id.UnmarshalBinary(binSample); err != nil {
		t.Fatalf("UnmarshalBinary error = %v", err)
	}
	text, err := id.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v", err)
	}
	if string(text) != "7d444840-9dc0-11d1-b245-5ffdce74fad2" {
		t.Fatalf("MarshalText = %q", text)
	}
	var fromText uuid.UUID
	if err := fromText.UnmarshalText(text); err != nil {
		t.Fatalf("UnmarshalText error = %v", err)
	}
	bin, err := fromText.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v", err)
	}
	if !bytes.Equal(bin, binSample) {
		t.Fatalf("MarshalBinary after the text round trip = %x, want %x", bin, binSample)
	}
}
