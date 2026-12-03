//go:build nanolize

package scenarios

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

func jsonID() uuid.UUID {
	return uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}
}

// jsonErr writes what the package's exported matchers say of an error that
// encoding/json returned, and the package's own message where it holds one.
func jsonErr(err error) string {
	if err == nil {
		return "err=<nil>"
	}
	said := "other"
	for _, part := range []string{"invalid UUID length: ", "invalid UUID format", "invalid urn prefix: "} {
		if i := strings.Index(err.Error(), part); i >= 0 {
			said = err.Error()[i:]
		}
	}
	return fmt.Sprintf("err=%q length=%t format=%t urn=%t", said,
		uuid.IsInvalidLengthError(err),
		errors.Is(err, uuid.ErrInvalidUUIDFormat),
		errors.Is(err, uuid.ErrInvalidURNPrefix))
}

// showJSONString unmarshals a JSON string holding s into a UUID that holds
// 0x11 in every byte and writes what the UUID is afterwards.
func showJSONString(s string) string {
	doc, err := json.Marshal(s)
	if err != nil {
		return "cannot write the document: " + err.Error()
	}
	id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	err = json.Unmarshal(doc, &id)
	return fmt.Sprintf("uuid=%s %s", id, jsonErr(err))
}

func init() {
	nanolize.Scenario("json_marshal_zero_uuid", func() string {
		out, err := json.Marshal(uuid.UUID{})
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_marshal_array_of_two_uuids", func() string {
		out, err := json.Marshal([2]uuid.UUID{jsonID(), {}})
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_marshal_uuid_in_interface_value", func() string {
		out, err := json.Marshal(map[string]interface{}{"id": jsonID(), "n": 1})
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_marshal_struct_with_tags_and_omitempty", func() string {
		type doc struct {
			A uuid.UUID  `json:"a"`
			B uuid.UUID  `json:"b,omitempty"`
			C *uuid.UUID `json:"c,omitempty"`
			D uuid.UUID  `json:"d,string"`
		}
		id := jsonID()
		out, err := json.Marshal(doc{A: id, C: &id})
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_marshal_struct_embedding_uuid", func() string {
		type named struct {
			uuid.UUID
			Name string
		}
		out, err := json.Marshal(named{UUID: jsonID(), Name: "n"})
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_marshal_indent_struct", func() string {
		type doc struct {
			ID  uuid.UUID
			IDs []uuid.UUID
		}
		out, err := json.MarshalIndent(doc{ID: jsonID(), IDs: []uuid.UUID{{}, jsonID()}}, "", "  ")
		return fmt.Sprintf("%s\nerr=%v", out, err)
	})
	nanolize.Scenario("json_marshal_map_with_uuid_keys", func() string {
		m := map[uuid.UUID]string{
			jsonID(): "sample",
			{}:       "zero",
			{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}: "max",
		}
		out, err := json.Marshal(m)
		return fmt.Sprintf("%s err=%v", out, err)
	})
	nanolize.Scenario("json_encoder_writes_uuid_line", func() string {
		var buf bytes.Buffer
		err := json.NewEncoder(&buf).Encode(jsonID())
		return fmt.Sprintf("%q err=%v", buf.String(), err)
	})

	nanolize.Scenario("json_unmarshal_empty_string", func() string {
		return showJSONString("")
	})
	nanolize.Scenario("json_unmarshal_string_of_one_space", func() string {
		return showJSONString(" ")
	})
	nanolize.Scenario("json_unmarshal_upper_case_urn", func() string {
		return showJSONString("URN:UUID:F47AC10B-58CC-0372-8567-0E02B2C3D479")
	})
	nanolize.Scenario("json_unmarshal_braced_string", func() string {
		return showJSONString("{f47ac10b-58cc-0372-8567-0e02b2c3d479}")
	})
	nanolize.Scenario("json_unmarshal_32_hex_digits", func() string {
		return showJSONString("f47ac10b58cc037285670e02b2c3d479")
	})
	nanolize.Scenario("json_unmarshal_canonical_with_trailing_space", func() string {
		return showJSONString("f47ac10b-58cc-0372-8567-0e02b2c3d479 ")
	})
	nanolize.Scenario("json_unmarshal_bad_hex_digit", func() string {
		return showJSONString("f47ac10b-58cc-0372-8567-0e02b2c3d47g")
	})
	nanolize.Scenario("json_unmarshal_bad_urn_prefix", func() string {
		return showJSONString("urn:guid:f47ac10b-58cc-0372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("json_unmarshal_string_with_escapes", func() string {
		id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
		err := json.Unmarshal([]byte(`"f47ac10b-58cc-0372-8567-0e02b2c3d479"`), &id)
		return fmt.Sprintf("uuid=%s %s", id, jsonErr(err))
	})
	nanolize.Scenario("json_unmarshal_slice_with_one_bad_element", func() string {
		var ids []uuid.UUID
		err := json.Unmarshal([]byte(`["f47ac10b-58cc-0372-8567-0e02b2c3d479", "nope", "00010203-0405-0607-0809-0a0b0c0d0e0f"]`), &ids)
		return jsonErr(err)
	})
	nanolize.Scenario("json_unmarshal_map_with_uuid_keys", func() string {
		var m map[uuid.UUID]int
		err := json.Unmarshal([]byte(`{"F47AC10B-58CC-0372-8567-0E02B2C3D479": 1, "{00010203-0405-0607-0809-0a0b0c0d0e0f}": 2, "urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479": 3}`), &m)
		var parts []string
		for id, n := range m {
			parts = append(parts, fmt.Sprintf("%s=%d", id, n))
		}
		sort.Strings(parts)
		return fmt.Sprintf("%s %s", strings.Join(parts, " "), jsonErr(err))
	})
	nanolize.Scenario("json_unmarshal_map_with_bad_uuid_key", func() string {
		var m map[uuid.UUID]int
		err := json.Unmarshal([]byte(`{"not-a-uuid": 1}`), &m)
		return fmt.Sprintf("entries=%d %s", len(m), jsonErr(err))
	})
	nanolize.Scenario("json_unmarshal_into_pointer_field", func() string {
		type doc struct {
			P *uuid.UUID `json:"p"`
		}
		var d doc
		err := json.Unmarshal([]byte(`{"p": "f47ac10b58cc037285670e02b2c3d479"}`), &d)
		if d.P == nil {
			return "p=<nil> " + jsonErr(err)
		}
		return fmt.Sprintf("p=%s %s", *d.P, jsonErr(err))
	})
	nanolize.Scenario("json_unmarshal_null_then_string_then_empty_string", func() string {
		type doc struct {
			ID uuid.UUID
		}
		d := doc{ID: jsonID()}
		var lines []string
		for _, in := range []string{
			`{"ID": null}`,
			`{"ID": "00010203-0405-0607-0809-0a0b0c0d0e0f"}`,
			`{"ID": ""}`,
			`{}`,
			`{"ID": "ffffffffffffffffffffffffffffffff"}`,
		} {
			err := json.Unmarshal([]byte(in), &d)
			lines = append(lines, fmt.Sprintf("%s -> %s %s", in, d.ID, jsonErr(err)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("json_round_trip_struct_twice", func() string {
		type doc struct {
			A uuid.UUID   `json:"a"`
			B []uuid.UUID `json:"b"`
		}
		in := doc{A: jsonID(), B: []uuid.UUID{{}, jsonID()}}
		first, err1 := json.Marshal(in)
		var back doc
		err2 := json.Unmarshal(first, &back)
		second, err3 := json.Marshal(back)
		return fmt.Sprintf("first=%s\nsecond=%s\nerrs=%v,%v,%v", first, second, err1, err2, err3)
	})
}
