//go:build nanolize

package uuid_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const jsonSample = "f47ac10b-58cc-0372-8567-0e02b2c3d479"

func jsonSampleUUID() uuid.UUID {
	return uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}
}

type jsonPair struct {
	ID1 uuid.UUID
	ID2 uuid.UUID
}

func TestJSONMarshalWritesCanonicalString(t *testing.T) {
	cases := []struct {
		name string
		v    interface{}
		want string
	}{
		{"value", jsonSampleUUID(), `"f47ac10b-58cc-0372-8567-0e02b2c3d479"`},
		{"zero value", uuid.UUID{}, `"00000000-0000-0000-0000-000000000000"`},
		{"all ones", uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, `"ffffffff-ffff-ffff-ffff-ffffffffffff"`},
		{"struct", jsonPair{ID1: jsonSampleUUID()}, `{"ID1":"f47ac10b-58cc-0372-8567-0e02b2c3d479","ID2":"00000000-0000-0000-0000-000000000000"}`},
		{"slice", []uuid.UUID{jsonSampleUUID(), {}}, `["f47ac10b-58cc-0372-8567-0e02b2c3d479","00000000-0000-0000-0000-000000000000"]`},
	}
	for _, tc := range cases {
		got, err := json.Marshal(tc.v)
		if err != nil {
			t.Errorf("%s: json.Marshal error = %v, want nil", tc.name, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("%s: json.Marshal = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestJSONMarshalThroughPointer(t *testing.T) {
	id := jsonSampleUUID()
	got, err := json.Marshal(&id)
	if err != nil {
		t.Fatalf("json.Marshal(pointer) error = %v", err)
	}
	if string(got) != `"`+jsonSample+`"` {
		t.Fatalf("json.Marshal(pointer) = %s", got)
	}
	got, err = json.Marshal(struct {
		P *uuid.UUID `json:"p"`
	}{&id})
	if err != nil {
		t.Fatalf("json.Marshal(struct with pointer) error = %v", err)
	}
	if string(got) != `{"p":"`+jsonSample+`"}` {
		t.Fatalf("json.Marshal(struct with pointer) = %s", got)
	}
}

func TestJSONMarshalMapKeyUsesText(t *testing.T) {
	m := map[uuid.UUID]int{
		jsonSampleUUID(): 2,
		{}:               1,
	}
	got, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("json.Marshal(map) error = %v", err)
	}
	want := `{"00000000-0000-0000-0000-000000000000":1,"f47ac10b-58cc-0372-8567-0e02b2c3d479":2}`
	if string(got) != want {
		t.Fatalf("json.Marshal(map) = %s, want %s", got, want)
	}

	var back map[uuid.UUID]int
	if err := json.Unmarshal([]byte(`{"F47AC10B-58CC-0372-8567-0E02B2C3D479":7}`), &back); err != nil {
		t.Fatalf("json.Unmarshal(map) error = %v", err)
	}
	if len(back) != 1 || back[jsonSampleUUID()] != 7 {
		t.Fatalf("json.Unmarshal(map) = %v, want one entry for %s with 7", back, jsonSample)
	}
}

func TestJSONUnmarshalAcceptedForms(t *testing.T) {
	inputs := []string{
		`"f47ac10b-58cc-0372-8567-0e02b2c3d479"`,
		`"F47AC10B-58CC-0372-8567-0E02B2C3D479"`,
		`"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479"`,
		`"URN:UUID:f47ac10b-58cc-0372-8567-0e02b2c3d479"`,
		`"{f47ac10b-58cc-0372-8567-0e02b2c3d479}"`,
		`"f47ac10b58cc037285670e02b2c3d479"`,
		`  "f47ac10b-58cc-0372-8567-0e02b2c3d479"  `,
		`"f47ac10b-58cc-0372-8567-0e02b2c3d479"`,
	}
	for _, in := range inputs {
		id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
		if err := json.Unmarshal([]byte(in), &id); err != nil {
			t.Errorf("json.Unmarshal(%s) error = %v, want nil", in, err)
			continue
		}
		if id != jsonSampleUUID() {
			t.Errorf("json.Unmarshal(%s) gave %s, want %s", in, id, jsonSample)
		}
	}
}

func TestJSONUnmarshalStruct(t *testing.T) {
	var s jsonPair
	data := []byte(`{"ID1": "f47ac10b-58cc-0372-8567-0e02b2c3d479", "ID2": "00010203-0405-0607-0809-0a0b0c0d0e0f"}`)
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	if s.ID1 != jsonSampleUUID() {
		t.Errorf("ID1 = %s, want %s", s.ID1, jsonSample)
	}
	if want := (uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}); s.ID2 != want {
		t.Errorf("ID2 = %s, want %s", s.ID2, want)
	}
}

func TestJSONEmptyStringFailsWithLengthZero(t *testing.T) {
	type tagged struct {
		ID1 uuid.UUID
		ID2 uuid.UUID `json:"ID2,omitempty"`
	}
	for _, data := range []string{`{"ID1": ""}`, `{"ID2": ""}`} {
		s := tagged{ID1: jsonSampleUUID(), ID2: jsonSampleUUID()}
		err := json.Unmarshal([]byte(data), &s)
		if err == nil {
			t.Errorf("json.Unmarshal(%s) error = nil, want the length error", data)
			continue
		}
		if !uuid.IsInvalidLengthError(err) {
			t.Errorf("json.Unmarshal(%s): IsInvalidLengthError(%q) = false", data, err.Error())
		}
		if !errors.Is(err, uuid.ErrInvalidLength) {
			t.Errorf("json.Unmarshal(%s): errors.Is(%q, ErrInvalidLength) = false", data, err.Error())
		}
		if !strings.Contains(err.Error(), "invalid UUID length: 0") {
			t.Errorf("json.Unmarshal(%s) error = %q, want it to say invalid UUID length: 0", data, err.Error())
		}
		if s.ID1 != jsonSampleUUID() || s.ID2 != jsonSampleUUID() {
			t.Errorf("json.Unmarshal(%s) failed and changed the fields to %s and %s", data, s.ID1, s.ID2)
		}
	}

	id := jsonSampleUUID()
	err := json.Unmarshal([]byte(`""`), &id)
	if err == nil {
		t.Fatal(`json.Unmarshal("") into a UUID gave no error`)
	}
	if !uuid.IsInvalidLengthError(err) || !strings.Contains(err.Error(), "invalid UUID length: 0") {
		t.Errorf(`json.Unmarshal("") error = %q, want the length error for 0`, err.Error())
	}
	if id != jsonSampleUUID() {
		t.Errorf(`json.Unmarshal("") failed and changed the UUID to %s`, id)
	}
}

func TestJSONUnmarshalRejectedStrings(t *testing.T) {
	lengthCases := []struct {
		in   string
		want string
	}{
		{`"12345"`, "invalid UUID length: 5"},
		{`"f47ac10b-58cc-0372-8567-0e02b2c3d47"`, "invalid UUID length: 35"},
		{`"f47ac10b-58cc-0372-8567-0e02b2c3d4790"`, "invalid UUID length: 37"},
	}
	for _, tc := range lengthCases {
		id := jsonSampleUUID()
		err := json.Unmarshal([]byte(tc.in), &id)
		if err == nil {
			t.Errorf("json.Unmarshal(%s) error = nil, want %q", tc.in, tc.want)
			continue
		}
		if !uuid.IsInvalidLengthError(err) {
			t.Errorf("json.Unmarshal(%s): IsInvalidLengthError(%q) = false", tc.in, err.Error())
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("json.Unmarshal(%s) error = %q, want it to say %q", tc.in, err.Error(), tc.want)
		}
		if id != jsonSampleUUID() {
			t.Errorf("json.Unmarshal(%s) failed and changed the UUID to %s", tc.in, id)
		}
	}

	formatCases := []string{
		`"f47ac10b-58cc-0372-8567-0e02b2c3d47g"`,
		`"f47ac10b+58cc-0372-8567-0e02b2c3d479"`,
		`"f47ac10b58cc037285670e02b2c3d47z"`,
	}
	for _, in := range formatCases {
		id := jsonSampleUUID()
		err := json.Unmarshal([]byte(in), &id)
		if err == nil {
			t.Errorf("json.Unmarshal(%s) error = nil, want invalid UUID format", in)
			continue
		}
		if !errors.Is(err, uuid.ErrInvalidUUIDFormat) {
			t.Errorf("json.Unmarshal(%s): errors.Is(%q, ErrInvalidUUIDFormat) = false", in, err.Error())
		}
		if !strings.Contains(err.Error(), "invalid UUID format") {
			t.Errorf("json.Unmarshal(%s) error = %q, want it to say invalid UUID format", in, err.Error())
		}
		if id != jsonSampleUUID() {
			t.Errorf("json.Unmarshal(%s) failed and changed the UUID to %s", in, id)
		}
	}

	id := jsonSampleUUID()
	err := json.Unmarshal([]byte(`"urn:uuix:f47ac10b-58cc-0372-8567-0e02b2c3d479"`), &id)
	if err == nil {
		t.Fatal("json.Unmarshal with the prefix urn:uuix: gave no error")
	}
	if !errors.Is(err, uuid.ErrInvalidURNPrefix) || !strings.Contains(err.Error(), `invalid urn prefix: "urn:uuix:"`) {
		t.Errorf("json.Unmarshal with the prefix urn:uuix: error = %q", err.Error())
	}
	if id != jsonSampleUUID() {
		t.Errorf("json.Unmarshal with the prefix urn:uuix: changed the UUID to %s", id)
	}
}

func TestJSONRoundTripAndSequence(t *testing.T) {
	s1 := jsonPair{ID1: jsonSampleUUID(), ID2: uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}}
	data, err := json.Marshal(&s1)
	if err != nil {
		t.Fatalf("json.Marshal error = %v", err)
	}
	want := `{"ID1":"f47ac10b-58cc-0372-8567-0e02b2c3d479","ID2":"00010203-0405-0607-0809-0a0b0c0d0e0f"}`
	if string(data) != want {
		t.Fatalf("json.Marshal = %s, want %s", data, want)
	}
	var s2 jsonPair
	if err := json.Unmarshal(data, &s2); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	if s2 != s1 {
		t.Fatalf("round trip gave %v, want %v", s2, s1)
	}

	// A failing document keeps the fields a success set.
	if err := json.Unmarshal([]byte(`{"ID1": ""}`), &s2); err == nil {
		t.Fatal("json.Unmarshal of an empty string gave no error")
	}
	if s2 != s1 {
		t.Fatalf("after a failed json.Unmarshal the value is %v, want %v", s2, s1)
	}

	// A later success overwrites the field it names and leaves the other.
	if err := json.Unmarshal([]byte(`{"ID1": "ffffffff-ffff-ffff-ffff-ffffffffffff"}`), &s2); err != nil {
		t.Fatalf("second json.Unmarshal error = %v", err)
	}
	if s2.ID1.String() != "ffffffff-ffff-ffff-ffff-ffffffffffff" {
		t.Fatalf("ID1 after the second json.Unmarshal = %s", s2.ID1)
	}
	if s2.ID2 != s1.ID2 {
		t.Fatalf("ID2 after the second json.Unmarshal = %s, want %s", s2.ID2, s1.ID2)
	}

	again, err := json.Marshal(s2)
	if err != nil {
		t.Fatalf("second json.Marshal error = %v", err)
	}
	if string(again) != `{"ID1":"ffffffff-ffff-ffff-ffff-ffffffffffff","ID2":"00010203-0405-0607-0809-0a0b0c0d0e0f"}` {
		t.Fatalf("second json.Marshal = %s", again)
	}
}
