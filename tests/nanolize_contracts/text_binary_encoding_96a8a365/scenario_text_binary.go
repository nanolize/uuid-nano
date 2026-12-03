//go:build nanolize

package scenarios

import (
	"bytes"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// describeErr writes an error by its message and by what the package's
// exported matchers say of it.
func describeErr(err error) string {
	if err == nil {
		return "err=<nil>"
	}
	return fmt.Sprintf("err=%q length=%t format=%t urn=%t",
		err.Error(),
		uuid.IsInvalidLengthError(err),
		errors.Is(err, uuid.ErrInvalidUUIDFormat),
		errors.Is(err, uuid.ErrInvalidURNPrefix))
}

// showUnmarshalText gives the input to UnmarshalText of a UUID that holds
// 0x11 in every byte and writes what the UUID is afterwards.
func showUnmarshalText(in []byte) string {
	id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	err := id.UnmarshalText(in)
	_, parseErr := uuid.ParseBytes(in)
	return fmt.Sprintf("uuid=%s %s same_as_ParseBytes=%t", hex.EncodeToString(id[:]), describeErr(err), err == parseErr)
}

// showUnmarshalBinary does the same for UnmarshalBinary.
func showUnmarshalBinary(in []byte) string {
	id := uuid.UUID{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	err := id.UnmarshalBinary(in)
	return fmt.Sprintf("uuid=%s %s", hex.EncodeToString(id[:]), describeErr(err))
}

func showFromBytes(in []byte) string {
	id, err := uuid.FromBytes(in)
	return fmt.Sprintf("uuid=%s %s", hex.EncodeToString(id[:]), describeErr(err))
}

func showMarshalText(id uuid.UUID) string {
	text, err := id.MarshalText()
	return fmt.Sprintf("text=%q len=%d err=%v", text, len(text), err)
}

func showMarshalBinary(id uuid.UUID) string {
	bin, err := id.MarshalBinary()
	return fmt.Sprintf("bytes=%s len=%d err=%v", hex.EncodeToString(bin), len(bin), err)
}

func counting(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(i + 1)
	}
	return out
}

func init() {
	nanolize.Scenario("marshal_text_zero_uuid", func() string {
		return showMarshalText(uuid.UUID{})
	})
	nanolize.Scenario("marshal_text_all_ff_uuid", func() string {
		return showMarshalText(uuid.UUID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	})
	nanolize.Scenario("marshal_text_one_byte_set_at_each_position", func() string {
		var lines []string
		for i := 0; i < 16; i++ {
			var id uuid.UUID
			id[i] = 0xa0 + byte(i)
			text, err := id.MarshalText()
			lines = append(lines, fmt.Sprintf("%d %s %v", i, text, err))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("marshal_text_twice_after_overwriting_first_result", func() string {
		id := uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79}
		first, err1 := id.MarshalText()
		for i := range first {
			first[i] = '?'
		}
		second, err2 := id.MarshalText()
		return fmt.Sprintf("first=%q %v\nsecond=%q %v\nuuid=%s", first, err1, second, err2, hex.EncodeToString(id[:]))
	})

	nanolize.Scenario("unmarshal_text_nil_input", func() string {
		return showUnmarshalText(nil)
	})
	nanolize.Scenario("unmarshal_text_38_bytes_square_brackets", func() string {
		return showUnmarshalText([]byte("[f47ac10b-58cc-0372-8567-0e02b2c3d479]"))
	})
	nanolize.Scenario("unmarshal_text_38_bytes_no_brackets_at_all", func() string {
		return showUnmarshalText([]byte("xf47ac10b-58cc-0372-8567-0e02b2c3d479x"))
	})
	nanolize.Scenario("unmarshal_text_38_bytes_only_opening_brace", func() string {
		return showUnmarshalText([]byte("{f47ac10b-58cc-0372-8567-0e02b2c3d4790"))
	})
	nanolize.Scenario("unmarshal_text_urn_prefix_mixed_case", func() string {
		return showUnmarshalText([]byte("uRn:UuId:F47ac10B-58cC-0372-8567-0E02b2c3D479"))
	})
	nanolize.Scenario("unmarshal_text_45_bytes_prefix_with_quote_and_newline", func() string {
		return showUnmarshalText([]byte("ur\"\n\tuid:f47ac10b-58cc-0372-8567-0e02b2c3d479"))
	})
	nanolize.Scenario("unmarshal_text_45_bytes_prefix_missing_colon", func() string {
		return showUnmarshalText([]byte("urn:uuid-f47ac10b-58cc-0372-8567-0e02b2c3d479"))
	})
	nanolize.Scenario("unmarshal_text_urn_prefix_then_bad_hex", func() string {
		return showUnmarshalText([]byte("urn:uuid:f47ac10b-58cc-0372-8567-0e02b2c3d4zz"))
	})
	nanolize.Scenario("unmarshal_text_36_bytes_all_hyphens", func() string {
		return showUnmarshalText([]byte(strings.Repeat("-", 36)))
	})
	nanolize.Scenario("unmarshal_text_36_bytes_hex_where_hyphens_belong", func() string {
		return showUnmarshalText([]byte("f47ac10b058cc0037208567a0e02b2c3d479"))
	})
	nanolize.Scenario("unmarshal_text_36_bytes_each_hyphen_replaced_in_turn", func() string {
		const good = "f47ac10b-58cc-0372-8567-0e02b2c3d479"
		var lines []string
		for _, pos := range []int{8, 13, 18, 23} {
			in := []byte(good)
			in[pos] = '_'
			lines = append(lines, fmt.Sprintf("%d %s", pos, showUnmarshalText(in)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("unmarshal_text_36_bytes_bad_hex_digit_at_each_position", func() string {
		const good = "f47ac10b-58cc-0372-8567-0e02b2c3d479"
		var lines []string
		for pos := 0; pos < len(good); pos++ {
			if good[pos] == '-' {
				continue
			}
			in := []byte(good)
			in[pos] = 'g'
			lines = append(lines, fmt.Sprintf("%d %s", pos, showUnmarshalText(in)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("unmarshal_text_32_bytes_with_hyphens_inside", func() string {
		return showUnmarshalText([]byte("f47ac10b-58cc-0372-8567-0e02b2c3"))
	})
	nanolize.Scenario("unmarshal_text_32_bytes_mixed_case_hex", func() string {
		return showUnmarshalText([]byte("F47aC10b58Cc037285670E02b2C3d479"))
	})
	nanolize.Scenario("unmarshal_text_canonical_with_trailing_newline", func() string {
		return showUnmarshalText([]byte("f47ac10b-58cc-0372-8567-0e02b2c3d479\n"))
	})
	nanolize.Scenario("unmarshal_text_canonical_with_leading_space", func() string {
		return showUnmarshalText([]byte(" f47ac10b-58cc-0372-8567-0e02b2c3d479"))
	})
	nanolize.Scenario("unmarshal_text_36_bytes_of_non_ascii", func() string {
		return showUnmarshalText([]byte(strings.Repeat("\xc3\xa9", 18)))
	})
	nanolize.Scenario("unmarshal_text_lengths_0_to_46_of_zero_digits", func() string {
		var lines []string
		for n := 0; n <= 46; n++ {
			lines = append(lines, fmt.Sprintf("%d %s", n, showUnmarshalText(bytes.Repeat([]byte("0"), n))))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("unmarshal_text_success_then_failure_then_success", func() string {
		var id uuid.UUID
		var lines []string
		for _, in := range []string{
			"{f47ac10b-58cc-0372-8567-0e02b2c3d479}",
			"f47ac10b-58cc-0372-8567",
			"f47ac10b-58cc-0372-8567-0e02b2c3d4xx",
			"000102030405060708090a0b0c0d0e0f",
			"000102030405060708090a0b0c0d0e0f",
		} {
			err := id.UnmarshalText([]byte(in))
			text, _ := id.MarshalText()
			lines = append(lines, fmt.Sprintf("%s -> %s %s", in, text, describeErr(err)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("unmarshal_text_input_slice_unchanged", func() string {
		in := []byte("URN:UUID:F47AC10B-58CC-0372-8567-0E02B2C3D479")
		var id uuid.UUID
		err := id.UnmarshalText(in)
		return fmt.Sprintf("input=%s uuid=%s %s", in, id, describeErr(err))
	})

	nanolize.Scenario("marshal_binary_zero_uuid", func() string {
		return showMarshalBinary(uuid.UUID{})
	})
	nanolize.Scenario("marshal_binary_counting_uuid", func() string {
		var id uuid.UUID
		copy(id[:], counting(16))
		return showMarshalBinary(id)
	})
	nanolize.Scenario("marshal_binary_result_overwritten_then_marshaled_again", func() string {
		var id uuid.UUID
		copy(id[:], counting(16))
		first, err1 := id.MarshalBinary()
		for i := range first {
			first[i] = 0xee
		}
		second, err2 := id.MarshalBinary()
		return fmt.Sprintf("first=%x %v\nsecond=%x %v\nuuid=%x", first, err1, second, err2, id[:])
	})
	nanolize.Scenario("unmarshal_binary_nil_input", func() string {
		return showUnmarshalBinary(nil)
	})
	nanolize.Scenario("unmarshal_binary_lengths_0_to_33", func() string {
		var lines []string
		for n := 0; n <= 33; n++ {
			lines = append(lines, fmt.Sprintf("%d %s", n, showUnmarshalBinary(counting(n))))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("unmarshal_binary_4096_bytes", func() string {
		return showUnmarshalBinary(make([]byte, 4096))
	})
	nanolize.Scenario("unmarshal_binary_canonical_text_as_bytes", func() string {
		return showUnmarshalBinary([]byte("f47ac10b-58cc-0372-8567-0e02b2c3d479"))
	})
	nanolize.Scenario("unmarshal_binary_16_ascii_bytes", func() string {
		return showUnmarshalBinary([]byte("0123456789abcdef"))
	})
	nanolize.Scenario("unmarshal_binary_input_overwritten_afterwards", func() string {
		in := counting(16)
		var id uuid.UUID
		err := id.UnmarshalBinary(in)
		for i := range in {
			in[i] = 0
		}
		return fmt.Sprintf("uuid=%x input=%x %s", id[:], in, describeErr(err))
	})
	nanolize.Scenario("unmarshal_binary_success_then_failure_then_success", func() string {
		var id uuid.UUID
		var lines []string
		for _, in := range [][]byte{counting(16), counting(15), counting(17), bytes.Repeat([]byte{0xab}, 16), nil} {
			err := id.UnmarshalBinary(in)
			bin, _ := id.MarshalBinary()
			lines = append(lines, fmt.Sprintf("%d bytes -> %x %s", len(in), bin, describeErr(err)))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("from_bytes_lengths_0_15_16_17", func() string {
		var lines []string
		for _, n := range []int{0, 15, 16, 17} {
			lines = append(lines, fmt.Sprintf("%d %s", n, showFromBytes(counting(n))))
		}
		return strings.Join(lines, "\n")
	})
	nanolize.Scenario("from_bytes_nil_input", func() string {
		return showFromBytes(nil)
	})
	nanolize.Scenario("from_bytes_input_overwritten_afterwards", func() string {
		in := counting(16)
		id, err := uuid.FromBytes(in)
		for i := range in {
			in[i] = 0xff
		}
		return fmt.Sprintf("uuid=%s input=%x %s", id, in, describeErr(err))
	})
	nanolize.Scenario("binary_of_text_of_binary", func() string {
		var id uuid.UUID
		err1 := id.UnmarshalBinary(counting(16))
		text, err2 := id.MarshalText()
		var back uuid.UUID
		err3 := back.UnmarshalText(text)
		bin, err4 := back.MarshalBinary()
		return fmt.Sprintf("text=%s bytes=%x errs=%v,%v,%v,%v", text, bin, err1, err2, err3, err4)
	})

	nanolize.Scenario("xml_element_and_attribute_use_text", func() string {
		type item struct {
			XMLName xml.Name  `xml:"item"`
			Key     uuid.UUID `xml:"key,attr"`
			ID      uuid.UUID `xml:"id"`
		}
		in := item{
			Key: uuid.UUID{0xf4, 0x7a, 0xc1, 0x0b, 0x58, 0xcc, 0x03, 0x72, 0x85, 0x67, 0x0e, 0x02, 0xb2, 0xc3, 0xd4, 0x79},
			ID:  uuid.UUID{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		}
		out, err := xml.Marshal(in)
		var back item
		err2 := xml.Unmarshal([]byte(`<item key="{F47AC10B-58CC-0372-8567-0E02B2C3D479}"><id>urn:uuid:00010203-0405-0607-0809-0a0b0c0d0e0f</id></item>`), &back)
		return fmt.Sprintf("xml=%s err=%v\nkey=%s id=%s err=%v", out, err, back.Key, back.ID, err2)
	})
}
