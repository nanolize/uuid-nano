//go:build nanolize

package null_uuid_scenarios

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"

	"nanolize"

	"github.com/google/uuid"
)

const scText = "12345678-abcd-1234-abcd-0123456789ab"

func scValid() uuid.NullUUID {
	return uuid.NullUUID{UUID: uuid.MustParse(scText), Valid: true}
}

// state shows a NullUUID and the error of the call that led to it.
func state(nu uuid.NullUUID, err error) string {
	if err != nil {
		return fmt.Sprintf("uuid=%s valid=%t err=%q", nu.UUID.String(), nu.Valid, err.Error())
	}
	return fmt.Sprintf("uuid=%s valid=%t err=none", nu.UUID.String(), nu.Valid)
}

// fields shows a NullUUID alone.
func fields(nu uuid.NullUUID) string {
	return fmt.Sprintf("uuid=%s valid=%t", nu.UUID.String(), nu.Valid)
}

// jsonKind names the kind of a JSON decoding error without its wording.
func jsonKind(err error) string {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case err == nil:
		return "none"
	case errors.As(err, &syn):
		return "syntax error"
	case errors.As(err, &typ):
		return "type error"
	}
	return "other error"
}

func init() {
	// ---- Scan ----
	nanolize.Scenario("scan_empty_string_on_zero_value", func() string {
		var nu uuid.NullUUID
		err := nu.Scan("")
		return state(nu, err)
	})
	nanolize.Scenario("scan_empty_string_on_valid_value", func() string {
		nu := scValid()
		err := nu.Scan("")
		return state(nu, err)
	})
	nanolize.Scenario("scan_empty_bytes_on_zero_value", func() string {
		var nu uuid.NullUUID
		err := nu.Scan([]byte{})
		return state(nu, err)
	})
	nanolize.Scenario("scan_empty_bytes_on_invalid_value_with_uuid_set", func() string {
		nu := uuid.NullUUID{UUID: uuid.MustParse(scText)}
		err := nu.Scan([]byte{})
		return state(nu, err)
	})
	nanolize.Scenario("scan_bad_string_after_valid_scan", func() string {
		var nu uuid.NullUUID
		first := nu.Scan(scText)
		out := state(nu, first)
		second := nu.Scan("test")
		return out + "\n" + state(nu, second)
	})
	nanolize.Scenario("scan_bytes_of_15", func() string {
		var nu uuid.NullUUID
		err := nu.Scan(make([]byte, 15))
		return state(nu, err)
	})
	nanolize.Scenario("scan_float64", func() string {
		nu := scValid()
		err := nu.Scan(1.5)
		return state(nu, err)
	})
	nanolize.Scenario("scan_uuid_value_itself", func() string {
		var nu uuid.NullUUID
		err := nu.Scan(uuid.MustParse(scText))
		return state(nu, err)
	})
	nanolize.Scenario("scan_nil_twice_after_valid", func() string {
		nu := scValid()
		first := nu.Scan(nil)
		out := state(nu, first)
		second := nu.Scan(nil)
		return out + "\n" + state(nu, second)
	})
	nanolize.Scenario("scan_bad_urn_prefix", func() string {
		var nu uuid.NullUUID
		err := nu.Scan("urn:xxxx:" + scText)
		return state(nu, err)
	})

	// ---- Value ----
	nanolize.Scenario("value_of_valid_and_invalid", func() string {
		v1, e1 := scValid().Value()
		v2, e2 := uuid.NullUUID{UUID: uuid.MustParse(scText)}.Value()
		v3, e3 := uuid.NullUUID{Valid: true}.Value()
		return fmt.Sprintf("valid: %T %v err=%v\ninvalid: %T %v err=%v\nvalid nil uuid: %T %v err=%v", v1, v1, e1, v2, v2, e2, v3, v3, e3)
	})

	// ---- binary ----
	nanolize.Scenario("unmarshal_binary_15_bytes_after_valid", func() string {
		nu := scValid()
		err := nu.UnmarshalBinary(make([]byte, 15))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_binary_empty_on_zero_value", func() string {
		var nu uuid.NullUUID
		err := nu.UnmarshalBinary(nil)
		return state(nu, err)
	})
	nanolize.Scenario("marshal_binary_invalid_then_unmarshal_result", func() string {
		data, merr := uuid.NullUUID{}.MarshalBinary()
		var nu uuid.NullUUID
		uerr := nu.UnmarshalBinary(data)
		return fmt.Sprintf("marshalled %d bytes err=%v\n%s", len(data), merr, state(nu, uerr))
	})
	nanolize.Scenario("marshal_binary_valid", func() string {
		data, err := scValid().MarshalBinary()
		return fmt.Sprintf("%x err=%v", data, err)
	})
	nanolize.Scenario("gob_round_trip_valid", func() string {
		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode(scValid()); err != nil {
			return "encode failed"
		}
		var nu uuid.NullUUID
		if err := gob.NewDecoder(&buf).Decode(&nu); err != nil {
			return "decode failed"
		}
		return fields(nu)
	})

	// ---- text ----
	nanolize.Scenario("marshal_text_valid_and_invalid", func() string {
		t1, e1 := scValid().MarshalText()
		t2, e2 := uuid.NullUUID{}.MarshalText()
		t3, e3 := uuid.NullUUID{UUID: uuid.MustParse(scText)}.MarshalText()
		return fmt.Sprintf("%q err=%v\n%q err=%v\n%q err=%v", t1, e1, t2, e2, t3, e3)
	})
	nanolize.Scenario("unmarshal_text_null_literal", func() string {
		var nu uuid.NullUUID
		err := nu.UnmarshalText([]byte("null"))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_text_empty", func() string {
		var nu uuid.NullUUID
		err := nu.UnmarshalText(nil)
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_text_bad_after_valid", func() string {
		nu := scValid()
		err := nu.UnmarshalText([]byte("12345678-abcd-1234-abcd-0123456789ag"))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_text_bad_urn_prefix", func() string {
		nu := scValid()
		err := nu.UnmarshalText([]byte("urn:xxxx:" + scText))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_text_upper_case_then_marshal_text", func() string {
		var nu uuid.NullUUID
		err := nu.UnmarshalText([]byte("12345678-ABCD-1234-ABCD-0123456789AB"))
		text, merr := nu.MarshalText()
		return fmt.Sprintf("%s\n%q err=%v", state(nu, err), text, merr)
	})
	nanolize.Scenario("json_map_with_nulluuid_keys", func() string {
		m := map[uuid.NullUUID]int{scValid(): 1, {}: 2}
		data, err := json.Marshal(m)
		return fmt.Sprintf("%s err=%v", data, err)
	})

	// ---- JSON ----
	nanolize.Scenario("unmarshal_json_null_with_spaces_on_valid", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON([]byte(" null "))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_json_null_with_spaces_on_zero_value", func() string {
		var nu uuid.NullUUID
		err := nu.UnmarshalJSON([]byte(" null "))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_json_bad_string_after_valid", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON([]byte(`"bad"`))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_json_empty_string_after_valid", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON([]byte(`""`))
		return state(nu, err)
	})
	nanolize.Scenario("unmarshal_json_number", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON([]byte(`123`))
		return fmt.Sprintf("%s kind=%s", fields(nu), jsonKind(err))
	})
	nanolize.Scenario("unmarshal_json_empty_input", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON(nil)
		return fmt.Sprintf("%s kind=%s", fields(nu), jsonKind(err))
	})
	nanolize.Scenario("unmarshal_json_upper_case_null", func() string {
		nu := scValid()
		err := nu.UnmarshalJSON([]byte("NULL"))
		return fmt.Sprintf("%s kind=%s", fields(nu), jsonKind(err))
	})
	nanolize.Scenario("unmarshal_json_braced_and_urn_strings", func() string {
		var a, b uuid.NullUUID
		e1 := a.UnmarshalJSON([]byte(`"{` + scText + `}"`))
		e2 := b.UnmarshalJSON([]byte(`"urn:uuid:` + scText + `"`))
		return state(a, e1) + "\n" + state(b, e2)
	})
	nanolize.Scenario("json_array_round_trip", func() string {
		in := []uuid.NullUUID{{}, scValid(), {Valid: true}, {UUID: uuid.MustParse(scText)}}
		data, err := json.Marshal(in)
		if err != nil {
			return "marshal failed: " + err.Error()
		}
		out := []uuid.NullUUID{scValid(), scValid(), scValid(), scValid()}
		uerr := json.Unmarshal(data, &out)
		text := string(data)
		for _, nu := range out {
			text += "\n" + fields(nu)
		}
		return fmt.Sprintf("%s\nunmarshal kind=%s", text, jsonKind(uerr))
	})
	nanolize.Scenario("json_struct_with_omitempty_and_pointer_fields", func() string {
		type record struct {
			A uuid.NullUUID  `json:"a,omitempty"`
			B *uuid.NullUUID `json:"b,omitempty"`
			C *uuid.NullUUID `json:"c"`
			D uuid.NullUUID  `json:"d"`
		}
		data, err := json.Marshal(record{D: scValid()})
		return fmt.Sprintf("%s err=%v", data, err)
	})
	nanolize.Scenario("json_null_into_pointer_field_and_value_field", func() string {
		type record struct {
			P *uuid.NullUUID `json:"p"`
			V uuid.NullUUID  `json:"v"`
		}
		p := scValid()
		r := record{P: &p, V: scValid()}
		err := json.Unmarshal([]byte(`{"p":null,"v":null}`), &r)
		return fmt.Sprintf("p is nil=%t\n%s\nkind=%s", r.P == nil, fields(r.V), jsonKind(err))
	})
}
