//go:build nanolize

package null_uuid_marshal_test

import (
	"bytes"
	"encoding"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

const marshalText = "12345678-abcd-1234-abcd-0123456789ab"

var marshalBytes = [16]byte{0x12, 0x34, 0x56, 0x78, 0xab, 0xcd, 0x12, 0x34, 0xab, 0xcd, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab}

func validOne() uuid.NullUUID {
	return uuid.NullUUID{UUID: uuid.UUID(marshalBytes), Valid: true}
}

// ---- binary ----

func TestMarshalBinaryOfValidIsThe16Bytes(t *testing.T) {
	got, err := validOne().MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	if !bytes.Equal(got, marshalBytes[:]) {
		t.Errorf("MarshalBinary = %x, want %x", got, marshalBytes[:])
	}
}

func TestMarshalBinaryOfInvalidIsEmptyWithoutError(t *testing.T) {
	got, err := uuid.NullUUID{}.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("MarshalBinary of the zero NullUUID = %x, want an empty result", got)
	}

	// The UUID does not show while Valid is false.
	got, err = uuid.NullUUID{UUID: uuid.UUID(marshalBytes)}.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("MarshalBinary of an invalid NullUUID = %x, want an empty result", got)
	}
}

func TestUnmarshalBinary16BytesSetsUUIDAndValid(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.UnmarshalBinary(marshalBytes[:]); err != nil {
		t.Fatalf("UnmarshalBinary error = %v, want nil", err)
	}
	if !nu.Valid {
		t.Errorf("Valid = false after UnmarshalBinary of 16 bytes, want true")
	}
	if nu.UUID != uuid.UUID(marshalBytes) {
		t.Errorf("UUID = %v, want %s", nu.UUID, marshalText)
	}
}

func TestUnmarshalBinaryOf16ZeroBytesIsAValidNilUUID(t *testing.T) {
	nu := uuid.NullUUID{UUID: uuid.UUID(marshalBytes)}
	if err := nu.UnmarshalBinary(make([]byte, 16)); err != nil {
		t.Fatalf("UnmarshalBinary error = %v, want nil", err)
	}
	if !nu.Valid {
		t.Errorf("Valid = false, want true: sixteen zero bytes are a UUID, not NULL")
	}
	if nu.UUID != uuid.Nil {
		t.Errorf("UUID = %v, want the Nil UUID", nu.UUID)
	}
}

func TestUnmarshalBinaryWrongLengthFailsWithUUIDErrorText(t *testing.T) {
	cases := []struct {
		data []byte
		want string
	}{
		{nil, "invalid UUID (got 0 bytes)"},
		{[]byte{}, "invalid UUID (got 0 bytes)"},
		{marshalBytes[:15], "invalid UUID (got 15 bytes)"},
		{append(append([]byte{}, marshalBytes[:]...), 0x00), "invalid UUID (got 17 bytes)"},
		{[]byte(marshalText), "invalid UUID (got 36 bytes)"},
	}
	for _, c := range cases {
		var nu uuid.NullUUID
		err := nu.UnmarshalBinary(c.data)
		if err == nil {
			t.Errorf("UnmarshalBinary of %d bytes: error = nil, want an error", len(c.data))
			continue
		}
		if err.Error() != c.want {
			t.Errorf("UnmarshalBinary of %d bytes: error = %q, want %q", len(c.data), err.Error(), c.want)
		}

		var u uuid.UUID
		uErr := u.UnmarshalBinary(c.data)
		if uErr == nil {
			t.Errorf("UUID.UnmarshalBinary of %d bytes: error = nil, want an error", len(c.data))
			continue
		}
		if err.Error() != uErr.Error() {
			t.Errorf("UnmarshalBinary of %d bytes: error = %q, UUID's is %q, want the same text", len(c.data), err.Error(), uErr.Error())
		}
		if nu.Valid {
			t.Errorf("UnmarshalBinary of %d bytes: Valid = true on a zero NullUUID after the failure, want false", len(c.data))
		}
	}
}

func TestBinaryRoundTripOfValid(t *testing.T) {
	src := validOne()
	data, err := src.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	var dst uuid.NullUUID
	if err := dst.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary error = %v, want nil", err)
	}
	if dst != src {
		t.Errorf("round trip = %+v, want %+v", dst, src)
	}
}

func TestBinaryThroughStandardInterfaces(t *testing.T) {
	var m encoding.BinaryMarshaler = validOne()
	data, err := m.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary error = %v, want nil", err)
	}
	var nu uuid.NullUUID
	var um encoding.BinaryUnmarshaler = &nu
	if err := um.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary error = %v, want nil", err)
	}
	if nu != validOne() {
		t.Errorf("got %+v, want %+v", nu, validOne())
	}
}

