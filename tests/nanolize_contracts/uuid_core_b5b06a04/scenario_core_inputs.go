//go:build nanolize

package uuid_core_scenarios

import (
	"fmt"
	"strings"

	"nanolize"

	"github.com/google/uuid"
)

// showParse gives one input to Parse, ParseBytes and Validate and shows
// what each of them answers.
func showParse(in string) string {
	var sb strings.Builder
	u, err := uuid.Parse(in)
	if err != nil {
		fmt.Fprintf(&sb, "Parse: error %s\n", err.Error())
	} else {
		fmt.Fprintf(&sb, "Parse: %s version=%s variant=%s\n", u.String(), u.Version().String(), u.Variant().String())
	}
	b, err := uuid.ParseBytes([]byte(in))
	if err != nil {
		fmt.Fprintf(&sb, "ParseBytes: error %s\n", err.Error())
	} else {
		fmt.Fprintf(&sb, "ParseBytes: %s\n", b.URN())
	}
	if err := uuid.Validate(in); err != nil {
		fmt.Fprintf(&sb, "Validate: error %s length_error=%t\n", err.Error(), uuid.IsInvalidLengthError(err))
	} else {
		sb.WriteString("Validate: ok\n")
	}
	return sb.String()
}

func showMustParse(in string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "panic: " + fmt.Sprint(r)
		}
	}()
	return uuid.MustParse(in).String()
}

func showCompare(a, b string) string {
	x, y := uuid.MustParse(a), uuid.MustParse(b)
	return fmt.Sprintf("%d %d %d", uuid.Compare(x, y), uuid.Compare(y, x), uuid.Compare(x, x))
}

// cycle gives the bytes start, start+1, ... again and again.
type cycle struct{ next byte }

func (c *cycle) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = c.next
		c.next++
	}
	return len(p), nil
}

