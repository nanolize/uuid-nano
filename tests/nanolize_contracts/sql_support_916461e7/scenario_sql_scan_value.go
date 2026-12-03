//go:build nanolize

package sql_support_scenarios

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"nanolize"

	"github.com/google/uuid"
)

var startBytes = uuid.UUID{
	0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
	0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10,
}

// show scans src into a UUID that already holds startBytes and writes what
// the scan returned and what the UUID holds afterwards.
func show(label string, src interface{}) string {
	u := startBytes
	err := u.Scan(src)
	return fmt.Sprintf("%s: err=%s uuid=%x\n", label, errText(err), [16]byte(u))
}

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%q", err.Error())
}

func init() {
	nanolize.Scenario("scan_empty_sources_into_set_uuid", func() string {
		var nilSlice []byte
		var b strings.Builder
		b.WriteString(show("nil", nil))
		b.WriteString(show("empty string", ""))
		b.WriteString(show("empty bytes", []byte{}))
		b.WriteString(show("nil bytes", nilSlice))
		return b.String()
	})

	nanolize.Scenario("scan_strings_in_each_parse_form", func() string {
		var b strings.Builder
		for _, s := range []string{
			"f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"F47AC10B-58CC-0372-8567-0E02B2C3D479",
			"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"URN:UUID:f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
			"f47ac10b58cc037285670e02b2c3d479",
			"00000000-0000-0000-0000-000000000000",
			"ffffffff-ffff-ffff-ffff-ffffffffffff",
		} {
			b.WriteString(show(s, s))
		}
		return b.String()
	})

	nanolize.Scenario("scan_malformed_strings", func() string {
		var b strings.Builder
		for _, s := range []string{
			" ",
			"x",
			"f47ac10b-58cc-0372-8567-0e02b2c3d4",
			"f47ac10b-58cc-0372-8567-0e02b2c3d4790",
			"f47ac10b-58cc-0372-8567-0e02b2c3d47g",
			"f47ac10b058cc-0372-8567-0e02b2c3d479",
			"f47ac10b-58cc-0372-8567-0e02b2c3d479 ",
			" f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"g47ac10b58cc037285670e02b2c3d479",
			"urn:xxid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"{f47ac10b-58cc-0372-8567-0e02b2c3d47z}",
		} {
			b.WriteString(show(fmt.Sprintf("%q", s), s))
		}
		return b.String()
	})

	nanolize.Scenario("scan_byte_slices_of_length_0_to_40", func() string {
		var b strings.Builder
		for n := 0; n <= 40; n++ {
			src := make([]byte, n)
			for i := range src {
				src[i] = "0123456789abcdef"[(i+n)%16]
			}
			b.WriteString(show(fmt.Sprintf("%d bytes %q", n, src), src))
		}
		return b.String()
	})

	nanolize.Scenario("scan_text_bytes_in_each_parse_form", func() string {
		var b strings.Builder
		for _, s := range []string{
			"f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
			"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
			"f47ac10b58cc037285670e02b2c3d479",
			"f47ac10b-58cc-0372-8567-0e02b2c3d47g",
			"f47ac10b-58cc-03",
		} {
			b.WriteString(show(fmt.Sprintf("bytes of %q", s), []byte(s)))
		}
		return b.String()
	})

	nanolize.Scenario("scan_sixteen_bytes_then_change_source", func() string {
		src := []byte{
			0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72,
			0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79,
		}
		var u uuid.UUID
		err := u.Scan(src)
		out := fmt.Sprintf("scan: err=%s uuid=%x\n", errText(err), [16]byte(u))
		for i := range src {
			src[i] = 0
		}
		out += fmt.Sprintf("after source zeroed: uuid=%x source=%x\n", [16]byte(u), src)
		return out
	})

	nanolize.Scenario("scan_unsupported_source_types", func() string {
		text := "f47ac10b-58cc-0372-8567-0e02b2c3d479"
		var nilString *string
		var nilUUID *uuid.UUID
		var b strings.Builder
		b.WriteString(show("int", 6))
		b.WriteString(show("int8", int8(6)))
		b.WriteString(show("int64", int64(6)))
		b.WriteString(show("uint64", uint64(6)))
		b.WriteString(show("float32", float32(1.5)))
		b.WriteString(show("float64", 1.5))
		b.WriteString(show("bool", true))
		b.WriteString(show("rune", 'f'))
		b.WriteString(show("byte", byte('f')))
		b.WriteString(show("time", time.Unix(0, 0)))
		b.WriteString(show("string pointer", &text))
		b.WriteString(show("nil string pointer", nilString))
		b.WriteString(show("array of 16 bytes", [16]byte{1}))
		b.WriteString(show("uuid", uuid.Nil))
		b.WriteString(show("uuid pointer", nilUUID))
		b.WriteString(show("null uuid", uuid.NullUUID{}))
		b.WriteString(show("string slice", []string{text}))
		b.WriteString(show("rune slice", []rune(text)))
		b.WriteString(show("byte slice pointer", &[]byte{1}))
		b.WriteString(show("empty struct", struct{}{}))
		b.WriteString(show("error", errors.New("x")))
		b.WriteString(show("stringer", time.Second))
		return b.String()
	})

	nanolize.Scenario("scan_failure_then_success_on_one_uuid", func() string {
		var u uuid.UUID
		var b strings.Builder
		step := func(label string, src interface{}) {
			err := u.Scan(src)
			val, verr := u.Value()
			b.WriteString(fmt.Sprintf("%s: err=%s uuid=%x value=%v value_err=%v\n",
				label, errText(err), [16]byte(u), val, verr))
		}
		step("good string", "f47ac10b-58cc-0372-8567-0e02b2c3d479")
		step("bad string", "f47ac10b-58cc-0372-8567-0e02b2c3d4")
		step("bad hex string", "f47ac10b-58cc-0372-8567-zzzzzzzzzzzz")
		step("bad raw hex string", "0102030405060708090a0b0c0d0e0fzz")
		step("bad type", 6)
		step("short bytes", []byte{1, 2, 3})
		step("nil", nil)
		step("16 bytes", []byte("0123456789abcdef"))
		step("empty string", "")
		step("same 16 bytes again", []byte("0123456789abcdef"))
		step("zero uuid text", "00000000-0000-0000-0000-000000000000")
		return b.String()
	})

	nanolize.Scenario("scan_parse_failure_error_identity", func() string {
		var u uuid.UUID
		var b strings.Builder
		for _, s := range []string{
			"f47ac10b-58cc-0372-8567-0e02b2c3d47g",
			"f47ac10b-58cc-0372-8567-0e02b2c3d4",
			"urn:xxid:f47ac10b-58cc-0372-8567-0e02b2c3d479",
		} {
			err := u.Scan(s)
			b.WriteString(fmt.Sprintf("%q: err=%s is_format=%t is_length=%t is_urn=%t unwrapped_nil=%t\n",
				s, errText(err),
				errors.Is(err, uuid.ErrInvalidUUIDFormat),
				uuid.IsInvalidLengthError(err),
				errors.Is(err, uuid.ErrInvalidURNPrefix),
				errors.Unwrap(err) == nil))
		}
		return b.String()
	})

	nanolize.Scenario("value_of_fixed_uuids", func() string {
		var b strings.Builder
		for _, u := range []uuid.UUID{
			uuid.Nil,
			uuid.Max,
			startBytes,
			uuid.NameSpaceDNS,
			{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79},
		} {
			val, err := u.Value()
			b.WriteString(fmt.Sprintf("%x: value=%v type=%T err=%v\n", [16]byte(u), val, val, err))
		}
		return b.String()
	})

	nanolize.Scenario("value_scanned_back_as_string_and_bytes", func() string {
		src := uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}
		val, err := src.Value()
		out := fmt.Sprintf("value=%v err=%v\n", val, err)
		var fromValue, fromBytes uuid.UUID
		err = fromValue.Scan(val)
		out += fmt.Sprintf("scan value: err=%s uuid=%x same=%t\n", errText(err), [16]byte(fromValue), fromValue == src)
		err = fromBytes.Scan([]byte(fmt.Sprint(val)))
		out += fmt.Sprintf("scan bytes of value: err=%s uuid=%x same=%t\n", errText(err), [16]byte(fromBytes), fromBytes == src)
		return out
	})
}