// ---- text ----

func TestMarshalTextOfValidIsTheUUIDText(t *testing.T) {
	got, err := validOne().MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	if string(got) != marshalText {
		t.Errorf("MarshalText = %q, want %q", got, marshalText)
	}

	want, wantErr := uuid.UUID(marshalBytes).MarshalText()
	if wantErr != nil {
		t.Fatalf("UUID.MarshalText error = %v", wantErr)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("MarshalText = %q, want the UUID's text %q", got, want)
	}
}

func TestMarshalTextOfInvalidIsNull(t *testing.T) {
	got, err := uuid.NullUUID{}.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	if string(got) != "null" {
		t.Errorf("MarshalText of the zero NullUUID = %q, want %q", got, "null")
	}

	got, err = uuid.NullUUID{UUID: uuid.UUID(marshalBytes)}.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	if string(got) != "null" {
		t.Errorf("MarshalText of an invalid NullUUID with a UUID set = %q, want %q", got, "null")
	}
}

func TestMarshalTextOfValidNilUUIDIsZeroText(t *testing.T) {
	got, err := uuid.NullUUID{Valid: true}.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	if string(got) != "00000000-0000-0000-0000-000000000000" {
		t.Errorf("MarshalText = %q, want the text of the Nil UUID", got)
	}
}

func TestUnmarshalTextAcceptsTheFormsParseBytesAccepts(t *testing.T) {
	inputs := []string{
		marshalText,
		"12345678-ABCD-1234-ABCD-0123456789AB",
		"urn:uuid:" + marshalText,
		"URN:UUID:" + marshalText,
		"{" + marshalText + "}",
		"12345678abcd1234abcd0123456789ab",
	}
	for _, in := range inputs {
		want, perr := uuid.ParseBytes([]byte(in))
		if perr != nil {
			t.Errorf("ParseBytes(%q) error = %v, the case needs an input it accepts", in, perr)
			continue
		}
		var nu uuid.NullUUID
		if err := nu.UnmarshalText([]byte(in)); err != nil {
			t.Errorf("UnmarshalText(%q) error = %v, want nil", in, err)
			continue
		}
		if !nu.Valid {
			t.Errorf("UnmarshalText(%q): Valid = false, want true", in)
		}
		if nu.UUID != want {
			t.Errorf("UnmarshalText(%q): UUID = %v, want ParseBytes's %v", in, nu.UUID, want)
		}
		if nu.UUID != uuid.UUID(marshalBytes) {
			t.Errorf("UnmarshalText(%q): UUID = %v, want %s", in, nu.UUID, marshalText)
		}
	}
}

func TestUnmarshalTextFailureClearsValidAndReturnsParseBytesError(t *testing.T) {
	inputs := []string{
		"",
		"null",
		"test",
		"12345678-abcd-1234-abcd-0123456789ag",
		"12345678_abcd-1234-abcd-0123456789ab",
		"urn:xxxx:" + marshalText,
		"12345678abcd1234abcd0123456789ag",
	}
	for _, in := range inputs {
		_, want := uuid.ParseBytes([]byte(in))
		if want == nil {
			t.Errorf("ParseBytes(%q) succeeded, the case needs an input it rejects", in)
			continue
		}
		nu := validOne()
		err := nu.UnmarshalText([]byte(in))
		if err == nil {
			t.Errorf("UnmarshalText(%q) error = nil, want an error", in)
			continue
		}
		if err.Error() != want.Error() {
			t.Errorf("UnmarshalText(%q) error = %q, want ParseBytes's %q", in, err.Error(), want.Error())
		}
		if nu.Valid {
			t.Errorf("UnmarshalText(%q): Valid = true after the failure, want false", in)
		}
	}
}

func TestUnmarshalTextSequenceFailureThenSuccess(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.UnmarshalText([]byte("nope")); err == nil {
		t.Fatalf("UnmarshalText(%q) error = nil, want an error", "nope")
	}
	if nu.Valid {
		t.Fatalf("Valid = true after a failed UnmarshalText, want false")
	}
	if err := nu.UnmarshalText([]byte(marshalText)); err != nil {
		t.Fatalf("UnmarshalText(%q) error = %v, want nil", marshalText, err)
	}
	if nu != validOne() {
		t.Errorf("after the second UnmarshalText: %+v, want %+v", nu, validOne())
	}
	other := "00000000-0000-0000-0000-000000000001"
	if err := nu.UnmarshalText([]byte(other)); err != nil {
		t.Fatalf("UnmarshalText(%q) error = %v, want nil", other, err)
	}
	if !nu.Valid || nu.UUID.String() != other {
		t.Errorf("after the third UnmarshalText: (%v, %v), want (%s, true)", nu.UUID, nu.Valid, other)
	}
}