func init() {
	nanolize.Scenario("canonical_lower_case", func() string {
		return showParse("f47ac10b-58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("canonical_upper_case_version_1", func() string {
		return showParse("F47AC10B-58CC-1372-A567-0E02B2C3D479")
	})
	nanolize.Scenario("canonical_all_zero", func() string {
		return showParse("00000000-0000-0000-0000-000000000000")
	})
	nanolize.Scenario("canonical_all_f", func() string {
		return showParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
	})
	nanolize.Scenario("canonical_microsoft_variant", func() string {
		return showParse("f47ac10b-58cc-4372-d567-0e02b2c3d479")
	})
	nanolize.Scenario("canonical_dash_in_digit_position", func() string {
		return showParse("f47ac10b-58cc-4372-8567-0e02b2c3d4-9")
	})
	nanolize.Scenario("canonical_digit_in_dash_position", func() string {
		return showParse("f47ac10b058cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("canonical_letter_g_last", func() string {
		return showParse("f47ac10b-58cc-4372-8567-0e02b2c3d47g")
	})
	nanolize.Scenario("canonical_leading_space_35_digits", func() string {
		return showParse(" f47ac10b-58cc-4372-8567-0e02b2c3d47")
	})
	nanolize.Scenario("urn_lower_case_prefix", func() string {
		return showParse("urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("urn_mixed_case_prefix", func() string {
		return showParse("uRN:Uuid:F47AC10B-58CC-6372-8567-0E02B2C3D479")
	})
	nanolize.Scenario("urn_wrong_prefix", func() string {
		return showParse("urn:guid:f47ac10b-58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("urn_prefix_with_tab_and_quote", func() string {
		return showParse("urn:\t\"id\":f47ac10b-58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("urn_right_prefix_bad_body", func() string {
		return showParse("urn:uuid:f47ac10b+58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("braced", func() string {
		return showParse("{f47ac10b-58cc-4372-8567-0e02b2c3d479}")
	})
	nanolize.Scenario("round_brackets_instead_of_braces", func() string {
		return showParse("(f47ac10b-58cc-4372-8567-0e02b2c3d479)")
	})
	nanolize.Scenario("opening_brace_only_then_digit", func() string {
		return showParse("{f47ac10b-58cc-4372-8567-0e02b2c3d4790")
	})
	nanolize.Scenario("closing_brace_missing_opening", func() string {
		return showParse("0f47ac10b-58cc-4372-8567-0e02b2c3d479}")
	})
	nanolize.Scenario("braced_bad_body", func() string {
		return showParse("{f47ac10b-58cc-4372-8567-0e02b2c3d47x}")
	})
	nanolize.Scenario("raw_hex_lower_case", func() string {
		return showParse("f47ac10b58cc437285670e02b2c3d479")
	})
	nanolize.Scenario("raw_hex_upper_case_future_variant", func() string {
		return showParse("F47AC10B58CC8372E5670E02B2C3D479")
	})
	nanolize.Scenario("raw_hex_with_one_dash", func() string {
		return showParse("f47ac10b-58cc437285670e02b2c3d47")
	})
	nanolize.Scenario("empty_input", func() string {
		return showParse("")
	})
	nanolize.Scenario("one_byte", func() string {
		return showParse("f")
	})
	nanolize.Scenario("length_31", func() string {
		return showParse("f47ac10b58cc437285670e02b2c3d47")
	})
	nanolize.Scenario("length_33", func() string {
		return showParse("f47ac10b58cc437285670e02b2c3d4790")
	})
	nanolize.Scenario("length_35", func() string {
		return showParse("f47ac10b-58cc-4372-8567-0e02b2c3d47")
	})
	nanolize.Scenario("length_37_trailing_newline", func() string {
		return showParse("f47ac10b-58cc-4372-8567-0e02b2c3d479\n")
	})
	nanolize.Scenario("length_44_short_urn", func() string {
		return showParse("urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d47")
	})
	nanolize.Scenario("length_46_long_urn", func() string {
		return showParse("urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d4790")
	})
	nanolize.Scenario("braced_urn_length_47", func() string {
		return showParse("{urn:uuid:f47ac10b-58cc-4372-8567-0e02b2c3d479}")
	})
	nanolize.Scenario("must_parse_braced", func() string {
		return showMustParse("{F47AC10B-58CC-4372-8567-0E02B2C3D479}")
	})
	nanolize.Scenario("must_parse_empty", func() string {
		return showMustParse("")
	})
	nanolize.Scenario("must_parse_wrong_urn_prefix", func() string {
		return showMustParse("URN:UUID=f47ac10b-58cc-4372-8567-0e02b2c3d479")
	})
	nanolize.Scenario("must_parse_bad_raw_hex", func() string {
		return showMustParse("f47ac10b58cc437285670e02b2c3d4zz")
	})
	nanolize.Scenario("compare_differs_in_last_byte", func() string {
		return showCompare("f47ac10b-58cc-4372-8567-0e02b2c3d479", "f47ac10b-58cc-4372-8567-0e02b2c3d47a")
	})
	nanolize.Scenario("compare_high_bit_first_byte", func() string {
		return showCompare("80000000-0000-0000-0000-000000000000", "7fffffffffffffffffffffffffffffff")
	})
	nanolize.Scenario("strings_of_three_uuids", func() string {
		list := uuid.UUIDs{
			uuid.MustParse("F47AC10B58CC437285670E02B2C3D479"),
			{},
			uuid.MustParse("urn:uuid:00010203-0405-0607-0809-0a0b0c0d0e0f"),
		}
		return strings.Join(list.Strings(), "\n")
	})
	nanolize.Scenario("strings_of_empty_list", func() string {
		return fmt.Sprintf("%d items", len(uuid.UUIDs{}.Strings()))
	})
	nanolize.Scenario("version_and_variant_names", func() string {
		var sb strings.Builder
		for _, v := range []uuid.Version{0, 9, 15, 16, 200} {
			sb.WriteString(v.String() + "\n")
		}
		for _, v := range []uuid.Variant{0, 1, 2, 3, 4, 5, 200} {
			sb.WriteString(v.String() + "\n")
		}
		return sb.String()
	})
	nanolize.Scenario("variant_at_each_top_three_bits", func() string {
		var sb strings.Builder
		for top := 0; top < 8; top++ {
			var u uuid.UUID
			u[8] = byte(top<<5) | 0x1f
			fmt.Fprintf(&sb, "%02x %s\n", u[8], u.Variant().String())
		}
		return sb.String()
	})
	nanolize.Scenario("pool_enabled_three_uuids_then_disabled_two", func() string {
		uuid.SetRand(&cycle{next: 0x20})
		defer uuid.SetRand(nil)
		uuid.EnableRandPool()
		var sb strings.Builder
		for i := 0; i < 3; i++ {
			sb.WriteString(uuid.New().String() + "\n")
		}
		uuid.DisableRandPool()
		for i := 0; i < 2; i++ {
			sb.WriteString(uuid.New().String() + "\n")
		}
		return sb.String()
	})
	nanolize.Scenario("pool_seventeen_uuids_last_two", func() string {
		uuid.SetRand(&cycle{next: 0x07})
		defer uuid.SetRand(nil)
		uuid.EnableRandPool()
		defer uuid.DisableRandPool()
		var last, before uuid.UUID
		for i := 0; i < 17; i++ {
			before = last
			last = uuid.New()
		}
		return before.String() + "\n" + last.String()
	})
	nanolize.Scenario("clock_sequence_from_source_bytes_fe_ff", func() string {
		uuid.SetRand(&cycle{next: 0xfe})
		defer uuid.SetRand(nil)
		uuid.SetClockSequence(-1)
		return fmt.Sprintf("%d", uuid.ClockSequence())
	})
}