func TestTextRoundTripOfValid(t *testing.T) {
	src := validOne()
	var m encoding.TextMarshaler = src
	text, err := m.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText error = %v, want nil", err)
	}
	var dst uuid.NullUUID
	var um encoding.TextUnmarshaler = &dst
	if err := um.UnmarshalText(text); err != nil {
		t.Fatalf("UnmarshalText(%q) error = %v, want nil", text, err)
	}
	if dst != src {
		t.Errorf("round trip = %+v, want %+v", dst, src)
	}
}

// ---- JSON ----

func TestMarshalJSONOfValidIsTheUUIDJSONString(t *testing.T) {
	got, err := validOne().MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON error = %v, want nil", err)
	}
	if string(got) != `"`+marshalText+`"` {
		t.Errorf("MarshalJSON = %s, want %q", got, marshalText)
	}

	want, wantErr := json.Marshal(uuid.UUID(marshalBytes))
	if wantErr != nil {
		t.Fatalf("json.Marshal(UUID) error = %v", wantErr)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("MarshalJSON = %s, want the UUID's JSON %s", got, want)
	}
}

func TestMarshalJSONOfInvalidIsNull(t *testing.T) {
	got, err := uuid.NullUUID{}.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON error = %v, want nil", err)
	}
	if string(got) != "null" {
		t.Errorf("MarshalJSON of the zero NullUUID = %s, want null", got)
	}

	got, err = uuid.NullUUID{UUID: uuid.UUID(marshalBytes)}.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON error = %v, want nil", err)
	}
	if string(got) != "null" {
		t.Errorf("MarshalJSON of an invalid NullUUID with a UUID set = %s, want null", got)
	}
}

func TestJSONMarshalOfStructFields(t *testing.T) {
	type record struct {
		A uuid.NullUUID  `json:"a"`
		B uuid.NullUUID  `json:"b"`
		C *uuid.NullUUID `json:"c"`
		D *uuid.NullUUID `json:"d"`
	}
	c := validOne()
	d := uuid.NullUUID{}
	got, err := json.Marshal(record{A: validOne(), C: &c, D: &d})
	if err != nil {
		t.Fatalf("json.Marshal error = %v, want nil", err)
	}
	want := `{"a":"` + marshalText + `","b":null,"c":"` + marshalText + `","d":null}`
	if string(got) != want {
		t.Errorf("json.Marshal = %s, want %s", got, want)
	}
}

func TestUnmarshalJSONStringSetsUUIDAndValid(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.UnmarshalJSON([]byte(`"` + marshalText + `"`)); err != nil {
		t.Fatalf("UnmarshalJSON error = %v, want nil", err)
	}
	if nu != validOne() {
		t.Errorf("UnmarshalJSON = %+v, want %+v", nu, validOne())
	}
}

func TestUnmarshalJSONNullResetsToZero(t *testing.T) {
	nu := validOne()
	if err := nu.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null) error = %v, want nil", err)
	}
	if nu != (uuid.NullUUID{}) {
		t.Errorf("UnmarshalJSON(null) = %+v, want the zero NullUUID", nu)
	}
	if nu.Valid {
		t.Errorf("Valid = true after UnmarshalJSON(null), want false")
	}
	if nu.UUID != uuid.Nil {
		t.Errorf("UUID = %v after UnmarshalJSON(null), want the Nil UUID", nu.UUID)
	}

	// On a zero receiver it stays zero.
	var zero uuid.NullUUID
	if err := zero.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null) on a zero receiver: error = %v, want nil", err)
	}
	if zero != (uuid.NullUUID{}) {
		t.Errorf("UnmarshalJSON(null) on a zero receiver = %+v, want the zero NullUUID", zero)
	}
}

func TestUnmarshalJSONBadInputFailsAndClearsValid(t *testing.T) {
	inputs := []string{
		`"test"`,
		`""`,
		`"12345678-abcd-1234-abcd-0123456789ag"`,
		`123`,
		`true`,
		`{}`,
		`nul`,
		``,
	}
	for _, in := range inputs {
		nu := validOne()
		err := nu.UnmarshalJSON([]byte(in))
		if err == nil {
			t.Errorf("UnmarshalJSON(%q) error = nil, want an error", in)
			continue
		}
		if nu.Valid {
			t.Errorf("UnmarshalJSON(%q): Valid = true after the failure, want false", in)
		}
	}
}

func TestUnmarshalJSONBadStringReturnsTheUUIDsError(t *testing.T) {
	const in = `"test"`
	var u uuid.UUID
	want := json.Unmarshal([]byte(in), &u)
	if want == nil {
		t.Fatalf("json.Unmarshal(%s) into a UUID succeeded, the case needs a failing input", in)
	}
	var nu uuid.NullUUID
	err := nu.UnmarshalJSON([]byte(in))
	if err == nil {
		t.Fatalf("UnmarshalJSON(%s) error = nil, want an error", in)
	}
	if err.Error() != want.Error() {
		t.Errorf("UnmarshalJSON(%s) error = %q, want the UUID's %q", in, err.Error(), want.Error())
	}
	if nu.Valid {
		t.Errorf("Valid = true after the failure, want false")
	}
}

func TestJSONUnmarshalOfStructFields(t *testing.T) {
	type record struct {
		A uuid.NullUUID  `json:"a"`
		B uuid.NullUUID  `json:"b"`
		C *uuid.NullUUID `json:"c"`
		D uuid.NullUUID  `json:"d"`
	}
	r := record{B: validOne(), D: validOne()}
	in := `{"a":"` + marshalText + `","b":null,"c":"{` + marshalText + `}"}`
	if err := json.Unmarshal([]byte(in), &r); err != nil {
		t.Fatalf("json.Unmarshal error = %v, want nil", err)
	}
	if r.A != validOne() {
		t.Errorf("a = %+v, want %+v", r.A, validOne())
	}
	if r.B != (uuid.NullUUID{}) {
		t.Errorf("b = %+v, want the zero NullUUID after a JSON null", r.B)
	}
	if r.C == nil {
		t.Fatalf("c = nil, want a NullUUID")
	}
	if *r.C != validOne() {
		t.Errorf("c = %+v, want %+v", *r.C, validOne())
	}
	if r.D != validOne() {
		t.Errorf("d = %+v, want it untouched (%+v): the key is absent", r.D, validOne())
	}
}

func TestJSONUnmarshalBadFieldFailsAndClearsValid(t *testing.T) {
	type record struct {
		A uuid.NullUUID `json:"a"`
	}
	r := record{A: validOne()}
	err := json.Unmarshal([]byte(`{"a":"not-a-uuid"}`), &r)
	if err == nil {
		t.Fatalf("json.Unmarshal error = nil, want an error")
	}
	if r.A.Valid {
		t.Errorf("a.Valid = true after the failure, want false")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	for _, src := range []uuid.NullUUID{validOne(), {}, {Valid: true}} {
		data, err := json.Marshal(src)
		if err != nil {
			t.Errorf("json.Marshal(%+v) error = %v, want nil", src, err)
			continue
		}
		dst := uuid.NullUUID{UUID: uuid.UUID{0xff}, Valid: true}
		if err := json.Unmarshal(data, &dst); err != nil {
			t.Errorf("json.Unmarshal(%s) error = %v, want nil", data, err)
			continue
		}
		if dst != src {
			t.Errorf("round trip of %+v through %s = %+v", src, data, dst)
		}
	}
}

func TestUnmarshalJSONSequenceValidNullFailureValid(t *testing.T) {
	var nu uuid.NullUUID
	if err := nu.UnmarshalJSON([]byte(`"` + marshalText + `"`)); err != nil {
		t.Fatalf("first UnmarshalJSON error = %v, want nil", err)
	}
	if nu != validOne() {
		t.Fatalf("after the first UnmarshalJSON: %+v, want %+v", nu, validOne())
	}
	if err := nu.UnmarshalJSON([]byte("null")); err != nil {
		t.Fatalf("UnmarshalJSON(null) error = %v, want nil", err)
	}
	if nu != (uuid.NullUUID{}) {
		t.Fatalf("after UnmarshalJSON(null): %+v, want the zero NullUUID", nu)
	}
	if out, err := nu.MarshalJSON(); err != nil || string(out) != "null" {
		t.Errorf("MarshalJSON after UnmarshalJSON(null) = (%s, %v), want (null, nil)", out, err)
	}
	if err := nu.UnmarshalJSON([]byte(`"bad"`)); err == nil {
		t.Fatalf("UnmarshalJSON of a bad string: error = nil, want an error")
	}
	if nu.Valid {
		t.Fatalf("Valid = true after a failed UnmarshalJSON, want false")
	}
	other := "00000000-0000-0000-0000-000000000001"
	if err := nu.UnmarshalJSON([]byte(`"` + other + `"`)); err != nil {
		t.Fatalf("last UnmarshalJSON error = %v, want nil", err)
	}
	if !nu.Valid || nu.UUID.String() != other {
		t.Errorf("after the last UnmarshalJSON: (%v, %v), want (%s, true)", nu.UUID, nu.Valid, other)
	}
	if out, err := nu.MarshalJSON(); err != nil || string(out) != `"`+other+`"` {
		t.Errorf("MarshalJSON after the last UnmarshalJSON = (%s, %v), want (%q, nil)", out, err, other)
	}
}
